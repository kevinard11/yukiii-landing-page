# CI KevInside

Workflow `push.yml` berjalan pada setiap push atau melalui tombol Run workflow. Gunakan tab Actions untuk melihat hasil dan mengunduh coverage Go
serta Vitest. Workflow ini membangun image untuk Compose dan K3s di runner.

- Backend menjalankan golangci-lint, Go Test dengan coverage, dan govulncheck.
- Frontend menjalankan ESLint, Vitest dengan coverage, Vite, dan npm audit.
- Integrasi menggunakan PostgreSQL sementara dan skrip pengujian migrasi,
  query, autentikasi, sesi, serta API. Tes MinIO membutuhkan image fixture lokal.
- Gitleaks memeriksa commit yang diuji, Semgrep memeriksa source, dan Trivy
  memeriksa dependency serta image. Pemindaian Trivy menggagalkan job saat
  menemukan kerentanan HIGH atau CRITICAL.

Untuk menjalankan bagian utama secara lokal, gunakan `go test ./...` dari
backend, lalu `npm ci`, `npm run lint`, `npm test`, dan `npm run build` dari
frontend. Jalankan `sh scripts/test-security.sh` dari root dengan Docker aktif.

Baseline verifikasi lokal menggunakan Go 1.26.3. govulncheck melaporkan
temuan pada toolchain tersebut dan dependency seperti pgx. Workflow memakai
patch Go terbaru yang tersedia di seri 1.26. Tinjau hasil pemindaian sebelum
menjadikan job ini syarat merge.


Pada GitHub Rulesets untuk `main`, aktifkan Require a pull request before
merging dan Require status checks to pass. Pilih check `CI required` dari GitHub
Actions setelah workflow dijalankan. Check ini gagal jika salah satu job gagal,
dilewati, atau dibatalkan. Aktifkan juga Require branches to be up to date before
merging agar commit terbaru diuji terhadap main.
