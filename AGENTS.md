# Panduan pengembangan KevInside

Pedoman ini berlaku di seluruh repo KevInside. Gunakan sebagai titik awal untuk perubahan aplikasi, database, dan infrastruktur terkait. Kontrak API, konfigurasi aktif, dan target Make harus diperiksa pada branch yang sedang dikerjakan. Beberapa target infrastruktur berkembang di branch terpisah pada repo layanan. Pastikan target tersedia sebelum menjalankannya.

## Gateway Traefik

Target `dev`, `up`, dan `k8s-two-nodes` menggunakan repo `yukiii-traefic`
melalui `TRAEFIK_DIR`. Referensi Nginx pada panduan lama menjelaskan topologi
sebelumnya dan berlaku sebagai referensi rollback. Nama VM gateway
`yukiii-nginx` masih dipakai untuk kompatibilitas. Healthcheck Traefik memakai
`TRAEFIK_HEALTHCHECK_*` dan ping internal. Pakai `NGINX_HEALTHCHECK_*` hanya
untuk listener HTTPS Nginx pada rollback. Untuk shutdown proxy lab gunakan `make edge-proxy-stop`
dari `yukiii-terraform`. Untuk startup lab, jalankan `make lab-vm-start` lalu
`make lab-services-up` di Terraform, kemudian `make k8s-two-nodes` di KevInside.
`make dev-stop` menghapus container PostgreSQL, pgAdmin dan Traefik DEV serta
mempertahankan volume. Lihat README di `yukiii-traefic` untuk CA dan dashboard.

## Cara bekerja

- Pahami tujuan, periksa perubahan lokal, dan ikuti pola yang sudah dipakai. Gunakan branch baru bila diminta. Pertahankan perubahan pengguna yang sudah ada dan pisahkan tugas yang berbeda saat melakukan commit. Push dan merge mengikuti permintaan pengguna.
- Buat perubahan dengan tanggung jawab jelas, penamaan yang mudah dicari, dan ukuran yang sesuai kebutuhan. Gunakan kembali fungsi serta komponen yang ada. Tambahkan komentar bahasa Indonesia pada aturan bisnis, batas keamanan, atau alasan konfigurasi yang tidak langsung terlihat dari kode.
- Utamakan pengalaman yang sudah berjalan. Jaga kompatibilitas API, izin, format data, dan UI saat memperbaiki satu fitur. Jika kontrak sengaja berubah, perbarui pemakai, dokumentasi, dan cara transisinya bersama.
- Pisahkan perubahan source dari file runtime. Hindari memasukkan `.env`, secret, private key, kubeconfig, state Terraform, log, PID, binary, arsip image, `node_modules`, `dist`, dan file konfigurasi lokal hasil generator ke Git, termasuk jika file runtime lama sudah telanjur terpantau.
- Untuk tugas yang menyentuh arsitektur, database, atau infrastruktur, jelaskan rencana dan dampak tiap mode bila pengguna meminta rencana terlebih dahulu. Saat troubleshooting, bedakan usulan perubahan kode dari tindakan yang mengubah layanan aktif.
- Pertahankan konvensi operasional Makefile: target start/up, stop/down, reload, dan logs punya perilaku yang jelas. Target background mengembalikan prompt terminal dan menyediakan cara melihat log. Pisahkan shutdown rutin dari perintah yang menghapus data atau volume.
- Perbarui bagian pedoman yang relevan bila perubahan memperkenalkan aturan yang akan dipakai lagi. Simpan panduan operasional terperinci di README dan kontrak API di Swagger. Catat batas verifikasi dan apa yang masih berupa rencana.

## Mulai dari sini

