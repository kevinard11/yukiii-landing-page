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

Periksa perubahan terlebih dahulu:

```bash
make git-status
```

Untuk menambahkan semua perubahan, membuat commit dengan pesan pilihan Anda, lalu push:

```bash
make git-commit-push MESSAGE="Tambah script Docker dasar"
```

`MESSAGE` wajib diisi. Jika kosong atau tidak diberikan, target akan berhenti dengan petunjuk penggunaan. Target ini menambahkan perubahan repository kecuali file `.DS_Store` dan cache `frontend/.vite/`. Periksa `make git-status` terlebih dahulu untuk memastikan perubahan yang akan disertakan.

Jika perubahan sudah di-commit dan hanya perlu di-push:

```bash
make git-push
```

Target `git-push` mendorong commit pada branch aktif ke upstream yang sudah disetel. Jika branch belum memiliki upstream, target memakai remote bernama `origin` dan menyetelnya.

Untuk melakukan langkah-langkah tersebut secara manual:

```bash
git add .
git commit -m "Update starter project"
git push
```

## Struktur

```text
.
├── backend/        # API Go
├── frontend/       # Vue.js + Vite
├── docker-compose.yml
└── Makefile
```
