# Starter Vue.js + Go

Starter project ini berisi frontend Vue dengan Vite dan backend API Go. Anda dapat menjalankannya dengan Docker atau langsung di komputer.

## Menjalankan KevInside di laptop

Terdapat tiga pilihan. Jalankan perintah dari root repository KevInside.

- **Development lokal:** nyalakan Docker Desktop untuk PostgreSQL, lalu jalankan `make dev`. Frontend tersedia di <http://localhost:5173>; backend berjalan di port 8080. Frontend mengikuti perubahan kode; gunakan `make backend-reload` untuk membangun ulang backend. Hentikan dengan `make dev-stop`.
- **Docker Compose:** nyalakan Docker Desktop, lalu jalankan `make up`. Aplikasi tersedia di <http://localhost:5173>. Hentikan container dengan `make down`.
- **Kubernetes lokal di VM Multipass:** jalankan `make k8s-local` setelah VM `kevinside-k3s` dan K3s siap, lalu buka <http://localhost:5174>. Deployment dan port forwarding berjalan di background; lihat progres dengan `make k8s-local-logs`. Hentikan aplikasi dan port forwarding milik script dengan `make k8s-local-stop`. Rincian persiapan dan troubleshooting ada di [panduan Kubernetes](kubernetes/README.md).

Kubernetes memakai PostgreSQL dan volume sendiri, terpisah dari database Docker Compose; data tidak otomatis tersalin. Hindari menjalankan dua service pada port host yang sama. Endpoint `/api/health` membutuhkan autentikasi dan dapat mengembalikan HTTP 401 tanpa sesi/token. MinIO dan Wazuh bersifat opsional untuk startup backend; fitur yang memerlukan layanan tersebut membutuhkan konfigurasi dan service yang tersedia.

### Pengaturan sesi untuk tiap mode

Dev dan Compose menggunakan origin `http://localhost:5173` atau `http://127.0.0.1:5173`; K3s lokal menggunakan port `5174`. Masing-masing memakai nama cookie default terpisah: `kevinside_dev_session`, `kevinside_docker_session`, dan `kevinside_k3s_session`. Browser tidak membedakan cookie berdasarkan port; pemisahan nama mencegah sesi saling menimpa. Setelah pembaruan, login kembali pada setiap mode. Dev dan Compose sama-sama menggunakan port host 5173/8080, sehingga perlu dijalankan bergantian kecuali port dan origin dikonfigurasi ulang.

Untuk fitur yang membutuhkan MinIO dan Wazuh lokal, jalankan `make up` di masing-masing repo
`yukiii-minio` dan `yukiii-wazuh`, lalu pilih `make dev` atau `make up` di KevInside.
Backend membaca CA gateway dari `EDGE_TLS_CA_FILE` untuk koneksi HTTPS ke MinIO dan probe Wazuh.
Target dev dan Compose memasangnya otomatis. Agar browser dapat membuka URL gambar MinIO,
CA lokal juga perlu dipercaya oleh browser atau sistem operasi.

Untuk K3s, `AUTH_ALLOWED_ORIGINS`, `AUTH_COOKIE_NAME`, dan `PASSWORD_RESET_URL` tersedia pada `kubernetes/overlays/local/config.env`; jalankan ulang deployment agar perubahan environment masuk ke Pod. Untuk dev/Compose, `.env` dapat mengatur `AUTH_ALLOWED_ORIGINS` dan `AUTH_COOKIE_NAME`. Nilai `AUTH_COOKIE_NAME` yang diisi eksplisit akan mengganti nama cookie default pada kedua mode tersebut. Jangan gunakan daftar origin lokal ini sebagai konfigurasi production.

IP audit ditentukan dari koneksi langsung kecuali proxy yang menghubungi backend tercantum dalam `TRUSTED_PROXIES`. Vite lokal saat ini meneruskan request ke backend, sehingga backend dapat melihat IP Vite/Pod, bukan IP pengguna asli. Di VPS, atur NGINX agar membersihkan atau membentuk header `X-Forwarded-For` secara tepercaya, teruskan rantai proxy yang benar, dan konfigurasikan `TRUSTED_PROXIES` hanya untuk proxy yang benar-benar dikendalikan. Pastikan juga jaringan mencegah akses langsung ke backend yang bisa melewati proxy. IP publik asli hanya dapat dicatat jika seluruh hop meneruskan alamat asli dengan benar; NAT, CDN, atau gateway dapat mengubah alamat yang terlihat. Jangan percaya seluruh jaringan Pod tanpa isolasi karena Pod lain dapat memalsukan header.

Migration `database/022_seed_terraform_kubernetes_guide.sql` menambahkan halaman panduan Terraform dan Kubernetes milik admin saat bootstrap database. Migrasi tidak menimpa halaman yang sudah ada.

Ketiga mode memakai folder `database/` dan `ensure-db.sh` yang sama. `make dev` menjalankan bootstrap Compose sebelum backend host; `make up` dan `docker compose up` menggunakan service `migrations` yang harus selesai sebelum backend; `make k8s-local` menjalankan Migration Job sebelum Deployment. Riwayat checksum `schema_scripts` berada pada masing-masing database, sehingga data pengguna tidak otomatis tersalin antar-volume. Menjalankan `make dev-backend` atau `docker compose up postgres` saja tidak menjalankan migrasi; gunakan `make dev-postgres` terlebih dahulu. Jangan jalankan migrasi bersamaan pada database yang sama.

Migrasi bawaan saat ini juga berisi akun dan contoh data development (termasuk admin awal dan akun Ainaya). Menonaktifkan token development tidak menghapus akun tersebut. Seed ini perlu ditinjau dan dipisahkan sebelum digunakan pada database production; migrasi lokal ini belum menjadi kebijakan seed production.

## Docker

Pastikan Docker Desktop/Engine aktif, lalu jalankan dari folder project:

```bash
make up
```

Container berjalan di background sehingga prompt terminal langsung kembali. Buka <http://localhost:5173>. Endpoint backend tersedia di <http://localhost:8080/api/health>. PostgreSQL tersedia di `localhost:5432`.

Pada mode development (`APP_ENV` kosong atau `development`), `make up` juga menjalankan pgAdmin di <http://localhost:5050>. Login default lokal: `admin@kevinside.dev` / `local_pgadmin_password`; ganti dengan `PGADMIN_EMAIL` dan `PGADMIN_PASSWORD` di `.env`. Server PostgreSQL `kevinside` sudah didaftarkan otomatis di pgAdmin, dengan host `postgres` dan port `5432`. Untuk keamanan, ubah kredensial lokal dan jangan gunakan default development di production. pgAdmin hanya dipasang pada profile Compose `dev`; saat production, gunakan `APP_ENV=production make up` agar pgAdmin tidak ikut dijalankan.

Database awal: `kevinside`, user: `kevinside`, password development default: `local_dev_password`. Anda dapat mengganti password dengan mengatur `POSTGRES_PASSWORD` di file `.env` pada root project. Dari container backend, host database nantinya adalah `postgres` dan port `5432`.