1. Jalankan `git status --short --branch`. Bedakan source yang sudah di-commit, perubahan pengguna yang sedang dikerjakan, dan artefak runtime. Pilih branch dasar yang sesuai tugas. Membuat branch tidak memindahkan perubahan lokal ke commit. Saat commit diminta, stage file tugas secara eksplisit. Merge ke `main` juga tidak otomatis memperbarui layanan yang sedang berjalan.
2. Tentukan tujuan tugas. Untuk fitur periksa kontrak API dan pemakainya. Untuk bug, catat gejala, mode, langkah reproduksi, dan tahap terakhir yang berhasil sebelum mengedit. Untuk perubahan data, identifikasi database yang menjadi target. Konfirmasi hanya bila keputusan penting belum jelas atau tindakan berisiko memerlukan izin.
3. Gunakan file yang merangkai runtime pada branch target sebagai sumber perilaku aktual. Gunakan AGENTS.md untuk prinsip dan README untuk alur kerja. Jika pedoman dan konfigurasi berbeda, sebutkan perbedaannya dan pastikan perubahan diarahkan ke mode serta branch yang tepat.
4. Pisahkan pekerjaan kode, pemeriksaan, dan operasi. Perubahan konfigurasi bisa diperiksa tanpa menyalakan atau memindahkan stack aktif. Sebelum restart, mengubah pemetaan domain, melakukan apply, atau menjalankan migrasi pada data yang dipakai, pastikan target dan dampaknya serta otorisasi yang berlaku.

| Jika tugasnya… | Mulai dari… |
| --- | --- |
| Fitur, API, atau data | Pendaftaran route di `backend/main.go`, lalu handler, business, repository, migrasi, dan pemakai di `frontend/src/services/`. Cari fitur sejenis sebelum membuat pola baru. |
| Login, sesi, atau RBAC | `auth_middleware.go`, `auth_cookie.go`, `permission_middleware.go` di `backend/internal/api/`, use case terkait, lalu `frontend/src/services/apiClient.js`, store sesi/izin, dan router. |
| Tampilan atau interaksi | Mulai dari route di `frontend/src/router/index.js`, lalu page, layout, komponen, dan CSS yang terkait. Cek apakah shell publik atau workspace yang perlu diubah. |
| Gateway, TLS, atau integrasi layanan | Mulai dari target Make mode tersebut dan konfigurasi efektifnya. Cek gateway dan layanan tujuan secara terpisah. Baca repo pemilik bila perubahan menyentuh domain, firewall, VM, atau service eksternal. |

## Arsitektur kode

| Lokasi | Tanggung jawab |
| --- | --- |
| `backend/main.go` | Membaca konfigurasi, merangkai dependency, mendaftarkan route dan middleware, serta memulai server Go. |
| `backend/internal/api` | Batas HTTP. Validasi dan decode input, ambil identitas terautentikasi, panggil use case, terjemahkan error ke status HTTP, dan tulis respons. |
| `backend/internal/business` | Use case, validasi bisnis, aturan kepemilikan, dan koordinasi operasi. |
| `backend/internal/models` | Model domain dan kontrak data yang dipakai lintas lapisan. |
| `backend/internal/repository`, `database` di bawah `backend/internal` | Koneksi PostgreSQL, query dengan parameter, filter, dan transaksi. |
| `backend/internal/storage`, `email`, `logging`, `audit`, `config` | Integrasi MinIO, email, log dan audit, serta konfigurasi lintas fitur. |
| `database/` di root repo | Migrasi SQL, seed, bootstrap, dan riwayat penerapan schema. |
| `frontend/src/pages`, `layouts`, `components`, `styles` | Halaman Vue, shell publik dan workspace, UI yang dapat dipakai ulang, serta gaya per fitur. |
| `frontend/src/services`, `stores`, `composables`, `router` | Panggilan API melalui klien bersama, state sesi dan izin, perilaku reaktif yang dapat dipakai ulang, serta navigasi. |

