-- Satu runbook lengkap untuk admin, tanpa memodifikasi panduan yang sudah diedit.
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, 'KevInside · Runbook startup semua service',
$page$
{
  "version": 1,
  "blocks": [
    {"type":"heading","data":{"level":2,"text":"Persiapan sekali"}},
    {"type":"paragraph","data":{"text":"Jalankan contoh make -C dari folder Iseng yang berisi kevInside, minesweeper, yukiii-traefic, yukiii-minio, yukiii-wazuh, yukiii-terraform, yukiii-nginx, dan codespace-infra. Start Docker sebelum DEV atau UAT. Untuk Prod lab siapkan Terraform, Multipass, dan kubectl."}},
    {"type":"ordered_list","data":{"items":[
      "make -C yukiii-minio env-init",
      "make -C yukiii-wazuh init",
      "Isi konfigurasi privat dari template masing-masing repo, termasuk akses bucket MinIO, akun Wazuh, dan kunci proxy Minesweeper yang sama di repo game dan KevInside. Simpan nilai terpisah per environment.",
      "make -C yukiii-wazuh config-check",
      "make -C yukiii-wazuh certs",
      "make -C yukiii-traefic certificates",
      "Percayai CA publik Traefik di perangkat pengujian. Dashboard lokal Traefik tersedia pada 127.0.0.1:19081/dashboard/. Gunakan Wazuh dan MinIO dengan kredensial lab."
    ]}},
    {"type":"heading","data":{"level":2,"text":"DEV · frontend dan backend lokal"}},
    {"type":"ordered_list","data":{"items":[
      "make -C yukiii-minio up",
      "make -C yukiii-wazuh up",
      "make -C minesweeper dev",
      "make -C kevInside dev",
      "make -C kevInside dev-logs, make -C minesweeper dev-logs, atau make -C yukiii-traefic logs dari terminal terpisah."
    ]}},
    {"type":"paragraph","data":{"text":"make dev KevInside menghidupkan PostgreSQL, pgAdmin, dan Traefik profil DEV. Minesweeper DEV memakai PostgreSQL game tersendiri. Untuk menjalankan hanya gateway pada profil ini, gunakan make -C yukiii-traefic local-up APP_MODE=dev."}},
    {"type":"paragraph","data":{"text":"Shutdown DEV: make -C kevInside dev-stop, make -C minesweeper dev-stop, make -C yukiii-wazuh down, lalu make -C yukiii-minio down. dev-stop KevInside juga menghentikan Traefik lokal."}},
    {"type":"heading","data":{"level":2,"text":"UAT · Docker Compose"}},
    {"type":"ordered_list","data":{"items":[
      "Hentikan DEV lebih dulu karena kedua mode memakai port dan jaringan laptop yang sama.",
      "make -C yukiii-minio up",
      "make -C yukiii-wazuh up",
      "make -C minesweeper up",
      "make -C kevInside up",
      "make -C kevInside ps dan make -C kevInside logs. Log game ada di make -C minesweeper logs."
    ]}},
    {"type":"paragraph","data":{"text":"make up KevInside menjalankan migrasi PostgreSQL dan menyiapkan Traefik profil Compose. Target gateway tersendiri: make -C yukiii-traefic local-up APP_MODE=compose."}},
    {"type":"paragraph","data":{"text":"Shutdown UAT: make -C kevInside down, make -C minesweeper down, make -C yukiii-traefic down, make -C yukiii-wazuh down, lalu make -C yukiii-minio down. Jalankan down hanya untuk stack yang selesai dipakai."}},
    {"type":"heading","data":{"level":2,"text":"Prod lab · K3s dua node di Multipass"}},
    {"type":"paragraph","data":{"text":"Untuk VM yang belum ada, periksa plan sebelum apply dari yukiii-terraform. Untuk lab yang sudah diprovision, mulai dari lab-vm-start."}},
    {"type":"table","data":{"rows":[
      ["Lingkup provisioning","Urutan target Make di yukiii-terraform"],
      ["Control plane","make init → make validate → make plan → make up"],
      ["Worker","make worker-plan → make worker-up → make worker-join"],
      ["VM MinIO dan Wazuh","make storage-init → make storage-plan → make storage-up"],
      ["VM gateway","make edge-init → make edge-plan → make edge-up"]
    ]}},
    {"type":"ordered_list","data":{"items":[
      "make -C yukiii-terraform lab-vm-start",
      "make -C yukiii-terraform nodes",
      "Di host atau VM privat yang dapat dijangkau Pod, atur MINESWEEPER_BIND_IP dan port privat di konfigurasi game, lalu jalankan make -C minesweeper up. Siapkan k3s.minesweeper di runtime/profiles.json Traefik.",
      "Di KevInside, siapkan nilai privat MINESWEEPER_URL, MINESWEEPER_PROXY_KEY, dan akses MinIO pada file Secret lokal yang sesuai (kubernetes/secret.local.env atau K8S_SECRET_ENV_FILE).",
      "make -C yukiii-terraform lab-services-up untuk memulai MinIO, Wazuh, dan Traefik sebelum rollout KevInside.",
      "make -C kevInside k8s-two-nodes",
      "make -C kevInside k8s-local-logs, lalu periksa kedua node Ready, Job migrasi Complete, replika backend/frontend siap, dan akses HTTPS lewat gateway."
    ]}},
    {"type":"paragraph","data":{"text":"Untuk console MinIO VM gunakan make -C yukiii-terraform minio-console. Shutdown Prod lab: make -C yukiii-terraform edge-proxy-stop, make -C kevInside k8s-local-stop, kemudian make -C yukiii-terraform storage-services-down EDGE_VM=1 dan make -C yukiii-terraform vm-stop. Hentikan stack Minesweeper dengan make down dari host game jika sudah selesai."}},
    {"type":"heading","data":{"level":2,"text":"Codespaces · GitHub Actions dan GHCR"}},
    {"type":"ordered_list","data":{"items":[
      "Pastikan CI push.yml lulus. Merge rilis KevInside ke main-prod untuk menerbitkan backend, frontend, dan migrations. Push ke main Minesweeper menerbitkan image app. Catat tag SHA dari dua run publikasi.",
      "Dari laptop dengan gh terautentikasi: gh codespace create -R kevinard11/yukiii-kevinside-codespace-infra -b main -m basicLinux32gb",
      "Buka terminal Codespace. Untuk package privat jalankan docker login ghcr.io dengan akses baca dan --password-stdin, memakai secret dari Codespaces.",
      "make init, lalu isi KEVINSIDE_TAG dan MINESWEEPER_TAG di .env.",
      "make config, make up, make ps, dan make url. Profil Codespaces menyalakan Traefik, frontend, backend, dan tugas migrasi KevInside, Minesweeper, dan PostgreSQL untuk kedua database. MinIO dan Wazuh tersedia di profil DEV/UAT dan Prod lab.",
      "Uji akses privat lebih dulu. Untuk demo publik, pada tab Ports ubah hanya port 8000 menjadi Public. Alternatif CLI dari laptop: gh codespace ports visibility 8000:public -c NAMA_CODESPACE.",
      "Gunakan make logs SERVICE=backend, make backup, dan make update setelah mengubah tag. Untuk shutdown gunakan make down, lalu hentikan Codespace lewat GitHub atau gh codespace stop -c NAMA_CODESPACE."
    ]}},
    {"type":"paragraph","data":{"text":"Dari laptop, make -C codespace-infra init lalu make -C codespace-infra local-up menjalankan profil yang sama dengan build source. Gunakan make -C codespace-infra down untuk menghentikannya."}},
    {"type":"heading","data":{"level":2,"text":"Nginx · rollback gateway lama"}},
    {"type":"paragraph","data":{"text":"Nginx adalah opsi rollback. Setelah Traefik yang bersangkutan dihentikan dan port 443 bebas, ikuti panduan rollback repo yukiii-nginx. Untuk profil laptop lama: make -C yukiii-nginx local-up APP_MODE=dev atau APP_MODE=compose. Gunakan make -C yukiii-nginx logs dan make -C yukiii-nginx down untuk melihat log dan menghentikannya."}},
    {"type":"heading","data":{"level":2,"text":"Verifikasi setelah startup"}},
    {"type":"bullet_list","data":{"items":[
      "Buka portal lewat domain HTTPS untuk mode aktif. Uji login, permainan tamu dari Enjoy, dan permainan akun dari dashboard.",
      "Lihat Home → Healthcheck untuk frontend, API, Minesweeper, MinIO, Wazuh, Traefik, dan opsi Nginx rollback. Nginx menampilkan Belum dikonfigurasi jika tidak ditetapkan sebagai target terpisah.",
      "Traefik: periksa /.well-known/kevinside/traefik lewat sertifikat yang dipercaya. MinIO: uji bucket dan akses objek. Wazuh: jalankan make -C yukiii-wazuh syslog-test untuk stack lokal, lalu lihat event di dashboard.",
      "Jaga file .env, Secret, kubeconfig, kunci CA, dan backup di penyimpanan privat. Simpan volume PostgreSQL dan object storage saat shutdown rutin."
    ]}}
  ]
}
$page$::jsonb
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
WHERE u.username = 'admin' AND r.role_name = 'admin'
  AND NOT u.is_deleted AND NOT r.is_deleted
  AND NOT EXISTS (
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id AND p.title = 'KevInside · Runbook startup semua service'
  );
