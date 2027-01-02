-- Satu panduan per fitur. Pertahankan halaman yang pernah dibuat atau dihapus admin.
WITH guide(title, content) AS (
 VALUES
 ('Itinerary · Fungsi, kode dan deployment', $page${"version":1,"blocks":[
 {"type": "callout", "data": {"variant": "info", "text": "Susun jadwal, pantau biaya, dan lihat kegiatan terdekat. Itinerary juga bisa dipakai untuk acara kampus atau pekerjaan tanpa tujuan perjalanan."}},
 {"type": "heading", "data": {"level": 2, "text": "1 · Cara menggunakan"}},
 {"type": "paragraph", "data": {"text": "Buka Ruang kerja → Itinerary. Pilih template, beri nama dan tentukan rentang tanggal. Tujuan bersifat opsional. Tinjau agenda dan biaya bawaan sebelum memakai ringkasan."}},
 {"type": "table", "data": {"rows": [["Bagian", "Contoh penggunaan"], ["Agenda", "Pilih satu hari atau semua tanggal. Isi jam, durasi, lokasi, tautan, foto atau titik peta. Tandai selesai, ditunda atau dilewati."], ["Biaya", "Masukkan ongkos saat membuat agenda atau tambah biaya terpisah. Tandai pengeluaran yang sudah dibayar."], ["Ringkasan", "Periksa progres, grafik anggaran dan urutan titik peta. Gunakan ikon Excel untuk mengunduh salinan."]]}},
 {"type": "paragraph", "data": {"text": "Dashboard menampilkan hingga lima agenda aktif dalam tujuh hari mulai hari ini, mengikuti WIB. Agenda yang sudah lewat jam mulainya tidak muncul. Jika jadwal tidak muncul di Kalender, periksa rentang tanggal dan pengaturan sembunyikan dari kalender."}},
 {"type": "heading", "data": {"level": 2, "text": "2 · Peta source code"}},
 {"type": "paragraph", "data": {"text": "Lokasi file dihitung dari folder utama repositori KevInside."}},
 {"type": "table", "data": {"rows": [["File atau folder", "Tanggung jawab"], ["frontend/src/pages/itinerary/ItineraryPage.vue", "Halaman utama, penyimpanan dan tab."], ["frontend/src/pages/itinerary/", "templates.js untuk contoh awal, agenda.js untuk status dan biaya, TripMap.vue untuk peta, excel.js untuk ekspor."], ["backend/internal/api/trips.go", "Permintaan /api/trips dan /api/trips/agenda."], ["backend/internal/trips/", "trips.go memeriksa data dan revisi. attachments.go memeriksa lampiran."], ["database/063_itineraries.sql dan 064_itinerary_created_at.sql", "Tabel, hak akses dan tanggal pembuatan."]]}},
 {"type": "heading", "data": {"level": 2, "text": "3 · Data dan izin akses"}},
 {"type": "paragraph", "data": {"text": "Izin internal bernama trips. PostgreSQL menyimpan rencana per pemilik dalam itineraries.plan, termasuk biaya, koordinat dan foto yang diperkecil jika dilampirkan. Saat peta dibuka, browser meminta petak peta ke OpenStreetMap. File Excel dibuat di browser."}},
 {"type": "heading", "data": {"level": 2, "text": "4 · Uji di laptop"}},
 {"type": "paragraph", "data": {"text": "Dari folder KevInside, jalankan make dev. Jika ada migrasi baru saat DEV sudah aktif, jalankan make dev-postgres-ensure sebelum make backend-reload."}},
 {"type": "paragraph", "data": {"text": "Dari folder frontend, jalankan npx vitest run tests/itinerary.test.js. Dari folder backend, jalankan go test ./... jika ada perubahan Go."}},
 {"type": "heading", "data": {"level": 2, "text": "5 · Rilis ke Cloudra"}},
 {"type": "paragraph", "data": {"text": "Fitur ini ikut rilis KevInside. Tidak perlu container, domain atau database terpisah. Commit hanya perubahan yang ingin dirilis. Perubahan yang belum di-commit tidak ikut terkirim."}},
 {"type": "table", "data": {"rows": [["Lokasi", "Perintah", "Yang perlu diperiksa"], ["Laptop · codespace-infra", "make release-check", "Periksa branch dan daftar commit semua aplikasi."], ["Laptop · codespace-infra", "make release", "Tunggu pemeriksaan, penggabungan ke main lalu main-prod, dan publikasi image GHCR selesai."], ["VPS · /opt/kevinside/infra", "make vps-release", "Pasang rilis setelah image backend, frontend dan migrations tersedia."], ["VPS · /opt/kevinside/infra", "make vps-ps", "Periksa layanan aktif dan pastikan proses migrasi selesai dengan kode 0."]]}},
 {"type": "paragraph", "data": {"text": "Jika ragu sebelum memasang versi baru, jalankan make vps-release-check di VPS. Rilis kode tidak menyalin data pribadi dari laptop ke VPS."}},
 {"type": "heading", "data": {"level": 2, "text": "6 · Periksa hasil"}},
 {"type": "callout", "data": {"variant": "info", "text": "Buat agenda untuk besok dengan satu biaya. Muat ulang, cocokkan dengan Kalender dan Dashboard, lalu periksa angka pada ekspor Excel."}}
 ]}$page$::jsonb),
 ('Draft Dokumen · Fungsi, kode dan deployment', $page${"version":1,"blocks":[
 {"type": "callout", "data": {"variant": "info", "text": "Buat surat dari template, simpan draft pribadi, lalu unduh Word atau cetak PDF. File hasil ekspor dibuat di perangkat pengguna."}},
 {"type": "heading", "data": {"level": 2, "text": "1 · Cara menggunakan"}},
 {"type": "paragraph", "data": {"text": "Buka Ruang kerja → Draft Dokumen → Undangan. Gunakan tombol tambah untuk membuat surat. Untuk memakai ulang surat tersimpan, pilih ikon kloning dan isi nama baru. Tombol tambah template masih dinonaktifkan."}},
 {"type": "table", "data": {"rows": [["Bagian", "Langkah"], ["Surat dan kegiatan", "Isi nomor, tanggal dan acara. Tambahkan kegiatan untuk hari lain. Tanggal berurutan bisa diringkas menjadi rentang. Periksa pratinjau bila menulis tanggal manual."], ["Undangan", "Tempel satu nama per baris atau impor CSV. Periksa kelompok internal dan eksternal. Nomor awal dan tanda titik koma akhir dibersihkan otomatis."], ["Hasil", "Simpan draft, periksa kop dan lampiran, lalu unduh DOCX atau pilih Simpan sebagai PDF di dialog cetak."]]}},
 {"type": "paragraph", "data": {"text": "Dashboard mengurutkan lima draft berdasarkan waktu pembuatan. Gunakan pencarian berdasarkan judul atau nomor surat untuk menemukan draft lama."}},
 {"type": "heading", "data": {"level": 2, "text": "2 · Peta source code"}},
 {"type": "paragraph", "data": {"text": "Lokasi file dihitung dari folder utama repositori KevInside."}},
 {"type": "table", "data": {"rows": [["File atau folder", "Tanggung jawab"], ["frontend/src/pages/documents/DocumentsPage.vue", "Daftar, editor, pratinjau, simpan dan cetak."], ["frontend/src/pages/documents/", "model.js mengatur data dan tanggal, guests.js membersihkan penerima, word.js membuat DOCX."], ["backend/internal/api/documents.go", "API /api/documents/drafts dan /api/documents/templates."], ["backend/internal/documents/", "store.go untuk akses data, docx.go untuk template dan undangan.docx sebagai contoh bawaan."], ["database/065_documents.sql", "Tabel document_drafts, document_templates dan izin documents."]]}},
 {"type": "heading", "data": {"level": 2, "text": "3 · Data dan izin akses"}},
 {"type": "paragraph", "data": {"text": "Isi draft tersimpan di PostgreSQL, termasuk data penerima yang dimasukkan. File DOCX dan PDF hasil ekspor tidak dikirim atau disimpan oleh server KevInside. Template yang disediakan server terpisah dari file hasil ekspor. Hindari data penerima nyata untuk pengujian."}},
 {"type": "heading", "data": {"level": 2, "text": "4 · Uji di laptop"}},
 {"type": "paragraph", "data": {"text": "Jalankan make dev dari KevInside. Jika template bawaan atau kode Go berubah, jalankan make backend-reload. Jika ada migrasi baru, jalankan make dev-postgres-ensure terlebih dahulu."}},
 {"type": "paragraph", "data": {"text": "Dari folder frontend, jalankan npx vitest run tests/documents.test.js. Dari folder backend, jalankan go test ./... jika ada perubahan Go."}},
 {"type": "heading", "data": {"level": 2, "text": "5 · Rilis ke Cloudra"}},
 {"type": "paragraph", "data": {"text": "Fitur ini ikut rilis KevInside. Tidak perlu container, domain atau database terpisah. Commit hanya perubahan yang ingin dirilis. Perubahan yang belum di-commit tidak ikut terkirim."}},
 {"type": "table", "data": {"rows": [["Lokasi", "Perintah", "Yang perlu diperiksa"], ["Laptop · codespace-infra", "make release-check", "Periksa branch dan daftar commit semua aplikasi."], ["Laptop · codespace-infra", "make release", "Tunggu pemeriksaan, penggabungan ke main lalu main-prod, dan publikasi image GHCR selesai."], ["VPS · /opt/kevinside/infra", "make vps-release", "Pasang rilis setelah image backend, frontend dan migrations tersedia."], ["VPS · /opt/kevinside/infra", "make vps-ps", "Periksa layanan aktif dan pastikan proses migrasi selesai dengan kode 0."]]}},
 {"type": "paragraph", "data": {"text": "Jika ragu sebelum memasang versi baru, jalankan make vps-release-check di VPS. Rilis kode tidak menyalin data pribadi dari laptop ke VPS."}},
 {"type": "heading", "data": {"level": 2, "text": "6 · Periksa hasil"}},
 {"type": "callout", "data": {"variant": "info", "text": "Buat draft contoh, simpan, muat ulang dan kloning. Pastikan draft asal tetap ada. Bandingkan kop, nomor surat, tanggal dan daftar penerima di pratinjau, Word dan PDF."}}
 ]}$page$::jsonb),
 ('Watermark TTE · Fungsi, kode dan deployment', $page${"version":1,"blocks":[
 {"type": "callout", "data": {"variant": "info", "text": "Beri keterangan penggunaan pada gambar tanda tangan. Gambar dan teks diproses di browser. KevInside tidak mengunggah atau menyimpan gambar masukan maupun hasil unduhan di server, PostgreSQL atau MinIO."}},
 {"type": "heading", "data": {"level": 2, "text": "1 · Cara menggunakan"}},
 {"type": "paragraph", "data": {"text": "Buka Playground → Watermark TTE tanpa login atau Ruang kerja → Watermark TTE setelah login. Pilih PNG, SVG, JPG atau JPEG, atau gambar langsung di layar."}},
 {"type": "table", "data": {"rows": [["Mode", "Aturan"], ["Teks bebas", "Tulis keterangan sendiri."], ["Template", "Nama dokumen dan tanggal penggunaan wajib diisi. Jika peminta diisi, tanggal permintaan juga wajib. Kosongkan peminta untuk menghilangkan kalimat permintaan."], ["Pratinjau", "Geser, putar atau ubah ukuran teks langsung pada gambar. Periksa keterbacaan sebelum mengunduh."], ["Unduh atau batal", "Pilih PNG, JPG atau JPEG. Jika dibatalkan, tidak ada riwayat hasil yang bisa dipulihkan dari KevInside."]]}},
 {"type": "heading", "data": {"level": 2, "text": "2 · Peta source code"}},
 {"type": "paragraph", "data": {"text": "Lokasi file dihitung dari folder utama repositori KevInside."}},
 {"type": "table", "data": {"rows": [["File atau folder", "Tanggung jawab"], ["frontend/src/pages/watermark/WatermarkPage.vue", "Input gambar, gambar tangan, kontrol posisi, pratinjau dan unduhan."], ["frontend/src/pages/watermark/watermark.js", "readImage membaca gambar, message menyusun teks, paint menggambar di canvas."], ["frontend/src/pages/watermark/watermark.css", "Tampilan editor dan kontrol."], ["frontend/src/router/index.js", "Rute /playground/watermark-tte dan /dashboard/watermark-tte."], ["database/062_watermark_menu.sql", "Izin baca menu watermark di ruang kerja."]]}},
 {"type": "heading", "data": {"level": 2, "text": "3 · Data dan izin akses"}},
 {"type": "paragraph", "data": {"text": "Fitur ini tidak memerlukan API untuk memproses tanda tangan. Browser membuat file melalui canvas dan Blob. Pengguna menentukan lokasi unduhan lewat pengaturan browser. Watermark visual tidak memverifikasi identitas penanda tangan."}},
 {"type": "heading", "data": {"level": 2, "text": "4 · Uji di laptop"}},
 {"type": "paragraph", "data": {"text": "Jalankan make dev dari KevInside. Perubahan Vue, CSS dan JavaScript dimuat Vite. Bila menambahkan izin melalui migrasi SQL baru, jalankan make dev-postgres-ensure."}},
 {"type": "paragraph", "data": {"text": "Dari folder frontend, jalankan npx vitest run tests/watermark.test.js. Dari folder backend, jalankan go test ./... jika ada perubahan Go."}},
 {"type": "heading", "data": {"level": 2, "text": "5 · Rilis ke Cloudra"}},
 {"type": "paragraph", "data": {"text": "Fitur ini ikut rilis KevInside. Tidak perlu container, domain atau database terpisah. Commit hanya perubahan yang ingin dirilis. Perubahan yang belum di-commit tidak ikut terkirim."}},
 {"type": "table", "data": {"rows": [["Lokasi", "Perintah", "Yang perlu diperiksa"], ["Laptop · codespace-infra", "make release-check", "Periksa branch dan daftar commit semua aplikasi."], ["Laptop · codespace-infra", "make release", "Tunggu pemeriksaan, penggabungan ke main lalu main-prod, dan publikasi image GHCR selesai."], ["VPS · /opt/kevinside/infra", "make vps-release", "Pasang rilis setelah image backend, frontend dan migrations tersedia."], ["VPS · /opt/kevinside/infra", "make vps-ps", "Periksa layanan aktif dan pastikan proses migrasi selesai dengan kode 0."]]}},
 {"type": "paragraph", "data": {"text": "Jika ragu sebelum memasang versi baru, jalankan make vps-release-check di VPS. Rilis kode tidak menyalin data pribadi dari laptop ke VPS."}},
 {"type": "heading", "data": {"level": 2, "text": "6 · Periksa hasil"}},
 {"type": "callout", "data": {"variant": "info", "text": "Gunakan coretan contoh di kedua rute. Periksa validasi nama peminta dan tanggal. Unduh PNG serta JPEG. Buka Network untuk memeriksa bahwa tidak ada unggahan gambar saat mengedit atau mengunduh."}}
 ]}$page$::jsonb),
 ('Resolusi · Fungsi, kode dan deployment', $page${"version":1,"blocks":[
 {"type": "callout", "data": {"variant": "info", "text": "Pantau target tahunan, progres dan XP. Hubungkan misi dengan agenda Kalender atau catatan Pages. Kapsul Waktu menyimpan surat untuk akhir tahun."}},
 {"type": "heading", "data": {"level": 2, "text": "1 · Cara menggunakan"}},
 {"type": "paragraph", "data": {"text": "Buka Ruang kerja → Resolusi, pilih tahun, lalu tambahkan misi. Isi aspek kehidupan, target tahunan, nilai saat ini dan satuan. Nilai pertama menjadi acuan otomatis. Mengganti target menetapkan acuan baru dari nilai saat itu."}},
 {"type": "table", "data": {"rows": [["Contoh", "Cara membaca progres"], ["Baca buku", "Dari 0 menuju 12 buku, nilai 3 berarti 25%."], ["Berat badan", "Dari 80 menuju 70 kg, nilai 75 berarti 50%. Target lebih rendah diperbolehkan."], ["Kalender dan Pages", "Tautkan jadwal olahraga atau catatan bacaan. Perbarui nilai misi saat sudah dilakukan."], ["Dashboard", "Hingga lima target tahun berjalan yang belum tercapai. Buka tahun terkait di Resolusi untuk melihat semua misi."]]}},
 {"type": "heading", "data": {"level": 2, "text": "2 · Peta source code"}},
 {"type": "paragraph", "data": {"text": "Lokasi file dihitung dari folder utama repositori KevInside."}},
 {"type": "table", "data": {"rows": [["File atau folder", "Tanggung jawab"], ["frontend/src/pages/ResolutionsPage.vue", "Pilihan tahun dan editor misi."], ["frontend/src/pages/resolutionStats.js", "Perhitungan progres, XP, level dan peringkat."], ["frontend/src/pages/GoalLinks.vue dan CapsuleGuardian.vue", "Tautan Kalender dan Pages serta tampilan Kapsul Waktu."], ["backend/internal/api/resolutions.go", "API /api/resolutions/{year} dan /api/resolutions/links/{kind}."], ["backend/internal/resolutions/plan.go", "Validasi revisi, akses pemilik dan tanggal pembukaan surat."], ["database/061_resolutions.sql", "Tabel annual_resolutions dan izin resolutions."]]}},
 {"type": "heading", "data": {"level": 2, "text": "3 · Data dan izin akses"}},
 {"type": "paragraph", "data": {"text": "PostgreSQL menyimpan maksimal 40 misi per akun per tahun. Surat Kapsul Waktu tersimpan di server. API menahan isi surat hingga 31 Desember tahun pilihan menurut waktu Jakarta. Surat yang telah disegel tidak bisa diganti. Pencarian tidak menelusuri isi surat."}},
 {"type": "heading", "data": {"level": 2, "text": "4 · Uji di laptop"}},
 {"type": "paragraph", "data": {"text": "Jalankan make dev dari KevInside. Bila mengubah Go saat server aktif, jalankan make backend-reload. Terapkan migrasi SQL baru terlebih dahulu dengan make dev-postgres-ensure."}},
 {"type": "paragraph", "data": {"text": "Dari folder frontend, jalankan npx vitest run tests/resolutions.test.js. Dari folder backend, jalankan go test ./... jika ada perubahan Go."}},
 {"type": "heading", "data": {"level": 2, "text": "5 · Rilis ke Cloudra"}},
 {"type": "paragraph", "data": {"text": "Fitur ini ikut rilis KevInside. Tidak perlu container, domain atau database terpisah. Commit hanya perubahan yang ingin dirilis. Perubahan yang belum di-commit tidak ikut terkirim."}},
 {"type": "table", "data": {"rows": [["Lokasi", "Perintah", "Yang perlu diperiksa"], ["Laptop · codespace-infra", "make release-check", "Periksa branch dan daftar commit semua aplikasi."], ["Laptop · codespace-infra", "make release", "Tunggu pemeriksaan, penggabungan ke main lalu main-prod, dan publikasi image GHCR selesai."], ["VPS · /opt/kevinside/infra", "make vps-release", "Pasang rilis setelah image backend, frontend dan migrations tersedia."], ["VPS · /opt/kevinside/infra", "make vps-ps", "Periksa layanan aktif dan pastikan proses migrasi selesai dengan kode 0."]]}},
 {"type": "paragraph", "data": {"text": "Jika ragu sebelum memasang versi baru, jalankan make vps-release-check di VPS. Rilis kode tidak menyalin data pribadi dari laptop ke VPS."}},
 {"type": "heading", "data": {"level": 2, "text": "6 · Periksa hasil"}},
 {"type": "callout", "data": {"variant": "info", "text": "Uji satu target naik dan satu target turun. Muat ulang dan periksa progres serta tautan. Jangan menyegel surat uji di akun pribadi karena slot surat tahun itu hanya satu."}}
 ]}$page$::jsonb)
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
