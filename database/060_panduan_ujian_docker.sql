-- Panduan terpisah agar edisi lama yang sudah disunting admin tidak tertimpa.
WITH guide(title, content) AS (
 VALUES ('Ujian Soal · Docker, mata pelajaran dan rilis', $page${"version":1,"blocks":[
 {"type":"callout","data":{"variant":"info","text":"Panduan baru setelah pemisahan layanan. Bank, tugas, jawaban dan hasil disimpan di database ujian_soal. Akun dan izin tetap di KevInside. Tidak perlu mengimpor ulang soal lama."}},
 {"type":"table","data":{"rows":[["Komponen","Peran"],["Dashboard KevInside","Login, izin dan menu Ujian Soal"],["Gateway Go","Validasi sesi dan identitas peserta"],["Ujian · Vue dan FastAPI","Bank, ujian, waktu dan penilaian"],["PostgreSQL","Database ujian_soal terpisah di server yang sama"]]}},
 {"type":"heading","data":{"text":"1 · Buat soal dan tugaskan","level":2}},
 {"type":"paragraph","data":{"text":"Admin membuka Bank soal → Buat soal, mengisi mata pelajaran, memilih jenis dan mengatur kunci. Untuk impor, pilih folder berisi satu berkas JSON seperti linux.json dan subfolder images untuk diagram PNG. Gunakan struktur ccna.json. Nama berkas menentukan kategori awal. ID yang sudah ada akan dilewati."}},
 {"type":"paragraph","data":{"text":"Di Ujian → Buat ujian, pilih pelajaran untuk menyaring soal. Pilihan tetap tersimpan saat berpindah filter. Setelah disimpan, buka Peserta dan centang judul untuk tiap akun. Peserta hanya melihat ujian yang ditugaskan dan hasil sendiri. Nilai esai lewat Hasil → Detail."}},
 {"type":"heading","data":{"text":"2 · Pemindahan pertama di VPS","level":2}},
 {"type":"callout","data":{"variant":"warning","text":"Pilih waktu tanpa ujian aktif. Timer tidak berhenti selama perpindahan. Lakukan make vps-backup dan simpan salinan di laptop sebelum memulai. Pastikan akun Docker VPS dapat membaca paket GHCR yukiii-bank-soal."}},
 {"type":"table","data":{"rows":[["Lokasi","Perintah"],["Laptop · codespace-infra","make release-check"],["Laptop · tunggu GHCR","make release"],["Laptop · hanya untuk VPS lama","make vps-install-ujian VPS_SSH=user@host VPS_PORT=22"],["VPS · /opt/kevinside/infra","make vps-release-check"],["VPS · jalankan dan periksa","make vps-release && make vps-ps"]]}},
 {"type":"paragraph","data":{"text":"Sesuaikan akun, host dan port SSH. Job ujian-init selesai dengan kode 0. Layanan ujian harus healthy. Cocokkan diagram, daftar peserta dan riwayat sebelum membuka ujian. Setelah itu gunakan make release di laptop dan make vps-release di VPS."}},
 {"type":"heading","data":{"text":"3 · Backup dan pemulihan","level":2}},
 {"type":"paragraph","data":{"text":"Pakai dump kevinside dan ujian_soal dari set backup yang sama bersama dump permainan. Tabel ujian lama dibekukan sebagai arsip. Jika salah satu database tidak cocok, jangan menghapus penanda migrasi. Periksa log dan pulihkan set lengkap di VPS kosong."}}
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