Setiap perintah start PostgreSQL melalui Makefile memastikan database `kevinside` tersedia dan menerapkan script SQL yang belum dijalankan dari folder `database/`. Riwayat disimpan pada tabel `public.schema_scripts`, termasuk nama file, checksum SHA-256, dan waktu penerapan. Namai script baru dengan urutan tiga digit, misalnya `003_add_user_email.sql`. Jika file script yang sudah diterapkan berubah, proses akan berhenti dan meminta Anda meninjau file tersebut. Untuk menjalankan ulang, hapus baris script itu dari tabel `schema_scripts` di DBeaver lalu jalankan `make dev-postgres`.

Migration `database/016_soft_delete.sql` menambahkan kolom `is_deleted` ke semua tabel aplikasi dan tabel pencatatan schema. Penghapusan melalui API mempertahankan row PostgreSQL dengan mengubah `is_deleted` menjadi `TRUE`; query normal menyembunyikan row tersebut. Penghapusan task juga menandai turunannya dan tautannya, sedangkan penghapusan halaman/album menandai metadata gambar/foto serta relasinya. Object gambar di MinIO tetap dihapus secara fisik oleh service sebelum metadata ditandai, sesuai kebutuhan storage.

Menghapus baris riwayat tidak membatalkan perubahan SQL yang sudah dilakukan. Setiap script dijalankan dalam satu transaksi sehingga script yang gagal akan di-rollback. Sebelum menjalankan ulang script yang berhasil sebelumnya, pastikan script aman dijalankan lagi pada data saat ini atau batalkan dulu perubahan sebelumnya secara manual. Tabel `"user"` memakai `password_hash` untuk menyimpan hash password; `updated_at` diperbarui otomatis saat baris berubah. File setup ada di `database/`.

Backend terhubung ke PostgreSQL dengan pool koneksi pada `backend/internal/database/`. Akun `admin` dibuat dari hash bcrypt pada `database/002_seed_admin.sql` jika username tersebut belum ada. Migration `003_user_profile_roles_and_password_reset.sql` menambahkan email wajib admin `drlobsterard@gmail.com`, role `admin`/`user`, tabel profile, dan penyimpanan token reset. Profile admin awal memakai nilai contoh (`Membaca`, `+620000000000`, `Administrator`) yang dapat diubah kemudian.

### Request logging

Middleware pada `backend/internal/logging/` mencatat seluruh request HTTP, termasuk request yang gagal autentikasi, error API, health check, Swagger, preflight CORS, dan route yang tidak dikenal. Pesan dikirim sebagai string syslog RFC 5424 dengan kalimat yang memuat IP sumber, username bila terautentikasi, aktivitas, method dan path, status HTTP, serta durasi. Contoh: `192.168.1.12 admin membuat task To-Do melalui POST "/todos"; request berhasil dengan HTTP 201 dalam 18 ms.` Username pada login sukses diambil dari hasil autentikasi. Body, password, bearer token, dan header Authorization tidak dicatat; query string juga tidak disertakan.

Logger menyimpan 50 baris terakhir dalam ring buffer di memori, menulis ke output aplikasi, dan secara opsional meneruskan salinan ke Wazuh. Baris lokal dapat dilihat melalui `make backend-logs` atau `docker compose logs -f backend`. Route baru tetap tercatat otomatis dengan pesan generik; untuk kalimat aktivitas yang lebih spesifik, tambahkan aturan pada `backend/internal/logging/activity.go`.

#### Integrasi Wazuh

Saat backend dijalankan dengan Docker Compose, Wazuh forwarding aktif secara default. `make up` memastikan external network `yukiii-logs` tersedia, lalu backend bergabung ke network tersebut dan mengirim ke `wazuh-syslog:514/udp`. Wazuh API TCP `55000` diperiksa secara berkala dari goroutine pengirim. Jika Wazuh tidak terjangkau, backend tetap menerima request dan menyimpan log untuk dikirim setelah Wazuh kembali tersedia. Antrean disimpan di volume Docker `wazuh_syslog_queue`, sehingga tetap ada setelah backend/container restart dan `make down` biasa. `make clean` menghapus volume tersebut.

Pengiriman Wazuh berjalan asynchronous dan dibatasi hingga 10 MiB antrean lokal; bila antrean penuh, log tetap tersedia di stdout dan ring buffer, tetapi salinan Wazuh baru tidak ditambahkan. Wazuh saat ini menerima syslog UDP, yang tidak memiliki acknowledgment. Karena itu antrean disimpan sampai probe Wazuh aktif dan paket berhasil diserahkan ke stack jaringan, tetapi UDP tidak dapat membuktikan bahwa setiap pesan diterima atau diindeks Wazuh. Pada saat backlog dikirim, duplikasi juga mungkin terjadi bila backend mati setelah mengirim paket namun sebelum menghapusnya dari antrean. RFC5424 yang digunakan logger dinormalisasi menjadi RFC3164 hanya untuk salinan Wazuh agar decoder Wazuh dapat membacanya.

Untuk menonaktifkan forwarding di Docker, set `WAZUH_SYSLOG_ENABLED=false` pada `.env` lalu jalankan ulang backend. Backend lokal melalui `make dev` menonaktifkan forwarding karena proses host tidak berada di external Docker network. Untuk perubahan endpoint/network di Compose, jalankan ulang dengan `make up`.

Secara default IP dicatat dari koneksi langsung (`RemoteAddr`). Jika backend berjalan di belakang Nginx atau reverse proxy GUI, isi `TRUSTED_PROXIES` dengan IP/CIDR proxy agar `X-Forwarded-For` atau `X-Real-IP` dapat dipercaya. Nilai ini harus hanya mencakup proxy yang Anda kendalikan; header dari sumber lain diabaikan. Contoh `.env`: `TRUSTED_PROXIES=172.20.20.10,172.20.20.0/24`.

### Dashboard dan pencarian ruang kerja

Setelah login, gunakan tautan di kanan judul daftar untuk membuka fitur atau klik salah satu entri untuk membuka detailnya. `GET /api/dashboard/summary` mempertahankan `todos` dan `pages`. Daftar `workspace` menambahkan hingga lima entri per fitur berdasarkan izin baca pengguna. Agenda Kalender tetap memakai widget tersendiri. Itinerary menampilkan agenda aktif hari ini hingga enam hari berikutnya. Resolusi menampilkan target tahun ini yang belum tercapai, termasuk target menurun. Draft Dokumen diurutkan dari tanggal pembuatan terbaru. Hari itinerary dan tahun resolusi mengikuti waktu Jakarta.

Ketik 2–100 karakter di pencarian ruang kerja. `GET /search?q=rapat` mengelompokkan hasil pribadi sesuai izin baca, termasuk Snippets bersama yang diizinkan. Relasi To-Do dan Pages hanya dimuat jika keduanya dapat dibaca. Pencarian lintas fitur tidak mengembalikan isi dokumen, foto agenda, kode snippet, atau surat Kapsul Waktu.

### To-Do API

Migration `database/008_todos.sql` membuat tabel `todos`; `database/009_todo_max_hierarchy_depth.sql` membatasi hierarki menjadi task utama dan satu tingkat subtask. Migration `database/010_todo_admin_examples.sql` menambahkan contoh task untuk admin. Migration diterapkan otomatis melalui `make dev-postgres` atau `make up`. Task dimiliki user dari bearer token. `parent_todo_id` membuat subtask langsung; subtask tidak dapat memiliki subtask sendiri. Parent harus milik user yang sama, dan menghapus parent menghapus turunannya. Kolom `position` mengatur urutan kartu dalam kolom status atau daftar subtask. Pages adalah fitur terpisah, dengan relasi opsional melalui `todo_links`.

