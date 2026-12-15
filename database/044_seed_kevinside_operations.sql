-- Gunakan katalog bahasa yang sudah ada jika nama Shell telah dibuat pengguna.
INSERT INTO public.snippet_languages (language_code, language_name, is_system)
VALUES ('shell', 'Shell', TRUE)
ON CONFLICT DO NOTHING;

WITH shell_language AS (
    SELECT COALESCE(
        (SELECT language_code FROM public.snippet_languages WHERE language_code = 'shell' AND NOT is_deleted),
        (SELECT language_code FROM public.snippet_languages WHERE lower(language_name) = 'shell' AND NOT is_deleted),
        'docker'
    ) AS code
),
catalog (language, title, description, content, tags) AS (
    VALUES
    ('shell', 'KevInside · Jalankan DEV',
     'Dari kevInside. PostgreSQL, pgAdmin, Traefik, backend, dan frontend dijalankan oleh Make. Jalankan DEV dan UAT bergantian.',
     $command$make dev
make dev-logs$command$, ARRAY['kevinside','dev','traefik']),
    ('shell', 'KevInside · Hentikan DEV dan cek PostgreSQL',
     'Dari kevInside. Jalankan ensure bila PostgreSQL DEV aktif dan perlu menerapkan migrasi. Jalankan dev-stop ketika selesai.',
     $command$make dev-postgres-ensure
make dev-stop$command$, ARRAY['kevinside','dev','postgresql']),
    ('docker', 'KevInside · Jalankan UAT Docker Compose',
     'Dari kevInside. Wazuh dan MinIO tetap layanan terpisah. Untuk game, jalankan make up dari minesweeper terlebih dahulu.',
     $command$make up
make ps
make logs$command$, ARRAY['kevinside','uat','compose']),
    ('docker', 'KevInside · Hentikan UAT dan Traefik lokal',
     'Dari folder Iseng yang berisi checkout berdampingan. Database dan volume tetap disimpan. Hentikan proxy saat tidak digunakan stack lain.',
     $command$make -C kevInside down
make -C minesweeper down
make -C yukiii-traefic down$command$, ARRAY['kevinside','uat','compose','traefik']),
    ('shell', 'KevInside · Jalankan lab K3s dua node',
     'Dari folder Iseng, untuk VM lab yang sudah diprovision. Mulai VM dan service pendukung sebelum rollout aplikasi.',
     $command$make -C yukiii-terraform lab-vm-start
make -C yukiii-terraform nodes
make -C yukiii-terraform lab-services-up
make -C kevInside k8s-two-nodes
make -C kevInside k8s-local-logs$command$, ARRAY['kevinside','k3s','terraform','multipass']),
    ('shell', 'KevInside · Hentikan lab K3s dua node',
     'Dari folder Iseng. Tunggu workload berhenti sebelum mematikan layanan dan VM. Target ini mempertahankan disk dan volume.',
     $command$make -C yukiii-terraform edge-proxy-stop
make -C kevInside k8s-local-stop
make -C yukiii-terraform storage-services-down EDGE_VM=1
make -C yukiii-terraform vm-stop
multipass list$command$, ARRAY['kevinside','k3s','terraform','multipass']),
    ('shell', 'KevInside · Periksa rollout K3s',
     'Pastikan kubectl memakai context lab yang benar. KevInside juga menyediakan make k8s-status dan make k8s-local-logs.',
     $command$kubectl config current-context
kubectl get nodes -o wide
kubectl get deployments,pods,jobs -A$command$, ARRAY['kevinside','k3s','healthcheck']),
    ('terraform', 'Terraform · Validasi rencana VM lab',
     'Dari yukiii-terraform. Target tanpa awalan untuk node utama, storage untuk MinIO dan Wazuh, serta edge untuk gateway. Plan menampilkan perubahan yang diusulkan.',
     $command$make init
make validate
make plan
make worker-plan
make storage-init
make storage-plan
make edge-init
make edge-plan$command$, ARRAY['kevinside','terraform','multipass']),
    ('shell', 'Traefik · Sediakan CA dan cek profil',
     'Dari folder Iseng. Siapkan CA Wazuh dahulu. Domain di config/profiles.json, override mesin di runtime/profiles.json, dashboard lokal di 127.0.0.1:19081/dashboard/.',
     $command$make -C yukiii-wazuh certs
make -C yukiii-traefic certificates
python3 yukiii-traefic/scripts/profiles.py origins dev
python3 yukiii-traefic/scripts/profiles.py vite-hosts compose$command$, ARRAY['kevinside','traefik','tls']),
    ('docker', 'Traefik · Jalankan atau hentikan gateway Docker',
     'Dari yukiii-traefic. Contoh profil DEV. Gunakan APP_MODE=compose untuk UAT. Buka terminal lain untuk down bila logs sedang diikuti.',
     $command$make local-up APP_MODE=dev
make logs
# Saat selesai
make down$command$, ARRAY['kevinside','traefik','compose']),
    ('shell', 'Traefik · Uji HTTPS dengan CA lokal',
     'Dari folder Iseng. Contoh DEV atau UAT ketika Traefik mendengarkan di laptop. Untuk K3s gunakan IP gateway lab yang aktif.',
     $command$curl --fail --show-error \
  --cacert yukiii-traefic/runtime/pki/ca.crt \
  --resolve yukiii-kevinside.com:443:127.0.0.1 \
  https://yukiii-kevinside.com/enjoy$command$, ARRAY['kevinside','traefik','tls','curl']),
    ('docker', 'Minesweeper · DEV, Docker, dan pengujian',
     'Dari minesweeper. Pilih mode DEV atau Docker. DEV berjalan di belakang dan menggunakan PostgreSQL khusus Minesweeper.',
     $command$make test
make build

# DEV
make dev
make dev-logs
make dev-stop

# Docker
make up
make logs
make down$command$, ARRAY['kevinside','minesweeper','python','compose']),
    ('docker', 'MinIO · Jalankan object storage lokal',
     'Dari yukiii-minio. Setelah env-init, isi kredensial privat di .env sebelum up. Untuk lab VM, tunnel console tersedia melalui make minio-console dari yukiii-terraform.',
     $command$make env-init
make up
make ps
make logs
# Saat selesai
make down$command$, ARRAY['kevinside','minio','storage','compose']),
    ('docker', 'Wazuh · Periksa konfigurasi dan syslog',
     'Dari yukiii-wazuh. syslog-test mengirim event uji via jaringan Docker. Konfirmasi penerimaan event di Wazuh Dashboard.',
     $command$make certs
make config-check
make up
make ps
make syslog-test
make logs-manager
# Saat selesai
make down$command$, ARRAY['kevinside','wazuh','syslog','compose']),
    ('shell', 'Nginx · Jalur rollback lab',
     'Dari yukiii-nginx pada checkout yang berisi konfigurasi lama. Lepaskan port dari Traefik dan baca prosedur rollback sebelum menjalankan proxy pengganti.',
     $command$make ui-up
make local-up APP_MODE=dev
make smoke
make logs
# Saat selesai
make down$command$, ARRAY['kevinside','nginx','rollback','tls']),
    ('go', 'GitHub Actions · Uji backend dan coverage lokal',
     'Dari root KevInside. Versi golangci-lint mengikuti push.yml, dan govulncheck memakai toolchain scanner yang dipin di workflow.',
     $command$cd backend
export GOWORK=off
golangci-lint run
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
GOTOOLCHAIN=go1.26.12 go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...$command$, ARRAY['kevinside','ci','coverage','go']),
    ('javascript', 'GitHub Actions · Uji frontend dan audit npm',
     'Dari root KevInside. npm test menjalankan Vitest dan menyimpan laporan coverage.',
     $command$cd frontend
npm ci
npm run lint
npm test
npm run build
npm audit --audit-level=high$command$, ARRAY['kevinside','ci','coverage','vue']),
    ('shell', 'GitHub Actions · Uji migrasi dan API lokal',
     'Dari root KevInside. Pengujian memakai PostgreSQL Docker sementara dan membutuhkan dependency frontend dari lockfile.',
     $command$npm ci --prefix frontend
make test-security$command$, ARRAY['kevinside','ci','postgresql','api']),
    ('docker', 'GitHub Actions · Gitleaks, Semgrep, dan Trivy source',
     'Dari root KevInside. Gitleaks memeriksa commit terakhir dengan redaksi. Semgrep memeriksa backend dan source frontend. Trivy memeriksa dependency.',
     $command$docker run --rm -v "$PWD:/repo:ro" zricethezav/gitleaks:v8.24.3 git /repo --redact --log-opts=-1
docker run --rm -v "$PWD:/src:ro" -w /src semgrep/semgrep:1.125.0 \
  semgrep scan --metrics=off --config p/default --error --exclude node_modules backend frontend/src
trivy fs --scanners vuln --skip-dirs frontend/node_modules --severity HIGH,CRITICAL --exit-code 1 .$command$, ARRAY['kevinside','ci','gitleaks','semgrep','trivy']),
    ('docker', 'GitHub Actions · Lint, build, dan scan image',
     'Dari root KevInside dengan Trivy CLI. Jalankan untuk backend dan frontend dengan target k3s dan development seperti matrix CI.',
     $command$for app in backend frontend; do
  docker run --rm -i hadolint/hadolint:v2.14.0 < "$app/Dockerfile" || exit
  for target in k3s development; do
    image="kevinside/$app:$target"
    docker build --target "$target" -t "$image" "$app" || exit
    trivy image --scanners vuln --severity HIGH,CRITICAL --exit-code 1 "$image" || exit
  done
done$command$, ARRAY['kevinside','ci','hadolint','trivy']),
    ('shell', 'GitHub Actions · Pantau check dan publikasi',
     'Dari checkout KevInside dengan GitHub CLI terautentikasi. PR_NUMBER dan RUN_ID diisi dari PR dan Actions. CI required merangkum semua job pada push.',
     $command$gh pr checks "${PR_NUMBER:?isi PR_NUMBER}" --watch
gh run list --workflow push.yml
gh run list --workflow publish-ghcr.yml
gh run watch "${RUN_ID:?isi RUN_ID}" --exit-status$command$, ARRAY['kevinside','ci','github-actions','ghcr']),
    ('docker', 'GHCR · Tarik image KevInside dan Minesweeper',
     'Isi dua tag SHA dari Actions. Ketiga image KevInside memakai tag yang sama. Untuk package privat, login dengan kredensial package yang berizin baca melalui stdin.',
     $command$printf '%s' "${GHCR_READ_TOKEN:?isi secret bila package privat}" | \
  docker login ghcr.io -u "${GITHUB_USER:?isi GITHUB_USER}" --password-stdin

for app in backend frontend migrations; do
  docker pull "ghcr.io/kevinard11/yukiii-landing-page/$app:${KEVINSIDE_TAG:?isi KEVINSIDE_TAG}"
done
docker pull "ghcr.io/kevinard11/yukiii-minesweeper/app:${MINESWEEPER_TAG:?isi MINESWEEPER_TAG}"$command$, ARRAY['kevinside','ci','ghcr','docker']),
    ('shell', 'Codespaces · Buat dan buka port lab',
     'GitHub CLI memerlukan akses Codespaces. Isi CODESPACE_NAME dari hasil create. Buka 8000 ke publik setelah verifikasi stack menggunakan data demo.',
     $command$gh codespace create -R kevinard11/yukiii-kevinside-codespace-infra -b main -m basicLinux32gb
gh codespace ssh -c "${CODESPACE_NAME:?isi CODESPACE_NAME}"
gh codespace ports -c "$CODESPACE_NAME"
gh codespace ports visibility 8000:public -c "$CODESPACE_NAME"$command$, ARRAY['kevinside','codespaces','traefik','github-cli']),
    ('docker', 'Codespaces · Jalankan lab dari GHCR',
     'Jalankan di codespace-infra. Isi kedua tag di .env setelah make init. make update menarik image sesuai tag baru. make local-up membangun di laptop.',
     $command$make init
# Isi KEVINSIDE_TAG dan MINESWEEPER_TAG di .env terlebih dahulu.
make config
make up
make ps
make url
make logs SERVICE=backend
# Setelah mengubah tag
make update$command$, ARRAY['kevinside','codespaces','ghcr','compose']),
    ('shell', 'Codespaces · Backup, cek resource, dan hentikan',
     'Jalankan command Make dari codespace-infra. Salin backup penting ke penyimpanan privat. gh codespace stop dijalankan dari laptop terautentikasi.',
     $command$make backup
docker stats --no-stream
docker system df
make down

# Dari laptop setelah keluar dari SSH
gh codespace stop -c "${CODESPACE_NAME:?isi CODESPACE_NAME}"$command$, ARRAY['kevinside','codespaces','backup','postgresql'])
),
prepared AS (
    SELECT CASE WHEN catalog.language = 'shell' THEN shell_language.code ELSE catalog.language END AS language,
           catalog.title, catalog.description, catalog.content, catalog.tags
    FROM catalog CROSS JOIN shell_language
)
INSERT INTO public.snippets (user_id, visibility, language, title, description, content, tags)
SELECT NULL, 'shared', p.language, p.title, p.description, p.content, p.tags
FROM prepared p
-- Jangan buat ulang snippet yang pernah dihapus lunak.
WHERE NOT EXISTS (
    SELECT 1 FROM public.snippets s WHERE s.user_id IS NULL AND s.title = p.title
)
ON CONFLICT (language, title) WHERE user_id IS NULL AND is_deleted = FALSE DO NOTHING;

WITH guides (title, content) AS (
    VALUES
    ('KevInside · Arsitektur dan peta repositori', $page$
    {"version":1,"blocks":[
      {"type":"heading","data":{"level":2,"text":"Aplikasi dan layanan"}},
      {"type":"paragraph","data":{"text":"Browser mengakses KevInside melalui Traefik dan Vue. Vue mem-proxy API ke backend Go. PostgreSQL menyimpan data dan sesi. Untuk Minesweeper, Go memvalidasi akses akun sebelum meneruskan request ke FastAPI."}},
      {"type":"table","data":{"rows":[
        ["Repo","Tanggung jawab"],
        ["yukiii-landing-page","Portal Vue, API Go, PostgreSQL, dan workflow CI serta rilis."],
        ["yukiii-minesweeper","Game Python dan Vue, mode tamu dalam memori serta progres akun di PostgreSQL."],
        ["yukiii-traefic","Profil gateway DEV, UAT Compose, dan K3s, termasuk TLS dan dashboard route."],
        ["yukiii-terraform","Provisioning Multipass untuk node K3s, gateway, MinIO, dan Wazuh."],
        ["yukiii-minio","Penyimpanan object S3-compatible untuk foto dan lampiran."],
        ["yukiii-wazuh","Penerimaan syslog, SIEM, dan dashboard pemantauan."],
        ["yukiii-kevinside-codespace-infra","Lab integrasi Compose berbasis GHCR, satu gateway dan dua database terpisah."],
        ["yukiii-nginx","Gateway terdahulu untuk referensi dan rollback lab."]
      ]}},
      {"type":"heading","data":{"level":2,"text":"Fitur portal"}},
      {"type":"bullet_list","data":{"items":[
        "Workspace memiliki dashboard, To-Do, kalender, Pages, album, Snippet, pencarian, dan Trash sesuai izin.",
        "Enjoy menyediakan Minesweeper tamu. Dashboard Minesweeper mencatat progres, riwayat, dan waktu terbaik untuk akun dengan izin.",
        "Sesi HttpOnly, CSRF, dan RBAC berlaku pada API. Akun dapat memakai TOTP. Administrator melihat audit dan healthcheck sesuai izin.",
        "Cari KevInside di Snippet untuk menemukan command yang bisa disalin dari workspace."
      ]}}
    ]}
    $page$::jsonb),
    ('KevInside · Operasi DEV, UAT, dan K3s', $page$
    {"version":1,"blocks":[
      {"type":"heading","data":{"level":2,"text":"Pilih environment"}},
      {"type":"table","data":{"rows":[
        ["Environment","Mulai","Pantau","Hentikan"],
        ["DEV di kevInside","make dev","make dev-logs","make dev-stop"],
        ["UAT di kevInside","make up","make ps dan make logs","make down, lalu make down di yukiii-traefic bila proxy tidak dipakai lagi."],
        ["K3s dua node","Di yukiii-terraform: make lab-vm-start, make nodes, dan make lab-services-up. Di kevInside: make k8s-two-nodes.","make k8s-local-logs dan make k8s-status dari kevInside.","Di Terraform: make edge-proxy-stop. Di kevInside: make k8s-local-stop. Di Terraform: make storage-services-down EDGE_VM=1, lalu make vm-stop."]
      ]}},
      {"type":"paragraph","data":{"text":"DEV dan UAT memakai port laptop yang sama pada konfigurasi bawaan. Untuk Minesweeper, jalankan make dev atau make up dari repo game sesuai profil. Pada K3s, pasang upstream privat yang dapat dijangkau node dan cocokkan key proxy antar layanan melalui konfigurasi privat."}},
      {"type":"heading","data":{"level":2,"text":"Traefik, TLS, dan log"}},
      {"type":"bullet_list","data":{"items":[
        "Profil domain bawaan berada di yukiii-traefic/config/profiles.json. Gunakan runtime/profiles.json untuk override khusus mesin. Jalankan ulang target profil setelah pengaturan domain berubah.",
        "Dashboard Traefik lokal ada di http://127.0.0.1:19081/dashboard/. Dashboard menunjukkan konfigurasi aktif dan status. Perubahan domain dilakukan di file profil.",
        "Jalankan make certificates dari yukiii-traefic dan verifikasi HTTPS menggunakan CA publik lab. Untuk contoh curl --cacert dan --resolve, cari Traefik di Snippet.",
        "Periksa healthcheck aplikasi dan status container secara terpisah. Untuk Wazuh, jalankan make syslog-test jika perlu lalu cek event di dashboard. Port sehat saja belum membuktikan indeks menerima log.",
        "Gunakan make minio-console dari yukiii-terraform untuk tunnel console VM. Pertahankan database, named volume, PVC, dan disk VM saat shutdown rutin."
      ]}},
      {"type":"heading","data":{"level":2,"text":"Urutan diagnosis"}},
      {"type":"ordered_list","data":{"items":[
        "Cocokkan branch, environment, origin, dan context kubectl jika menggunakan K3s.",
        "Periksa gateway dan frontend, lalu API, database, dan service terkait. Untuk K3s cek kedua node Ready dan Job migrasi Complete.",
        "Uji jalur yang dipakai browser. Verifikasi sesi atau permainan tamu. Cocokkan HTTPS, host yang diizinkan Vite, origin Go, dan cookie."
      ]}}
    ]}
    $page$::jsonb),
    ('KevInside · Rilis GHCR dan lab Codespaces', $page$
    {"version":1,"blocks":[
      {"type":"heading","data":{"level":2,"text":"CI dan rilis"}},
      {"type":"paragraph","data":{"text":"Workflow push.yml memeriksa setiap push melalui Go Test, golangci-lint, Vitest, ESLint, Vite, coverage, fixture PostgreSQL dan API, Gitleaks, Semgrep, govulncheck, npm audit, Hadolint, dan Trivy. Job CI required merangkum hasil untuk proteksi branch."}},
      {"type":"table","data":{"rows":[
        ["Repo","Pemicu publikasi","Tag"],
        ["KevInside","PR ke main-prod di-merge. Publikasi mencakup backend, frontend, dan migrations.","sha-<SHA merge main-prod> yang sama untuk ketiga image."],
        ["Minesweeper","Push ke main. Workflow juga bisa dijalankan manual.","sha-<SHA commit Minesweeper> untuk image app."]
      ]}},
      {"type":"heading","data":{"level":2,"text":"Menjalankan lab"}},
      {"type":"ordered_list","data":{"items":[
        "Buat Codespace 2 core dari repo yukiii-kevinside-codespace-infra, atau gunakan make local-up untuk build dari checkout lokal berdampingan.",
        "Jalankan make init dan isi KEVINSIDE_TAG serta MINESWEEPER_TAG di .env. Untuk package privat, pakai login GHCR dengan akses baca dan --password-stdin.",
        "Jalankan make config, make up, make ps, dan make url. Sebelum demo publik, uji login dan permainan serta gunakan akun demo. Port yang diteruskan adalah 8000 milik Traefik.",
        "Jalankan make backup untuk dump kedua database, make update setelah mengganti tag, dan make down untuk menghentikan container. Hentikan Codespace dari GitHub saat selesai memakai compute."
      ]}},
      {"type":"heading","data":{"level":2,"text":"HTTPS, origin, dan akses publik"}},
      {"type":"paragraph","data":{"text":"GitHub menyediakan HTTPS dari forwarded port. Dalam alur Codespaces, Traefik memulihkan origin publik hanya untuk pola loopback gateway yang cocok dan Sec-Fetch-Site: same-origin. KevInside tetap memeriksa origin dan CSRF. Port publik dapat kembali privat setelah Codespace dimulai ulang."}},
      {"type":"paragraph","data":{"text":"Gunakan tab Ports untuk memeriksa alamat dan visibilitas aktual. Jangan menaruh token, password, .env, URL bertanda tangan, atau output log mentah di Pages maupun Snippet."}}
    ]}
    $page$::jsonb)
)
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, g.title, g.content
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
CROSS JOIN guides g
WHERE u.username = 'admin' AND r.role_name = 'admin'
  AND NOT u.is_deleted AND NOT r.is_deleted
  AND NOT EXISTS (
    -- Pertahankan judul yang sudah ada, termasuk Page yang dihapus lunak.
    SELECT 1 FROM public.pages p WHERE p.user_id = u.user_id AND p.title = g.title
  );
