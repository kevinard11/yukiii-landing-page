# KevInside di Kubernetes lokal

Konfigurasi ini untuk belajar pada satu VM Linux dengan K3s. PostgreSQL memiliki volume sendiri, terpisah dari Docker Compose. Frontend memakai Vite development server yang ada; konfigurasi ini belum ditujukan sebagai deployment production. MinIO dan Wazuh adalah layanan eksternal dan opsional.

## Persiapan

1. Siapkan K3s di VM dan akses cluster dengan `kubectl` pada mesin tempat perintah dijalankan. Pastikan kubeconfig dapat menjangkau API server VM, bukan alamat loopback VM. Jangan membagikan kubeconfig karena berisi akses cluster.
2. Periksa dan pilih context secara eksplisit dengan `kubectl config get-contexts`. Semua perintah Makefile di bawah harus memakai `KUBE_CONTEXT=<context-lokal>`.
3. Siapkan storage class yang mendukung `ReadWriteOnce`. K3s biasanya menyediakan local-path storage. Storage lokal satu node bukan backup dan tidak melindungi data jika VM/disk hilang.
4. Salin `kubernetes/secret.example.env` ke `kubernetes/secret.local.env`, lalu isi password PostgreSQL dan JWT secret unik minimal 32 karakter. File lokal ini diabaikan Git. Secret Kubernetes bukan enkripsi otomatis: batasi akses cluster dan atur enkripsi saat dibutuhkan.
5. Nilai lokal di `overlays/local/config.env` menonaktifkan token dev, MinIO, dan Wazuh secara default. Untuk mengaktifkan MinIO, isi `MINIO_ENDPOINT` dengan `host:port` yang dapat dijangkau dari Pod, serta access key dan secret key dalam file secret lokal. Untuk Wazuh isi alamat VM dan aktifkan `WAZUH_SYSLOG_ENABLED`. Alamat `localhost` di Pod menunjuk Pod itu sendiri, bukan Mac atau VM lain. Antrean syslog Wazuh memakai volume disk sementara per Pod. Antrean bertahan saat container backend restart dan berakhir saat Pod diganti.

## Image frontend dan backend

Bangun image di Mac dengan `make k8s-images`. Target ini mengompilasi binary backend saat build image. Pod menjalankan binary langsung, dan startup probe memberi waktu hingga sekitar dua menit untuk membuka port 8080. K3s menggunakan containerd di VM, sehingga image Docker Desktop tidak otomatis tersedia di VM. Contoh alur untuk VM Multipass bernama `kevinside-k3s`:

```sh
docker save kevinside-backend:local kevinside-frontend:local -o /tmp/kevinside-images.tar
multipass transfer /tmp/kevinside-images.tar kevinside-k3s:/tmp/kevinside-images.tar
multipass exec kevinside-k3s -- sudo k3s ctr images import /tmp/kevinside-images.tar
```

Sesuaikan nama VM. Pastikan arsitektur image sesuai arsitektur VM. Setelah perubahan kode, ulangi build dan impor; karena tag `local` tetap sama, restart deployment dengan `kubectl --context <context-lokal> -n kevinside rollout restart deployment/backend deployment/frontend` setelah impor. Alternatif ke depan adalah registry dengan tag image yang berbeda setiap rilis.

## Menjalankan aplikasi

```sh
make k8s-apply KUBE_CONTEXT=<context-lokal>
make k8s-status KUBE_CONTEXT=<context-lokal>
make k8s-logs KUBE_CONTEXT=<context-lokal>
make k8s-forward KUBE_CONTEXT=<context-lokal>
```

Ganti `<context-lokal>` dengan nama context, tanpa tanda `<` dan `>`. Port-forward berjalan di foreground; buka `http://localhost:5174` di komputer tempat perintah dijalankan dan tekan Ctrl+C untuk menghentikannya. Port 5174 sengaja berbeda dari Vite dev biasa pada 5173. Vite mem-proxy API ke backend melalui Service Kubernetes. Untuk akses melalui VM NGINX di masa depan, perlu Service yang diekspos dan pengaturan TLS, origin, serta proxy secara terpisah.

Target `k8s-apply` membuat namespace dan Secret, menunggu PostgreSQL, membuat ConfigMap dari folder `database/`, menjalankan Job migrasi dan menunggu sukses, kemudian menjalankan aplikasi. Riwayat checksum tetap menggunakan tabel `schema_scripts` seperti Compose. Jika Job gagal, lihat `kubectl --context <context-lokal> -n kevinside logs job/kevinside-migrate`. Perbaiki masalah dan jalankan kembali `make k8s-apply`.

Setelah mengubah `config.env` atau Secret, jalankan kembali `k8s-apply` dan restart backend dengan `kubectl --context <context-lokal> -n kevinside rollout restart deployment/backend` karena environment Pod dibaca saat Pod dibuat. Menjalankan migrasi bersamaan dari beberapa proses terhadap database yang sama tidak didukung.

## Menghentikan

`make k8s-stop KUBE_CONTEXT=<context-lokal>` menurunkan replika frontend, backend, dan PostgreSQL menjadi nol. PVC dan database tetap ada. Untuk menjalankan kembali gunakan `k8s-apply` yang mengembalikan replika sesuai manifest. Jangan hapus PVC bila data masih diperlukan.

Untuk deployment Multipass lokal yang dijalankan dengan `make k8s-local`, gunakan `make k8s-local-stop` untuk menghentikan port-forward yang dikelola script dan menurunkan replika workload sekaligus. VM, K3s dan PVC tetap ada. Port-forward yang dijalankan manual di terminal lain perlu dihentikan di terminal tersebut. Jika deployment masih berlangsung, tunggu selesai sebelum menjalankan stop.

Perintah `make dev` dan Docker Compose sebelumnya tetap tersedia dan menggunakan database serta portnya sendiri. Saat memakai frontend dev lokal, pastikan backend lokal dan PostgreSQL Compose dijalankan seperti biasa.

## Deploy otomatis pada VM Multipass lokal

Setelah VM `kevinside-k3s` dan K3s aktif, jalankan `make k8s-local` dari root KevInside. Script membuat kubeconfig lokal terpisah, membuat credential acak sekali jika belum ada, membangun dan mengimpor image, menjalankan migrasi, dan menunggu aplikasi siap. Deployment berjalan di background dan setelah siap membuka port forwarding di `http://localhost:5174`. Lihat progres dengan `make k8s-local-logs`; Ctrl+C hanya menghentikan tampilan log. Jalankan `make k8s-local-stop-forward` untuk menghentikan port forwarding; Pod tetap berjalan. Log disimpan di `backend/tmp/k8s-local.log`. Gunakan `make k8s-local-up` bila hanya ingin deploy tanpa port forwarding.

File `kubernetes/kubeconfig.local.yaml` dan `kubernetes/secret.local.env` berisi akses sensitif dan diabaikan Git; simpan file secret dengan aman. Jika file secret hilang saat database masih ada, pulihkan file semula. Password PostgreSQL yang baru tidak otomatis mengubah password database yang sudah dibuat. Nama VM dapat disesuaikan dengan `K8S_VM_NAME=nama-vm make k8s-local-up`.
