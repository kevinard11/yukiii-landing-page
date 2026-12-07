-- Siapkan panduan yang sama untuk admin di DEV, UAT, dan Prod.
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, 'Panduan Kalender KevInside',
$document$
{
  "version": 1,
  "blocks": [
    {"type":"heading","data":{"level":2,"text":"Topologi"}},
    {"type":"paragraph","data":{"text":"Vue → middleware Go untuk sesi, CSRF, dan RBAC → handler Kalender → business service → repository PostgreSQL. PostgreSQL menyimpan acara, tag teks, warna, dan metadata lampiran. MinIO menyimpan isi lampiran pada bucket privat, di prefix calendar/<event_id>/. Dev, Docker Compose, dan K3s memakai direktori migrasi yang sama."}},
    {"type":"heading","data":{"level":2,"text":"Cara memakai kalender"}},
    {"type":"ordered_list","data":{"items":[
      "Buka Kalender untuk melihat acara dan tenggat To-Do dalam tampilan bulanan. Pilih tanggal untuk membuka agenda berjam. Acara sepanjang hari tampil pada baris tersendiri. Klik tenggat untuk membuka tugas terkait pada papan To-Do.",
      "Klik Acara baru dan isi judul, waktu mulai dan selesai, atau pilih Sepanjang hari. Isi lokasi dan catatan bila diperlukan. Pilih warna dan masukkan hingga delapan tag yang dipisahkan koma. Dropdown filter menyaring acara menurut tag.",
      "Simpan acara dahulu, lalu tambahkan lampiran JPEG, PNG, GIF, WebP, atau PDF maksimal 10 MiB per file. Klik nama file untuk membuka URL sementara yang berlaku hingga 10 menit.",
      "Acara berjam memakai zona waktu browser. Acara sepanjang hari mempertahankan tanggal yang dipilih meskipun dibuka dari zona waktu lain."
    ]}},
    {"type":"heading","data":{"level":2,"text":"Izin, penghapusan, dan penyimpanan"}},
    {"type":"paragraph","data":{"text":"RBAC mengatur aksi baca, buat, edit, dan hapus dengan cakupan milik sendiri, semua, atau role tertentu. Izin baca To-Do diperiksa tersendiri sebelum tenggat tampil di Kalender. Unggah lampiran memakai izin edit acara; hapus lampiran memakai izin hapus. Admin bawaan mendapat akses lintas pemilik dan role user bawaan hanya mengelola acara sendiri."}},
    {"type":"paragraph","data":{"text":"Hapus acara menandainya terhapus dan memblokir permintaan URL lampiran baru. Objek tetap tersimpan secara privat. Hapus lampiran secara langsung untuk menghapus objeknya dari penyimpanan. URL yang sudah terbit dapat tetap berlaku sampai kedaluwarsa selama objek masih ada. Saat MinIO berhenti, agenda dan pengelolaan data acara tetap berfungsi; operasi yang memerlukan isi lampiran melaporkan penyimpanan tidak tersedia."}},
    {"type":"heading","data":{"level":2,"text":"API dan migrasi"}},
    {"type":"paragraph","data":{"text":"GET /api/calendar mengambil satu rentang agenda dengan from dan until. POST /api/calendar/events membuat acara, PUT dan DELETE memakai ID acara. Subrute attachments digunakan untuk daftar, unggah, akses sementara, dan hapus. Kontrak tersedia di Swagger. Migrasi 036 menyiapkan tabel dan izin; migrasi 037 menambahkan panduan ini untuk admin."}}
  ]
}
$document$::jsonb
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
WHERE u.username = 'admin' AND r.role_name = 'admin'
  AND NOT u.is_deleted AND NOT r.is_deleted
  AND NOT EXISTS (
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id AND p.title = 'Panduan Kalender KevInside'
  );
