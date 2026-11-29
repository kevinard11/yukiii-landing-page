package logging

import (
	"context"
	"io"
	"log"
	"sync"
)

// writerSink mendefinisikan komponen pencatatan aktivitas dan pengiriman log.
type writerSink struct {
	mu     sync.Mutex
	logger *log.Logger
}

// newWriterSink Membungkus io.Writer agar dapat menerima baris log.
func newWriterSink(writer io.Writer) LogSink {
	if writer == nil {
		return nil
	}
	return &writerSink{logger: log.New(writer, "", 0)}
}

// WriteLog menulis log untuk pencatatan dan pengiriman log.
func (s *writerSink) WriteLog(_ context.Context, line string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logger.Print(line)
	return nil
}
