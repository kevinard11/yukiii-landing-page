-- Panduan privat pemilik akun admin. Pertahankan perubahan yang dibuat melalui Pages.
WITH guide(title, content) AS (
  VALUES ('Ujian Soal · Panduan admin dan peserta', $page${"version":1,"blocks":[
    {"type":"callout","data":{"text":"Masuk ke Dashboard → Fitur → Ujian Soal. Gunakan akun KevInside yang sama. Hanya admin yang mengelola soal, menugaskan peserta dan memeriksa seluruh hasil.","variant":"info"}},
    {"type":"table","data":{"rows":[["Langkah","Admin","Peserta"],["1","Siapkan bank soal","Masuk ke KevInside"],["2","Buat ujian dan pilih soal","Buka tab Ujian"],["3","Centang ujian untuk peserta","Mulai atau lanjutkan"],["4","Nilai esai di Hasil","Lihat hasil pribadi"]]}},
    {"type":"heading","data":{"text":"1 · Siapkan bank soal","level":2}},
    {"type":"paragraph","data":{"text":"Buka Bank soal → Buat soal. Untuk pilihan ganda, centang semua jawaban benar. Untuk menjodohkan, pilih kelompok untuk tiap kartu. Untuk esai, admin menentukan benar atau salah setelah peserta selesai."}},
    {"type":"paragraph","data":{"text":"Untuk memakai bank lokal, klik Impor folder bank lalu pilih ujian-soal/backend/bank yang memuat ccna.json dan images. Gunakan hanya materi yang boleh dibagikan. Tunggu konfirmasi jumlah soal. ID lama dilewati agar edit admin tetap tersimpan. Periksa kunci soal nonaktif sebelum mengaktifkannya."}},
    {"type":"heading","data":{"text":"2 · Buat ujian dan beri akses","level":2}},
    {"type":"paragraph","data":{"text":"Di Ujian → Buat ujian, isi judul, menit, jumlah soal, nilai lulus dan batas percobaan. Pilih soal aktif atau gunakan Pilih hasil aktif setelah menyaring bank. Jumlah soal dibatasi oleh soal aktif yang dipilih, maksimal 500."}},
    {"type":"callout","data":{"text":"Biarkan opsi tampilan kunci mati bila ada ujian ulang. Jika diaktifkan, peserta dapat melihat kunci setelah mengumpulkan setiap percobaan.","variant":"warning"}},
    {"type":"paragraph","data":{"text":"Di Peserta, cari nama akun aktif lalu centang satu atau beberapa judul. Tunggu konfirmasi setiap kali menyimpan. Melepas centang mencegah percobaan baru. Riwayat dan sesi yang sudah dimulai tetap bisa dibuka lewat Hasil."}},
    {"type":"heading","data":{"text":"3 · Kerjakan dan periksa hasil","level":2}},
    {"type":"paragraph","data":{"text":"Peserta memilih Mulai ujian, menandai soal ragu-ragu dan menunggu status Tersimpan sebelum keluar. Waktu tetap berjalan. Jika koneksi putus, tekan Coba lagi. Saat waktu habis server hanya menghitung jawaban terakhir yang sudah tersimpan."}},
    {"type":"paragraph","data":{"text":"Pilih Akhiri ujian → Kumpulkan untuk mengunci jawaban. Tiap soal bernilai sama. Pilihan dan pasangan harus tepat seluruhnya. Jika ada esai, admin membuka Hasil → Detail, memberi nilai semua esai lalu memilih Simpan nilai esai. Nilai akhir adalah persentase soal benar."}},
    {"type":"heading","data":{"text":"4 · Rilis dan pemeriksaan","level":2}},
    {"type":"table","data":{"rows":[["Lokasi","Perintah","Tujuan"],["Laptop · codespace-infra","make release-check","Tinjau semua commit yang akan ikut"],["Laptop · codespace-infra","make release","Tunggu CI dan publikasi image GHCR"],["VPS · /opt/kevinside/infra","make vps-release","Pasang image dan migrasi KevInside"]]}},
    {"type":"paragraph","data":{"text":"Uji dengan satu admin dan dua akun peserta. Tugaskan ujian singkat ke satu peserta saja dan periksa bahwa peserta kedua tidak melihatnya. Data dan gambar tersimpan dalam PostgreSQL KevInside. Backup database mencakup modul ini. Tidak ada sinkronisasi otomatis dengan aplikasi lokal atau SQLite."}}
  ]}
  $page$::jsonb)
)
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, g.title, g.content
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
CROSS JOIN guide g
WHERE u.username = 'admin' AND r.role_name = 'admin'
  AND NOT u.is_deleted AND NOT r.is_deleted
  AND NOT EXISTS (
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id AND p.title = g.title
  );
