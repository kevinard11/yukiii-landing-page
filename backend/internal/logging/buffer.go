package logging

import (
	"context"
	"sync"
)

// LogSink accepts a formatted syslog line. Implementations can forward the
// same message to another destination, such as a remote syslog server.
type LogSink interface {
	WriteLog(ctx context.Context, line string) error
}

// MemoryBuffer keeps the most recent log lines in process memory.
type MemoryBuffer struct {
	mu       sync.RWMutex
	entries  []string
	capacity int
	next     int
	count    int
}

// NewMemoryBuffer membuat memory buffer dan menyiapkan dependency yang dibutuhkan.
func NewMemoryBuffer(capacity int) *MemoryBuffer {
	if capacity < 1 {
		capacity = 50
	}
	return &MemoryBuffer{entries: make([]string, capacity), capacity: capacity}
}

// WriteLog menulis log untuk pencatatan dan pengiriman log.
func (b *MemoryBuffer) WriteLog(_ context.Context, line string) error {
	b.mu.Lock()
	b.entries[b.next] = line
	b.next = (b.next + 1) % b.capacity
	if b.count < b.capacity {
		b.count++
	}
	b.mu.Unlock()
	return nil
}

// Recent returns a copy of buffered lines from oldest to newest.
func (b *MemoryBuffer) Recent() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	lines := make([]string, 0, b.count)
	start := b.next - b.count
	if start < 0 {
		start += b.capacity
	}
	for i := 0; i < b.count; i++ {
		lines = append(lines, b.entries[(start+i)%b.capacity])
	}
	return lines
}

// multiSink mendefinisikan komponen pencatatan aktivitas dan pengiriman log.
type multiSink struct {
	sinks []LogSink
}

// newMultiSink Membuat satu sink yang meneruskan log ke beberapa tujuan.
func newMultiSink(sinks ...LogSink) LogSink {
	return multiSink{sinks: sinks}
}

// WriteLog menulis log untuk pencatatan dan pengiriman log.
func (m multiSink) WriteLog(ctx context.Context, line string) error {
	var firstErr error
	for _, sink := range m.sinks {
		if sink == nil {
			continue
		}
		if err := sink.WriteLog(ctx, line); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