| Method | Endpoint | Fungsi |
|---|---|---|
| POST | `/todos` | Membuat task atau subtask |
| GET | `/todos` | Daftar semua task milik user, termasuk subtask, untuk board; mendukung filter status, prioritas, tenggat, pencarian, dan pagination |
| GET | `/todos/{todo_id}` | Detail task, seluruh pohon subtask, dan progres penyelesaian |
| PATCH | `/todos/{todo_id}` | Mengubah task, status, posisi kartu, parent, atau tenggat |
| DELETE | `/todos/{todo_id}` | Menghapus task beserta seluruh turunannya |

`GET /todos` tanpa filter parent mengembalikan semua task user, termasuk subtask; gunakan `parent_todo_id` pada respons untuk membangun hubungan task di frontend. Untuk mengambil hanya subtask langsung dari satu parent, gunakan `GET /todos?parent_todo_id={todo_id}`. `GET /todos/{todo_id}` menyertakan subtask secara rekursif; tiap tingkat berisi `subtask_count`, `completed_subtask_count`, `descendant_count`, `completed_descendant_count`, dan `progress_percent`. Semua response task menyertakan `links`: referensi Pages memiliki `page_id`, `title`, dan `path` (`/pages/{page_id}`), sedangkan URL publik memiliki `url` serta `title` opsional. Pada PATCH, kirim `null` untuk menghapus `start_at`, `due_at`, atau melepaskan task dari parent. Field `links` yang tidak dikirim tidak berubah; `"links": []` menghapus semua link task. Perpindahan status tanpa `position` baru menempatkan task di bagian akhir kolom tujuan. Status yang tersedia adalah `todo`, `in_progress`, `blocked`, dan `done`; prioritas `low`, `medium`, `high`, dan `urgent`.

Task hanya dapat dipindahkan ke `done` jika semua subtask-nya sudah `done`. Jika masih ada yang terbuka, API merespons `409 Conflict` dengan jumlah task turunan yang belum selesai. Mengubah subtask dari `done` ke status lain akan membuka kembali induknya yang sebelumnya `done`. Membuat subtask terbuka di bawah task selesai juga membuka kembali induknya. Perubahan status hierarki dilakukan dalam transaksi.

Semua endpoint To-Do membutuhkan autentikasi. Kontrak lengkap request dan response tersedia di Swagger pada <http://localhost:8080/swagger/index.html>.

### Pages API

Migration `database/014_pages.sql` membuat tabel `pages` dan `page_images`; `database/015_todo_links.sql` membuat tabel penghubung `todo_links`; migration diterapkan otomatis melalui `make dev-postgres` atau `make up`. Setiap halaman dimiliki oleh user dari bearer token. Isi halaman disimpan sebagai dokumen JSON versi 1 yang terdiri dari blok `heading`, `paragraph`, `bullet_list`, `ordered_list`, `table`, `image`, `callout`, `quote`, atau `divider`. JSON blok disimpan di PostgreSQL; bytes gambar disimpan di MinIO dan tabel hanya menyimpan metadata serta `object_key`.

| Method | Endpoint | Fungsi |
|---|---|---|
| POST | `/pages` | Membuat halaman; `todo_ids` opsional menghubungkan halaman ke task |
| GET | `/pages` | Daftar halaman milik user, task terkait, dengan pagination `limit` dan `offset` |
| GET | `/pages/{page_id}` | Detail halaman, metadata gambar, dan task terkait |
| PATCH | `/pages/{page_id}` | Mengubah judul, dokumen blok, dan/atau task terkait |
| DELETE | `/pages/{page_id}` | Menghapus halaman dan gambar yang tercatat |
| POST | `/pages/{page_id}/images` | Upload gambar menggunakan multipart/form-data |
| GET | `/pages/{page_id}/images/{image_id}` | Metadata gambar dan presigned URL 15 menit |
| DELETE | `/pages/{page_id}/images/{image_id}` | Menghapus gambar dan metadata |

Ukuran maksimum satu gambar **1 MB (1.000.000 byte)**. Batas ini diatur pada `backend/internal/config/upload_limits.go` melalui `MaxPageImageSizeBytes`. Format mengikuti validasi gambar album: JPEG, PNG, GIF, WebP, serta subset SVG statis yang diperiksa keamanannya. Buat halaman terlebih dahulu, unggah gambar, lalu simpan `image_id` pada blok gambar. API hanya menerima image ID yang memang terdaftar pada halaman yang sama. Menghapus gambar juga menghapus blok gambar yang merujuknya dari dokumen.

Migration `015_todo_links.sql` memakai satu tabel untuk referensi Pages dan URL publik dari task. Pada `POST /todos`, `links` menerima elemen `{"type":"page","page_id":12}` atau `{"type":"url","url":"https://example.com/article","title":"Artikel referensi"}`. Pada `PATCH /todos/{todo_id}`, field `links` yang tidak dikirim mempertahankan hubungan lama, sedangkan array kosong menghapus seluruh links task. Pada `POST /pages`, `todo_ids` opsional menghubungkan halaman baru ke beberapa task; `PATCH /pages/{page_id}` menerima field yang sama untuk mengganti relasi, dan array kosong melepas semua task. GET pages menampilkan `linked_todos` berisi `todo_id`, `title`, dan path API `/todos/{todo_id}`. GET todos menampilkan link Pages dengan judul halaman dan path API `/pages/{page_id}`. Relasi hanya dapat dibuat antarobjek milik user yang sama; database menghapus relasi saat task atau halaman dihapus.

MinIO opsional untuk konten teks. Saat MinIO mati, membuat halaman, membaca halaman, serta mengubah judul atau blok non-gambar tetap dapat berjalan. Upload, mengambil URL akses gambar, dan menghapus gambar memerlukan MinIO. Menghapus halaman tanpa gambar tidak memerlukan MinIO; jika halaman memiliki gambar, backend menghapus object MinIO dahulu dan membatalkan penghapusan jika storage tidak tersedia. Semua endpoint memerlukan autentikasi dan membatasi data ke pemilik halaman. Browser menggunakan cookie sesi HttpOnly; Bearer token tetap tersedia untuk Swagger dan klien non-browser. Request/response terdokumentasi di Swagger pada <http://localhost:8080/swagger/index.html>.

Contoh membuat task dan memindahkannya ke kolom `in_progress`:

```bash
curl -X POST 'http://localhost:8080/todos' \
  -H 'Authorization: Bearer <token>' \
  -H 'Content-Type: application/json' \
  -d '{"title":"Siapkan environment development","priority":"high"}'

curl -X PATCH 'http://localhost:8080/todos/1' \
  -H 'Authorization: Bearer <token>' \
  -H 'Content-Type: application/json' \
  -d '{"status":"in_progress","position":1024}'
```

### Persiapan album dan MinIO

