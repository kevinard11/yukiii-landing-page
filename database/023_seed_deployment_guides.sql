-- Seed dua panduan deployment untuk admin. Rerun tidak menimpa halaman yang diedit.
-- Pengecekan judul termasuk halaman terhapus untuk menghindari duplikasi.
DO $check_admin$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public."user" WHERE username = 'admin') THEN
        RAISE EXCEPTION 'User admin tidak ditemukan; panduan deployment belum dapat dibuat';
    END IF;
END
$check_admin$;

INSERT INTO public.pages (user_id, title, content)
SELECT admin.user_id, 'Panduan Deployment KevInside di AWS atau GCP dengan Terraform',
$content${
  "version": 1,
  "blocks": [
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Tujuan dan topologi"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Panduan ini adalah rencana deployment KevInside pada cloud seperti AWS atau Google Cloud. Terraform menyiapkan infrastruktur, GitHub Actions membangun image, container registry menyimpan image, dan Kubernetes menjalankan aplikasi pada VM. Saat halaman ini dibuat, alur cloud dan GitHub Actions belum diterapkan."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Rencana topologi: pengguna → HTTPS → NGINX pada VM terpisah → layanan KevInside pada cluster K3s; backend terhubung ke PostgreSQL, MinIO, dan Wazuh melalui jaringan yang diatur. Jika K3s hanya memiliki satu node, kegagalan VM membuat aplikasi tidak tersedia."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "1. Infrastruktur dengan Terraform"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Pilih penyedia dan pastikan provider Terraform mendukung resource yang dibutuhkan.",
          "Siapkan akun cloud, autentikasi yang memiliki hak seperlunya, proyek atau account, region, dan anggaran biaya.",
          "Buat konfigurasi Terraform khusus cloud: VM KevInside, VM NGINX, VM MinIO, VM Wazuh bila dibutuhkan, jaringan, subnet, disk, dan aturan firewall.",
          "Jalankan terraform init dan terraform plan; tinjau resource serta biaya sebelum terraform apply.",
          "Konfigurasikan backup, proteksi data, dan tempat penyimpanan state yang aman; jangan commit state atau credential ke Git."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Konfigurasi Multipass lokal tidak langsung dapat dipakai di AWS/GCP. AWS menggunakan resource seperti EC2 dan VPC; Google Cloud menggunakan Compute Engine dan VPC. Detail provider dan manifest harus disesuaikan."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "2. Menyiapkan K3s dan layanan"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Pasang dan amankan K3s pada VM KevInside; pastikan node Ready dan storage untuk PostgreSQL tersedia.",
          "Siapkan NGINX di VM terpisah untuk HTTPS dan routing ke frontend serta API. Pilih cara ekspos Service Kubernetes yang sesuai lingkungan.",
          "Siapkan MinIO dan Wazuh di VM masing-masing; atur DNS atau IP dan buka hanya port yang diperlukan antar-VM.",
          "Siapkan konfigurasi dan Secret untuk database, JWT, serta MinIO di cluster; nonaktifkan token development untuk produksi.",
          "Pastikan backup PostgreSQL serta data MinIO dapat dipulihkan. PersistentVolume saja bukan backup."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Konfigurasi origin, cookie Secure, header proxy terpercaya, dan TLS antar-service perlu disesuaikan dengan topologi. Batasi akses Kubernetes API; hindari membuka akses admin ke internet secara luas."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "3. GitHub Actions dan registry"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Tambahkan workflow GitHub Actions pada repository KevInside untuk build image frontend dan backend.",
          "Push image ke registry seperti GitHub Container Registry dengan tag versi atau digest yang dapat ditelusuri ke commit.",
          "Pastikan arsitektur image sesuai VM cloud, misalnya amd64 atau arm64; build multi-architecture bila diperlukan.",
          "Atur Kubernetes agar dapat menarik image privat menggunakan identitas atau imagePullSecrets yang sesuai.",
          "Ubah manifest VPS/cloud agar menunjuk image registry dan konfigurasi environment yang benar."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Terraform dan GitHub Actions memiliki tugas berbeda. Terraform menyiapkan infrastruktur; GitHub Actions dapat menyiapkan image dan memicu perubahan aplikasi pada cluster Kubernetes. GitHub Actions tidak wajib menjalankan git pull di VM ketika cluster menarik image dari registry."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "4. Akses deployment dan urutan rilis"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Sediakan jalur aman dari runner GitHub Actions ke Kubernetes API, misalnya runner di jaringan privat; batasi akses jaringan.",
          "Gunakan identitas deployment dengan RBAC terbatas pada namespace dan resource yang memang dibutuhkan, hindari kubeconfig admin penuh.",
          "Bangun dan publikasikan image, jalankan Job migrasi terkontrol, lalu perbarui deployment frontend/backend.",
          "Periksa rollout, log, dan fungsi aplikasi; simpan versi image sebelumnya sebagai pilihan rollback.",
          "Rencanakan backup dan kompatibilitas migrasi: rollback image tidak otomatis membatalkan perubahan database."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Keputusan seperti domain, lokasi registry, TLS, metode runner, aturan firewall, dan strategi backup perlu dipastikan ketika penyedia cloud dipilih. Resource cloud yang aktif dapat menimbulkan biaya."
      }
    }
  ]
}$content$::jsonb
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM public.pages AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Panduan Deployment KevInside di AWS atau GCP dengan Terraform'
  );