- Alur umum adalah **route → handler → business → repository atau adapter**. Letakkan SQL di repository, aturan bisnis di lapisan use case, dan pemetaan HTTP di handler. Gunakan transaksi ketika beberapa perubahan data harus berhasil atau batal bersama. Ikuti pola sekitar saat menyentuh bagian lama dan perbaiki pemisahan tanggung jawab secara bertahap.
- Saat menambah endpoint, periksa registrasi di `backend/main.go`, pemetaan izin di `backend/internal/api/permission_middleware.go`, kebutuhan katalog RBAC dan migrasinya, anotasi Swagger, serta proxy Vite jika memakai prefix API baru. Perbarui `backend/docs/` lewat `make api-docs` bila kontrak OpenAPI berubah.
- Pertahankan alur UI publik dan workspace setelah login. Tema terang dan gelap halaman publik dibatasi ke shell publik, mengikuti perangkat sampai dipilih pengguna, dan disimpan di browser. Pertahankan keterbacaan teks serta logo di dua tema, navigasi mobile, dan hasil cetak CV yang terang.
- Pertahankan penanda menu aktif, tampilan mobile, dan pengaturan panel yang sudah menjadi bagian alur pengguna. Untuk daftar panjang, gunakan area scroll atau pencarian sesuai pola fitur. Pertahankan nilai form, fokus keyboard, dan state yang masuk akal ketika panel dibuka, diciutkan, atau dimuat ulang.
- Untuk form RBAC, tampilkan editor setelah role dipilih atau pembuatan role dimulai. Kontrol buka dan ciut memakai ikon panah. Menciutkan panel tidak menghapus draft. Tampilkan status memuat, kosong, gagal, atau penyimpanan sedang berjalan sesuai kebutuhan.

## Kontrak perilaku dan keamanan

- **Sesi dan CSRF.** Server menyimpan sesi di PostgreSQL dan mengirim cookie sesi HttpOnly. Klien Vue memakai `GET /session`, lalu menyertakan `X-CSRF-Token` dan origin yang sah untuk perubahan dengan cookie, termasuk multipart. Pertahankan jalur Bearer dan pemeriksaan sesi yang sesuai. Token development hanya boleh di environment development. Perubahan atau reset password mencabut sesi akun. Jangan simpan token autentikasi di localStorage.
- **MFA TOTP.** Kebijakan per akun di RBAC mencabut sesi saat berubah dan berlaku untuk Administrator. Profil juga mendukung TOTP mandiri dengan password saat ini, kode tambahan saat menonaktifkan faktor aktif, dan batas kebijakan wajib dari RBAC. Signup menetapkan role user dan penetapan role akun hanya dapat dilakukan Administrator. Login yang memerlukan TOTP baru membuat sesi setelah kode diverifikasi. Pertahankan enkripsi secret, recovery code sekali pakai, batas percobaan, dan kunci yang konsisten pada replika untuk database yang sama. Jangan masukkan kunci, kode, atau QR ke log.
- **Otorisasi.** Backend memeriksa aksi, role terkini, kepemilikan, dan cakupan `own`, `all`, atau role target. Menu yang disembunyikan hanya membantu navigasi. Periksa juga akses langsung ke route dan objek. Delegasi RBAC tidak boleh melampaui izin pemberi, dan role Admin bawaan dilindungi. Izin healthcheck dibedakan per layanan.
- **Ujian Soal.** Jalur utama memakai gateway Go ke FastAPI dan Vue dari repo ujian-soal melalui EXAMS_URL. Hanya job ujian-init yang boleh membaca tabel lama dan menulis ke database ujian_soal saat pemindahan. Jangan membuka port aplikasi ke publik, meneruskan cookie ke service atau menghapus arsip lama. Pertahankan pasangan backup kevinside dan ujian_soal. Akses dashboard dan API mengikuti izin `exams.read`. Periksa juga role admin dari sesi untuk pengelolaan. Gunakan ID akun KevInside untuk penugasan dan kepemilikan percobaan. Pertahankan snapshot, tenggat server dan isolasi diagram. Jangan sertakan bank lokal, SQLite atau kunci jawaban dalam aset frontend. Uji penugasan, batas waktu dan akses lintas peserta melalui `scripts/test-security.sh`.
- **To-Do dan Pages.** Subtugas satu tingkat. Task induk hanya dapat ditandai selesai setelah semua subtugas selesai. UI menyembunyikan task selesai setelah 24 jam secara bawaan dan menyediakan tampilan riwayat; ini bukan penghapusan data. Pertahankan tautan To-Do ↔ Pages serta pembatasan kepemilikan pada kedua sisi.
- **Favorit, Snippet, Trash, dan pencarian.** Pertahankan preferensi per pengguna dan aturan visibilitas Snippet. Filter hasil dan akses objek mengikuti cakupan izin. Pertahankan semantik soft delete dan restore pada data yang mendukungnya. Metadata yang dihapus lunak tidak berarti objek yang sudah dihapus dari MinIO bisa dipulihkan.
- **Konten dan upload.** Pages adalah dokumen blok JSON. Render teks sebagai teks dan validasi blok, URL, tipe, ukuran, serta dimensi file. Pertahankan pembatasan SVG aktif. Batas gambar Pages diatur di `backend/internal/config/upload_limits.go` (1 MB desimal saat ini). MinIO memakai bucket privat. Baca dan tulis melalui backend setelah pemeriksaan izin, lalu terbitkan URL akses berumur pendek bila diperlukan. Jaga perbedaan endpoint internal MinIO dan endpoint yang dapat dijangkau browser untuk URL presigned. Jangan ubah host, skema, atau path setelah URL ditandatangani.
- **Log dan audit.** Pertahankan pencatatan aksi dan aktor sesuai hak akses. Terima IP forwarded hanya dari proxy tepercaya. Redaksi password, cookie, token, ID sesi dari log dan query URL bertanda tangan. Integrasi syslog/antrian harus punya batas waktu dan tidak menggagalkan startup aplikasi saat Wazuh tidak tersedia.
- **Dashboard dan notifikasi.** Pertahankan ringkasan task yang mendekati tenggat atau terlambat serta Pages yang baru diedit sesuai cakupan akun. Notifikasi hanya boleh dibaca atau ditandai oleh pemiliknya. Pertahankan jumlah belum dibaca dan status kosong yang jelas. Audit log mengikuti RBAC, termasuk filter dan pembatasan data yang dikembalikan API.
- **Login dan reset password.** Jaga aturan lockout untuk login gagal dan pemulihan akun melalui alur yang sudah tersedia. Simpan token reset sebagai hash, batasi masa berlaku dan penggunaan, serta hindari mengungkap keberadaan akun dari respons permintaan reset.
- **Healthcheck.** Pisahkan keadaan setiap layanan. Nginx diperiksa pada listener TLS dengan verifikasi sertifikat, MinIO pada koneksi dan bucket, dan probe dashboard Wazuh tidak membuktikan syslog sudah diterima dan diindeks. Backend tetap dapat berjalan saat layanan opsional tidak tersedia.