Migration `database/006_album_storage.sql` membuat tabel `albums` dan `photos`; migration `database/007_photo_notes.sql` menambahkan kolom `notes` pada foto. Migration diterapkan otomatis saat menjalankan `make dev-postgres` atau `make up`; riwayatnya dicatat pada `public.schema_scripts`. Tabel menyimpan metadata foto dan `object_key`; file foto berada di bucket MinIO. Endpoint hapus album menghapus object pada prefix MinIO sebelum menghapus record album beserta metadata foto.

Adapter object storage ada di `backend/internal/storage/`, dengan implementasi MinIO pada `backend/internal/storage/minio/`. Adapter menyediakan pemeriksaan bucket, pembuatan prefix album, upload, hapus object/prefix, dan presigned URL untuk digunakan oleh service album. Backend memeriksa akses dan keberadaan bucket saat startup jika `MINIO_ENDPOINT` diatur. Jika variabel itu kosong, koneksi MinIO dilewati agar aplikasi yang belum memakai album tetap dapat dijalankan; dalam kondisi ini `POST /albums` merespons 503 dan tidak membuat record. Bucket tidak dibuat otomatis; buat bucket privat `kevinside` melalui MinIO terlebih dahulu.

Saat `POST /albums` berhasil, service membuat record PostgreSQL lalu menulis folder marker kosong `album_id/` ke bucket `kevinside`, misalnya `kevinside/42/`. Upload mendukung JPEG (`.jpg`/`.jpeg`), PNG, GIF, WebP, dan subset SVG statis; ekstensi harus sesuai dengan signature isi. File maksimal 10 MiB dan SVG maksimal 1 MiB. SVG hanya menerima elemen gambar dan teks statis; script, event handler, style, DTD, serta referensi eksternal ditolak. Form upload dapat menyertakan field `notes` opsional (maksimal 2000 karakter), yang disimpan di tabel `photos`. URL akses foto yang dikembalikan oleh GET bersifat presigned dan berlaku selama 15 menit.

Konfigurasi backend: `MINIO_ENDPOINT`, `MINIO_DOCKER_ENDPOINT`, `MINIO_PUBLIC_ENDPOINT`, `MINIO_REGION`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, dan `MINIO_USE_SSL`. Buat access key khusus aplikasi yang hanya memiliki izin yang diperlukan pada bucket album; jangan pakai root credential MinIO untuk aplikasi atau frontend. `MINIO_ENDPOINT` dipakai backend Go yang berjalan langsung di laptop (biasanya `127.0.0.1:9000`). `MINIO_DOCKER_ENDPOINT` dipakai backend container; pada Docker Desktop biasanya `host.docker.internal:9000`. Jika kedua Compose memakai jaringan Docker eksternal yang sama, endpoint container dapat memakai nama service MinIO, misalnya `minio:9000`. `MINIO_PUBLIC_ENDPOINT` dipakai hanya untuk membentuk URL foto yang dibuka browser: untuk MinIO lokal laptop gunakan `localhost:9000`; untuk MinIO pada VM gunakan IP VM dan port S3-nya. `MINIO_REGION` default-nya `us-east-1`, sesuai default MinIO, dan perlu diubah bila server memakai region khusus. Nilai region eksplisit mencegah SDK mengirim request lokasi bucket saat membuat URL presigned.

Salin `.env.example` menjadi `.env`, lalu isi access key aplikasi MinIO. `make dev` tetap menjalankan backend langsung di laptop dan menggunakan `MINIO_ENDPOINT=127.0.0.1:9000`; `make up` tetap menjalankan backend di Docker dan menggunakan `MINIO_DOCKER_ENDPOINT=host.docker.internal:9000`. Kedua mode memakai `MINIO_PUBLIC_ENDPOINT=localhost:9000` karena browser mengakses MinIO melalui port laptop. Jika MinIO sedang mati, backend tetap berjalan; operasi foto akan gagal sementara dan pratinjau menampilkan pesan tidak tersedia.

Untuk mencoba MinIO VM tanpa mengganti konfigurasi lokal, jalankan `make configure-vm-services` setelah VM MinIO/Wazuh aktif. Perintah tersebut menyiapkan file lokal privat `.env.vm` serta `kubernetes/config.vm.env`. Gunakan `make dev-vm` untuk backend development yang mengakses MinIO/Wazuh VM, atau `make up-vm` untuk Docker Compose yang mengakses alamat VM. Kedua target memakai alamat VM sebagai endpoint internal sekaligus endpoint URL foto yang dibuka browser. `make dev`, `make up`, dan `make k8s-two-node` (alias: `make k8s-two-nodes`) tetap terpisah dari mode VM. Untuk K3s, file `kubernetes/config.vm.env` dipakai saat deploy jika tersedia.

Untuk backend lokal dengan `make dev`, variabel dari `.env` dimuat otomatis. Jika menjalankan binary backend secara langsung di luar Make, ekspor variabel environment yang sama sebelum menjalankannya:

```bash
cp .env.example .env
# Isi MINIO_ENDPOINT=127.0.0.1:9000, MINIO_PUBLIC_ENDPOINT=localhost:9000,
# MINIO_ACCESS_KEY, dan MINIO_SECRET_KEY di .env terlebih dahulu.
set -a
. ./.env
set +a
make dev-backend
```

Saat backend dimulai dengan konfigurasi MinIO aktif, log akan menyatakan bucket terhubung. Bila endpoint atau bucket tidak dapat diakses, backend mencatat error dan tetap berjalan; fitur yang membutuhkan storage dapat gagal sampai MinIO kembali tersedia.

### API user dan password

Dokumentasi interaktif tersedia pada <http://localhost:8080/swagger/index.html> dalam development. Untuk body request, UI menyediakan pilihan **JSON** atau **Isi lewat form**; nilai dari kolom form tetap dikirim sebagai JSON sesuai API. Spesifikasi OpenAPI/Swagger dapat ditemukan di `backend/docs/swagger.json` dan `backend/docs/swagger.yaml`. Untuk meregenerasi spesifikasi setelah menambah atau mengubah route/API, beri anotasi Swaggo pada handler di `backend/internal/api/`, lalu jalankan `make api-docs`. Contoh anotasi, model request/response, dan pendaftaran UI berada di `backend/internal/api/`, `backend/docs/`, serta `backend/internal/apidocs/`.

Swagger UI aktif secara default saat `APP_ENV` bukan `production`, dan tidak didaftarkan dalam production. Perilaku ini dapat diatur dengan `SWAGGER_ENABLED=true` atau `SWAGGER_ENABLED=false`. Bila menggunakan Docker, atur nilai tersebut di `.env`. Contoh menjalankan mode production: `APP_ENV=production make up`.

Login tersedia melalui `POST /login`. Kirim tepat satu field identitas (`identifier`, `username`, atau `email`) dan `password`. Contoh: `{"email":"drlobsterard@gmail.com","password":"<password>"}`. Respons sukses berisi user; JWT 24 jam dikirim sebagai cookie `HttpOnly`, bukan sebagai data yang dapat dibaca JavaScript. Role dikembalikan melalui `user.role.role_name` dan `user.role.role_description`. `GET /session` memvalidasi cookie dan memulihkan profil user setelah browser di-refresh; `POST /logout` menghapus cookie.

