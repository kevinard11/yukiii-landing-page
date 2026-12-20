-- Tabel koneksi tetap bisa diedit di Pages dan dirender sebagai diagram tanpa MinIO.
WITH guides(title, content) AS (
  VALUES
    ('KevInside · Topologi 01 · DEV — make dev', $page$
    {"version":1,"blocks":[
      {"type":"paragraph","data":{"text":"Untuk iterasi Vue dan Go di Mac. Vite dan Go berjalan langsung di laptop, sedangkan Docker menjalankan gateway, PostgreSQL dan pgAdmin. Baca panah dari kiri ke kanan, lalu temukan nama tujuan di kolom asal untuk melanjutkan alur."}},
      {"type":"table","data":{"rows":[["Topologi · DEV","Koneksi","Tujuan"],["Browser","HTTPS 443","Traefik DEV"],["Traefik DEV","HTTP 5173","Vite di Mac"],["Traefik DEV","S3 · HTTP 9000","MinIO"],["Traefik DEV","HTTPS 5601","Dashboard Wazuh"],["Vite di Mac","API · HTTP 8080","Go di Mac"],["Go di Mac","SQL 5432","DB KevInside"],["Go di Mac","HTTP 8000","FastAPI game"],["Go di Mac","S3 · HTTPS 443","Traefik DEV"],["Go di Mac","Syslog UDP 514","Wazuh Manager"],["FastAPI game","SQL 5545","DB Minesweeper"]]}},
      {"type":"heading","data":{"text":"Cara membaca alur","level":2}},
      {"type":"paragraph","data":{"text":"Buka https://yukiii-kevinside.com. Traefik memilih tujuan dari domain dan meneruskan trafik ke host.docker.internal:5173. Vite menyajikan Vue dan meneruskan API ke Go. GET /login membuka halaman, sedangkan POST /login diproses oleh Go."}},
      {"type":"paragraph","data":{"text":"Di Enjoy, iframe /apps/minesweeper/ dan API game melewati Go. Backend memakai 127.0.0.1:8000 untuk FastAPI. Vite game mandiri di 5175 terpisah dari jalur ini. PostgreSQL game memetakan port laptop 5545 ke 5432 di container."}},
      {"type":"paragraph","data":{"text":"Go memakai yukiii-minio.com melalui Traefik untuk penyimpanan berkas. Tujuan audit lokal adalah 127.0.0.1:514. Dashboard yukiii-wazuh.com menggunakan jalur HTTPS tersendiri."}},
      {"type":"heading","data":{"text":"Menjalankan dan menghentikan","level":2}},
      {"type":"ordered_list","data":{"items":["Dari folder Iseng siapkan Docker dan CA lab. Hentikan UAT bila aktif karena port dan volume aplikasi dipakai bersama.","Untuk fitur lengkap jalankan make -C yukiii-minio up, make -C yukiii-wazuh up dan make -C minesweeper dev.","Jalankan make -C kevInside dev. Target ini menyiapkan Traefik profil dev, PostgreSQL, migrasi dan pgAdmin, lalu menjalankan Go dan Vite di latar belakang.","Jalankan make -C kevInside dev-stop dan make -C minesweeper dev-stop. Hentikan MinIO dan Wazuh dengan make down di repo masing-masing jika selesai dipakai."]}},
      {"type":"heading","data":{"text":"Verifikasi dan diagnosis","level":2}},
      {"type":"bullet_list","data":{"items":["Cek make -C kevInside dev-logs. Jika Vite lokal berfungsi tetapi domain gagal, periksa hosts, CA dan profil Traefik. Jika hanya API gagal, cek backend 8080.","Uji login, buka Pages dan coba permainan tamu. Untuk SIEM, cari event uji berdasarkan waktunya di Wazuh. Respons dashboard saja belum membuktikan penerimaan syslog."]}},
      {"type":"heading","data":{"text":"Acuan konfigurasi","level":2}},
      {"type":"paragraph","data":{"text":"kevInside/Makefile, frontend/vite.config.js, docker-compose.yml, yukiii-traefic/config/profiles.json bagian dev dan minesweeper/compose.dev.yml."}}
    ]}
    $page$::jsonb),
    ('KevInside · Topologi 02 · UAT — make up', $page$
    {"version":1,"blocks":[
      {"type":"paragraph","data":{"text":"UAT menguji paket container di Docker Compose. Alur browser mirip DEV, tetapi Vite dan Go kini memakai nama service Docker. Gunakan make up untuk menguji integrasi sebelum rollout ke lab."}},
      {"type":"table","data":{"rows":[["Topologi · UAT Compose","Koneksi","Tujuan"],["Browser","HTTPS 443","Traefik Compose"],["Traefik Compose","yukiii-edge · 5173","kevinside-frontend"],["Traefik Compose","S3 · 9000","MinIO"],["Traefik Compose","HTTPS 5601","Dashboard Wazuh"],["kevinside-frontend","API · HTTP 8080","backend"],["backend","SQL 5432","DB KevInside"],["backend","HTTP 8000","minesweeper"],["backend","S3 · HTTPS 443","Traefik Compose"],["backend","yukiii-logs · UDP 514","wazuh-syslog"],["minesweeper","SQL 5432","DB Minesweeper"]]}},
      {"type":"heading","data":{"text":"Cara membaca alur","level":2}},
      {"type":"paragraph","data":{"text":"Traefik memilih kevinside-frontend:5173 di jaringan eksternal yukiii-edge. Vite meneruskan API ke backend:8080 pada jaringan aplikasi. Dalam container, localhost hanya menunjuk container itu sendiri."}},
      {"type":"paragraph","data":{"text":"Go memakai http://minesweeper:8000 untuk game terintegrasi. Domain yukiii-minesweeper.com juga memiliki rute gateway tersendiri. Kedua aplikasi memiliki PostgreSQL masing-masing. DB KevInside memakai volume lokal yang juga digunakan DEV secara bawaan."}},
      {"type":"paragraph","data":{"text":"Jaringan yukiii-logs membawa syslog ke alias wazuh-syslog. Jalur S3 dan UI Wazuh melewati Traefik. Hindari menjalankan gateway Nginx lama bersamaan pada port 443."}},
      {"type":"heading","data":{"text":"Menjalankan dan menghentikan","level":2}},
      {"type":"ordered_list","data":{"items":["Hentikan DEV dengan make -C kevInside dev-stop dan make -C minesweeper dev-stop dari Iseng.","Jalankan make -C yukiii-minio up, make -C yukiii-wazuh up dan make -C minesweeper up. Lalu jalankan make -C kevInside up untuk profil compose dan migrasi.","Periksa make -C kevInside ps dan buka https://yukiii-kevinside.com.","Untuk berhenti jalankan make down di kevInside, minesweeper, yukiii-traefic, yukiii-wazuh dan yukiii-minio sesuai stack yang dipakai. Pertahankan volume database."]}},
      {"type":"heading","data":{"text":"Verifikasi dan diagnosis","level":2}},
      {"type":"bullet_list","data":{"items":["Jika muncul 502, periksa make -C kevInside logs dan docker network inspect yukiii-edge. Pastikan alias frontend dan game terdaftar serta Traefik memakai profil compose.","Uji upload dan pratinjau, lalu jalankan make -C yukiii-wazuh syslog-test dan cari event di indeks. Uji aksi aplikasi juga untuk memastikan pengiriman dari container backend."]}},
      {"type":"heading","data":{"text":"Acuan konfigurasi","level":2}},
      {"type":"paragraph","data":{"text":"kevInside/Makefile, docker-compose.yml, docker-compose.edge.yml, yukiii-traefic/config/profiles.json bagian compose dan minesweeper/compose.yml."}}
    ]}
    $page$::jsonb),
    ('KevInside · Topologi 03 · K3s — make k8s-two-nodes', $page$
    {"version":1,"blocks":[
      {"type":"paragraph","data":{"text":"Lab ini menguji rollout aplikasi ke dua node K3s di Multipass. Halaman 04 menjelaskan penyediaan VM. Diagram ini mengikuti trafik aplikasi setelah infrastruktur siap."}},
      {"type":"table","data":{"rows":[["Topologi · K3s dua node","Koneksi","Tujuan"],["Browser","HTTPS 443","Traefik edge"],["Traefik edge","TLS 443 · VM server","Traefik origin"],["Traefik edge","TLS 443 · S3","VM MinIO"],["Traefik edge","TLS 443 · dasbor","VM Wazuh"],["Traefik origin","ClusterIP 5173","Service frontend"],["Service frontend","2 replika","Pod Vue / Vite"],["Pod Vue / Vite","Service backend 8080","Pod Go × 2"],["Pod Go × 2","SQL 5432","PostgreSQL + PVC"],["Pod Go × 2","HTTPS 443 · S3","Traefik edge"],["Pod Go × 2","Syslog UDP 514","VM Wazuh"],["Pod Go × 2","URL privat game","Minesweeper eksternal"]]}},
      {"type":"heading","data":{"text":"Cara membaca alur","level":2}},
      {"type":"paragraph","data":{"text":"Traefik di VM edge memeriksa domain, lalu membuka koneksi TLS ke proxy origin di VM server. Origin mengarah ke ClusterIP Service frontend. Service membagi request ke Pod siap. Port-forward 5174 adalah jalur pengujian lokal tersendiri."}},
      {"type":"paragraph","data":{"text":"Image dimuat ke containerd pada kedua node. Job migrasi menyiapkan schema sebelum aplikasi siap. Overlay dua node meminta dua replika frontend dan backend. PostgreSQL tetap satu replika dengan PVC, sehingga dua node tidak menjamin ketersediaan database saat node penyimpan gagal."}},
      {"type":"paragraph","data":{"text":"Backend memakai alamat edge untuk S3 dan pemeriksaan dashboard. Syslog langsung menuju IP privat Wazuh. Game berjalan di luar cluster. Pastikan URL game dapat dijangkau Pod serta kunci proxy cocok. Rute domain game pada gateway dikonfigurasi terpisah melalui k3s.minesweeper."}},
      {"type":"heading","data":{"text":"Menjalankan dan menghentikan","level":2}},
      {"type":"ordered_list","data":{"items":["Dari Iseng jalankan make -C yukiii-terraform lab-vm-start dan make -C yukiii-terraform nodes. Tunggu kedua node Ready.","Siapkan origin game privat dan jalankan make -C minesweeper up pada host game. Jalankan make -C yukiii-terraform lab-services-up lalu make -C kevInside k8s-two-nodes.","Pantau make -C kevInside k8s-local-logs. Setelah rollout akses https://yukiii-kevinside.com melalui IP gateway lab.","Saat selesai hentikan edge dengan make -C yukiii-terraform edge-proxy-stop, lalu make -C kevInside k8s-local-stop. Lanjutkan urutan shutdown infrastruktur di halaman 04."]}},
      {"type":"heading","data":{"text":"Verifikasi dan diagnosis","level":2}},
      {"type":"bullet_list","data":{"items":["Dari kevInside jalankan kubectl --kubeconfig kubernetes/kubeconfig.local.yaml -n kevinside get pods,svc,jobs,pvc -o wide. Pastikan Job Complete, PVC Bound dan replika siap. Cek node tempat Pod dijadwalkan.","Jika port-forward berhasil tetapi domain gagal, telusuri hosts → TLS edge → TLS origin → ClusterIP. Jika hanya game gagal, uji konektivitas dari jaringan Pod ke host privat game."]}},
      {"type":"heading","data":{"text":"Acuan konfigurasi","level":2}},
      {"type":"paragraph","data":{"text":"kevInside/scripts/k8s-local-up.sh, scripts/k8s-edge-overlay.py, kubernetes/overlays/local-two-node/workloads.yaml, yukiii-terraform/scripts/configure-edge.sh dan yukiii-traefic/scripts/render.py."}}
    ]}
    $page$::jsonb),
    ('KevInside · Topologi 04 · Terraform dan Multipass — lima VM', $page$
    {"version":1,"blocks":[
      {"type":"paragraph","data":{"text":"Terraform mengatur infrastruktur lab dan Multipass menjalankan VM. Panah menunjukkan hubungan pengelolaan dan dependensi. Lihat halaman 03 untuk alur request K3s."}},
      {"type":"table","data":{"rows":[["Topologi · Terraform","Koneksi","Tujuan"],["Terraform","provisioning","Multipass"],["Multipass","control plane","kevinside-k3s"],["Multipass","worker","kevinside-k3s-worker"],["Multipass","gateway","yukiii-nginx"],["Multipass","object storage","yukiii-minio"],["Multipass","SIEM","yukiii-wazuh"],["kevinside-k3s-worker","join cluster","kevinside-k3s"],["lab-services-up","konfigurasi","Traefik edge + origin"],["lab-services-up","Compose di VM","MinIO + Wazuh"],["k8s-two-nodes","rollout","Cluster K3s"]]}},
      {"type":"heading","data":{"text":"Cara membaca alur","level":2}},
      {"type":"paragraph","data":{"text":"Dua VM pertama membentuk cluster. Tiga VM lain menjalankan gateway, penyimpanan objek dan SIEM. Nama VM yukiii-nginx dipertahankan untuk kompatibilitas. Gateway aktif memakai Traefik dari repo yukiii-traefic."}},
      {"type":"paragraph","data":{"text":"Script configure-edge.sh mengambil alamat VM saat ini dan memasang Traefik pada edge serta origin server, MinIO dan Wazuh. Pada tahap pradeploy, Service frontend mungkin belum tersedia. Rollout aplikasi melengkapi jalur setelah ClusterIP tersedia."}},
      {"type":"paragraph","data":{"text":"Minesweeper terpisah dari lima VM. Pilih host privat yang bisa dijangkau Pod dan gateway. Periksa alamat bind, port, firewall dan konfigurasi game setelah alamat host berubah."}},
      {"type":"heading","data":{"text":"Menjalankan dan menghentikan","level":2}},
      {"type":"ordered_list","data":{"items":["Hanya untuk membuat lab baru di yukiii-terraform, jalankan make init, make validate dan make plan. Tinjau rencana sebelum make up. Untuk worker gunakan make worker-plan, make worker-up dan make worker-join.","Untuk VM layanan gunakan make storage-init, make storage-plan dan make storage-up. Untuk edge gunakan make edge-init, make edge-plan dan make edge-up. Tinjau tiap plan sebelum tahap up.","Untuk lab yang sudah ada cukup jalankan make lab-vm-start, make nodes dan make lab-services-up. Setelah game siap, jalankan make -C ../kevInside k8s-two-nodes.","Shutdown dari yukiii-terraform secara berurutan dengan make edge-proxy-stop, make -C ../kevInside k8s-local-stop, make storage-services-down EDGE_VM=1 dan make vm-stop. Hentikan game terpisah pada hostnya. Disk VM tetap ada."]}},
      {"type":"heading","data":{"text":"Verifikasi dan diagnosis","level":2}},
      {"type":"bullet_list","data":{"items":["Gunakan multipass list untuk memeriksa lima VM. make nodes hanya menampilkan dua node K3s. Periksa pemetaan domain ke IP edge bila VM mendapat IP baru.","Uji objek MinIO dan event audit Wazuh secara terpisah. Gunakan make minio-console untuk akses console melalui tunnel. Hindari membagikan state Terraform, kubeconfig atau kunci privat."]}},
      {"type":"heading","data":{"text":"Acuan konfigurasi","level":2}},
      {"type":"paragraph","data":{"text":"yukiii-terraform/Makefile, scripts/configure-edge.sh, scripts/vm-ip.sh, yukiii-traefic/config/profiles.json dan kevInside/Makefile."}}
    ]}
    $page$::jsonb),
    ('KevInside · Topologi 05 · GitHub Codespaces — lab Compose', $page$
    {"version":1,"blocks":[
      {"type":"paragraph","data":{"text":"Satu Codespace menjalankan Compose dari repo yukiii-kevinside-codespace-infra. GitHub meneruskan satu port web ke Traefik. Diagram ini mengikuti alur pengguna setelah image GHCR tersedia."}},
      {"type":"table","data":{"rows":[["Topologi · Codespaces","Koneksi","Tujuan"],["Browser","HTTPS","GitHub Ports"],["GitHub Ports","forward 8000","Traefik"],["Traefik","HTTP 5173","Vite preview"],["Vite preview","API · HTTP 8080","Go KevInside"],["Go KevInside","SQL 5432","DB KevInside"],["Go KevInside","HTTP 8000","Minesweeper"],["Minesweeper","SQL 5432","DB game"],["DB KevInside","penyimpanan","PostgreSQL bersama"],["DB game","penyimpanan","PostgreSQL bersama"]]}},
      {"type":"heading","data":{"text":"Cara membaca alur","level":2}},
      {"type":"paragraph","data":{"text":"GitHub menangani HTTPS untuk URL dari make url. Traefik meneruskan halaman dan request API ke Vite preview. Pada profil production, aturan khusus memulihkan Origin untuk request same-origin dari gateway Codespaces. Gunakan URL hasil forwarding saat menguji login."}},
      {"type":"paragraph","data":{"text":"Port 8000 yang diteruskan adalah milik Traefik. Port 8000 Minesweeper hanya dipanggil lewat nama service internal. Enjoy menggunakan jalur tamu. Permainan akun melalui sesi KevInside dan penyimpanan game."}},
      {"type":"paragraph","data":{"text":"Satu PostgreSQL menyimpan dua database di jaringan data. db-init menyiapkan database dan migrations menerapkan schema. MinIO serta Wazuh tidak dijalankan di profil ini. Akun bawaan dinonaktifkan, gunakan akun dan data uji."}},
      {"type":"heading","data":{"text":"Menjalankan dan menghentikan","level":2}},
      {"type":"ordered_list","data":{"items":["Di terminal Codespace repo infra jalankan make init. Atur KEVINSIDE_TAG dan MINESWEEPER_TAG ke tag GHCR yang sudah terbit untuk masing-masing aplikasi. Gunakan akses baca package jika image privat.","Jalankan make config, make up, make ps dan make url. Mulai dari port privat. Jika perlu demo publik, ubah hanya port 8000 menjadi Public di tab Ports setelah menguji login.","Untuk pembaruan jalankan make backup, perbarui tag, lalu make update. Untuk berhenti jalankan make down kemudian Stop Codespace di GitHub."]}},
      {"type":"heading","data":{"text":"Verifikasi dan diagnosis","level":2}},
      {"type":"bullet_list","data":{"items":["Periksa make logs SERVICE=backend jika login gagal. Cocokkan origin dengan URL saat ini. Jangan membuka port PostgreSQL atau API langsung ke publik.","Uji Enjoy dan permainan akun. Jika web terbuka tetapi game gagal, telusuri jalur Go ke minesweeper:8000 dan status database game. Simpan backup di luar Codespace sebelum menghapusnya."]}},
      {"type":"heading","data":{"text":"Acuan konfigurasi","level":2}},
      {"type":"paragraph","data":{"text":"codespace-infra/compose.yml, configs/traefik/routes.yml, scripts/lab.sh dan Makefile. make local-up memakai build lokal di laptop, tanpa forwarding GitHub."}}
    ]}
    $page$::jsonb),
    ('KevInside · Topologi 06 · Cloudra — VPS NAT dan Cloudflare Tunnel', $page$
    {"version":1,"blocks":[
      {"type":"paragraph","data":{"text":"Domain kevinside.my.id masuk lewat Cloudflare Tunnel ke satu VPS NAT. Traefik memilih host, sedangkan Nginx menyajikan aset Vue dan meneruskan API. Diagram mengikuti arah request. Koneksi tunnel sendiri dibuka keluar oleh cloudflared."}},
      {"type":"table","data":{"rows":[["Topologi · Cloudra VPS","Koneksi","Tujuan"],["Browser","HTTPS 443","Cloudflare"],["Cloudflare","tunnel","cloudflared"],["cloudflared","HTTP 8000","Traefik"],["Traefik","HTTP 5173","Nginx frontend"],["Nginx frontend","baca aset Vue","frontend_assets"],["Nginx frontend","API · HTTP 8080","Go KevInside"],["Go KevInside","SQL 5432","DB KevInside"],["Go KevInside","HTTP 8000","Minesweeper"],["Minesweeper","SQL 5432","DB game"],["frontend-assets","salin saat rilis","frontend_assets"]]}},
      {"type":"heading","data":{"text":"Cara membaca alur","level":2}},
      {"type":"paragraph","data":{"text":"Di Cloudflare, route kevinside.my.id mengarah ke http://traefik:8000 di jaringan Docker. Port host 127.0.0.1:8000 dipakai untuk diagnosis lokal VPS. Browser publik tidak memerlukan akses langsung ke IP NAT, backend atau database."}},
      {"type":"paragraph","data":{"text":"Job frontend-assets menyalin dist dari image GHCR ke volume frontend_assets. Nginx membaca volume secara read-only. Navigasi HTML /login mengembalikan Vue, sementara POST /login, /api dan /apps/minesweeper melewati Go. Vite preview tidak berjalan di VPS."}},
      {"type":"paragraph","data":{"text":"Kedua database berbagi satu service PostgreSQL dan volume persisten. MinIO serta Wazuh tidak ada pada profil ini. Jika VPS gagal, semua service ikut terdampak. Simpan salinan backup kedua database di luar VPS."}},
      {"type":"heading","data":{"text":"Menjalankan dan menghentikan","level":2}},
      {"type":"ordered_list","data":{"items":["Di VPS masuk ke /opt/kevinside/infra. Untuk instalasi baru siapkan konfigurasi, image proxy dan kredensial sesuai panduan deployment Cloudra. Jalankan make vps-check, make vps-up lalu make vps-tunnel.","Untuk rilis berikutnya pastikan image KevInside dari merge main-prod dan game dari main sudah tersedia di GHCR. Jalankan make vps-backup, catat tag lama, ubah hanya tag aplikasi yang dirilis di .env.vps lalu make vps-check dan make vps-update.","Periksa make vps-ps dan docker stats --no-stream. make vps-down menghentikan aplikasi dan tunnel tanpa menghapus volume."]}},
      {"type":"heading","data":{"text":"Verifikasi dan diagnosis","level":2}},
      {"type":"bullet_list","data":{"items":["Dari VPS uji curl -fsS -H 'Host: kevinside.my.id' http://127.0.0.1:8000/ping. Jika berhasil tetapi akses publik gagal, periksa DNS, status connector dan tujuan route di Cloudflare.","Dari browser buka https://kevinside.my.id/.well-known/kevinside/traefik lalu uji login dan game. Ping hanya menguji gateway. Untuk masalah API gunakan make vps-logs SERVICE=backend.","db-init, migrations dan frontend-assets merupakan job sekali jalan. Exited (0) berarti selesai normal. Jika UI masih versi lama, periksa tag frontend dan hasil penyalinan aset."]}},
      {"type":"heading","data":{"text":"Acuan konfigurasi","level":2}},
      {"type":"paragraph","data":{"text":"codespace-infra/compose.yml, compose.vps.yml, configs/traefik/routes.vps.yml dan configs/nginx/vps.conf. Kredensial GHCR, token tunnel serta isi file environment harus tetap privat."}}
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
