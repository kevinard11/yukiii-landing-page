-- Panduan disediakan untuk admin dan tidak menimpa halaman yang sudah diedit.
-- Judul halaman yang sudah terhapus juga dihitung agar migrasi ulang tidak menduplikasi data.
DO $check_admin$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public."user" WHERE username = 'admin') THEN
        RAISE EXCEPTION 'User admin tidak ditemukan; panduan dua node belum dapat dibuat';
    END IF;
END
$check_admin$;

INSERT INTO public.pages (user_id, title, content)
SELECT admin.user_id, 'Panduan Topologi Dua VM: Terraform, Docker dan Kubernetes KevInside',
$content${
  "version": 1,
  "blocks": [
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Gambaran dan topologi dua VM"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Panduan ini menjelaskan konfigurasi lokal KevInside dengan dua VM Multipass dalam satu cluster K3s. MinIO dan Wazuh merupakan service terpisah dan tidak dipasang pada kedua VM ini. NGINX terpisah serta cloud masih merupakan rencana."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Topologi: Mac → Terraform → Multipass → VM kevinside-k3s (K3s server/control plane, Pod frontend, Pod backend, PostgreSQL dan volume) + VM kevinside-k3s-worker (K3s agent, Pod frontend dan backend). Kedua VM membentuk satu cluster. Docker Desktop di Mac membangun image lalu image diimpor ke masing-masing VM. Browser mengakses frontend melalui port forwarding localhost:5174."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "1. Terraform dan state"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Terraform membaca konfigurasi repository yukiii-terraform dan menggunakan provider Multipass untuk mengelola VM Ubuntu. File main.tf mendefinisikan server, worker.tf mendefinisikan worker, variables.tf menyimpan parameter, outputs.tf menampilkan hasil, dan cloud-init.yaml memasang K3s pada server saat dibuat."
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Jalankan make init untuk menyiapkan provider.",
          "Jalankan make plan dan tinjau rencana, kemudian make up untuk membuat infrastruktur baru.",
          "Pada instalasi lama yang sudah memiliki server, gunakan make worker-plan untuk meninjau perubahan dan make worker-up untuk membuat worker secara terarah.",
          "Jalankan make nodes untuk melihat status kedua node."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "make worker-up memakai targeted apply agar perubahan server lama tidak ikut diterapkan; Terraform memperingatkan bahwa ini bukan pola rutin. Periksa make plan untuk perubahan lain. Terraform state membantu melacak resource, tetapi bukan backup VM atau database. Simpan state dan data secara aman; jangan memasukkan state atau credential ke Git."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "2. Multipass, K3s server, dan worker"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Multipass menjalankan kedua VM Ubuntu di Mac. Server kevinside-k3s menyediakan control plane, menerima perintah Kubernetes, dan juga dapat menjalankan Pod. Worker kevinside-k3s-worker menjalankan K3s agent dan workload aplikasi. Periksa VM dengan multipass list dan multipass info NAMA_VM; alamat IP VM dapat berubah."
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Script join-worker.sh memeriksa kesiapan server dan memperoleh alamat serta versi K3s server.",
          "Token join dikirim ke worker dan disimpan dalam file dengan akses terbatas; token tidak dimasukkan ke Terraform state.",
          "K3s agent dipasang dengan versi server dan bergabung ke cluster.",
          "Periksa dengan make nodes; kedua node diharapkan berstatus Ready."
        ]
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "3. Docker, containerd, dan Kubernetes"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Docker Desktop membangun image frontend dan backend dari source code. Script mengekspor image dan mengimpornya ke containerd pada kedua VM. K3s menggunakan containerd untuk menjalankan container. Docker Compose merupakan mode terpisah; Kubernetes tidak menjalankan Docker Compose."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Pod adalah unit yang menjalankan container. Deployment menentukan kondisi yang diinginkan, misalnya dua replika frontend atau backend, dan Kubernetes berusaha mempertahankannya. Service menyediakan alamat stabil untuk mengakses Pod yang dapat berubah IP atau dibuat ulang."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Overlay dua node meminta dua replika frontend dan dua backend serta mengutamakan penyebaran replika ke node berbeda. Penyebaran bergantung pada kapasitas dan kondisi node sehingga bukan jaminan mutlak."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "4. Menjalankan KevInside di dua node"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Pastikan Docker Desktop, Multipass dan kedua VM berjalan, serta jalankan make nodes pada repository Terraform untuk memeriksa node Ready.",
          "Pada repository KevInside jalankan make k8s-two-node; perintah berjalan di background.",
          "Jalankan make k8s-local-logs untuk mengikuti proses. Setelah selesai buka http://localhost:5174.",
          "Untuk menghentikan workload dan port forwarding tanpa menghapus volume database, jalankan make k8s-local-stop."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Saat deployment, script membangun image, mengimpornya ke dua VM, menyiapkan PostgreSQL dan menjalankan Job migrasi, menerapkan overlay dua node, menunggu rollout, lalu membuka port forwarding. Build image lokal saat ini masih ditujukan untuk pengembangan, bukan image produksi."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Mode lain tetap terpisah: make dev untuk pengembangan lokal, make up untuk Docker Compose, dan make k8s-local untuk K3s satu node. Periksa kemungkinan konflik port dan kapasitas sebelum menjalankan beberapa mode sekaligus."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "5. Alur request"
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Browser membuka localhost:5174 dan port forwarding meneruskan koneksi ke Service frontend.",
          "Service mengarahkan koneksi ke salah satu Pod frontend yang siap.",
          "Frontend mengirim request API melalui Service backend.",
          "Salah satu Pod backend memproses request dan mengakses PostgreSQL bila diperlukan.",
          "Response dikirim kembali ke frontend dan browser."
        ]
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "6. PostgreSQL, migrasi, dan lingkungan"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "PostgreSQL menggunakan PersistentVolumeClaim dan volume lokal pada VM server. Menghentikan workload tidak otomatis menghapus volume. Job migrasi memeriksa riwayat dan checksum schema_scripts, lalu menerapkan script baru yang belum tercatat; jangan mengubah isi migrasi yang sudah diterapkan."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Database development, Docker Compose, dan K3s dapat memakai volume berbeda. Script migrasi dan seed dapat sama tanpa menyinkronkan data pengguna, file, atau credential. Backup dan pemindahan data tetap perlu direncanakan. Seed lama masih memuat data development sehingga belum menjadi kebijakan seed produksi yang final."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "7. Batasan dan langkah menuju VPS atau cloud"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Cluster ini belum sepenuhnya high availability: control plane dan PostgreSQL beserta volume lokal masih berada pada satu VM. Bila VM tersebut mati, database tidak otomatis berpindah. Backup dan pengujian pemulihan tetap diperlukan. Worker yang mati dapat digantikan penempatan workload di server jika kapasitas dan kondisi memungkinkan."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Pada VPS, AWS, atau GCP, provider Multipass lokal tidak langsung digunakan untuk membuat infrastruktur. Siapkan provider Terraform, jaringan, firewall, storage, secret, serta mekanisme instalasi yang sesuai. Manifest Kubernetes dapat menjadi dasar, tetapi overlay lokal dan import image dari Mac perlu disesuaikan."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Alur yang dapat direncanakan: CI/CD membangun image dan mengirimnya ke registry; cluster menarik image berdasarkan versi; reverse proxy atau Ingress mengelola akses dan HTTPS. Pastikan arsitektur image sesuai VM, akses cluster dibatasi, serta database dan object storage memiliki backup. Integrasi produksi tersebut belum diterapkan pada konfigurasi lokal ini."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Perintah ringkas"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Terraform: make init; make plan; make up; make worker-join; make nodes. Untuk server lama yang sudah dikelola Terraform: make worker-plan lalu make worker-up setelah rencana ditinjau. KevInside: make k8s-two-node; make k8s-local-logs; make k8s-local-stop. Untuk instalasi baru buat kedua VM terlebih dahulu sebelum make worker-join."
      }
    }
  ]
}$content$::jsonb
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM public.pages AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Panduan Topologi Dua VM: Terraform, Docker dan Kubernetes KevInside'
  );
