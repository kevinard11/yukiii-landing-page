# Starter Vue.js + Go

Starter project ini berisi frontend Vue dengan Vite dan backend API Go. Anda dapat menjalankannya dengan Docker atau langsung di komputer.

## Docker

Pastikan Docker Desktop/Engine aktif, lalu jalankan dari folder project:

```bash
make up
```

Container berjalan di background sehingga prompt terminal langsung kembali. Buka <http://localhost:5173>. Endpoint backend tersedia di <http://localhost:8080/api/health>. PostgreSQL tersedia di `localhost:5432`.

Database awal: `kevinside`, user: `kevinside`, password development default: `local_dev_password`. Anda dapat mengganti password dengan mengatur `POSTGRES_PASSWORD` di file `.env` pada root project. Dari container backend, host database nantinya adalah `postgres` dan port `5432`.

Setiap perintah start PostgreSQL melalui Makefile memastikan database `kevinside` tersedia dan menerapkan script SQL yang belum dijalankan dari folder `database/`. Riwayat disimpan pada tabel `public.schema_scripts`, termasuk nama file, checksum SHA-256, dan waktu penerapan. Namai script baru dengan urutan tiga digit, misalnya `003_add_user_email.sql`. Jika file script yang sudah diterapkan berubah, proses akan berhenti dan meminta Anda meninjau file tersebut. Untuk menjalankan ulang, hapus baris script itu dari tabel `schema_scripts` di DBeaver lalu jalankan `make dev-postgres`.

Menghapus baris riwayat tidak membatalkan perubahan SQL yang sudah dilakukan. Setiap script dijalankan dalam satu transaksi sehingga script yang gagal akan di-rollback. Sebelum menjalankan ulang script yang berhasil sebelumnya, pastikan script aman dijalankan lagi pada data saat ini atau batalkan dulu perubahan sebelumnya secara manual. Tabel `"user"` memakai `password_hash` untuk menyimpan hash password; `updated_at` diperbarui otomatis saat baris berubah. File setup ada di `database/`.

Backend terhubung ke PostgreSQL dengan pool koneksi pada `backend/internal/database/`. API `GET http://localhost:8080/user` mengembalikan daftar user tanpa menyertakan `password_hash`. Akun `admin` dibuat dari hash bcrypt pada `database/002_seed_admin.sql` jika username tersebut belum ada.

Login tersedia melalui `POST http://localhost:8080/login` dengan JSON `{"username":"admin","password":"<password>"}`. Respons sukses berisi `user` dan JWT `token` yang berlaku 24 jam. JWT ditandatangani dengan HS256; `JWT_SECRET` minimal 32 karakter. Untuk development, Makefile dan Compose menyediakan secret default. Ganti melalui variabel `JWT_SECRET` di `.env` sebelum memakai deployment.

```bash
make logs     # ikuti log Docker; Ctrl+C untuk keluar dari tampilan log
make ps       # status container
make down     # hentikan dan hapus container/network
make build    # build image tanpa menjalankan container
make restart  # restart container
```

Tanpa Make, gunakan `docker compose up --build -d` untuk mulai dan `docker compose down` untuk berhenti.

## Development lokal tanpa Docker

Pasang Go, Node.js/npm, Make, dan Docker Desktop/Engine. Aplikasi frontend dan backend berjalan langsung di komputer, sedangkan PostgreSQL berjalan di container. Jalankan:

```bash
make dev
```

PostgreSQL, frontend, dan backend berjalan di background, lalu prompt langsung kembali. Jika dependency Vite belum terpasang, Make memasangnya. Buka <http://localhost:5173>.

Untuk menjalankan hanya PostgreSQL beserta pemeriksaan database dan schema, gunakan `make dev-postgres`. Database tersedia di `localhost:5432`. Target ini membuat ulang container PostgreSQL agar bind mount terbaru untuk folder `database/` terpasang; volume data bernama tetap dipertahankan.

Perintah terpisah:

```bash
make dev-frontend
make dev-backend
```

Perintah tersebut juga berjalan di background. Setelah mengubah kode Go, jalankan `make backend-reload` untuk membangun ulang dan memulai ulang backend. Untuk PostgreSQL, gunakan:

```bash
make dev-postgres-start   # jalankan database saja
make dev-postgres-logs    # ikuti log PostgreSQL
make dev-postgres-stop    # hentikan database
make dev-postgres-reload  # terapkan ulang konfigurasi Compose dengan membuat ulang container
```

Untuk kontrol seluruh proses development:

```bash
make dev-logs       # ikuti log frontend, backend, dan PostgreSQL
make backend-logs   # ikuti log backend saja
make frontend-logs  # ikuti log frontend saja
make dev-stop       # hentikan frontend/backend lokal dan semua container Compose
```

`make dev-stop` memeriksa PID service dan listener pada port `5173`/`8080`, menunggu proses berhenti, lalu mencoba menghentikannya paksa jika masih hidup. Pemindaian proses orphan menggunakan `lsof` (tersedia bawaan di macOS). Perintah gagal dengan pesan PID jika sistem operasi menolak sinyal berhenti; file PID tidak dihapus sebelum proses terkonfirmasi berhenti.

`dev-postgres-reload` mempertahankan volume data dan menjalankan ulang pemeriksaan schema. Variabel inisialisasi seperti `POSTGRES_USER`, `POSTGRES_DB`, dan `POSTGRES_PASSWORD` hanya berlaku saat volume database masih kosong; mengganti nilainya setelah database dibuat tidak mengubah user, database, atau password yang sudah ada. Jika tabel dihapus, proses ensure membuat tabel kosong kembali; data yang sudah terhapus tidak dapat dipulihkan tanpa backup.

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

`MESSAGE` wajib diisi. Jika kosong atau tidak diberikan, target akan berhenti dengan petunjuk penggunaan. Target ini mengecualikan `.DS_Store` dan perubahan file runtime pada folder `backend/tmp/` serta `frontend/tmp/`. Periksa `make git-status` terlebih dahulu untuk memastikan perubahan yang akan disertakan.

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
