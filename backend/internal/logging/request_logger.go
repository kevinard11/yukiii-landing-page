package logging

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"errors"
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

// Config mendefinisikan komponen pencatatan aktivitas dan pengiriman log.
type Config struct {
	ApplicationName  string
	Hostname         string
	TrustedProxies   string
	GatewayTokenFile string
	BufferSize       int
}

// RequestLogger mendefinisikan komponen pencatatan aktivitas dan pengiriman log.
type RequestLogger struct {
	application  string
	hostname     string
	processID    string
	trusted      []netip.Prefix
	gatewayToken string
	buffer       *MemoryBuffer
	sink         LogSink
}

// NewRequestLogger membuat request logger dan menyiapkan dependency yang dibutuhkan.
func NewRequestLogger(config Config, output io.Writer, additionalSinks ...LogSink) (*RequestLogger, error) {
	trusted, err := parseTrustedProxies(config.TrustedProxies)
	if err != nil {
		return nil, err
	}
	// Baca token sekali saat startup. Token disimpan di file privat, bukan pada header log.
	gatewayToken := ""
	if config.GatewayTokenFile != "" {
		rawToken, err := os.ReadFile(config.GatewayTokenFile)
		if err != nil {
			return nil, fmt.Errorf("baca token gateway: %w", err)
		}
		gatewayToken = strings.TrimSpace(string(rawToken))
		if decoded, err := hex.DecodeString(gatewayToken); err != nil || len(decoded) != 32 {
			return nil, errors.New("token gateway audit harus 32 byte dalam format hex")
		}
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
		application:  safeSyslogToken(config.ApplicationName),
		hostname:     safeSyslogToken(config.Hostname),
		processID:    strconv.Itoa(os.Getpid()),
		trusted:      trusted,
		gatewayToken: gatewayToken,
		buffer:       buffer,
		sink:         newMultiSink(sinks...),
	}, nil
}

// RecentLogs mengambil log terakhir.
func (l *RequestLogger) RecentLogs() []string {
	return l.buffer.Recent()
}

// Middleware menjalankan middleware untuk pencatatan dan pengiriman log.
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

// isSwaggerAssetRequest memeriksa swagger asset request untuk pencatatan dan pengiriman log.
func isSwaggerAssetRequest(requestPath string) bool {
	if requestPath == "/swagger/index.html" {
		return false
	}
	return requestPath == "/swagger" || strings.HasPrefix(requestPath, "/swagger/") || strings.HasPrefix(requestPath, "/swagger-")
}

// clientIP Menentukan IP client dengan memperhatikan proxy yang dipercaya.
func (l *RequestLogger) clientIP(request *http.Request) string {
	if l.gatewayToken == "" {
		return resolveClientIP(request.RemoteAddr, request.Header, l.trusted)
	}
	// Dalam mode gateway, header IP hanya dipercaya jika Nginx menyertakan token privat.
	tokens := request.Header.Values("X-Kevinside-Gateway-Token")
	addresses := request.Header.Values("X-Kevinside-Client-IP")
	// Traefik menghapus header IP khusus dan membentuk X-Real-IP dari koneksi.
	// Header ini tetap membutuhkan token privat dan hanya boleh berisi satu IP.
	if len(addresses) == 0 {
		addresses = request.Header.Values("X-Real-IP")
	}
	if len(tokens) == 1 && len(addresses) == 1 &&
		subtle.ConstantTimeCompare([]byte(tokens[0]), []byte(l.gatewayToken)) == 1 {
		if address, err := netip.ParseAddr(addresses[0]); err == nil {
			return address.Unmap().String()
		}
	}
	return resolveClientIP(request.RemoteAddr, request.Header, nil)
}

// ClientIP exposes the trusted-proxy-aware client IP resolver to other middleware.
func (l *RequestLogger) ClientIP(request *http.Request) string {
	return l.clientIP(request)
}

// formatSyslog Membentuk header dan isi pesan menggunakan format RFC5424.
func (l *RequestLogger) formatSyslog(timestamp time.Time, severity int, message string) string {
	priority := 16*8 + severity // local0 facility
	return fmt.Sprintf("<%d>1 %s %s %s %s HTTP - %s", priority,
		timestamp.Format(time.RFC3339Nano), l.hostname, l.application, l.processID, message)
}

// safeSyslogToken Membersihkan nilai header supaya tidak merusak format syslog.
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

// statusWriter mendefinisikan komponen pencatatan aktivitas dan pengiriman log.
type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader menulis header untuk pencatatan dan pengiriman log.
func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

// Write menjalankan write untuk pencatatan dan pengiriman log.
func (w *statusWriter) Write(content []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(content)
}

// Unwrap menyediakan response writer asli.
func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