Cookie sesi menggunakan `Path=/`, host-only scope, `HttpOnly`, dan `SameSite=Lax`. `Secure` aktif otomatis pada `APP_ENV=production` dan dapat diaktifkan dengan `AUTH_COOKIE_SECURE=true` untuk environment HTTPS lain. Ini tetap bekerja bila TLS berhenti pada Nginx/WAF karena atribut `Secure` dikonfigurasi di KevInside, bukan ditebak dari koneksi internal backend. Jangan atur `Domain` atau rewrite `Path` pada cookie di reverse proxy.

Atur `AUTH_ALLOWED_ORIGINS` sebagai daftar origin frontend yang persis, dipisah koma, misalnya `https://kevinside.example.com`. Nilai ini dipakai untuk CORS credential dan validasi `Origin` pada operasi cookie yang mengubah data; wildcard tidak diterima. Saat production, variabel ini wajib diisi. Untuk arsitektur proxy yang disarankan, frontend dan API memakai satu origin publik: proxy menyajikan Vue lalu meneruskan prefix API seperti `/login`, `/session`, `/logout`, `/albums`, `/pages`, dan `/todos` ke backend. Proxy harus meneruskan header `Origin` dan cookie `Set-Cookie` apa adanya. Jika frontend dan API berada pada site berbeda, set `AUTH_COOKIE_SAME_SITE=none` dan `AUTH_COOKIE_SECURE=true`, lalu daftarkan origin frontend yang tepat.

Token bearer tetap didukung backend untuk Swagger dan klien non-browser. JWT ditandatangani dengan HS256; `JWT_SECRET` minimal 32 karakter. Untuk development, Makefile dan Compose menyediakan secret default. Ganti melalui variabel `JWT_SECRET` di `.env` sebelum deployment. Token development `ainayaaurelya` memakai principal dari user `admin`, sedangkan `ainayaaurel` memakai principal user `ainaya`; kedua akun harus aktif dan memiliki role yang sesuai. Token bypass aktif default di luar production dan nonaktif default pada `APP_ENV=production`; atur `DEV_TOKENS_ENABLED=false` untuk mematikannya secara eksplisit.

Login mengunci akun setelah batas kegagalan tercapai dalam jendela waktu kebijakan. Nilai awalnya 3 kegagalan dalam 1 menit dan durasi lock 5 menit. `lock_expires_at` dihitung sejak waktu akun dikunci. Setelah waktu itu lewat, password yang salah tetap tidak membuka akun; login dengan password yang benar membuka akun secara otomatis dan mencatat waktu pembukaan. Admin juga dapat membuka akun secara manual. Setiap event lock/unlock membuat notifikasi pada tabel umum `notifications` untuk akun terkait dan seluruh admin aktif. Pengguna hanya dapat membaca dan menandai notifikasi miliknya sendiri.

| Method | Endpoint | Akses | Fungsi |
|---|---|---|---|
| GET | `/admin/login-security/config` | Admin | Membaca kebijakan lockout |
| PATCH | `/admin/login-security/config` | Admin | Mengubah batas kegagalan, jendela menit, dan durasi lock |
| GET | `/admin/login-security/locked-users` | Admin | Melihat akun yang masih terkunci |
| POST | `/admin/login-security/users/{user_id}/unlock` | Admin | Membuka lock akun secara manual |
| GET | `/notifications` | Login | Membaca notifikasi milik pengguna, mendukung filter unread dan pagination |
| PATCH | `/notifications/{notification_id}/read` | Login | Menandai notifikasi milik sendiri telah dibaca |

Nilai kebijakan dapat diubah sebagian, misalnya `{"max_failed_attempts":5,"failure_window_minutes":10,"lock_duration_minutes":15}`. Batas valid: 1-20 percobaan, jendela 1-1440 menit, dan durasi 1-10080 menit. Migration `database/011_login_security.sql` membuat tabel kebijakan dan status lock per akun; `database/013_general_notifications.sql` membuat tabel notifikasi umum dan memindahkan histori notifikasi admin lama. `database/012_seed_ainaya_dev.sql` menambahkan user `ainaya` dengan role `user`, profile contoh, dan satu To-Do contoh.

| Method | Endpoint | Akses | Fungsi |
|---|---|---|---|
| GET | `/user` | Login | Daftar user beserta profile |
| GET | `/user/{user_id_atau_username}` | Login | Detail user beserta profile |
| POST | `/signup` | Publik | Membuat akun dengan role `user` dan profile |
| POST | `/user` | Admin | Membuat akun; role `user` secara default, dapat diisi `admin` atau `user` |
| PATCH | `/user/{user_id_atau_username}` | Pemilik akun atau admin | Mengubah username/email; password opsional |
| PATCH | `/password/change` | Login | Mengganti password dengan password sekarang |
| POST | `/reset-password` | Publik | Meminta link reset dengan body `{"email":"user@example.com"}` |
| PATCH | `/reset-password` | Publik | Mengatur password baru dengan body `{"token":"<token-dari-email>","new_password":"..."}` |
| POST | `/albums` | Login | Membuat album untuk user dari token |
| GET | `/albums` | Login | Mendapatkan album milik user dari token |
| GET | `/albums/{album_id}` | Login | Mendapatkan detail album dan daftar metadata foto |
| PATCH | `/albums/{album_id}` | Login | Mengubah title dan/atau description album |
| DELETE | `/albums/{album_id}` | Login | Menghapus object MinIO, album, dan metadata fotonya |
| POST | `/albums/{album_id}/photos` | Login | Upload foto multipart dengan field `file` (maksimal 10 MiB) |
| GET | `/albums/{album_id}/photos/{photo_id}` | Login | Mendapatkan metadata foto dan URL akses sementara |
| DELETE | `/albums/{album_id}/photos/{photo_id}` | Login | Menghapus object foto dan metadata fotonya |
| POST | `/todos` | Login | Membuat task atau subtask |
| GET | `/todos` | Login | Daftar semua task, termasuk subtask, untuk board dengan filter dan pagination |
| GET | `/todos/{todo_id}` | Login | Detail task, pohon subtask rekursif, dan progres |
| PATCH | `/todos/{todo_id}` | Login | Mengubah task, status, prioritas, tenggat, parent, atau posisi |
| DELETE | `/todos/{todo_id}` | Login | Menghapus task dan turunannya |
| GET | `/admin/login-security/config` | Admin | Kebijakan lockout login |
| PATCH | `/admin/login-security/config` | Admin | Mengubah kebijakan lockout login |
| GET | `/admin/login-security/locked-users` | Admin | Daftar akun terkunci |
| POST | `/admin/login-security/users/{user_id}/unlock` | Admin | Membuka kunci akun |
| GET | `/notifications` | Login | Daftar notifikasi milik pengguna |
| PATCH | `/notifications/{notification_id}/read` | Login | Menandai notifikasi milik sendiri sudah dibaca |
| GET | `/api/health` | Login | Status backend |

Contoh membuat album:

```http
POST /albums
Authorization: Bearer <token>
Content-Type: application/json

{"title":"Liburan Bali","description":"Foto liburan keluarga"}
```

`GET /albums` mengembalikan array album terbaru lebih dahulu. Semua endpoint album menggunakan identitas dari sesi cookie atau Bearer token dan hanya dapat membaca atau mengubah album milik user yang login. `PATCH` menerima satu atau kedua field `title` dan `description`; field yang dihilangkan tidak berubah. `DELETE` merespons `204 No Content`. Spesifikasi tersedia di Swagger pada <http://localhost:8080/swagger/index.html>.

