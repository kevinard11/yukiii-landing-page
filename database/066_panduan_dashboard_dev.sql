-- Panduan terpisah agar edisi lama yang sudah disunting admin tidak tertimpa.
WITH guide(title, content) AS (
 VALUES ('Dashboard dan pencarian · Saat data tidak muncul di DEV', $page${"version":1,"blocks":[
 {"type": "callout", "data": {"variant": "info", "text": "Jika Itinerary, Resolusi dan Draft Dokumen tiba-tiba kosong bersama setelah perubahan kode Go, jalankan make backend-reload dari folder KevInside. Setelah backend siap, klik Muat ulang di dashboard. Periksa data asli di menu masing-masing sebelum membuat ulang apa pun."}},
 {"type": "heading", "data": {"level": 2, "text": "1 · Pilih langkah sesuai perubahan"}},
 {"type": "paragraph", "data": {"text": "Di DEV, Vite bisa langsung menampilkan antarmuka baru sementara proses Go masih memakai program lama. Menjalankan make dev lagi bisa melewati backend yang sudah hidup. Menyegarkan browser saja tidak membangun ulang Go."}},
 {"type": "table", "data": {"rows": [["Perubahan", "Langkah di folder KevInside"], ["Mulai bekerja", "make dev"], ["Vue atau CSS", "Tunggu Vite memuat perubahan. Jika perlu, tekan Cmd + Shift + R di Mac."], ["Go atau respons API", "make backend-reload"], ["Ada migrasi SQL baru", "make dev-postgres-ensure && make backend-reload"], ["Periksa log aplikasi", "make dev-app-logs lalu Ctrl + C untuk berhenti membaca log"], ["Selesai bekerja", "make dev-stop"]]}},
 {"type": "heading", "data": {"level": 2, "text": "2 · Apa yang muncul di dashboard?"}},
 {"type": "paragraph", "data": {"text": "Klik judul item untuk membuka detail. Gunakan tautan kanan atas untuk melihat daftar lengkap. Ringkasan hanya mengambil sebagian data yang dapat diakses akun."}},
 {"type": "table", "data": {"rows": [["Daftar", "Isi ringkasan"], ["Agenda Kalender", "Hari ini, besok dan kemarin. Acara kalender dan kegiatan itinerary dapat muncul bersama."], ["Agenda Itinerary", "Maksimal lima kegiatan dari hari ini hingga enam hari berikutnya, mengikuti WIB. Kegiatan selesai, ditunda, dilewati atau sudah lewat jam mulainya tidak muncul."], ["Resolusi", "Maksimal lima target tahun ini yang belum tercapai. Target menurun juga dihitung, misalnya berat badan dari 75 menuju 70 kg."], ["Draft Dokumen", "Lima draft yang paling baru dibuat. Mengedit draft lama tidak mengubah tanggal pembuatannya."], ["To-Do", "Tugas terlambat dan tugas dengan tenggat dalam tujuh hari."], ["Pages", "Lima halaman yang terakhir diperbarui."]]}},
 {"type": "callout", "data": {"variant": "info", "text": "Jika sekarang pukul 15.00 WIB, agenda pukul 11.00 hari ini sudah lewat meski belum dicentang selesai. Buka Itinerary atau cari nama kegiatannya untuk melihat kembali."}},
 {"type": "heading", "data": {"level": 2, "text": "3 · Temukan item lewat pencarian"}},
 {"type": "paragraph", "data": {"text": "Ketik 2–100 karakter di Cari di ruang kerja. Coba nama kegiatan, lokasi acara, nomor surat, judul resolusi atau bahasa snippet. Klik hasil untuk membukanya atau tekan Esc untuk menutup daftar."}},
 {"type": "paragraph", "data": {"text": "Pencarian mencakup To-Do, Pages, Kalender, Itinerary beserta agendanya, Draft Dokumen, Resolusi dan Snippets. Izin baca diperiksa per fitur. Isi surat Kapsul Waktu tetap privat dan tidak dicari."}},
 {"type": "heading", "data": {"level": 2, "text": "4 · Kalau masih kosong"}},
 {"type": "paragraph", "data": {"text": "Pastikan akun dan lingkungan yang dibuka benar. Data DEV, Docker lokal dan VPS terpisah. Jika satu daftar kosong, periksa tanggal, status dan izin baca. Jika muncul pesan versi server, periksa apakah backend yang dituju sudah diperbarui."}},
 {"type": "paragraph", "data": {"text": "Buka Developer Tools → Network, klik Muat ulang, lalu periksa GET /api/dashboard/summary. Respons 200 seharusnya memiliki workspace. Daftar kosong berarti tidak ada item yang cocok. Jika kolomnya hilang, periksa versi backend. Untuk 401, masuk ulang. Untuk 403, periksa izin Dashboard."}},
 {"type": "callout", "data": {"variant": "warning", "text": "Jangan hapus volume PostgreSQL atau mengubah riwayat migrasi untuk mengatasi tampilan kosong. Hindari membagikan cookie, token atau isi respons pribadi."}},
 {"type": "heading", "data": {"level": 2, "text": "5 · Saat siap merilis ke Cloudra"}},
 {"type": "paragraph", "data": {"text": "Setelah pengujian lokal, commit hanya perubahan yang akan dirilis. Di laptop, buka codespace-infra lalu jalankan make release-check dan periksa daftar commit. Jalankan make release dan tunggu image GHCR terbit. Di VPS, buka /opt/kevinside/infra lalu jalankan make vps-release dan make vps-ps. Periksa kembali dashboard setelah login."}}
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
