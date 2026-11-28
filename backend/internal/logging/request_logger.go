package logging

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultBufferSize = 50

type Config struct {
	ApplicationName string
	Hostname        string
	TrustedProxies  string
	BufferSize      int
}

type RequestLogger struct {
	application string
	hostname    string
	processID   string
	trusted     []netip.Prefix
	buffer      *MemoryBuffer
	sink        LogSink
}

func NewRequestLogger(config Config, output io.Writer, additionalSinks ...LogSink) (*RequestLogger, error) {
	trusted, err := parseTrustedProxies(config.TrustedProxies)
	if err != nil {
		return nil, err
	}
	if config.ApplicationName == "" {
		config.ApplicationName = "kevinside-api"
	}
	if config.Hostname == "" {
		config.Hostname, _ = os.Hostname()
	}
	if config.Hostname == "" {
		config.Hostname = "kevinside"
	}
	if config.BufferSize == 0 {
		config.BufferSize = defaultBufferSize
	}
	buffer := NewMemoryBuffer(config.BufferSize)
	var sinks []LogSink
	sinks = append(sinks, buffer)
	if output != nil {
		sinks = append(sinks, newWriterSink(output))
	}
	sinks = append(sinks, additionalSinks...)
	return &RequestLogger{
		application: safeSyslogToken(config.ApplicationName),
		hostname:    safeSyslogToken(config.Hostname),
		processID:   strconv.Itoa(os.Getpid()),
		trusted:     trusted,
		buffer:      buffer,
		sink:        newMultiSink(sinks...),
	}, nil
}

func (l *RequestLogger) RecentLogs() []string {
	return l.buffer.Recent()
}

func (l *RequestLogger) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isSwaggerAssetRequest(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		startedAt := time.Now()
		requestContext, audit := withRequestAudit(r.Context())
		request := r.WithContext(requestContext)
		writer := &statusWriter{ResponseWriter: w}
		panicked := false
		defer func() {
			panicValue := recover()
			if panicValue != nil {
				panicked = true
				if writer.status == 0 {
					writer.status = http.StatusInternalServerError
				}
			}
			status := writer.status
			if status == 0 {
				if request.Context().Err() != nil {
					status = 499 // client closed request
				} else {
					status = http.StatusOK
				}
			}
			elapsed := time.Since(startedAt)
			message := requestMessage(audit.Actor(), l.clientIP(request), request, status, elapsed.Milliseconds(), panicked)
			line := l.formatSyslog(time.Now().UTC(), syslogSeverity(status, panicked), message)
			_ = l.sink.WriteLog(context.Background(), line)
			if panicValue != nil {
				panic(panicValue)
			}
		}()
		next.ServeHTTP(writer, request)
	})
}

func isSwaggerAssetRequest(requestPath string) bool {
	if requestPath == "/swagger/index.html" {
		return false
	}
	return requestPath == "/swagger" || strings.HasPrefix(requestPath, "/swagger/") || strings.HasPrefix(requestPath, "/swagger-")
}

func (l *RequestLogger) clientIP(request *http.Request) string {
	return resolveClientIP(request.RemoteAddr, request.Header, l.trusted)
}

func (l *RequestLogger) formatSyslog(timestamp time.Time, severity int, message string) string {
	priority := 16*8 + severity // local0 facility
	return fmt.Sprintf("<%d>1 %s %s %s %s HTTP - %s", priority,
		timestamp.Format(time.RFC3339Nano), l.hostname, l.application, l.processID, message)
}

func safeSyslogToken(value string) string {
	value = strings.Map(func(character rune) rune {
		if character <= 0x20 || character > 0x7e {
			return '_'
		}
		return character
	}, value)
	if value == "" || value == "-" {
		return "kevinside"
	}
	return value
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(content []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(content)
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