## Database, migrasi, dan seed

- Satu sumber migrasi berurutan di `database/` dipakai oleh dev, Compose, dan Kubernetes/K3s. Jalankan migrasi sebelum backend menerima request. Jalur yang hanya memulai atau reload backend perlu memastikan migrasi secara terpisah. Jika DB lokal sudah berjalan, `make dev-postgres-ensure` menerapkan migrasi tanpa membuat ulang container.
- Jangan mengubah migrasi yang sudah diterapkan. Tambahkan nomor berikutnya dan pertahankan checksum di `public.schema_scripts`. Hindari migrasi paralel pada database yang sama. Verifikasi database kosong, upgrade dari schema lama bila relevan, integritas data, dan penerapan ulang.
- Seed yang dibutuhkan harus aman dijalankan ulang dan tidak menimpa edit pengguna. Untuk panduan di Pages admin, gunakan migrasi baru dengan dokumen blok yang valid. Pisahkan data development dari data production. Migrasi historis masih berisi contoh development. Periksa kebijakan seed sebelum deployment production.
- Database, volume, bucket, dan secret berbeda antar environment. Kesamaan schema tidak berarti data otomatis disalin. Rencanakan backup, pemulihan, atau perpindahan data secara eksplisit. Jangan mereset volume atau mengubah riwayat checksum untuk menutupi error migrasi.

## DEV, UAT, dan Prod