INSERT INTO public.pages (user_id, title, content)
SELECT admin.user_id, 'Panduan Deployment KevInside pada VPS dengan K3s',
$content${
  "version": 1,
  "blocks": [
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Tujuan dan topologi"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Panduan ini adalah rencana deployment KevInside pada penyedia VPS biasa. Alur image registry dan GitHub Actions tetap dapat dipakai walaupun penyedia VPS tidak memiliki provider Terraform. K3s, deployment cloud, registry, dan workflow CI/CD produksi belum disiapkan oleh konfigurasi lokal saat halaman ini dibuat."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Topologi rencana: pengguna → HTTPS → VPS NGINX → VPS KevInside dengan K3s satu node. Backend menghubungi VPS MinIO dan VPS Wazuh melalui jaringan yang tersedia. PostgreSQL dapat berjalan di cluster KevInside dengan penyimpanan dan backup yang sesuai."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "1. Menyiapkan VPS dan jaringan"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Buat VPS melalui panel penyedia atau Terraform jika provider yang sesuai tersedia; siapkan CPU, RAM, disk, OS dan arsitektur yang cocok.",
          "Siapkan koneksi antar-VPS melalui jaringan privat jika tersedia, atau jalur privat aman lain sesuai kemampuan penyedia.",
          "Atur firewall: buka HTTPS ke NGINX; batasi akses SSH, Kubernetes API, PostgreSQL, MinIO, dan syslog sesuai kebutuhan serta sumber tepercaya.",
          "Pasang K3s pada VPS KevInside; periksa node Ready dan ketersediaan storage class.",
          "Pasang NGINX, MinIO, dan Wazuh pada VPS masing-masing sesuai rancangan."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Port jaringan internal contoh: MinIO S3 API menggunakan TCP 9000 dan syslog menggunakan UDP 514 bila konfigurasi Wazuh memang demikian. Port aktual dan pembatasan sumber perlu diverifikasi pada masing-masing deployment."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "2. Build image dan registry"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "GitHub Actions membaca source KevInside dan membangun image frontend/backend.",
          "Workflow mengirim image ke GitHub Container Registry atau registry lain dengan tag versi yang jelas.",
          "Perbarui manifest Kubernetes untuk menggunakan nama image dan versi registry.",
          "Atur izin tarik image privat menggunakan imagePullSecrets atau mekanisme identitas yang cocok.",
          "Pastikan image sesuai arsitektur VPS; Mac Apple Silicon ARM64 dan VPS AMD64 dapat berbeda."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Dengan registry, VPS tidak perlu melakukan git pull source aplikasi untuk menjalankan Pod. Alternatif belajar adalah clone repository dan build di VPS secara manual, tetapi image registry lebih mudah ditelusuri versinya."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "3. Deployment aplikasi"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Siapkan ConfigMap dan Secret Kubernetes untuk database, JWT dan integrasi eksternal; jangan commit nilai rahasia.",
          "Pastikan database memiliki penyimpanan persisten, backup, dan rencana pemulihan.",
          "Jalankan Job migrasi database terkontrol, lalu deploy frontend dan backend dengan image yang ditentukan.",
          "Konfigurasikan NGINX untuk HTTPS, meneruskan frontend dan route API, serta mempertahankan cookie dan Origin sesuai pengaturan aplikasi.",
          "Periksa rollout, akses browser, login, koneksi PostgreSQL, dan integrasi MinIO/Wazuh ketika tersedia."
        ]
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "4. GitHub Actions menuju cluster"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Cluster yang dituju adalah cluster Kubernetes/K3s pada VPS KevInside. Runner GitHub Actions mengirim instruksi deployment ke Kubernetes API; Kubernetes kemudian menarik image dan mengatur Pod."
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Pilih jalur akses yang aman ke Kubernetes API; runner dalam jaringan privat atau koneksi privat dapat dipertimbangkan.",
          "Gunakan identitas khusus deployment dengan RBAC terbatas; jangan gunakan kubeconfig admin K3s untuk workflow produksi.",
          "Simpan credential atau identitas sesuai platform secara aman dan batasi aksesnya.",
          "Tambahkan pemeriksaan deployment dan rencana rollback; rollback aplikasi tidak otomatis membalikkan migrasi database."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Terraform bersifat opsional untuk penyedia VPS: jika provider yang sesuai tersedia, Terraform dapat membuat VPS dan jaringan. Jika tidak, buat VPS melalui panel penyedia, lalu kelola deployment dengan K3s dan GitHub Actions. VM dan cluster satu node memiliki satu titik kegagalan."
      }
    }
  ]
}$content$::jsonb
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM public.pages AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Panduan Deployment KevInside pada VPS dengan K3s'
  );
