-- Simpan panduan sebagai Page bawaan tanpa menimpa catatan yang sudah diedit.
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, 'Panduan Sesi, CSRF, dan Keamanan KevInside',
jsonb_build_object('version', 1, 'blocks', jsonb_build_array(
    jsonb_build_object('type', 'heading', 'data', jsonb_build_object('level', 2, 'text', 'Browser → Backend → PostgreSQL')),
    jsonb_build_object('type', 'paragraph', 'data', jsonb_build_object('text', 'Login membuat sesi baru. Browser menyimpan JWT di cookie HttpOnly. Backend memeriksa sesi serta izin yang masih aktif pada setiap request. GET /session memberikan token CSRF yang disimpan Vue di memori.')),
    jsonb_build_object('type', 'paragraph', 'data', jsonb_build_object('text', 'Perubahan dengan cookie memerlukan Origin yang diizinkan dan header X-CSRF-Token. Klien Bearer tetap diperiksa sesi dan izin RBAC. Token development hanya berlaku bila diaktifkan di environment development.')),
    jsonb_build_object('type', 'heading', 'data', jsonb_build_object('level', 2, 'text', 'Kelola sesi dari profil')),
    jsonb_build_object('type', 'paragraph', 'data', jsonb_build_object('text', 'Buka profil untuk melihat perangkat aktif, mencabut satu sesi, atau keluar dari semua perangkat. Mengganti atau me-reset password mencabut semua sesi. Admin yang memiliki izin Cabut sesi juga dapat mencabut sesi sesuai cakupan role.')),
    jsonb_build_object('type', 'heading', 'data', jsonb_build_object('level', 2, 'text', 'Gambar dan audit')),
    jsonb_build_object('type', 'paragraph', 'data', jsonb_build_object('text', 'Album dan Pages memvalidasi format, dimensi, dan isi gambar. Gunakan bucket MinIO privat. Backend memeriksa akses ke album atau halaman sebelum membuat URL untuk 15 menit. Audit mencatat aksi tanpa menyimpan JWT, cookie, token CSRF, atau ID sesi.'))
))
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
WHERE u.username = 'admin' AND r.role_name = 'admin' AND NOT u.is_deleted
  AND NOT EXISTS (
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id AND p.title = 'Panduan Sesi, CSRF, dan Keamanan KevInside'
  );
