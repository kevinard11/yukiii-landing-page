-- Panduan dibuat sekali dan tidak dihidupkan kembali setelah soft delete.
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, 'Panduan RBAC KevInside',
jsonb_build_object('version',1,'blocks',jsonb_build_array(
  jsonb_build_object('type','heading','data',jsonb_build_object('level',2,'text','Topologi RBAC')),
  jsonb_build_object('type','paragraph','data',jsonb_build_object('text','Browser → API Go → autentikasi → izin fitur dan aksi → query dengan cakupan → PostgreSQL. user.role_id menunjuk role. rbac_permissions adalah katalog. rbac_role_permissions menghubungkan satu role dengan banyak izin. rbac_scope_roles menyimpan role pemilik yang diizinkan.')),
  jsonb_build_object('type','heading','data',jsonb_build_object('level',2,'text','Alur pengelolaan akses')),
  jsonb_build_object('type','ordered_list','data',jsonb_build_object('items',jsonb_build_array(
    'Buka Admin → Role dan akses. Buat role dan centang beberapa fitur serta aksi.',
    'Pilih milik sendiri, semua pengguna, atau role pemilik tertentu. Untuk Healthcheck, pilih layanan satu per satu.',
    'Tetapkan role ke pengguna. Backend membaca role aktif dari PostgreSQL pada request berikutnya.',
    'Untuk menonaktifkan role, pindahkan dahulu pengguna yang masih memakainya.'
  ))),
  jsonb_build_object('type','heading','data',jsonb_build_object('level',2,'text','Alur request')),
  jsonb_build_object('type','paragraph','data',jsonb_build_object('text','Backend membaca identitas dari sesi, lalu memeriksa izin sebelum menjalankan handler. Aksi tanpa izin menghasilkan HTTP 403. Query memfilter kepemilikan sebelum pagination. Detail di luar cakupan dilaporkan tidak ditemukan. Cakupan Audit Log memakai role pelaku saat ini. Dashboard hanya mengirim ringkasan. Perubahan kebijakan login global membutuhkan izin System Edit untuk semua pengguna.')),
  jsonb_build_object('type','heading','data',jsonb_build_object('level',2,'text','Kode dan API')),
  jsonb_build_object('type','paragraph','data',jsonb_build_object('text','Migrasi 029 membuat katalog dan relasi izin. auth_middleware.go memuat identitas terkini. permission_middleware.go menjaga route dan detail. access_scope.go membentuk kondisi query. rbac_repository.go menyimpan role dan izin dalam transaksi. RolesPage.vue memuat form admin dan permissions.js mengatur menu.')),
  jsonb_build_object('type','paragraph','data',jsonb_build_object('text','API: GET dan POST /api/rbac/roles, PATCH dan DELETE /api/rbac/roles/{role_id}, PATCH /api/rbac/users/{user_id}/role, GET /api/rbac/permissions dan GET /api/rbac/me. Ringkasan ada di /api/dashboard/summary. Status tersedia di /api/health dan /api/health/{service}. Probe Nginx memakai HTTPS dengan sertifikat tepercaya.'))
))
FROM public."user" u
WHERE u.username='admin'
  AND NOT EXISTS (SELECT 1 FROM public.pages p WHERE p.user_id=u.user_id AND p.title='Panduan RBAC KevInside');
