-- Panduan baru ditambahkan tanpa menimpa edit pengguna atau memulihkan Page yang dihapus.
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, 'Panduan CI dan Publikasi GHCR KevInside',
$document$
{
  "version": 1,
  "blocks": [
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Alur CI KevInside"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Workflow .github/workflows/push.yml berjalan pada setiap push dan dapat dijalankan manual. Hasil ada di GitHub Actions. Check CI required hanya lulus jika seluruh kelompok job lulus. Pemblokiran merge juga memerlukan ruleset GitHub yang mewajibkan check tersebut. Pada akun repo privat yang digunakan saat implementasi, pengaktifan ruleset memerlukan paket GitHub yang mendukungnya."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Pemeriksaan yang dijalankan"
      }
    },
    {
      "type": "bullet_list",
      "data": {
        "items": [
          "Backend testing — Go Test menjalankan pengujian fungsi backend dan menghasilkan coverage.out. go tool cover merangkum cakupan statement dan artefak go-coverage dapat diunduh dari Actions.",
          "Backend linting — golangci-lint memeriksa govet, ineffassign dan staticcheck sesuai backend/.golangci.yml.",
          "Frontend linting — ESLint memeriksa Vue dan JavaScript dengan frontend/eslint.config.js.",
          "Frontend build — Vite memastikan aplikasi Vue dapat dikompilasi.",
          "Unit testing frontend — Vitest menguji fungsi dan komponen Vue, termasuk kalender, visibilitas To-Do, CSRF, izin navigasi dan PageIntro. Coverage disimpan sebagai artefak vitest-coverage.",
          "Database dan API — scripts/test-security.sh membuat PostgreSQL sementara, menguji migrasi, penerapan ulang dan query. Pengujian API mencakup sesi, CSRF, RBAC, cakupan izin, kalender, TOTP dan jalur proxy Vite dev/preview. Tes MinIO tambahan memerlukan image fixture lokal.",
          "Dependency scanning — govulncheck memeriksa dependency Go yang digunakan aplikasi, npm audit memeriksa dependency npm, dan Trivy filesystem memeriksa dependency source.",
          "Secret scanning — Gitleaks memeriksa commit yang diuji dengan redaksi temuan. Pengaturan saat ini memakai --log-opts=-1 sehingga cakupannya satu commit.",
          "Static security analysis — Semgrep Community Edition memeriksa pola kode tidak aman. Pengecualian cookie terbatas pada konfigurasi Secure yang sudah diuji untuk development dan production.",
          "Dockerfile linting — Hadolint memeriksa Dockerfile backend dan frontend.",
          "Container build dan scanning — matrix membangun backend/frontend untuk target development dan k3s. Trivy memindai image dan menggagalkan job jika menemukan HIGH atau CRITICAL.",
          "Coverage menunjukkan kode yang tersentuh pengujian. Workflow saat ini menyimpan laporan tanpa menetapkan persentase minimum."
        ]
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Perbaikan dan batas verifikasi"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Tes CA privat MinIO memakai konteks terpisah untuk penolakan sertifikat dan penerimaan CA tepercaya agar retry tidak menghabiskan deadline skenario berikutnya. Backend K3s berjalan non-root dan membaca token audit melalui grup. Frontend runtime menjalankan CLI Vite langsung, dengan esbuild versi sama yang dibangun memakai Go yang dipatch. Tes lokal mencakup DEV, UAT dan K3s dua node. Scan memakai database kerentanan yang berkembang sehingga hasil pada push berikutnya dapat berbeda."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Publikasi ke GHCR"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Workflow .github/workflows/publish-ghcr.yml berjalan setelah pull request ke main-prod di-merge. Workflow membangun target k3s backend dan frontend untuk linux/amd64 dan linux/arm64. Autentikasi publish memakai GITHUB_TOKEN dengan izin packages:write pada job. Publikasi pertama berhasil untuk kedua image. Image menggunakan tag sha- diikuti merge commit SHA lengkap. Workflow publikasi menghasilkan image, sedangkan rollout aplikasi dilakukan operator."
      }
    },
    {
      "type": "bullet_list",
      "data": {
        "items": [
          "Backend — ghcr.io/kevinard11/yukiii-landing-page/backend:sha-<MERGE_SHA>",
          "Frontend — ghcr.io/kevinard11/yukiii-landing-page/frontend:sha-<MERGE_SHA>",
          "Gunakan SHA yang sama untuk pasangan backend dan frontend. Pastikan kedua job publish sukses sebelum deployment."
        ]
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Menjalankan image yang sudah diterbitkan"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Ganti <MERGE_SHA> dengan SHA dari run publikasi dan siapkan konfigurasi privat di mesin tujuan. Untuk package privat, autentikasi Docker ke ghcr.io menggunakan akun serta kredensial berizin read:packages melalui password-stdin. Simpan kredensial di credential store mesin, bukan dalam Page, source atau riwayat perintah."
      }
    },
    {
      "type": "bullet_list",
      "data": {
        "items": [
          "Unduh backend dengan docker pull ghcr.io/kevinard11/yukiii-landing-page/backend:sha-<MERGE_SHA> dan frontend dengan docker pull ghcr.io/kevinard11/yukiii-landing-page/frontend:sha-<MERGE_SHA>.",
          "Siapkan PostgreSQL dan jalankan migrasi dari database/ pada revisi source yang sesuai sebelum backend menerima request. Container image aplikasi tidak menjalankan migrasi secara otomatis.",
          "Contoh backend — docker run -d --name kevinside-backend --network <APP_NETWORK> --env-file <PRIVATE_BACKEND_ENV_FILE> -p 127.0.0.1:8080:8080 ghcr.io/kevinard11/yukiii-landing-page/backend:sha-<MERGE_SHA>. File env memuat konfigurasi DB dan secret khusus environment serta BACKEND_PORT=8080.",
          "Contoh frontend — docker run -d --name kevinside-frontend --network <APP_NETWORK> -e VITE_API_PROXY_TARGET=http://kevinside-backend:8080 -p 127.0.0.1:5173:5173 ghcr.io/kevinard11/yukiii-landing-page/frontend:sha-<MERGE_SHA>. Kedua container harus berada pada jaringan Docker yang sama.",
          "Untuk domain tambahan, pasang EDGE_VITE_HOSTS pada container frontend dan selaraskan AUTH_ALLOWED_ORIGINS backend, URL reset password, atribut cookie, TLS dan domain Traefik dengan origin yang dipakai browser.",
          "Periksa docker logs kevinside-backend dan docker logs kevinside-frontend, lalu buka frontend melalui origin yang sudah diizinkan. Lindungi log sebelum membagikannya.",
          "Hentikan contoh container dengan docker stop kevinside-frontend kevinside-backend. Pengelolaan data PostgreSQL dilakukan terpisah sesuai konfigurasi volume."
        ]
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Status uji pengguna dan langkah lanjutan"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Pengguna berhasil menjalankan image GHCR secara lokal. Integrasi frontend ke backend masih mendapat penolakan origin request dan dijadwalkan untuk diselesaikan kemudian. Contoh perintah di panduan ini memerlukan penyesuaian jaringan, konfigurasi privat, origin, TLS serta dependency environment sebelum digunakan. Pages ini tidak menyimpan password, token, private key, koneksi database privat atau URL bertanda tangan."
      }
    }
  ]
}
$document$::jsonb
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
WHERE u.username = 'admin' AND r.role_name = 'admin'
  AND NOT u.is_deleted AND NOT r.is_deleted
  AND NOT EXISTS (
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id AND p.title = 'Panduan CI dan Publikasi GHCR KevInside'
  );