Gunakan nama lingkungan berikut di rencana, laporan, dan panduan agar perintahnya tidak ambigu.
Nama ini menunjukkan jalur pengembangan atau deployment. Periksa `APP_ENV`, target host,
dan konfigurasi aktif secara terpisah. Overlay K3s lokal masih dapat menggunakan
`APP_ENV=development` untuk simulasi jalur Prod.

| Lingkungan | Target KevInside | Jalur dan pemeriksaan utama |
| --- | --- | --- |
| **DEV** | `make dev` | Go dan Vite di Mac, PostgreSQL dan pgAdmin dari Docker, profil Nginx dev. Vite mendukung perubahan frontend saat berjalan. Gunakan `make backend-reload` untuk build ulang Go, `make dev-logs` untuk log, dan `make dev-stop` untuk shutdown. Periksa UI, API, migrasi lokal, dan alur browser. |
| **UAT** | `make up` | Backend dan frontend dalam Docker Compose, profil Nginx compose. Periksa hasil build image, env dan mount efektif, healthcheck container, migrasi, rute HTTPS, serta alur pengguna seperti login dan upload. Gunakan `make ps`, `make logs`, dan `make down`. |
| **Prod** | `make k8s-two-nodes` | Jalur deployment K3s dua node, mulai dari image dan migrasi sampai rollout dan Nginx. Gunakan `make k8s-local-logs` untuk progres, `make k8s-two-node-up` bila perlu output langsung di terminal, serta `make k8s-local-stop` untuk menghentikan workload. Periksa dua node Ready, Job migrasi Complete, replika aplikasi siap, dan HTTPS dari gateway ke layanan. |

`make k8s-local` tersedia untuk lab K3s satu node dan port-forward. Gunakan sebagai pemeriksaan tambahan.

### Aturan perubahan lintas lingkungan

- Evaluasi dampak setiap perubahan pada DEV, UAT, dan Prod. Gunakan kontrak API, aturan akses, dan sumber migrasi yang sama. Tempatkan perbedaan port, host, origin, CA, flag debug, atau kredensial pada env, profil Compose, atau overlay K3s yang sesuai.
- Untuk perubahan konfigurasi, telusuri default backend hingga pemanggilnya. Periksa `.env.example` dan Makefile lokal, Compose dasar dan overlay edge, ConfigMap/Secret serta generator overlay K3s, dan konfigurasi repo layanan yang benar-benar terkait. Perbarui contoh konfigurasi jika ada variabel baru yang perlu diisi pengguna.
- Gunakan DEV untuk iterasi dan UAT untuk menguji paket Docker serta integrasi. Sebelum menyatakan jalur Prod lulus, verifikasi pada cluster yang sesuai, lewat gateway yang digunakan klien. Pemeriksaan render YAML, build image, atau probe TLS saja memberi bukti parsial. Laporkan setiap mode sebagai diuji langsung, diperiksa konfigurasinya, atau belum diuji, berikut alasannya.
- Untuk fitur lintas layanan, periksa login dan cookie melalui origin yang benar, akses menurut RBAC, kesehatan tiap dependency, serta upload dan URL presigned dari browser jika terkait. Gunakan data uji yang terisolasi. Verifikasi restart dan shutdown bila perubahan menyentuh startup, persistensi, atau jaringan.
- Untuk Prod publik, gunakan konfigurasi yang memang disiapkan untuk production, secret khusus, TLS yang dipercaya klien, kebijakan seed production, audit dan pemantauan, backup serta cara memulihkan data. Nonaktifkan token development dan batasi Swagger serta akses admin sesuai kebijakan deployment. Siapkan prosedur rollback sebelum perubahan berisiko. Dua VM lokal adalah sarana pengujian jalur ini dan belum membuktikan kesiapan layanan publik.

### Dari mana konfigurasi runtime berasal

