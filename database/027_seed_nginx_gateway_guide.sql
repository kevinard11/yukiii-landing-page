-- Panduan hanya dibuat sekali untuk admin. Perubahan isi dan soft delete tetap dihormati.
DO $check_admin$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public."user" WHERE username = 'admin') THEN
        RAISE EXCEPTION 'User admin tidak ditemukan; panduan gateway Nginx belum dapat dibuat';
    END IF;
END
$check_admin$;

INSERT INTO public.pages (user_id, title, content)
SELECT admin.user_id, 'Panduan Nginx dan HTTPS KevInside untuk Dev, Docker, dan K3s',
$content${"version":1,"blocks":[
{"type":"heading","data":{"level":2,"text":"Topologi dan domain"}},
{"type":"paragraph","data":{"text":"Browser menuju Nginx lewat TCP 443. kevinside.com menuju frontend yang meneruskan API ke Go, yukiii-minio.com menuju API S3, dan yukiii-wazuh.com menuju dashboard Wazuh. Backend KevInside juga memanggil MinIO dan memeriksa dashboard Wazuh melalui domain HTTPS di Nginx."}},
{"type":"paragraph","data":{"text":"Nginx mempertahankan Host dan URI asli agar tanda tangan request S3 dan foto tetap valid. Konsol MinIO terpisah dari domain API. Untuk K3s, gateway memakai koneksi HTTPS 443 lagi ke Nginx origin pada tiap VM dan memverifikasi sertifikat origin. Syslog dari node KevInside ke Wazuh tetap langsung memakai UDP 514."}},
{"type":"heading","data":{"level":2,"text":"Dev dan Docker Compose di laptop"}},
{"type":"ordered_list","data":{"items":["Jalankan make edge-up di yukiii-minio dan yukiii-wazuh. Konfigurasikan akun MinIO dan buat bucket privat kevinside.","Di yukiii-nginx jalankan make certificates, lalu sudo sh scripts/hosts.sh 127.0.0.1. Percayai runtime/pki/ca.crt di sistem dan browser mengikuti README yukiii-nginx. Jangan menyalin kunci CA ke layanan.","Hentikan mode KevInside sebelumnya, lalu jalankan make dev EDGE=1 atau make up EDGE=1. Buka https://kevinside.com.","Gunakan make smoke di yukiii-nginx untuk memeriksa tiga domain dengan verifikasi TLS. Uji login, CRUD, unggah dan pratinjau gambar, healthcheck admin, serta arsip Wazuh."]}},
{"type":"heading","data":{"level":2,"text":"K3s dengan dua node Multipass"}},
{"type":"ordered_list","data":{"items":["Siapkan VM K3s, MinIO, dan Wazuh. Jalankan make edge-init, make edge-plan, dan make edge-up dari yukiii-terraform untuk membuat VM gateway terpisah.","Siapkan file konfigurasi privat MinIO dan Wazuh. Isi kredensial MinIO VM pada kubernetes/secret.local.env KevInside tanpa mengganti password database atau JWT lama. Buat bucket kevinside di VM MinIO.","Jalankan make k8s-two-nodes EDGE=1 dan lihat proses dengan make k8s-local-logs. Deploy memakai migrasi yang sama dengan mode laptop. Script menyiapkan origin TLS, aturan firewall, dan container layanan.","Dapatkan IP dari multipass info yukiii-nginx, jalankan sudo sh scripts/hosts.sh di yukiii-nginx dengan IP tersebut, lalu jalankan make smoke IP=<IP VM>. Jika deteksi IP SSH gagal, ulangi deployment dengan EDGE_ADMIN_IP berisi IPv4 laptop pada jaringan Multipass.","Hentikan workload dengan make k8s-local-stop di KevInside dan hentikan VM gateway dengan make edge-stop di Terraform. Kembalikan pemetaan domain ke 127.0.0.1 untuk mode laptop."]}},
{"type":"heading","data":{"level":2,"text":"Firewall dan batas pengujian"}},
{"type":"paragraph","data":{"text":"Gateway membuka TCP 443. Origin hanya menerima TCP 443 dari gateway. SSH dibatasi ke alamat pengelola. Port K3s 6443/TCP, 8472/UDP dan 10250/TCP dibatasi sesuai peran node dan kebutuhan jaringan cluster. Wazuh menerima 514/UDP dari dua IP node dan filter sebelum Docker DNAT mencegah bypass UFW."}},
{"type":"paragraph","data":{"text":"Healthcheck Wazuh memeriksa dashboard HTTPS. Jika dashboard tidak tersedia, antrean syslog lokal dipertahankan. UDP tidak memberi konfirmasi penerimaan. Lihat event di arsip Wazuh untuk memverifikasi penerimaan."}},
{"type":"paragraph","data":{"text":"Sertifikat lab dan override hosts ditujukan untuk jaringan lokal. Pada VPS atau CSP, ganti dengan DNS dan sertifikat publik untuk gateway, pertahankan verifikasi TLS origin, dan terapkan pembatasan firewall sesuai jaringan hosting. Jaga dashboard Wazuh di belakang akses admin atau VPN. Database dan volume object storage tiap environment tetap terpisah."}}
]}$content$::jsonb
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM public.pages AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Panduan Nginx dan HTTPS KevInside untuk Dev, Docker, dan K3s'
  );
