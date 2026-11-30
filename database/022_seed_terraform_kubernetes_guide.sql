-- Membuat satu halaman panduan untuk admin, tanpa menimpa halaman yang sudah diedit.
-- Pemeriksaan judul juga mencakup halaman yang dihapus agar rerun tidak membuat duplikat.
DO $check_admin$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public."user" WHERE username = 'admin') THEN
        RAISE EXCEPTION 'User admin tidak ditemukan; panduan Pages belum dapat dibuat';
    END IF;
END
$check_admin$;

INSERT INTO public.pages (user_id, title, content)
SELECT admin.user_id, 'Panduan Terraform dan Kubernetes KevInside Lokal',
$content${
  "version": 1,
  "blocks": [
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "Gambaran arsitektur"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Terraform di Mac menggunakan provider Multipass untuk membuat VM Ubuntu kevinside-k3s. Cloud-init memasang K3s di VM. K3s menjalankan cluster Kubernetes satu node; kubectl di Mac dapat mengelolanya melalui kubeconfig. KevInside dijalankan sebagai Pod frontend, backend, dan PostgreSQL; MinIO, Wazuh, dan NGINX direncanakan pada VM terpisah."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "1. Membuat VM menggunakan Terraform"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Repository: /Users/kevin/API/Project/Iseng/yukiii-terraform, branch init-local-k3s. Root module berada di environments/local/kevinside. Provider komunitas todoroff/multipass menghubungkan Terraform ke Multipass; Multipass membuat VM Ubuntu 24.04 dengan 4 CPU, RAM 4 GB, dan disk 30 GB."
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "versions.tf menentukan provider dan versi Terraform.",
          "variables.tf menyimpan nama VM, CPU, RAM, disk, dan image Ubuntu.",
          "main.tf mendefinisikan multipass_instance dan proteksi prevent_destroy.",
          "outputs.tf menampilkan nama VM.",
          "cloud-init.yaml memasang K3s di VM saat pertama kali dibuat."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Command awal dari folder repository: terraform version; multipass version; multipass list. Lalu jalankan terraform -chdir=environments/local/kevinside init -input=false dan terraform -chdir=environments/local/kevinside validate."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Untuk membuat VM, dijalankan terraform -chdir=environments/local/kevinside apply -auto-approve -input=false. Dalam penggunaan biasa, make init, make plan, dan make up tersedia; make up meminta persetujuan setelah rencana ditampilkan."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Unduhan pertama gagal karena checksum image Ubuntu tidak sesuai. Pada percobaan kedua, Terraform dihentikan setelah menunggu, tetapi Multipass kemudian menampilkan VM sudah dibuat. Karena Terraform belum mencatatnya, VM diimpor menggunakan: terraform -chdir=environments/local/kevinside import multipass_instance.kevinside kevinside-k3s."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Setelah import, terraform plan menampilkan satu perubahan in-place dan tidak meminta penghapusan. Image dan cloud_init_file diabaikan oleh ignore_changes karena metadata kedua nilai itu tidak dapat dibaca kembali saat import. Jika ingin mengubah OS atau cloud-init, rencanakan VM baru; perubahan tersebut tidak otomatis diterapkan pada VM yang sudah ada."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "State Terraform disimpan lokal dan tidak masuk Git. Simpan cadangan dengan aman. Menghapus atau mengganti VM dapat menghilangkan data di disk VM; prevent_destroy melindungi VM sampai konfigurasi sengaja diubah."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "2. Pemasangan dan pemeriksaan K3s"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Cloud-init mengunduh installer resmi K3s dan memasangnya sebagai service. K3s di VM ini menjalankan control plane sekaligus workload pada satu node. Jika VM mati, cluster dan aplikasi pada node tersebut tidak tersedia."
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Periksa VM: multipass list",
          "Periksa service K3s: multipass exec kevinside-k3s -- sudo systemctl is-active k3s",
          "Periksa node: multipass exec kevinside-k3s -- sudo k3s kubectl get nodes",
          "Periksa cloud-init jika gagal: multipass exec kevinside-k3s -- sudo cat /var/log/cloud-init-output.log"
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Pada pengujian, service K3s aktif dan node kevinside-k3s berstatus Ready. IP VM dapat berubah; periksa menggunakan multipass list."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Agar kubectl Mac dapat mengakses cluster, dari repository yukiii-terraform jalankan make kubeconfig, lalu export KUBECONFIG=\"$HOME/.kube/kevinside-k3s.yaml\" dan kubectl get nodes. Kubeconfig adalah credential admin dan tidak boleh dibagikan atau dimasukkan ke Git. make kubeconfig menolak menimpa file yang sudah ada."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "3. Menjalankan KevInside di Kubernetes"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Repository aplikasi: /Users/kevin/API/Project/Iseng/kevInside, branch kubernetes-local-kevinside. Folder kubernetes/base berisi Namespace, Deployment, Service, dan StatefulSet; folder kubernetes/overlays/local berisi konfigurasi lokal. Database menggunakan PersistentVolumeClaim yang terpisah dari volume Docker Compose."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Dari root KevInside, jalankan make k8s-local-up. Script scripts/k8s-local-up.sh membaca IP VM Multipass, membuat kubeconfig lokal, memeriksa node, dan membuat credential acak sekali jika file belum ada."
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Membangun image backend dan frontend dengan make k8s-images.",
          "Mengekspor image Docker ke arsip sementara, mengirimnya ke VM melalui multipass transfer, lalu mengimpornya menggunakan sudo k3s ctr images import.",
          "Membuat namespace dan Secret Kubernetes.",
          "Menjalankan PostgreSQL dan menunggu StatefulSet siap.",
          "Membuat ConfigMap dari folder database lalu menjalankan Migration Job.",
          "Menjalankan Deployment dan Service frontend/backend, me-restart Deployment agar image local terbaru digunakan, lalu menunggu rollout siap."
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Migration Job menggunakan database/ensure-db.sh. Script membaca public.schema_scripts untuk mengetahui migrasi yang sudah diterapkan dan memeriksa checksum. Job mencatat semua script selesai pada pengujian."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Kubeconfig aplikasi disimpan di kubernetes/kubeconfig.local.yaml dan credential database/JWT di kubernetes/secret.local.env; keduanya diabaikan Git. Jika credential lokal hilang saat database sudah memiliki data, pulihkan file yang sama. Membuat password baru pada Secret tidak otomatis mengubah password PostgreSQL yang sudah terinisialisasi."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Image dibangun di Docker Desktop Mac, sedangkan K3s memakai containerd di VM. Karena itu, image perlu diimpor ke K3s. Pod di cluster memiliki jaringan sendiri; localhost di dalam Pod merujuk Pod itu sendiri, bukan Mac atau VM MinIO."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "4. Probe dan hasil pengujian"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Probe backend awal memanggil GET /api/health, tetapi endpoint itu membutuhkan autentikasi dan merespons 401. Manifest diubah menggunakan probe TCP port 8080. Probe ini hanya memeriksa apakah port menerima koneksi, bukan kesehatan seluruh dependency aplikasi."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Hasil pengujian: Pod frontend, backend, dan PostgreSQL siap; Migration Job Completed; frontend melalui port-forward merespons HTTP 200. Request /api/health melalui frontend mencapai backend dan merespons 401 karena belum diautentikasi. Login browser belum diuji. MinIO dan Wazuh belum dikonfigurasi pada cluster lokal."
      }
    },
    {
      "type": "heading",
      "data": {
        "level": 2,
        "text": "5. Akses aplikasi dan perintah operasional"
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Jalankan dari folder KevInside: KUBECONFIG=\"$PWD/kubernetes/kubeconfig.local.yaml\" make k8s-forward KUBE_CONTEXT=default. Biarkan terminal tetap terbuka, kemudian kunjungi http://localhost:5174. Tekan Ctrl+C untuk menghentikan port forwarding."
      }
    },
    {
      "type": "ordered_list",
      "data": {
        "items": [
          "Status: KUBECONFIG=\"$PWD/kubernetes/kubeconfig.local.yaml\" make k8s-status KUBE_CONTEXT=default",
          "Log backend: KUBECONFIG=\"$PWD/kubernetes/kubeconfig.local.yaml\" make k8s-logs KUBE_CONTEXT=default",
          "Hentikan aplikasi: KUBECONFIG=\"$PWD/kubernetes/kubeconfig.local.yaml\" make k8s-stop KUBE_CONTEXT=default",
          "Jalankan kembali: make k8s-local-up"
        ]
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "k8s-stop menurunkan replika frontend, backend, dan PostgreSQL menjadi nol; PVC database tetap disimpan. Cluster satu VM tidak memberikan high availability dan storage lokal bukan backup. Untuk development harian, make dev tetap tersedia dengan PostgreSQL Compose yang datanya terpisah dari Kubernetes."
      }
    },
    {
      "type": "paragraph",
      "data": {
        "text": "Nilai MINIO_ENDPOINT dan WAZUH_SYSLOG_ENABLED pada kubernetes/overlays/local/config.env masih menonaktifkan integrasi. Alamat dan credential perlu disesuaikan setelah service eksternal tersedia. NGINX pada VM terpisah memerlukan rancangan akses Service, HTTPS, origin, dan proxy."
      }
    }
  ]
}$content$::jsonb
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM public.pages AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Panduan Terraform dan Kubernetes KevInside Lokal'
  );
