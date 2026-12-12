package config

import (
	"crypto/x509"
	"fmt"
	"os"
)

// EdgeTLSRoots menambahkan CA gateway ke CA sistem tanpa menonaktifkan verifikasi TLS.
func EdgeTLSRoots(path string) (*x509.CertPool, error) {
	if path == "" {
		return nil, nil
	}
	pem, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("baca CA gateway: %w", err)
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("baca CA sistem: %w", err)
	}
	if !roots.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("file CA gateway tidak berisi sertifikat PEM")
	}
	return roots, nil
}