| Mode | Periksa dalam urutan ini |
| --- | --- |
| **DEV** | Target `dev` → profil dev Nginx → `backend-start`/`frontend-start` di Makefile → `.env` atau `VM_ENV_FILE` bila dipilih → nilai yang diekspor oleh target. Periksa juga proses yang sudah berjalan karena perubahan konfigurasi baru efektif setelah proses memuat ulang. |
| **UAT** | Target `up` → `.env` atau `COMPOSE_ENV_FILE` → `docker-compose.yml` + `docker-compose.edge.yml` → profil compose Nginx dan env/mount container yang hidup. Overlay dapat mengganti nilai Compose dasar. Jalankan pemeriksaan dengan file dan profil yang sama seperti startup. |
| **Prod lokal** | Target `k8s-two-nodes` → `scripts/k8s-local-up.sh` → base, overlay lokal dan dua node → `scripts/k8s-edge-overlay.py` untuk overlay runtime → ConfigMap, Secret, dan env eksplisit pada Deployment. Untuk jalur edge, jangan berasumsi `kubernetes/config.vm.env` dipakai. Makefile hanya memakai file itu pada jalur non-edge yang mendukungnya. |

- Pakai `.env.example` untuk mencari opsi yang aman didokumentasikan. Jangan menampilkan isi Secret atau hasil render penuh yang memuat kredensial. Untuk file runtime, cek nama variabel, path mount, dan nilai nonrahasia yang diperlukan saja.
- Jalur request publik yang biasa dipakai adalah browser → Nginx → Vite/frontend → API Go untuk prefix yang diproksikan. Vite mempertahankan Host publik karena cookie dev dan origin login bergantung padanya. Request navigasi HTML ke `/login` dan `/signup` membuka halaman Vue, sementara request API tetap diteruskan ke Go. Periksa `frontend/vite.config.js` sebelum menambah aturan proxy atau mengganti Host.
- Default domain lab adalah `yukiii-kevinside.com`, `yukiii-minio.com`, dan `yukiii-wazuh.com`. Cocokkan tujuan DNS dengan profil aktif. Domain MinIO untuk API S3 dan URL bertanda tangan berbeda fungsinya dari Console admin. `localhost` di Mac, container, dan pod menunjuk lingkungan masing-masing.

### Infrastruktur dan pemisahan layanan

- DEV dan UAT berebut port laptop 5173/8080 dan memakai PostgreSQL lokal yang sama menurut konfigurasi bawaan. Jalankan bergantian. K3s menggunakan database sendiri dan port-forward lokal 5174. Cookie sesi bawaan terpisah per mode. Cocokkan domain, origin CORS, security cookie, reset URL, IP gateway, dan CA sebelum menguji login atau storage.
- Untuk DEV atau UAT, MinIO/Wazuh lokal dihidupkan lewat Make dari repo masing-masing saat fitur itu dibutuhkan. Gunakan profil Nginx yang sesuai dan satu tujuan domain per mode. Gunakan konfigurasi VM khusus (`configure-vm-services`, `dev-vm`, `up-vm`) hanya bila memang ingin mengarahkan mode host ke layanan di VM. Cek overlay dan env efektif karena pengaturan gateway dapat mengganti endpoint langsung.
- Selalu verifikasi TLS dan nama sertifikat. Mount atau baca CA lokal secara eksplisit untuk probe Nginx dan koneksi layanan yang melewati gateway sesuai dukungan branch. Gunakan `NGINX_HEALTHCHECK_DIAL_ADDRESS` untuk tujuan jaringan berbeda tanpa mengubah SNI. Perbedaan trust store backend dan browser dapat membuat healthcheck backend berhasil sementara pratinjau dari browser masih gagal.
- Kubernetes membangun image di laptop, mengimpor ke containerd setiap node, menjalankan Job migrasi, menunggu rollout, lalu menyiapkan gateway. Untuk image K3s, kompilasi Go saat build image dan jalankan binary langsung. Pertahankan pin port listener numerik seperti `BACKEND_PORT=8080` serta `enableServiceLinks: false` agar env otomatis dari Service tidak bertabrakan. Gunakan startup probe untuk memberi waktu inisialisasi, readiness untuk menerima trafik, dan liveness untuk mendeteksi proses macet. Periksa strategi refresh image bila tag tetap dipakai.
- Dua replika aplikasi tidak membuat PostgreSQL atau control plane menjadi high availability. PostgreSQL lokal memakai satu replika dan PVC pada node asal. Untuk cloud/VPS, evaluasi registry, identity, jaringan, TLS, secret, backup, pemantauan, dan penyimpanan sebelum memindahkan lab.

