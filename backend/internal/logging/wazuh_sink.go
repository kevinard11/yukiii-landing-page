package logging

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	defaultWazuhRetryInterval = 5 * time.Second
	defaultWazuhQueueLimit    = 10 << 20 // 10 MiB
	wazuhProbeTimeout         = 1500 * time.Millisecond
)

// WazuhSinkConfig configures a persistent, asynchronous syslog forwarder.
type WazuhSinkConfig struct {
	SyslogAddress string
	ProbeAddress  string
	Probe         func(context.Context) error
	QueuePath     string
	RetryInterval time.Duration
	MaxQueueBytes int64
}

// WazuhSink persists request logs locally and forwards them over UDP when the
// Wazuh API port is reachable. Local persistence keeps Wazuh outages separate
// from API availability.
type WazuhSink struct {
	syslogAddress string
	probeAddress  string
	probe         func(context.Context) error
	queuePath     string
	retryInterval time.Duration
	maxQueueBytes int64

	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

// NewWazuhSink membuat wazuh sink dan menyiapkan dependency yang dibutuhkan.
func NewWazuhSink(config WazuhSinkConfig) (*WazuhSink, error) {
	if _, _, err := net.SplitHostPort(config.SyslogAddress); err != nil {
		return nil, fmt.Errorf("alamat syslog Wazuh tidak valid: %w", err)
	}
	if config.Probe == nil {
		if _, _, err := net.SplitHostPort(config.ProbeAddress); err != nil {
			return nil, fmt.Errorf("alamat pemeriksaan Wazuh tidak valid: %w", err)
		}
	}
	if strings.TrimSpace(config.QueuePath) == "" {
		return nil, errors.New("path antrean syslog Wazuh wajib diisi")
	}
	if config.RetryInterval <= 0 {
		config.RetryInterval = defaultWazuhRetryInterval
	}
	if config.MaxQueueBytes <= 0 {
		config.MaxQueueBytes = defaultWazuhQueueLimit
	}
	if err := os.MkdirAll(filepath.Dir(config.QueuePath), 0o750); err != nil {
		return nil, fmt.Errorf("buat direktori antrean syslog Wazuh: %w", err)
	}
	queue, err := os.OpenFile(config.QueuePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("buka antrean syslog Wazuh: %w", err)
	}
	if err := queue.Close(); err != nil {
		return nil, fmt.Errorf("tutup antrean syslog Wazuh: %w", err)
	}
	if err := recoverQueueTail(config.QueuePath); err != nil {
		return nil, fmt.Errorf("pulihkan antrean syslog Wazuh: %w", err)
	}
	// Context ini memberi sinyal penghentian khusus untuk goroutine forwarding log.
	ctx, cancel := context.WithCancel(context.Background())
	sink := &WazuhSink{
		syslogAddress: config.SyslogAddress,
		probeAddress:  config.ProbeAddress,
		probe:         config.Probe,
		queuePath:     config.QueuePath,
		retryInterval: config.RetryInterval,
		maxQueueBytes: config.MaxQueueBytes,
		ctx:           ctx,
		cancel:        cancel,
		done:          make(chan struct{}),
	}
	// Goroutine ini mengirim log di background sehingga request API tidak menunggu Wazuh.
	go sink.forwardLoop()
	return sink, nil
}

// recoverQueueTail memulihkan queue tail untuk pencatatan dan pengiriman log.
func recoverQueueTail(queuePath string) error {
	content, err := os.ReadFile(queuePath)
	if err != nil {
		return err
	}
	if len(content) == 0 || content[len(content)-1] == '\n' {
		return nil
	}
	lastCompleteRecord := bytes.LastIndexByte(content, '\n') + 1
	queue, err := os.OpenFile(queuePath, os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := queue.Truncate(int64(lastCompleteRecord)); err != nil {
		_ = queue.Close()
		return err
	}
	if err := queue.Sync(); err != nil {
		_ = queue.Close()
		return err
	}
	return queue.Close()
}

// WriteLog durably queues a single line. It never performs network I/O.
func (s *WazuhSink) WriteLog(_ context.Context, line string) error {
	line = strings.NewReplacer("\r", " ", "\n", " ").Replace(line)
	record := []byte(line + "\n")

	s.mu.Lock()
	defer s.mu.Unlock()
	info, err := os.Stat(s.queuePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("periksa antrean syslog Wazuh: %w", err)
	}
	if info != nil && info.Size()+int64(len(record)) > s.maxQueueBytes {
		return fmt.Errorf("antrean syslog Wazuh mencapai batas %d byte", s.maxQueueBytes)
	}
	queue, err := os.OpenFile(s.queuePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("buka antrean syslog Wazuh: %w", err)
	}
	if _, err := queue.Write(record); err != nil {
		_ = queue.Close()
		return fmt.Errorf("simpan log ke antrean Wazuh: %w", err)
	}
	if err := queue.Sync(); err != nil {
		_ = queue.Close()
		return fmt.Errorf("sinkronkan antrean Wazuh: %w", err)
	}
	if err := queue.Close(); err != nil {
		return fmt.Errorf("tutup antrean Wazuh: %w", err)
	}
	return nil
}

// Close stops the background forwarder. Any records not yet sent remain on disk.
func (s *WazuhSink) Close() {
	s.cancel()
	<-s.done
}

// forwardLoop meneruskan loop untuk pencatatan dan pengiriman log.
func (s *WazuhSink) forwardLoop() {
	// Tutup channel done agar pemanggil Close mengetahui goroutine ini sudah selesai.
	defer close(s.done)
	ticker := time.NewTicker(s.retryInterval)
	// Hentikan ticker saat goroutine selesai agar timer tidak terus berjalan.
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.flushPending()
		}
	}
}

