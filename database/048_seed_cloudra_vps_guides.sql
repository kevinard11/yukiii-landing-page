-- Dua panduan operasional VPS untuk admin. Pertahankan dokumen yang telah diedit.
WITH guides(title, content) AS (
  VALUES
    ('KevInside · Deployment dan update Cloudra VPS', $page$
    {"version":1,"blocks":[
      {"type":"heading","data":{"level":2,"text":"Arsitektur dan akses"}},
      {"type":"paragraph","data":{"text":"Cloudra VPS NAT menjalankan Docker Compose dengan PostgreSQL yang memiliki database KevInside dan Minesweeper, frontend static Nginx, backend Go, Minesweeper, Traefik dan Cloudflare Tunnel. Domain aplikasi adalah https://kevinside.my.id. Source infra berada di repo yukiii-kevinside-codespace-infra, profil compose.vps.yml. Direktori deployment di VPS adalah /opt/kevinside/infra."}},
      {"type":"heading","data":{"level":2,"text":"1. Publikasi image setelah perubahan source"}},
      {"type":"ordered_list","data":{"items":[
        "Buat branch fitur dari main, lakukan perubahan dan pengujian lokal sesuai AGENTS.md, lalu commit dan push branch tersebut.",
        "Periksa GitHub Actions push.yml. Jika ada check gagal, perbaiki pada branch yang sama dan tunggu sampai seluruh check wajib lulus. Merge PR ke main.",
        "Untuk perubahan KevInside, buat PR dari main ke main-prod lalu merge setelah review dan check. Workflow Publish KevInside to GHCR menerbitkan backend, frontend, dan migrations setelah PR main-prod di-merge.",
        "Buka hasil workflow publikasi dan pastikan ketiga image berhasil dengan SHA merge main-prod yang sama. Salin tag lengkap sha-<SHA merge main-prod> sebagai KEVINSIDE_TAG.",
        "Untuk perubahan Minesweeper, setelah PR masuk main, workflow publish-ghcr.yml menerbitkan image app. Salin tag sha-<SHA commit main Minesweeper> sebagai MINESWEEPER_TAG. Jika hanya satu aplikasi berubah, pertahankan tag aplikasi lainnya."
      ]}},
      {"type":"table","data":{"rows":[
        ["Image GHCR","Tag pada VPS"],
        ["ghcr.io/kevinard11/yukiii-landing-page/backend, frontend, migrations","KEVINSIDE_TAG=sha-<SHA merge main-prod>"],
        ["ghcr.io/kevinard11/yukiii-minesweeper/app","MINESWEEPER_TAG=sha-<SHA main Minesweeper>"]
      ]}},
      {"type":"heading","data":{"level":2,"text":"2. Backup sebelum update"}},
      {"type":"ordered_list","data":{"items":[
        "Dari Terminal laptop, jalankan ssh -p 30297 root@103.155.224.225. Masukkan password melalui prompt SSH atau gunakan key SSH yang telah diatur.",
        "Pada VPS, jalankan cd /opt/kevinside/infra, kemudian make vps-ps dan make vps-check untuk memeriksa konfigurasi dan kondisi awal.",
        "Jalankan make vps-backup. Pastikan perintah berhasil dan kedua file kevinside.dump dan minesweeper.dump tersedia pada direktori backups/vps-<waktu>-<suffix> yang dicetak command.",
        "Salin backup ke penyimpanan privat di luar VPS dan simpan catatan dua tag image yang sedang digunakan. Contoh dari Terminal laptop, scp -P 30297 -r root@103.155.224.225:/opt/kevinside/infra/backups/NAMA_BACKUP ./ . Ganti NAMA_BACKUP dengan nama direktori aktual."
      ]}},
      {"type":"heading","data":{"level":2,"text":"3. Mengganti tag dan menjalankan rilis"}},
      {"type":"ordered_list","data":{"items":[
        "Di VPS dan dalam /opt/kevinside/infra, jalankan nano .env.vps.",
        "Ubah KEVINSIDE_TAG=sha-COMMIT_TERBARU serta MINESWEEPER_TAG=sha-COMMIT_TERBARU sesuai tag yang berhasil dipublikasikan. Gunakan SHA lengkap dan ubah hanya tag yang diperlukan.",
        "Simpan dengan Ctrl+O, Enter, lalu keluar dengan Ctrl+X. Pertahankan kredensial database, JWT, TOTP, kunci proxy, konfigurasi origin, dan .env.tunnel.",
        "Jalankan make vps-check, kemudian make vps-update. Script menarik image PostgreSQL, migrations, backend, frontend-assets, dan Minesweeper, menjalankan job init/migrasi, menyalin aset Vue, serta menunggu service siap. Traefik dan Nginx patched menggunakan image lokal yang sudah dipasang.",
        "Jalankan make vps-ps. Container utama harus berjalan, job db-init, migrations dan frontend-assets normalnya Exited (0). Jika Cloudflared belum berjalan, jalankan make vps-tunnel."
      ]}},
      {"type":"heading","data":{"level":2,"text":"4. Verifikasi rilis"}},
      {"type":"bullet_list","data":{"items":[
        "Jalankan curl -fsS -H 'Host: kevinside.my.id' http://127.0.0.1:8000/ping pada VPS. Gateway yang siap merespons OK.",
        "Buka https://kevinside.my.id setelah DNS aktif. Uji halaman utama, login, logout, permainan Minesweeper tamu dan permainan akun, serta data sebelumnya.",
        "Jika ingin melihat log, gunakan make vps-logs SERVICE=backend, make vps-logs SERVICE=migrations, make vps-logs SERVICE=frontend atau make vps-logs SERVICE=cloudflared.",
        "Gunakan docker stats --no-stream, free -h, df -h / dan docker system df untuk memantau resource VPS setelah update."
      ]}},
      {"type":"heading","data":{"level":2,"text":"5. Jika rilis bermasalah"}},
      {"type":"paragraph","data":{"text":"Periksa log dan status job sebelum retry. Untuk error unauthorized saat pull GHCR, jalankan docker login ghcr.io -u kevinard11 di VPS dan masukkan PAT classic yang memiliki read:packages melalui prompt. Jika rilis sebelumnya kompatibel dengan schema database yang sudah ada, kembalikan kedua tag pada .env.vps sesuai kebutuhan, lalu jalankan make vps-update. Jika migrasi membuat schema tidak kompatibel, tentukan prosedur restore terhadap backup terlebih dahulu. Jangan menghapus volume database atau membuat ulang kredensial saat troubleshooting."}},
      {"type":"heading","data":{"level":2,"text":"6. Perubahan konfigurasi infra"}},
      {"type":"paragraph","data":{"text":"Apabila perubahan berada di repo codespace-infra (Compose, Makefile, Nginx, Traefik, script), pindahkan source infra yang sudah direview dari checkout laptop ke /opt/kevinside/infra tanpa menyalin file runtime privat. Contoh dari checkout infra yang telah di-commit, git archive HEAD | ssh -p 30297 root@103.155.224.225 'tar -xf - -C /opt/kevinside/infra'. Jika versi image patched Traefik atau Nginx berubah, build untuk linux/amd64 di workstation/CI, lalu transfer dengan docker save dan docker load ke VPS sesuai nama tag pada Compose. Jalankan make vps-check dan make vps-update setelah file dan image sesuai."}},
      {"type":"paragraph","data":{"text":"Rujukan operasional adalah README.md, compose.vps.yml, Makefile dan scripts/vps.sh pada repo infra. Simpan password, token GHCR, token tunnel dan file .env hanya di penyimpanan privat."}}
    ]}
    $page$::jsonb),
    ('KevInside · Command operasional Cloudra VPS', $page$
    {"version":1,"blocks":[
      {"type":"heading","data":{"level":2,"text":"Akses awal"}},
      {"type":"ordered_list","data":{"items":[
        "Dari Terminal laptop, ssh -p 30297 root@103.155.224.225",
        "Di VPS, cd /opt/kevinside/infra",
        "Jalankan command Make dari direktori infra. File .env.vps menyimpan konfigurasi production dan .env.tunnel menyimpan token connector secara privat."
      ]}},
      {"type":"heading","data":{"level":2,"text":"Command deployment dan service"}},
      {"type":"table","data":{"rows":[
        ["Command","Fungsi"],
        ["make vps-init","Membuat .env.vps dengan kredensial acak dan .env.tunnel jika belum ada. Digunakan saat setup awal."],
        ["make vps-check","Validasi konfigurasi Compose tanpa mencetak nilai secret."],
        ["make vps-up","Pull image release dan jalankan aplikasi, database, migrasi, frontend-assets dan gateway. Menunggu kesiapan service."],
        ["make vps-tunnel","Pull dan jalankan Cloudflared. Membutuhkan token connector yang sudah diinput."],
        ["make vps-down","Hentikan seluruh container pada profil VPS dan tunnel. Named volume database tetap ada."],
        ["make vps-ps","Tampilkan seluruh status container, termasuk job inisialisasi dan migrasi yang selesai."],
        ["make vps-logs","Lihat 100 baris terakhir log seluruh service."],
        ["make vps-logs SERVICE=backend","Lihat log satu service. Ganti backend dengan frontend, migrations, db-init, postgres, minesweeper, traefik atau cloudflared."],
        ["make vps-backup","Buat dump PostgreSQL format custom untuk kedua database dalam backups/vps-<waktu>-<suffix>."],
        ["make vps-update","Pull image berdasarkan tag saat ini dan jalankan ulang deployment, termasuk migrasi serta pemeriksaan kesiapan."],
        ["docker stats","Pantau CPU dan RAM container secara interaktif. Tekan Ctrl+C untuk keluar."],
        ["docker stats --no-stream","Ambil satu snapshot penggunaan resource container."],
        ["free -h","Periksa penggunaan RAM VPS."],
        ["df -h /","Periksa penggunaan storage VPS."],
        ["docker system df","Periksa ukuran image, container, volume dan build cache Docker."]
      ]}},
      {"type":"heading","data":{"level":2,"text":"Urutan command sehari-hari"}},
      {"type":"table","data":{"rows":[
        ["Kebutuhan","Urutan command"],
        ["Startup","make vps-up → make vps-tunnel → make vps-ps"],
        ["Update rilis","make vps-backup → nano .env.vps → make vps-check → make vps-update → make vps-ps"],
        ["Diagnosis","make vps-ps → make vps-logs SERVICE=backend → make vps-logs SERVICE=traefik → make vps-logs SERVICE=cloudflared"],
        ["Shutdown rutin","make vps-down"]
      ]}},
      {"type":"heading","data":{"level":2,"text":"Verifikasi tanpa domain publik"}},
      {"type":"bullet_list","data":{"items":[
        "Di VPS, curl -fsS -H 'Host: kevinside.my.id' http://127.0.0.1:8000/ping. Hasil yang diharapkan OK.",
        "Dari laptop, ssh -N -L 18000:127.0.0.1:8000 -p 30297 root@103.155.224.225. Biarkan terminal terbuka, lalu pada terminal kedua jalankan curl -fsS -H 'Host: kevinside.my.id' http://127.0.0.1:18000/ping. Akhiri forwarding dengan Ctrl+C.",
        "Periksa HTTPS publik dengan curl -fsS https://kevinside.my.id/.well-known/kevinside/traefik setelah route dan DNS Cloudflare aktif. Login browser production memakai origin HTTPS yang dikonfigurasi.",
        "Untuk memeriksa DNS, jalankan dig @1.1.1.1 +short kevinside.my.id NS dan dig @1.1.1.1 +short kevinside.my.id A dari laptop."
      ]}},
      {"type":"heading","data":{"level":2,"text":"Registry dan tunnel"}},
      {"type":"paragraph","data":{"text":"Jika image privat tidak dapat ditarik, jalankan docker login ghcr.io -u kevinard11 pada VPS dan masukkan PAT classic read:packages melalui prompt password. Connector Cloudflare memakai file .env.tunnel. Route Published application kevinside.my.id mengarah ke HTTP traefik:8000 pada network Docker. Jangan menyimpan token dalam Pages maupun Git."}},
      {"type":"paragraph","data":{"text":"Untuk operasi rutin gunakan make vps-down sehingga volume PostgreSQL tetap tersedia. Hindari opsi down -v atau penghapusan volume karena database menyimpan data pengguna."}}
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
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id AND p.title = g.title
  );
