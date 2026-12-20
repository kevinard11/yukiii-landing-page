package logging

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWazuhSinkProbesOnlyWithPendingLogs(t *testing.T) {
	queuePath := filepath.Join(t.TempDir(), "syslog.log")
	if err := os.WriteFile(queuePath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	probes := 0
	sink := &WazuhSink{
		queuePath: queuePath,
		ctx:       context.Background(),
		probe: func(context.Context) error {
			probes++
			return errors.New("uji pengiriman saat Wazuh tidak tersedia")
		},
	}

	sink.flushPending()
	if probes != 0 {
		t.Fatalf("antrean kosong: probe = %d, ingin 0", probes)
	}

	record := "event uji\n"
	if err := os.WriteFile(queuePath, []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	sink.flushPending()
	pending, err := os.ReadFile(queuePath)
	if err != nil {
		t.Fatal(err)
	}
	if probes != 1 || string(pending) != record {
		t.Fatalf("probe = %d, antrean = %q", probes, pending)
	}
}