// flushPending mengirim pending untuk pencatatan dan pengiriman log.
func (s *WazuhSink) flushPending() {
	// Lewati probe jaringan saat tidak ada log yang menunggu.
	info, err := os.Stat(s.queuePath)
	if err != nil || info.Size() == 0 {
		return
	}

	// Pertahankan antrean saat probe Wazuh gagal.
	if s.probe != nil {
		ctx, cancel := context.WithTimeout(s.ctx, wazuhProbeTimeout)
		err := s.probe(ctx)
		cancel()
		if err != nil {
			return
		}
	} else {
		probe, err := net.DialTimeout("tcp", s.probeAddress, wazuhProbeTimeout)
		if err != nil {
			return
		}
		_ = probe.Close()
	}

	s.mu.Lock()
	pending, err := os.ReadFile(s.queuePath)
	s.mu.Unlock()
	if err != nil || len(pending) == 0 {
		return
	}

	connection, err := net.DialTimeout("udp", s.syslogAddress, wazuhProbeTimeout)
	if err != nil {
		return
	}
	// Tutup koneksi UDP setelah proses pengiriman log selesai.
	defer connection.Close()

	var sentBytes int
	for _, record := range bytesLines(pending) {
		message := wazuhCompatibleSyslog(record.line)
		if _, err := connection.Write([]byte(message)); err != nil {
			break
		}
		sentBytes = record.end
	}
	if sentBytes > 0 {
		s.removeSentPrefix(sentBytes)
	}
}

// queuedLine mendefinisikan komponen pencatatan aktivitas dan pengiriman log.
type queuedLine struct {
	line string
	end  int
}

// bytesLines Memecah isi file queue menjadi log lengkap yang siap dikirim.
func bytesLines(content []byte) []queuedLine {
	lines := make([]queuedLine, 0)
	start := 0
	for index, value := range content {
		if value != '\n' {
			continue
		}
		lines = append(lines, queuedLine{line: string(content[start:index]), end: index + 1})
		start = index + 1
	}
	return lines
}

// removeSentPrefix Menghapus bagian queue yang sudah berhasil diteruskan ke Wazuh.
func (s *WazuhSink) removeSentPrefix(sentBytes int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	content, err := os.ReadFile(s.queuePath)
	if err != nil || sentBytes > len(content) {
		return
	}
	temporaryPath := s.queuePath + ".tmp"
	temporary, err := os.OpenFile(temporaryPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, writeErr := temporary.Write(content[sentBytes:])
	syncErr := temporary.Sync()
	closeErr := temporary.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		_ = os.Remove(temporaryPath)
		return
	}
	if err := os.Rename(temporaryPath, s.queuePath); err != nil {
		_ = os.Remove(temporaryPath)
	}
}

// Wazuh 4.x's syslog predecoder expects an RFC3164 header. The application
// keeps its RFC5424 line for stdout and only normalizes the forwarded copy.
func wazuhCompatibleSyslog(line string) string {
	separator := " HTTP - "
	messageStart := strings.Index(line, separator)
	if messageStart < 0 {
		return line + "\n"
	}
	header := strings.Fields(line[:messageStart])
	if len(header) != 5 {
		return line + "\n"
	}
	timestamp, err := time.Parse(time.RFC3339Nano, header[1])
	if err != nil {
		return line + "\n"
	}
	return fmt.Sprintf("%s %s %s[%s]: %s\n",
		timestamp.Format("Jan _2 15:04:05"), header[2], header[3], header[4], line[messageStart+len(separator):])
}