Contoh upload foto dengan notes:

```bash
curl -X POST 'http://localhost:8080/albums/42/photos' \
  -H 'Authorization: Bearer <token>' \
  -F 'file=@/path/to/photo.jpg' \
  -F 'notes=Foto saat liburan di Bali'
```

Contoh body signup dan pembuatan user admin:

```json
{
  "username": "kevin",
  "email": "kevin@example.com",
  "password": "password-minimal-8-karakter",
  "profile": { "hobbies": "membaca", "phone": "+628123456789", "job": "developer" }
}
```

Password saat signup, update, ganti, atau reset harus minimal 8 karakter dan memiliki huruf kecil, huruf besar, angka, serta simbol. Batas atasnya 72 byte mengikuti batas bcrypt.

Untuk PATCH user, field bersifat opsional (`username`, `email`, `password`). Mengubah password melalui endpoint ini memerlukan `current_password` untuk akun sendiri; admin yang mengubah akun orang lain dapat langsung menetapkan password baru. Endpoint khusus `PATCH /password/change` selalu memerlukan `current_password` dan `new_password`.

`POST /reset-password` memeriksa email di tabel user. Jika akun ditemukan, backend menyimpan hash token dan mengirim tautan; respons tetap sama jika email tidak ditemukan agar endpoint tidak membocorkan akun mana yang terdaftar. Token berlaku satu jam dan dapat digunakan satu kali. Tautan lengkapnya berbentuk `http://localhost:5173/reset-password?token=<token-acak>`; contoh format: `http://localhost:5173/reset-password?token=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA` (token contoh ini bukan token aktif). Saat `APP_ENV` bukan `production` dan SMTP belum dikonfigurasi, tautan ditulis ke log backend agar flow dapat dicoba secara lokal. Untuk mengirim email sungguhan, atur `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`, dan `PASSWORD_RESET_URL`. Default URL reset adalah `http://localhost:5173/reset-password`; frontend perlu membaca query `token` dan mengirimnya ke `PATCH /reset-password`. Untuk menjalankan backend di luar Docker, ekspor variabel environment yang sama ke proses backend. Middleware HTTP berada di `backend/internal/api/`, sementara validasi token dan logika akun berada di `backend/internal/business/`.

```bash
make logs     # ikuti log Docker; Ctrl+C untuk keluar dari tampilan log
make ps       # status container
make down     # hentikan dan hapus container/network
make build    # build image tanpa menjalankan container
make restart  # restart container
```

`make down` juga menghentikan pgAdmin pada profile development, tetapi mempertahankan volume PostgreSQL agar data tetap ada. `make clean` menghapus volume database. Perintah Docker Compose tidak menghentikan Pod Kubernetes; gunakan `make k8s-stop` dengan context yang sesuai untuk itu.

Tanpa Make, gunakan `docker compose up --build -d` untuk mulai dan `docker compose down` untuk berhenti.

## Development lokal tanpa Docker

Pasang Go, Node.js/npm, Make, dan Docker Desktop/Engine. Aplikasi frontend dan backend berjalan langsung di komputer, sedangkan PostgreSQL berjalan di container. Jalankan:

```bash
make dev
```

PostgreSQL, frontend, dan backend berjalan di background, lalu prompt langsung kembali. Jika dependency Vite belum terpasang, Make memasangnya. Buka <http://localhost:5173>.

Untuk menjalankan hanya PostgreSQL beserta pemeriksaan database dan schema, gunakan `make dev-postgres`. Database tersedia di `localhost:5432`. Target ini memakai kembali container PostgreSQL jika konfigurasinya sama. Gunakan `make dev-postgres-reload` untuk memaksa container dibuat ulang sambil mempertahankan volume data.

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

## Commit lokal KevInside

Jalankan dari root repo KevInside pada branch kerja. Tinjau daftar berkas dan isinya sebelum commit.

```bash
make commit-check
git diff
make commit MESSAGE="Tambahkan simulasi fitur ruang kerja di halaman publik"
git show --stat -1
```

`make commit` juga bisa dijalankan tanpa `MESSAGE`. Pesan bawaannya adalah “Perbarui source KevInside”. Perintah ini hanya membuat commit lokal. Push dan rilis tetap dijalankan terpisah.

Periksa baris **Sertakan** dan **Lewati**. Perubahan lama di branch yang sama ikut masuk jika memenuhi filter. Target berhenti jika ada perubahan yang sudah di-stage. File baru dibatasi ke jenis source yang dikenal di frontend, backend, database, scripts, kubernetes, dan workflow GitHub. File lokal seperti `.env`, key, dan `docker-compose.ghcr.yml` dilewati. Filter nama file tidak mendeteksi rahasia di dalam kode. Periksa juga isi file baru karena belum muncul di `git diff`.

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

## Kubernetes lokal dengan dua VM

Siapkan server dan worker menggunakan petunjuk repository `yukiii-terraform`, kemudian pastikan `make nodes` di repository tersebut menunjukkan kedua node `Ready`. Docker Desktop, Multipass, dan kubectl harus berjalan. Dari repository KevInside:

```sh
make k8s-two-nodes      # alias dua node; build dan deploy di background, port lokal 5174
make k8s-local-logs     # ikuti log proses deploy
make k8s-local-stop     # hentikan workload dan port forward, tanpa menghapus data
```

Untuk melihat proses deploy langsung di terminal gunakan `make k8s-two-node-up`. Image dibangun di Mac dan diimpor ke containerd di kedua VM, lalu migrasi dijalankan sebelum aplikasi. Overlay ini membuat dua replika frontend dan backend dan mengutamakan penyebaran ke node berbeda jika kapasitas tersedia. `make k8s-local` tetap memakai konfigurasi satu node; `make dev` dan Docker Compose tetap terpisah.

PostgreSQL tetap satu replika dengan volume lokal yang terikat pada node asal; dua node ini belum menyediakan high availability untuk database atau control plane. Saat node tersebut mati, database tidak otomatis berpindah beserta datanya. Pod aplikasi juga bergantung pada kapasitas kedua node. Konfigurasi lokal ini memakai image pengembangan dan bukan panduan produksi; pada VPS atau cloud gunakan registry, secret aman, penyimpanan dan backup yang sesuai, serta konfigurasi jaringan dan TLS lingkungan tersebut. Migrasi dan seed tetap menggunakan script yang sama dengan environment Kubernetes sebelumnya.

## Integrasi lokal dengan VM MinIO dan Wazuh

Siapkan dan jalankan VM service dari repository `yukiii-terraform` menggunakan `make services-vm-up`. Setelah VM dan container siap, dari repository KevInside jalankan `make configure-vm-services`. Perintah ini membaca alamat VM saat ini dan credential container MinIO, lalu membuat `.env.vm` serta `kubernetes/config.vm.env` yang diabaikan Git dan memperbarui hanya credential MinIO di `kubernetes/secret.local.env`. File `.env.vm` dibuat ulang dari `.env`; simpan perubahan khusus di tempat lain sebelum menjalankan ulang perintah. PostgreSQL dan JWT pada secret Kubernetes tetap dipertahankan.

