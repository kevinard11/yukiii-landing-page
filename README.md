# Starter Vue.js + Go

Starter project ini berisi frontend Vue dengan Vite dan backend API Go. Anda dapat menjalankannya dengan Docker atau langsung di komputer.

## Docker

Pastikan Docker Desktop/Engine aktif, lalu jalankan dari folder project:

```bash
make up
```

Container berjalan di background sehingga prompt terminal langsung kembali. Buka <http://localhost:5173>. Endpoint backend tersedia di <http://localhost:8080/api/health>.

```bash
make logs     # ikuti log Docker; Ctrl+C untuk keluar dari tampilan log
make ps       # status container
make down     # hentikan dan hapus container/network
make build    # build image tanpa menjalankan container
make restart  # restart container
```

Tanpa Make, gunakan `docker compose up --build -d` untuk mulai dan `docker compose down` untuk berhenti.

## Development lokal tanpa Docker

Pasang Go, Node.js/npm, dan Make. Docker tidak diperlukan. Jalankan:

```bash
make dev
```

Frontend dan backend berjalan di background, lalu prompt langsung kembali. Jika dependency Vite belum terpasang, Make memasangnya. Buka <http://localhost:5173>.

Perintah terpisah:

```bash
make dev-frontend
make dev-backend
```

Perintah tersebut juga berjalan di background. Setelah mengubah kode Go, jalankan `make backend-reload` untuk membangun ulang dan memulai ulang backend. Untuk kontrol proses lokal:

```bash
make dev-logs       # ikuti log frontend dan backend
make backend-logs   # ikuti log backend saja
make frontend-logs  # ikuti log frontend saja
make dev-stop       # hentikan frontend dan backend lokal
```

Proxy API memakai `localhost:8080` saat dijalankan lokal dan `backend:8080` saat dijalankan dengan Docker Compose.

GNU Make tersedia umum di Linux/macOS. Di Windows gunakan WSL atau Git Bash dengan GNU Make dan Docker Desktop.

## Push perubahan ke Git

Periksa status repository dengan `make git-status`. Commit perubahan terlebih dahulu, lalu jalankan:

```bash
git add .
git commit -m "Update starter project"
make git-push
```

Target `git-push` mendorong commit pada branch aktif ke upstream yang sudah disetel. Jika branch belum memiliki upstream, target memakai remote bernama `origin` dan menyetelnya. Perubahan yang belum di-commit tidak ikut ter-push.

## Struktur

```text
.
├── backend/        # API Go
├── frontend/       # Vue.js + Vite
├── docker-compose.yml
└── Makefile
```
