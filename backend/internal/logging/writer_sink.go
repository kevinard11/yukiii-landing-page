package logging

import (
	"context"
	"io"
	"log"
	"sync"
)

type writerSink struct {
	mu     sync.Mutex
	logger *log.Logger
}

func newWriterSink(writer io.Writer) LogSink {
	if writer == nil {
		return nil
	}
	return &writerSink{logger: log.New(writer, "", 0)}
}

func (s *writerSink) WriteLog(_ context.Context, line string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logger.Print(line)
	return nil
}