### Pembagian tanggung jawab antar-repo

Repo layanan biasanya berdampingan dengan `kevInside`. Gunakan dokumen ini untuk memahami integrasi, lalu baca Makefile, README, dan konfigurasi repo pemilik untuk operasi spesifik. Bila tugas hanya meminta perubahan KevInside, lakukan perubahan di KevInside.

| Repo | Tanggung jawab |
| --- | --- |
| `kevInside` | Aplikasi, migrasi, Compose aplikasi, dan manifest Kubernetes. |
| `yukiii-terraform` | Provisioning Multipass, node K3s, VM layanan, bootstrap aplikasi layanan, firewall, serta konfigurasi gateway/origin di VM. State lab terpisah untuk cluster, storage, dan edge. |
| `yukiii-nginx` | Profil dev, Compose, dan K3s, domain, CA, render konfigurasi TLS gateway dan origin, serta UI pengelolaan profil. |
| `yukiii-minio` | API S3, Console administrasi, dan volume objek. |
| `yukiii-wazuh` | Manager, Indexer, Dashboard, jalur syslog, rules/decoder, serta retensi arsip. |

### Urutan lab dua node dan aturan jaringan

1. Gunakan Terraform `init`, `plan`, dan `apply` melalui target masing-masing hanya saat provisioning atau perubahan infrastruktur yang diminta. Untuk pemakaian rutin VM yang sudah dibuat, jalankan `make lab-vm-start` dan `make nodes` dari Terraform. Jika checkout belum punya target gabungan, cek target `k8s-vm-start` dan `edge-start`. Tunggu kedua node Ready.
2. Gunakan `make edge-services-up` di Terraform bila ingin memulai MinIO dan Wazuh lebih dulu. Jalankan `make k8s-two-nodes` dari KevInside untuk deployment aplikasi lengkap dan konfigurasi Nginx setelah workload siap. Gunakan log sampai gateway siap. Jika hanya perlu konfigurasi gateway dan origin setelah workload ready, gunakan `make edge-service-up` atau target dasar `edge-configure` sesuai branch.
3. Untuk shutdown teratur, hentikan gateway dan origin Nginx (`make edge-nginx-stop`), lalu `make k8s-local-stop` di KevInside dan tunggu workload berhenti. Kembali ke Terraform untuk `make storage-services-down EDGE_VM=1` lalu `make vm-stop`. Verifikasi `multipass list`. Target stop mempertahankan PVC, named volume, dan disk VM.
4. Di mode VM, browser menggunakan HTTPS 443 ke gateway. Gateway meneruskan ke Nginx origin lewat HTTPS 443 dengan CA/SNI yang diverifikasi. Gunakan IP aktif yang ditemukan lewat Multipass dan skema DNS, alias jaringan, atau port yang sesuai lingkungan. Port layanan internal tidak perlu dipublikasikan melalui gateway.
5. Console MinIO terikat pada loopback VM di port 9001. API S3 melewati domain MinIO di HTTPS 443. Gunakan `make minio-console` dari Terraform bila tersedia, biarkan tunnel aktif, dan buka `http://127.0.0.1:19001` di laptop. Jangan membuka port Console ke jaringan untuk memecahkan masalah akses browser.
6. Batasi SSH ke IP pengelola, pertahankan koneksi yang diperlukan K3s antarnode, dan batasi syslog UDP 514 ke sumber node K3s yang diizinkan di profil gateway. Periksa aturan UFW dan jalur Docker/NAT sebelum mengubah firewall. UDP syslog di lab tidak mengonfirmasi pengiriman dan tidak boleh dianggap jalur aman untuk jaringan publik. Periksa dashboard serta indeks Wazuh untuk membuktikan penerimaan log. Bedakan rules yang menghasilkan alert dari retensi arsip. Default retensi development saat ini 1 jam dan dapat diubah lewat `WAZUH_ARCHIVE_RETENTION` di repo Wazuh.
7. MinIO memerlukan jam yang sinkron untuk request bertanda tangan. Saat IP VM berubah, perbarui binding layanan, domain/host aliases, aturan jaringan, dan konfigurasi gateway. Jangan menyimpan IP hasil discovery atau salinan CA privat ke source. Saat mount CA untuk verifikasi, gunakan sertifikat publik CA.

