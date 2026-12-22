-- Gunakan diagram asli Pages agar panduan tetap terbaca di VPS tanpa MinIO.
WITH guide(title, content) AS (
  VALUES ('KevInside · Instalasi VPS baru dan akses publik', $page$
  {"version":1,"blocks":[
    {"type":"callout","data":{"variant":"info","text":"Pertama kali memasang KevInside? Ikuti langkah 1–5 secara berurutan. Jika VPS sudah aktif dan Anda hanya ingin memperbarui aplikasi, langsung ke bagian 6."}},
    {"type":"table","data":{"rows":[["Tujuan","Laptop · codespace-infra","VPS · /opt/kevinside/infra"],["Instalasi pertama","make vps-send","make vps-bootstrap"],["Rilis berikutnya","make release","make vps-release"]]}},
    {"type":"callout","data":{"variant":"warning","text":"Instalasi ini membuat database kosong. Jika ingin pindah server dengan akun, Pages dan peringkat lama, siapkan pemulihan tiga database serta kunci MFA terlebih dahulu. Pertahankan server lama dan DNS produksi sampai pemulihan teruji."}},
    {"type":"heading","data":{"level":2,"text":"Gambaran akses publik"}},
    {"type":"table","data":{"rows":[["Topologi · VPS baru","Koneksi","Tujuan"],["Browser","HTTPS","Cloudflare"],["Cloudflare","Tunnel","cloudflared"],["cloudflared","HTTP · 8000","Traefik"],["Traefik","Web · 5173","Nginx"],["Traefik","Game · 8000","Capsah"],["Nginx","API · 8080","KevInside Go"],["KevInside Go","Game · 8000","Minesweeper"],["KevInside Go","SQL · 5432","DB KevInside"],["Minesweeper","SQL · 5432","DB Minesweeper"],["Capsah","SQL · 5432","DB Capsah"]]}},
    {"type":"paragraph","data":{"text":"Ketiga database berada di satu PostgreSQL. Tunnel menghubungkan VPS ke Cloudflare dari dalam jaringan Docker. Port aplikasi dan database tidak perlu dibuka ke internet. Profil ini tidak menjalankan MinIO atau Wazuh."}},
    {"type":"divider","data":{}},
    {"type":"heading","data":{"level":2,"text":"1 · VPS — siapkan server kosong"}},
    {"type":"paragraph","data":{"text":"Contoh ini memakai Ubuntu atau Debian pada AMD64 atau ARM64. Gunakan satu akun SSH yang dapat menjalankan Docker. Siapkan Docker Engine, Compose v2 yang mendukung !reset dan Buildx. Pastikan port lokal 8000 kosong."}},
    {"type":"table","data":{"rows":[["Urutan","Jalankan di terminal VPS"],["Paket sistem","sudo apt-get update"],["Alat pendukung","sudo apt-get install -y git make python3 python3-bcrypt openssl curl ca-certificates"],["Periksa Docker","docker info && docker compose version && docker buildx version"],["Buat folder induk","sudo install -d -m 700 -o \"$(id -un)\" -g \"$(id -gn)\" /opt/kevinside"],["Akses image privat","docker login ghcr.io -u USER_GITHUB"]]}},
    {"type":"paragraph","data":{"text":"Ganti USER_GITHUB dengan akun yang bisa membaca semua paket aplikasi. Masukkan PAT classic dengan read:packages pada prompt password. Tunggu publikasi GHCR ketiga aplikasi selesai. Biarkan subfolder infra belum dibuat."}},
    {"type":"heading","data":{"level":2,"text":"2 · Laptop — kirim paket instalasi"}},
    {"type":"paragraph","data":{"text":"Buka folder codespace-infra. Pastikan Docker dan SSH siap. Ganti operator, vps.example.com dan 22 dengan akun, alamat SSH dan port VPS. Pada VPS NAT, gunakan port SSH yang diberikan penyedia."}},
    {"type":"table","data":{"rows":[["Langkah","Perintah di laptop"],["Periksa ketersediaan perintah","make help"],["Kirim ke server baru","make vps-send VPS_SSH=operator@vps.example.com VPS_PORT=22"]]}},
    {"type":"paragraph","data":{"text":"Laptop mendeteksi arsitektur server, membangun image Traefik dan Nginx, lalu mengirim keduanya bersama konfigurasi serta skrip ke /opt/kevinside/infra. Jika folder infra sudah ada, periksa isinya sebelum melanjutkan. Jangan menghapus instalasi lama."}},
    {"type":"heading","data":{"level":2,"text":"3 · VPS — pasang dan uji aplikasi"}},
    {"type":"callout","data":{"variant":"info","text":"Ganti app.example.com dengan subdomain baru milik Anda di Cloudflare. Gunakan nama yang sama untuk DOMAIN, header Host dan rute publik. Alamat SSH boleh berbeda."}},
    {"type":"table","data":{"rows":[["Urutan","Perintah di VPS"],["Masuk ke folder","cd /opt/kevinside/infra"],["Pasang sekali","make vps-bootstrap DOMAIN=app.example.com"],["Periksa container","make vps-ps"],["Uji gateway","curl -fsS -H 'Host: app.example.com' http://127.0.0.1:8000/ping"],["Uji halaman utama","curl -fsS -H 'Host: app.example.com' http://127.0.0.1:8000/ >/dev/null"],["Atur akun admin","make vps-admin-password"]]}},
    {"type":"paragraph","data":{"text":"Bootstrap mengambil SHA terbaru, membuat .env.vps dan .env.tunnel, menyiapkan origin HTTPS, lalu menjalankan database, migrasi dan aplikasi. Jangan jalankan make vps-init terlebih dahulu. Simpan cadangan privat .env.vps beserta kunci enkripsi MFA."}},
    {"type":"callout","data":{"variant":"success","text":"Lanjutkan jika /ping menjawab OK, halaman utama berhasil diakses dan password admin sudah ditetapkan. Job db-init, migrations dan frontend-assets yang selesai dengan Exited (0) adalah normal."}},
    {"type":"heading","data":{"level":2,"text":"4 · Cloudflare dan VPS — buka akses publik"}},
    {"type":"ordered_list","data":{"items":["Cloudflare · Buka Networking → Tunnels dan buat tunnel baru untuk VPS ini. Salin token connector dari petunjuk instalasi.","VPS · Dari /opt/kevinside/infra jalankan nano .env.tunnel. Isi nilai setelah TUNNEL_TOKEN= dengan token connector saja. Simpan dan tutup editor.","VPS · Jalankan chmod 600 .env.tunnel lalu make vps-tunnel. Pastikan connector terhubung di Cloudflare.","Cloudflare · Pilih tunnel baru → Routes → Add route → Published application. Isi sesuai tabel berikut dan simpan."]}},
    {"type":"table","data":{"rows":[["Kolom Cloudflare","Contoh"],["Subdomain","app"],["Domain","example.com"],["Type","HTTP"],["URL tujuan","traefik:8000"]]}},
    {"type":"paragraph","data":{"text":"Gunakan nama layanan traefik karena cloudflared berjalan di container tersendiri. Alamat localhost di dalamnya menunjuk kembali ke connector. Pastikan hostname baru tidak berbenturan dengan record DNS yang sudah digunakan."}},
    {"type":"callout","data":{"variant":"warning","text":"Jangan simpan password, PAT, token tunnel atau isi file .env di Pages maupun Git. ID tunnel berbeda dari token connector."}},
    {"type":"heading","data":{"level":2,"text":"5 · Browser — pastikan siap dipakai"}},
    {"type":"bullet_list","data":{"items":["Buka https://app.example.com dari jaringan lain menggunakan domain Anda. Pastikan halaman utama tampil melalui HTTPS.","Masuk sebagai admin, selesaikan pengaturan MFA, buka Pages lalu uji logout.","Uji Minesweeper dan Capsah sebagai tamu dan setelah login. Pastikan data permainan akun dapat dibaca kembali."]}},
    {"type":"divider","data":{}},
    {"type":"heading","data":{"level":2,"text":"6 · Rilis versi baru — dua perintah rutin"}},
    {"type":"table","data":{"rows":[["Topologi · Rilis","Koneksi","Tujuan"],["Laptop","make release","GitHub Actions"],["GitHub Actions","Uji dan publikasi","GHCR"],["GHCR","make vps-release","VPS baru"],["GHCR","make vps-release","VPS lain jika perlu"]]}},
    {"type":"table","data":{"rows":[["Lokasi","Perintah","Kapan"],["Laptop · codespace-infra","make release","Setelah menguji dan membuat commit di branch fitur. Tunggu semua check dan publikasi GHCR berhasil."],["VPS · /opt/kevinside/infra","make vps-release","Jalankan sekali di setiap VPS yang ingin diperbarui. Lalu periksa make vps-ps."]]}},
    {"type":"paragraph","data":{"text":"Gunakan alur yang sama untuk KevInside, Capsah, Minesweeper atau gabungannya. Setiap VPS memeriksa ketiga versi secara mandiri. Perubahan skrip infra dan image proxy perlu diperbarui terpisah. Untuk rincian, cari halaman Deployment dan update Cloudra VPS."}},
    {"type":"heading","data":{"level":2,"text":"Jika ada kendala"}},
    {"type":"table","data":{"rows":[["Gejala","Langkah berikutnya"],["Target Make tidak ditemukan","Periksa folder dan versi codespace-infra dengan make help. Laptop harus memiliki vps-send dan paket di VPS harus memiliki vps-bootstrap."],["GHCR menolak akses","Periksa izin baca paket, lalu ulangi docker login ghcr.io dengan akun operator di VPS."],["Bootstrap berhenti setelah .env.vps dibuat","Periksa make vps-ps dan make vps-logs. Setelah penyebabnya diperbaiki, gunakan make vps-up dengan file yang sama. Hindari membuat ulang kredensial."],["Lokal berhasil, domain gagal","Periksa make vps-logs SERVICE=cloudflared, status tunnel, DNS dan tujuan traefik:8000. Jika koneksi keluar dibatasi, periksa port 7844 TCP dan UDP."],["Halaman terbuka tetapi login gagal","Cocokkan alamat HTTPS di browser dengan LAB_ORIGIN dan LAB_HOST di .env.vps. Periksa make vps-logs SERVICE=backend."]]}}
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