Untuk development host gunakan `make dev-vm`; bila backend sudah berjalan, hentikan dengan `make backend-stop` terlebih dahulu. Untuk Compose gunakan `make up-vm`. Untuk Kubernetes jalankan `make k8s-two-nodes` (alias `make k8s-two-node`); file `kubernetes/config.vm.env` dipakai bila ada. Jika alamat VM berubah, jalankan kembali `make services-vm-up` pada repository Terraform dan `make configure-vm-services` pada repository ini, lalu restart mode aplikasi yang digunakan. Untuk kembali ke konfigurasi K3s asal, pindahkan atau hapus `kubernetes/config.vm.env` dan deploy ulang.

Healthcheck MinIO memeriksa bucket `kevinside`, bukan hanya status container. Bucket pada VM adalah storage baru dan tidak otomatis berisi data dari Docker Mac; backup dan perpindahan data perlu direncanakan secara terpisah. Probe Wazuh memeriksa koneksi TCP API dan bukan bukti pengindeksan syslog. Konfigurasi ini untuk lab lokal: MinIO HTTP dan syslog UDP tidak terenkripsi, serta subnet VM lokal dipercaya oleh Wazuh; terapkan pembatasan firewall, TLS, identitas service dan penyimpanan secret yang sesuai sebelum penggunaan jaringan publik.

### Akses HTTPS melalui Nginx

Repo `yukiii-nginx` memuat panduan sertifikat, domain dan firewall. Setelah menyiapkan repo layanan dan CA, jalankan `make dev`, `make up`, atau `make k8s-two-nodes` dari KevInside. Gunakan satu mode untuk domain yang sama dan arahkan tiga domain di laptop sesuai mode. Panduan yang sama tersedia di Pages admin melalui migrasi 027.

### Role dan akses

Admin dapat membuat role di **Admin → Role dan akses**, memberi beberapa izin fitur, dan
menetapkannya ke pengguna. Untuk izin berbasis pemilik, pilih milik sendiri, semua pengguna,
atau daftar role pemilik. Kebijakan login global memerlukan izin System Edit dengan cakupan
semua pengguna. Healthcheck memiliki izin terpisah untuk backend, frontend,
MinIO, Wazuh, Minesweeper, Traefik, dan Nginx. Panduan topologi dan alur muncul sebagai **Panduan RBAC KevInside** di Pages admin.

Startup yang menjalankan migrasi perlu menerapkan migrasi RBAC sebelum backend baru melayani
request. Jika hanya memulai backend secara manual, jalankan migrasi database terpisah lebih
dahulu. Probe frontend memakai `FRONTEND_HEALTHCHECK_URL`. Traefik memakai
`TRAEFIK_HEALTHCHECK_URL` untuk ping internal pada `/.well-known/kevinside/traefik`.
DEV memakai loopback laptop, Compose memakai alias Docker, dan Prod lab K3s
memakai IP VM gateway. Jika perlu, gunakan `TRAEFIK_HEALTHCHECK_DIAL_ADDRESS`
dan `TRAEFIK_HEALTHCHECK_CA_FILE` untuk mengatur tujuan koneksi dan CA privat
sambil tetap memverifikasi nama sertifikat. Codespaces memeriksa gateway dari
jaringan Docker internalnya.

Nginx memerlukan `NGINX_HEALTHCHECK_URL` sendiri dan memeriksa identitas pada
header Server dari listener HTTPS. Isi pengaturan itu hanya pada konfigurasi
rollback yang memakai Nginx. Bila kosong, widget menampilkan **Belum dikonfigurasi**.
Panduan **KevInside · Runbook startup semua service** tersedia di Pages admin
setelah migrasi 046.

Role **Admin** bawaan memiliki semua izin dan tidak dapat diubah. Role **User** awalnya
mendapat Dashboard, To-Do, Pages, Album, dan Snippet. Admin bisa mengubah izin User tanpa
mengganti nama role. Untuk membuat pengelola khusus, aktifkan **Role dan akses → Baca**
serta aksi yang dibutuhkan, misalnya **Buat**, **Edit**, atau **Tetapkan role**. Berikan aksi
penetapan hanya kepada pengelola yang juga bertugas mengatur role pengguna lain.

## Sesi, CSRF, dan akses gambar

Gunakan Go 1.26 atau lebih baru untuk build backend di laptop. Saat deployment pertama yang menerapkan migrasi 033, masuk kembali untuk membuat sesi baru. Mode `make dev`, `make up`, dan `make k8s-two-nodes` memakai urutan migrasi yang sama. Jika hanya menjalankan backend, terapkan migrasi database untuk environment tersebut terlebih dahulu.

- **Profil → Sesi aktif** menampilkan perangkat, IP, dan aktivitas terakhir. Cabut satu sesi atau keluar dari semua perangkat. Penggantian dan reset password juga mencabut semua sesi.
- `GET /session` mengembalikan token CSRF pada sesi cookie. Kirim token sebagai `X-CSRF-Token` bersama cookie dan `Origin` yang terdaftar di `AUTH_ALLOWED_ORIGINS` untuk request yang mengubah data. Vue menangani header ini untuk JSON dan multipart. Bearer API tetap memakai JWT dengan sesi aktif dan tidak memerlukan header CSRF.
- `GET /sessions` menampilkan sesi sendiri. `DELETE /sessions/{session_id}` mencabut satu sesi. `DELETE /sessions` mencabut semua sesi sendiri. `DELETE /api/admin/users/{user_id}/sessions` memerlukan izin `sessions:revoke` dengan cakupan yang mencakup akun tujuan.
- Gunakan bucket MinIO privat tanpa bucket policy. Beri service account izin `s3:GetBucketPolicy` selain izin operasi objek agar backend bisa memeriksa bahwa bucket privat. Setelah pemeriksaan izin, API memberikan URL foto atau gambar yang berlaku 15 menit. URL yang sudah diterbitkan dapat dipakai sampai kedaluwarsa. Raster dibatasi 8.192 piksel per sisi dan 24 juta piksel, termasuk total frame GIF. SVG dibatasi 1 MiB dan hanya mendukung elemen serta atribut statis yang diizinkan.
- Jalankan `make test-security` untuk pengujian backend, frontend, dan API dengan PostgreSQL Docker sementara. Pengujian menggunakan akun dan volume yang terpisah dari database aplikasi. Jika image lokal `yukiii-minio:local` tersedia, pengujian juga memulai MinIO sementara. Gunakan `SECURITY_MINIO_IMAGE` untuk memilih image lokal lain.

## MFA TOTP

Administrator membuka **Admin → RBAC → TOTP**, memilih pengguna, dan menyimpan kebijakan. Akun bawaan tetap bisa login dengan password sampai TOTP diwajibkan. Perubahan kebijakan mencabut sesi akun yang dipilih. Saat login berikutnya, pengguna memindai QR dari layar login, mengonfirmasi kode 6 digit, lalu menyimpan delapan kode pemulihan sekali pakai. Setelah penyiapan, login hanya menampilkan kolom kode. Jika perangkat hilang, gunakan kode pemulihan. Administrator juga dapat menonaktifkan lalu mewajibkan TOTP kembali untuk mendaftarkan perangkat baru.

