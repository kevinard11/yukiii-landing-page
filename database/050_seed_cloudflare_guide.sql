-- Panduan operasional admin. Nilai rahasia dan ID tunnel tidak disalin ke Git.
WITH guide(title, content) AS (
  VALUES ('KevInside · Cloudflare — DNS, HTTPS, Redirect Rules dan Tunnel', $page$
  {"version":1,"blocks":[
    {"type":"paragraph","data":{"text":"Tujuan akhir untuk semua pengunjung adalah https://kevinside.my.id. Panduan ini melengkapi Topologi 06 dan panduan deployment Cloudra. Perubahan DNS dan redirect dilakukan di Cloudflare tanpa membangun ulang image aplikasi."}},
    {"type":"table","data":{"rows":[
      ["Topologi · Cloudflare","Koneksi","Tujuan"],
      ["Browser","HTTP atau HTTPS","Cloudflare"],
      ["Cloudflare","301 untuk www","Domain utama HTTPS"],
      ["Cloudflare","Tunnel","cloudflared di VPS"],
      ["cloudflared di VPS","HTTP 8000","Traefik"],
      ["Traefik","HTTP 5173","Nginx frontend"],
      ["Nginx frontend","API · HTTP 8080","Go KevInside"]
    ]}},
    {"type":"heading","data":{"level":2,"text":"1. Delegasi domain dan DNS"}},
    {"type":"ordered_list","data":{"items":[
      "Pilih zona kevinside.my.id di Cloudflare. Di registrar, cocokkan nameserver dengan pasangan yang diberikan untuk zona ini. Pasangan saat pemasangan adalah celine.ns.cloudflare.com dan gerardo.ns.cloudflare.com. Pastikan zona Active.",
      "Buka DNS → Records. Catat nilai lama sebelum mengubah apa pun. Jika nama @ atau www masih memakai A atau AAAA milik halaman parkir, ganti hanya record web yang bertentangan. Pertahankan MX, TXT dan record layanan lain.",
      "Gunakan konfigurasi berikut. Ganti <UUID> dengan Tunnel ID dari akun Cloudflare yang sama. Jika route tunnel sudah membuat CNAME untuk domain utama, periksa record itu tanpa membuat duplikat."
    ]}},
    {"type":"table","data":{"rows":[
      ["Nama","Tipe","Target","Proxy dan TTL"],
      ["@","CNAME","<UUID>.cfargotunnel.com","Proxied · Auto"],
      ["www","CNAME","kevinside.my.id","Proxied · Auto"]
    ]}},
    {"type":"paragraph","data":{"text":"@ mewakili kevinside.my.id. Record www yang diproksikan memungkinkan Cloudflare menjalankan redirect. CNAME sendiri tidak mengubah alamat di browser. Jangan arahkan domain ke IP NAT atau port SSH. Untuk record Proxied, hasil dig A dapat berisi IP Cloudflare meskipun dashboard menampilkan CNAME."}},
    {"type":"heading","data":{"level":2,"text":"2. Hubungkan tunnel dengan Traefik di VPS"}},
    {"type":"ordered_list","data":{"items":[
      "Di Cloudflare, buka daftar Cloudflare Tunnels dan pilih tunnel Cloudra. Periksa Published application routes. Hostname harus kevinside.my.id, tanpa subdomain tambahan dan tanpa filter path. Pilih service HTTP dengan URL traefik:8000.",
      "Di VPS jalankan cd /opt/kevinside/infra. Pastikan LAB_HOST=kevinside.my.id dan LAB_ORIGIN=https://kevinside.my.id di .env.vps. Untuk pemasangan pertama, ikuti panduan deployment Cloudra sebelum memulai layanan.",
      "Saat menyiapkan connector, isi TUNNEL_TOKEN di .env.tunnel melalui editor privat di VPS. Tunnel ID dipakai untuk target DNS, sedangkan token mengautentikasi connector. Jangan masukkan token ke Git, Pages, tangkapan layar atau riwayat perintah.",
      "Jalankan make vps-check dan make vps-ps. Jika stack belum berjalan, jalankan make vps-up lalu make vps-tunnel. Periksa kembali make vps-ps dan status Healthy di Cloudflare."
    ]}},
    {"type":"paragraph","data":{"text":"cloudflared membuka koneksi keluar dari VPS NAT. Di jaringan Compose, http://traefik:8000 menunjuk gateway. localhost di dalam container cloudflared akan menunjuk container itu sendiri. Gunakan 127.0.0.1:8000 hanya untuk pengujian dari host VPS."}},
    {"type":"heading","data":{"level":2,"text":"3. Paksa HTTPS dan alihkan www"}},
    {"type":"paragraph","data":{"text":"Pastikan HTTPS untuk domain utama dan www sudah memiliki sertifikat aktif. Di SSL/TLS → Edge Certificates aktifkan Always Use HTTPS. Automatic HTTPS Rewrites tidak menggantikan redirect HTTP ke HTTPS."}},
    {"type":"paragraph","data":{"text":"Di Rules → Redirect Rules pilih Create rule → Single Redirect. Gunakan pengaturan berikut, kemudian pilih Deploy. Jika sudah ada rule setara, edit rule itu agar aturan tidak bertumpuk."}},
    {"type":"table","data":{"rows":[
      ["Pengaturan","Nilai"],
      ["Rule name","Redirect www to KevInside"],
      ["Match","Wildcard pattern"],
      ["Request URL","http*://www.kevinside.my.id/*"],
      ["Target URL","https://kevinside.my.id/${2}"],
      ["Status code","301 · Permanent"],
      ["Preserve query string","Enabled"]
    ]}},
    {"type":"paragraph","data":{"text":"Wildcard pertama mencakup akhiran protokol, yaitu s untuk HTTPS atau kosong untuk HTTP. Wildcard kedua menangkap path sesudah garis miring. Tulis ${2} apa adanya. Batasi sumber ke www agar domain tujuan tidak mengalihkan dirinya sendiri. Redirect di Cloudflare tidak membutuhkan tunnel kedua atau router www di Traefik."}},
    {"type":"heading","data":{"level":2,"text":"4. Verifikasi dari laptop"}},
    {"type":"table","data":{"rows":[
      ["Perintah","Hasil yang diharapkan"],
      ["dig +short NS kevinside.my.id","Dua nameserver yang cocok dengan zona Cloudflare"],
      ["dig @1.1.1.1 +short www.kevinside.my.id A","IP publik Cloudflare. Ulangi dengan @8.8.8.8 sebagai pembanding."],
      ["curl -sSI http://kevinside.my.id/","Location mengarah ke https://kevinside.my.id/"],
      ["curl -sSI 'http://www.kevinside.my.id/login?cek=1'","Periksa Location. Tujuan akhir https://kevinside.my.id/login?cek=1"],
      ["curl -sSI 'https://www.kevinside.my.id/login?cek=1'","301 dengan path dan parameter tetap utuh"],
      ["curl -sSL -H 'Accept: text/html' -o /dev/null -w '%{http_code} %{url_effective}' 'https://www.kevinside.my.id/login?cek=1'","200 https://kevinside.my.id/login?cek=1"],
      ["curl -i https://kevinside.my.id/.well-known/kevinside/traefik","200, isi OK dan header X-KevInside-Proxy: traefik"]
    ]}},
    {"type":"paragraph","data":{"text":"Buka halaman utama, halaman login dan Enjoy di browser. Pastikan judul dan isi benar-benar KevInside. Respons 200 dari halaman parkir atau ping saja belum membuktikan frontend dan API siap."}},
    {"type":"heading","data":{"level":2,"text":"5. Jika akses gagal"}},
    {"type":"bullet_list","data":{"items":[
      "Halaman DNSCloud tampil meski nameserver sudah benar. Periksa target record @ di Cloudflare dan hapus konflik dengan record parkir setelah memastikan fungsinya.",
      "Laptop gagal menemukan www tetapi resolver publik berhasil. Cek /etc/hosts, DNS VPN dan cache lokal. Untuk menguji langsung, ganti IP_CF dengan salah satu hasil dig A saat ini, lalu jalankan curl -sSI --resolve www.kevinside.my.id:443:IP_CF https://www.kevinside.my.id/. Opsi ini hanya berlaku untuk satu perintah.",
      "www menghasilkan 404. Pastikan www berstatus Proxied, rule sudah aktif, sumber cocok dan tidak ada aturan lebih awal yang mengambil alih. Traefik VPS hanya mengenali domain utama untuk halaman aplikasi.",
      "Redirect berulang. Periksa urutan rule dan pastikan tidak ada redirect balik ke www. Nonaktifkan hanya rule baru yang bermasalah dan uji kembali dengan curl.",
      "Gateway gagal diakses. Dari host VPS jalankan curl -i -H 'Host: kevinside.my.id' http://127.0.0.1:8000/ping. Jika OK, periksa route, status connector dan make vps-logs SERVICE=cloudflared. Jika gagal, cek make vps-ps dan make vps-logs SERVICE=traefik. Samarkan data sensitif sebelum membagikan log."
    ]}},
    {"type":"heading","data":{"level":2,"text":"Acuan"}},
    {"type":"bullet_list","data":{"items":[
      "Repo codespace-infra pada compose.vps.yml, configs/traefik/routes.vps.yml, configs/nginx/vps.conf dan scripts/vps.sh",
      "https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/routing-to-tunnel/dns/",
      "https://developers.cloudflare.com/ssl/edge-certificates/additional-options/always-use-https/",
      "https://developers.cloudflare.com/rules/url-forwarding/examples/redirect-www-to-root/"
    ]}}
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
