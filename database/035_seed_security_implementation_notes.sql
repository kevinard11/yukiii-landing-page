-- Tambahkan catatan lengkap sebagai Page tersendiri agar panduan 034 dan edit pengguna tetap utuh.
-- Pencarian judul juga mencakup soft delete, sehingga seed ulang tidak menghidupkan Page yang dihapus.
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, 'Catatan Implementasi Keamanan KevInside',
$document$
{
  "version": 1,
  "blocks": [
    {"type":"heading","data":{"level":2,"text":"Tujuan dan alur perubahan"}},
    {"type":"paragraph","data":{"text":"Perubahan pada branch security-session-csrf membuat sesi login dapat dicabut, melindungi perubahan data yang dikirim dari browser, memperketat upload, dan menguji RBAC melalui API. Alurnya adalah browser atau klien API → middleware Go → pemeriksaan sesi dan izin di PostgreSQL → handler fitur. Untuk gambar, handler juga berkomunikasi dengan MinIO."}},
    {"type":"heading","data":{"level":2,"text":"Sesi login dan pencabutan"}},
    {"type":"ordered_list","data":{"items":[
      "Migrasi 033 membuat tabel auth_sessions untuk menyimpan ID sesi acak, pemilik, browser, IP dari resolver proxy tepercaya, waktu login, aktivitas terakhir, waktu kedaluwarsa, dan waktu pencabutan. JWT dan token CSRF tidak disimpan di tabel.",
      "Saat login berhasil, AuthService membuat sesi dan memasukkan ID sesi ke klaim jti pada JWT. Browser menyimpan JWT dalam cookie HttpOnly. Middleware memeriksa sesi aktif dan membaca role terbaru pada setiap request yang diautentikasi, sehingga JWT lama tidak mengunci akses pada role lama.",
      "GET /sessions menampilkan sesi milik sendiri. DELETE /sessions/{session_id} mencabut satu sesi. DELETE /sessions mencabut semua sesi, termasuk yang sedang dipakai. POST /logout mencabut sesi saat ini.",
      "DELETE /api/admin/users/{user_id}/sessions memakai izin sessions:revoke. Cakupan izin menentukan akun mana yang boleh dikelola. Migrasi memberi izin ini kepada role admin.",
      "Trigger PostgreSQL mencabut semua sesi ketika hash password berubah. Pencabutan terjadi dalam transaksi perubahan password yang sama, termasuk saat reset password. Pengguna kemudian perlu login kembali."
    ]}},
    {"type":"paragraph","data":{"text":"Dari halaman Profil → Sesi aktif, pengguna bisa melihat browser, IP, waktu aktivitas terakhir, dan penanda perangkat yang sedang dipakai. Token Bearer development hanya berfungsi jika dinyalakan pada APP_ENV=development."}},
    {"type":"heading","data":{"level":2,"text":"CSRF untuk cookie browser"}},
    {"type":"paragraph","data":{"text":"Browser mengirim cookie secara otomatis. Agar request yang mengubah data benar-benar berasal dari frontend resmi, backend memeriksa Origin dan token X-CSRF-Token pada POST, PUT, PATCH, dan DELETE. Token diperoleh dari GET /session, terikat pada sesi, dan disimpan Vue di memori. Klien Vue menambahkan header untuk JSON maupun multipart. Jika sesi dicabut, token CSRF lama ikut kehilangan akses."}},
    {"type":"paragraph","data":{"text":"Klien yang mengirim Authorization: Bearer tetap melalui pemeriksaan sesi dan izin, tanpa header CSRF. Login, signup, dan reset password belum memiliki sesi, sehingga pemeriksaan Origin browser dilakukan sebelum body diproses. Klien CLI dapat mengakses endpoint publik tanpa Origin."}},
    {"type":"heading","data":{"level":2,"text":"Keamanan gambar, MinIO, dan Pages"}},
    {"type":"bullet_list","data":{"items":[
      "Album dan Pages memeriksa ekstensi, isi biner, ukuran, dan dimensi gambar. Raster dibatasi 8.192 piksel per sisi dan 24 juta piksel. Total piksel frame GIF juga dibatasi.",
      "SVG dibatasi 1 MiB dan hanya menerima elemen serta atribut statis yang diizinkan. Backend menolak DTD, script, dan referensi eksternal. Vue merender teks dokumen sebagai teks, membatasi URL gambar ke HTTP atau HTTPS, dan menampilkan pesan bila pratinjau tidak bisa dimuat.",
      "Nama objek dibuat oleh backend. Akses gambar diperiksa berdasarkan pemilik dan cakupan RBAC. MinIO harus memakai bucket privat tanpa bucket policy. Backend memerlukan izin s3:GetBucketPolicy untuk memeriksanya.",
      "URL bertanda tangan berlaku 15 menit. URL yang sudah diterbitkan tetap bisa dipakai sampai kedaluwarsa. Jika MinIO berhenti, fitur gambar dapat melaporkan bahwa penyimpanan tidak tersedia sementara. Sesi dan konten teks Pages tetap berfungsi.",
      "Pengujian menemukan dan memperbaiki query soft delete foto yang memakai sintaks PostgreSQL yang salah."
    ]}},
    {"type":"heading","data":{"level":2,"text":"RBAC dan audit"}},
    {"type":"paragraph","data":{"text":"Cakupan own berarti milik sendiri, all berarti semua pemilik, dan role mengikuti role pemilik yang terdaftar. Pengelola nonadmin tidak bisa memberikan aksi atau cakupan di luar hak yang dimilikinya, termasuk lewat penetapan role yang sudah ada. Perubahan role berlaku pada request berikutnya tanpa menunggu JWT habis."}},
    {"type":"paragraph","data":{"text":"Audit mencatat login, logout, pencabutan sesi, perubahan kata sandi, dan status penolakan akses. Password, JWT, cookie, token CSRF, dan ID sesi tidak masuk audit log. Pada pencabutan oleh admin, log mencatat ID pengguna tujuan."}},
    {"type":"heading","data":{"level":2,"text":"Pengujian dan cara membaca hasil"}},
    {"type":"ordered_list","data":{"items":[
      "Jalankan make test-security untuk mengulang uji backend, frontend, dan API. PostgreSQL sementara memakai migrasi aplikasi dengan pemeriksaan checksum. MinIO sementara digunakan saat image lokal tersedia.",
      "Uji API memeriksa sesi dicabut, perubahan dan reset password, token CSRF yang hilang atau berasal dari sesi lain, hak own/all/role, penolakan akses ke ID milik orang lain, delegasi role, serta akses MinIO privat.",
      "Uji proxy Vite dev dan preview lulus untuk login, daftar sesi, CSRF, dan logout. Image backend Docker dibangun dan diuji melalui signup, login, baca sesi, dan logout. Build image frontend K3s serta pemeriksaan manifest juga lulus.",
      "Deployment langsung di K3s belum diuji karena VM berhenti. Database dan volume aplikasi tidak digunakan untuk uji integrasi."
    ]}},
    {"type":"heading","data":{"level":2,"text":"Saat memakai perubahan ini"}},
    {"type":"paragraph","data":{"text":"Build lokal memerlukan Go 1.26 atau lebih baru. Setelah migrasi 033 diterapkan, pengguna dengan JWT lama perlu login kembali. Migrasi 034 membuat panduan ringkas, sedangkan migrasi 035 menambahkan catatan ini. Dev, Docker Compose, dan K3s memakai direktori migrasi yang sama. Buka README KevInside untuk detail konfigurasi dan Swagger untuk kontrak API."}}
  ]
}
$document$::jsonb
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
WHERE u.username = 'admin' AND r.role_name = 'admin'
  AND NOT u.is_deleted AND NOT r.is_deleted
  AND NOT EXISTS (
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id AND p.title = 'Catatan Implementasi Keamanan KevInside'
  );
