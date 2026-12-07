package business

import (
	"testing"
	"time"
)

func TestTOTPRFC6238AndReplay(t *testing.T) {
	secret := []byte("12345678901234567890")
	now := time.Unix(59, 0)
	code := "287082" // Enam digit terakhir dari vektor HMAC-SHA1 RFC 6238 (94287082).
	step, ok := matchedTOTPStep(secret, now, code, -1)
	if !ok || step != 1 {
		t.Fatalf("kode RFC 6238 ditolak: step=%d", step)
	}
	if _, ok := matchedTOTPStep(secret, now, code, step); ok {
		t.Fatal("kode yang sudah dipakai diterima kembali")
	}
	if _, ok := matchedTOTPStep(secret, now.Add(30*time.Second), code, -1); !ok {
		t.Fatal("kode interval sebelumnya ditolak dalam batas toleransi")
	}
	if _, ok := matchedTOTPStep(secret, now.Add(60*time.Second), code, -1); ok {
		t.Fatal("kode kedaluwarsa diterima")
	}
}