## Verifikasi dan diagnosis

| Gejala | Periksa lebih dahulu |
| --- | --- |
| Login berhasil tetapi sesi tidak terbaca, atau muncul 401/403 | Cek Host, origin, nama dan atribut cookie untuk mode itu, `GET /session`, serta header CSRF pada request perubahan. Pisahkan kegagalan autentikasi dari penolakan RBAC atau CSRF. |
| Backend hidup tetapi login mengeluh tabel sesi tidak ada | Pastikan database tujuan benar dan migrasi sesi tercatat di `schema_scripts`. Pada development dengan database Compose yang sudah berjalan, gunakan `make dev-postgres-ensure` sesuai scope tugas. |
| K3s menunggu rollout sampai timeout | Periksa Deployment, event, log pod saat ini dan sebelumnya, serta image yang berjalan. Alamat `BACKEND_PORT` berbentuk `tcp://…` menandakan konflik env Service. Periksa nilai port numerik dan `enableServiceLinks` di Deployment sebelum mengubah timeout. |
| Nginx merespons 502 atau healthcheck merah | Bedakan TLS listener gateway, sertifikat/SNI, rute origin, dan readiness upstream. Uji jalur berurutan dari gateway ke frontend dan API. |
| MinIO sehat tetapi gambar gagal dibuka | Cek URL presigned dari browser, endpoint publik, trust CA browser, waktu VM, bucket/policy, dan izin objek. Untuk Console lokal gunakan tunnel yang dijelaskan di atas. |
| Wazuh dashboard hidup tetapi log tidak muncul | Cek sink/antrian backend, UDP 514 dan IP sumber yang diizinkan, log manager, lalu archive atau alert index. Probe dashboard hanya memeriksa akses ke dashboard. |


- Pilih pemeriksaan yang sesuai perubahan dan lingkungan. Untuk perubahan kontrak API, cek kasus sukses, input gagal, akses tanpa sesi, role/cakupan yang salah, dan kepemilikan objek. Untuk UI, periksa build, navigasi, state pengguna, serta desktop dan mobile jika relevan. Gunakan database atau bucket sementara untuk pengujian yang menulis data.
- Gunakan `make test-security` untuk verifikasi sesi, CSRF, RBAC, migrasi, dan integrasi MinIO sesuai fixture yang tersedia. Untuk konfigurasi, gunakan pemeriksaan Compose, `kubectl kustomize`, serta pemeriksaan shell atau Terraform yang relevan. Build atau render berhasil belum membuktikan deployment berjalan. Nyatakan mode mana yang benar-benar diuji.
- Untuk error startup, identifikasi mode, branch, context kubectl, dan tahap terakhir yang sukses. Mulai dari log Make, status VM/container, event dan log pod terbaru/previous, atau log backend. Migrasi sukses tidak menjamin pod backend siap. Periksa port, env efektif, dependensi, probe, dan image sebelum menaikkan timeout.
- Setelah perbaikan operasional, verifikasi hasil lewat jalur yang digunakan pengguna. Untuk K3s, cek node Ready, Job migrasi Complete, Deployment siap, dan respons HTTPS lewat gateway. Periksa MinIO/Wazuh terpisah jika terkait. Respons `401` dari endpoint sesi tanpa cookie bisa membuktikan rute mencapai backend, tetapi tidak membuktikan login berhasil.
- Laporkan file yang berubah, alasan, hasil verifikasi, dan langkah yang benar-benar masih diperlukan. Pertahankan batas ketika mode lain belum diuji, VM berhenti, atau diperlukan persetujuan untuk mengubah lingkungan aktif.