Pengguna dan Administrator juga dapat mengatur TOTP akun sendiri melalui **Profil → Verifikasi dua langkah (TOTP)**. Konfirmasikan password saat mengubah status dan masukkan kode Authenticator atau kode pemulihan saat menonaktifkan faktor yang sudah terdaftar. Akun nonadmin mengikuti aturan wajib dari RBAC. Dari **Profil → Informasi pribadi**, pengguna dapat mengubah hobi, nomor telepon, dan pekerjaan. Signup menggunakan role `user`. Penetapan role akun hanya tersedia bagi Administrator.

Migrasi `038_totp_mfa.sql` dan `039_totp_profile_policy.sql` berlaku di semua lingkungan. Go mengenkripsi secret dengan AES-GCM, menyimpan hash kode pemulihan, dan memakai PostgreSQL untuk membatasi percobaan serta menolak penggunaan ulang kode pada semua replika. Audit mencatat aktivitas verifikasi dan perubahan kebijakan. Token development untuk akun yang diwajibkan TOTP ditolak, dan pengelolaan kebijakan memerlukan sesi Administrator.

| Lingkungan | Konfigurasi kunci |
| --- | --- |
| DEV dan UAT lokal | `make dev` dan `make up` memakai `.totp.key` yang sama karena volume PostgreSQL lokal dipakai bergantian. Kunci dibuat otomatis pada startup pertama. Untuk database terpisah, gunakan nilai `TOTP_ENCRYPTION_KEY` yang berbeda. |
| K3s lokal | `make k8s-two-nodes` menambahkan kunci tersendiri ke `kubernetes/secret.local.env` dan meneruskannya ke kedua replika melalui Secret. |
| Klaster lain | Isi `TOTP_ENCRYPTION_KEY` pada Secret backend dengan 32 byte acak dalam format hex, misalnya hasil `openssl rand -hex 32`. Gunakan kunci yang sama pada semua replika yang memakai database tersebut. |

Simpan cadangan kunci bersama cadangan PostgreSQL. Penggantian kunci tanpa pemindahan data akan membuat secret TOTP yang sudah terdaftar tidak dapat dibaca. Sinkronkan jam host dan node K3s untuk kode TOTP. Jika DEV sudah hidup saat mengubah source, jalankan `make dev-postgres-ensure` sebelum `make backend-reload`.

## Minesweeper di Playground dan dashboard

Minesweeper tetap memakai repository dan PostgreSQL tersendiri. Menu **Playground**
membuka permainan tamu tanpa login. Menu dashboard **Minesweeper** mengikuti izin RBAC
`minesweeper:read` dari migrasi 042. Role admin dan user mendapat izin awal,
sementara role kustom dapat diberi izin melalui RBAC. Permainan yang dibuat
dari dashboard langsung menyimpan progres dan hasil. Ranking menampilkan
waktu kemenangan terbaik per akun di tiap tingkat kesulitan.

Frontend memuat iframe same-origin melalui `/apps/minesweeper/`. Jika game tidak
tersedia, iframe menampilkan panel **Coba lagi**. Backend Go
meneruskan API permainan, memeriksa sesi serta CSRF untuk akun, dan hanya
mengirim identitas yang sudah diverifikasi. Cookie dan secret JWT tidak
dikirim ke Minesweeper. Atur `MINESWEEPER_PROXY_KEY` dengan nilai acak unik
minimal 32 karakter yang sama di kedua service untuk tiap environment.

| Environment | Jalankan Minesweeper | Konfigurasi KevInside |
| --- | --- | --- |
| DEV | `make dev` di Minesweeper | Tambahkan key ke .env. Alamat default backend game adalah http://127.0.0.1:8000. |
| UAT | `make up` di Minesweeper | Tambahkan key ke file env Compose. Compose KevInside memakai http://minesweeper:8000 melalui yukiii-edge. |
| Prod lab K3s | Jalankan stack Minesweeper tersendiri pada host/VM yang bisa dijangkau pod KevInside | Tambahkan MINESWEEPER_URL dan MINESWEEPER_PROXY_KEY ke kubernetes/secret.local.env. Deploy ulang KevInside agar Secret dibaca. |

Untuk K3s, set MINESWEEPER_BIND_IP pada stack game ke alamat interface privat
yang dapat dijangkau node dan gunakan alamat itu pada MINESWEEPER_URL.
Jika lintas host, gunakan jaringan privat yang dibatasi firewall atau HTTPS
dengan sertifikat tepercaya. Pakai database dan key yang terpisah untuk
setiap environment dan jangan menyimpan secret di Git. Akses browser tetap
melalui origin KevInside yang sudah dikonfigurasi untuk login.


Healthcheck Minesweeper tersedia di **Home → Healthcheck** pada akun admin.
Ia memeriksa /api/health di alamat internal MINESWEEPER_URL, termasuk akses
PostgreSQL bila dikonfigurasi. Akses langsung ke UI tamu melalui Traefik
tersedia di https://yukiii-minesweeper.com. Permainan akun tetap dibuka melalui
dashboard KevInside agar origin serta sesi tetap konsisten.

## Ujian Soal di dashboard

Masuk ke **Fitur → Ujian Soal** di `/dashboard/ujian-soal`. Simpan repo `ujian-soal` di sebelah repo ini. Layanan Docker FastAPI dan Vue berjalan melalui gateway Go yang memeriksa sesi, CSRF dan izin. `make dev` dan `make up` membangun layanan tersebut. File lokal .ujian.key dipakai ulang untuk akses database. Simpan file ini selama volume masih digunakan. Mode tanpa EXAMS_URL hanya untuk instalasi lama sebelum migrasi. API memakai prefix `/api/exams/`. Migrasi 058 menambah tabel dan izin, sedangkan migrasi 059 menambahkan **Ujian Soal · Panduan admin dan peserta** ke Pages milik akun admin.

1. Admin membuat soal atau memilih **Bank soal → Impor folder bank** dan menunjuk folder lokal `ujian-soal/backend/bank`. Impor hanya materi yang boleh digunakan. Impor ulang melewati ID lama. Riwayat dan akun SQLite tetap terpisah.
2. Pilih **Ujian → Buat ujian**, tentukan aturan dan pilih minimal satu soal aktif. Tinjauan kunci awalnya mati.
3. Buka **Peserta**, centang judul di bawah akun yang dituju. Melepas centang mencegah percobaan baru. Riwayat dan sesi yang telah dimulai tetap dapat diakses lewat **Hasil**.
4. Peserta mengerjakan soal dan menunggu status **Tersimpan** sebelum keluar. Waktu dihitung di server. Admin memeriksa esai di **Hasil**.

Jalankan `sh scripts/test-security.sh` untuk pengujian migrasi, otorisasi dan penilaian dengan database sementara. Rilis dari folder `codespace-infra` dengan `make release-check` lalu `make release`. Setelah image terbit jalankan `make vps-release` di VPS. Untuk VPS yang sudah ada, pasang dulu konfigurasi menurut UJIAN.md di codespace-infra. Setelah pemindahan, backup wajib mencakup database kevinside dan ujian_soal. Untuk uji lintas repo jalankan `make portal-test` di repo ujian-soal, kemudian `TEST_UJIAN=1 sh scripts/test-security.sh` di sini.
