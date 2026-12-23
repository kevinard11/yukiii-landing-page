-- Gunakan diagram asli Pages agar panduan tetap terbaca di VPS tanpa MinIO.
WITH guide(title, content) AS (
  VALUES ('KevInside · Backup ke laptop dan restore ke VPS baru', $page${"version":1,"blocks":[
    {"type":"callout","data":{"text":"Hanya menyimpan cadangan? Cukup langkah 1–2. Saat pindah VPS lanjutkan sampai langkah 6. Panduan ini untuk instalasi standar dengan tiga database aktif.","variant":"info"}},
    {"type":"table","data":{"rows":[["Topologi · Pindah VPS","Koneksi","Tujuan"],["VPS lama","SSH · tiga database","Laptop"],["Laptop","age · passphrase","Arsip .age"],["Arsip .age","Laptop → SSH","VPS baru"],["VPS baru","Cek data","Tunnel baru"]]}},
    {"type":"table","data":{"rows":[["Ikut dipulihkan","Disiapkan ulang"],["KevInside · akun, hash password, Pages, data aplikasi","Login ulang, akses Git dan GHCR"],["Minesweeper · permainan tersimpan","Image aplikasi dan proxy"],["Capsah · grup, anggota, skor dan riwayat","Domain, DNS dan token tunnel"],["Kunci MFA untuk autentikator lama","File di MinIO atau penyimpanan eksternal bila digunakan"]]}},
    {"type":"heading","data":{"text":"1 · Siapkan laptop sekali","level":2}},
    {"type":"paragraph","data":{"text":"Buka terminal di repo codespace-infra terbaru. Ganti operator, host dan port SSH dengan data masing-masing VPS. Pada VPS NAT gunakan port eksternal. Cocokkan sidik jari host dengan informasi penyedia sebelum menerima koneksi."}},
    {"type":"table","data":{"rows":[["Terminal · Laptop","Perintah"],["Periksa target Make","make help"],["Pasang age di macOS","brew install age"],["Uji koneksi ke sumber","ssh -p 22 operator@lama.example.com \"cd /opt/kevinside/infra && python3 --version && docker compose version\""]]}},
    {"type":"paragraph","data":{"text":"VPS lama cukup memiliki instalasi standar di /opt/kevinside/infra dengan PostgreSQL aktif dan .env.vps asli. Tidak perlu memperbarui skrip server lama. make vps-backup hanya menyimpan dump di VPS tanpa kunci MFA."}},
    {"type":"heading","data":{"text":"2 · Simpan backup ke laptop","level":2}},
    {"type":"callout","data":{"text":"Khusus pindah permanen, jadwalkan pemeliharaan. Hentikan semua penulisan sejak sebelum backup terakhir sampai perpindahan selesai. Ketiga database disalin berurutan. Penulisan di tengah proses dapat menyebabkan data antarlayanan berbeda.","variant":"warning"}},
    {"type":"paragraph","data":{"text":"Saat pindah, jalankan langkah berikut dari /opt/kevinside/infra di VPS lama. Akses publik akan terhenti. Lewati untuk backup berkala tanpa downtime."}},
    {"type":"table","data":{"rows":[["Terminal · VPS","Perintah"],["VPS lama · jeda saat pindah","docker compose --env-file .env.vps -f compose.yml -f compose.vps.yml --profile tunnel stop cloudflared backend capsah minesweeper"]]}},
    {"type":"table","data":{"rows":[["Terminal · Laptop","Perintah"],["Unduh arsip terenkripsi","make vps-download VPS_SSH=operator@lama.example.com VPS_PORT=22"],["Lihat file terbaru","ls -lt \"$HOME/KevInside-Backups\""],["Pilih arsip · ganti nama contoh sesuai hasil unduhan","export BACKUP=\"$HOME/KevInside-Backups/vps-YYYYMMDDTHHMMSSZ.age\""],["Periksa passphrase dan integritas","make vps-verify"]]}},
    {"type":"paragraph","data":{"text":"Masukkan passphrase panjang dan unik saat age meminta, lalu konfirmasi. Simpan di pengelola password terpisah dari arsip. Jalankan export BACKUP lagi jika membuka terminal baru."}},
    {"type":"callout","data":{"text":"Tanpa passphrase, arsip tidak bisa dipulihkan. Simpan salinan kedua di media terpisah. Jangan masukkan arsip, kunci atau passphrase ke Git, Pages maupun chat. Verifikasi age tidak menggantikan latihan restore di VPS kosong.","variant":"warning"}},
    {"type":"heading","data":{"text":"3 · Siapkan VPS baru yang kosong","level":2}},
    {"type":"paragraph","data":{"text":"Ikuti persiapan server di “KevInside · Instalasi VPS baru dan akses publik”. Pasang Docker Engine, Compose v2, Buildx, Git, Make, Python 3, OpenSSL dan curl. Sisakan ruang untuk arsip sementara, database, WAL dan image. Siapkan akses Git untuk repo privat serta akses baca GHCR untuk akun operator yang sama."}},
    {"type":"table","data":{"rows":[["Terminal · VPS","Perintah"],["VPS baru · cek Docker","docker info && docker compose version && docker buildx version"],["Siapkan folder induk","sudo install -d -m 700 -o \"$(id -un)\" -g \"$(id -gn)\" /opt/kevinside"],["Masuk ke GHCR","docker login ghcr.io -u USER_GITHUB"]]}},
    {"type":"table","data":{"rows":[["Terminal · Laptop","Perintah"],["Kirim paket sekali dengan Docker aktif","make vps-send VPS_SSH=operator@baru.example.com VPS_PORT=22"]]}},
    {"type":"callout","data":{"text":"Setelah vps-send langsung gunakan vps-restore. Jangan jalankan vps-bootstrap, vps-init atau vps-up lebih dulu. Restore membutuhkan folder infra baru tanpa konfigurasi, container atau volume KevInside lama.","variant":"warning"}},
    {"type":"heading","data":{"text":"4 · Pulihkan dari laptop","level":2}},
    {"type":"paragraph","data":{"text":"Periksa kembali BACKUP, alamat tujuan dan DOMAIN. Gunakan hostname akhir tanpa https atau path. Pastikan semua image rilis sudah tersedia. Hanya pulihkan arsip tepercaya buatan sendiri."}},
    {"type":"table","data":{"rows":[["Terminal · Laptop","Perintah"],["Cek pilihan arsip","ls -lh \"$BACKUP\""],["Pulihkan ke server baru","make vps-restore VPS_SSH=operator@baru.example.com VPS_PORT=22 DOMAIN=app.example.com BACKUP=\"$BACKUP\""]]}},
    {"type":"paragraph","data":{"text":"Masukkan passphrase arsip. Skrip membuat kredensial database dan kunci sesi baru, memulihkan kunci MFA dan ketiga database, lalu menjalankan migrasi dan aplikasi versi rilis terbaru. Tunnel belum aktif. Password tetap berlaku sesuai kebijakan akun VPS. Pengguna perlu login ulang."}},
    {"type":"heading","data":{"text":"5 · Bandingkan sebelum membuka akses","level":2}},
    {"type":"paragraph","data":{"text":"Dari /opt/kevinside/infra, bandingkan data di kedua server. Halaman panduan bisa bertambah karena migrasi. Periksa jumlah akun, permainan dan poin setiap grup."}},
    {"type":"table","data":{"rows":[["Terminal · VPS","Perintah"],["Periksa layanan","make vps-ps"],["Akun dan Pages","docker exec kevinside-vps-postgres-1 psql -U postgres -d kevinside -c 'SELECT (SELECT count(*) FROM public.\"user\") AS akun, (SELECT count(*) FROM pages) AS halaman;'"],["Permainan tersimpan","docker exec kevinside-vps-postgres-1 psql -U postgres -d minesweeper -c 'SELECT count(*) FROM games;'"],["Skor per grup","docker exec kevinside-vps-postgres-1 psql -U postgres -d capsah -c 'SELECT club, count(*), sum(score) FROM club_members GROUP BY club ORDER BY club;'"],["VPS baru · uji gateway","curl -fsS -H 'Host: app.example.com' http://127.0.0.1:8000/ping"]]}},
    {"type":"heading","data":{"text":"6 · Alihkan akses dan lanjutkan rilis","level":2}},
    {"type":"paragraph","data":{"text":"Buat tunnel khusus server baru. Isi TUNNEL_TOKEN di .env.tunnel pada VPS baru. Setelah hasil sesuai, arahkan hostname akhir ke http://traefik:8000 melalui tunnel baru. Jangan biarkan dua server menerima perubahan bersamaan."}},
    {"type":"table","data":{"rows":[["Terminal · VPS","Perintah"],["VPS baru · isi token secara privat","nano .env.tunnel"],["Jalankan connector","make vps-tunnel"],["Periksa status","make vps-ps"]]}},
    {"type":"paragraph","data":{"text":"Uji HTTPS, login admin dan MFA, Pages, permainan Minesweeper serta peringkat Capsah. Pertahankan server lama tanpa penulisan sampai hasil terkonfirmasi. Untuk rilis rutin berikutnya gunakan dua perintah ini."}},
    {"type":"table","data":{"rows":[["Terminal · Laptop","Perintah"],["Setelah commit aplikasi · dari codespace-infra","make release"]]}},
    {"type":"table","data":{"rows":[["Terminal · VPS","Perintah"],["Setelah semua image terbit · dari /opt/kevinside/infra","make vps-release"]]}},
    {"type":"heading","data":{"text":"Jika terjadi masalah","level":2}},
    {"type":"table","data":{"rows":[["Gejala","Tindakan"],["Passphrase salah atau arsip rusak","Periksa nama arsip, ulangi vps-verify atau gunakan salinan kedua. Jangan alihkan DNS."],["Target terisi","Periksa alamat SSH dan riwayat instalasi. Pilih VPS kosong lain. Jangan hapus volume untuk memaksa restore."],["Restore terputus","Periksa akses Git, GHCR dan kapasitas disk. Jika ada .restore-incomplete jangan hapus penanda atau jalankan aplikasi. Gunakan target bersih setelah masalah diperbaiki."],["Data sudah pulih, aplikasi gagal start","Periksa make vps-ps dan make vps-logs SERVICE=migrations. Jika tiga database sudah pulih dan penanda tidak ada, perbaiki startup lalu jalankan make vps-up."],["Batal sebelum server baru menerima perubahan","Tutup akses baru. Jalankan make vps-up lalu make vps-tunnel di sumber dan kembalikan rute lama. Jika sudah ada perubahan di tujuan, rekonsiliasi data terlebih dahulu."]]}}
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
