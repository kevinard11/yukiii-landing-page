-- Panduan dibuat sekali untuk admin; halaman yang telah diedit atau dihapus tidak ditimpa.
DO $check_admin$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public."user" WHERE username = 'admin') THEN
        RAISE EXCEPTION 'User admin tidak ditemukan; panduan service VM belum dapat dibuat';
    END IF;
END
$check_admin$;

INSERT INTO public.pages (user_id, title, content)
SELECT admin.user_id, 'Panduan Menjalankan KevInside dengan VM MinIO dan Wazuh',
$content${"version":1,"blocks":[
{"type":"heading","data":{"level":2,"text":"Topologi dan persiapan"}},
{"type":"paragraph","data":{"text":"KevInside dapat dijalankan dalam mode development di Mac, Docker Compose, atau K3s. MinIO dan Wazuh masing-masing berjalan dalam VM Multipass terpisah sebagai container Docker. Pastikan Multipass dan Docker Desktop sudah berjalan, kedua VM service sudah dibuat, serta repository yukiii-terraform, yukiii-minio, yukiii-wazuh dan KevInside tersedia bersebelahan."}},
{"type":"paragraph","data":{"text":"Pada penggunaan pertama siapkan file .env privat di repository MinIO dan Wazuh sesuai README masing-masing. Script menyalinnya ke VM hanya jika file .env VM belum ada. Konfigurasi VM yang sudah ada dan sertifikat Wazuh tidak ditimpa. Perubahan lokal untuk integrasi ini perlu tersedia di tiap repository sebelum target dapat dipakai."}},
{"type":"heading","data":{"level":2,"text":"1. Jalankan VM dan service"}},
{"type":"ordered_list","data":{"items":["Buka terminal di repository yukiii-terraform.","Jika kedua VM belum pernah dibuat, jalankan make storage-init, make storage-plan, lalu tinjau rencana sebelum make storage-up.","Jalankan make services-vm-up untuk menyalakan VM dan container MinIO serta Wazuh. Untuk satu service saja gunakan make minio-vm-up atau make wazuh-vm-up.","Gunakan multipass list untuk melihat status dan alamat VM. Periksa container dengan multipass exec yukiii-minio -- sudo docker ps dan multipass exec yukiii-wazuh -- sudo docker ps."]}},
{"type":"paragraph","data":{"text":"VM dan volume MinIO baru tidak otomatis berisi bucket, foto, atau object yang tersimpan di Docker Mac. Backup dan perpindahan data lama harus direncanakan secara terpisah. Healthcheck KevInside memerlukan bucket bernama kevinside."}},
{"type":"heading","data":{"level":2,"text":"2. Siapkan konfigurasi KevInside"}},
{"type":"ordered_list","data":{"items":["Buka terminal di repository KevInside, lalu jalankan make configure-vm-services setelah VM dan container MinIO hidup.","Perintah membaca alamat VM dan credential container MinIO, lalu membuat .env.vm dan kubernetes/config.vm.env untuk penggunaan lokal.","Perintah juga memperbarui credential MinIO di kubernetes/secret.local.env; nilai JWT dan password PostgreSQL yang sudah ada tetap dipertahankan. File secret Kubernetes harus sudah ada.","Jangan membagikan atau memasukkan file konfigurasi privat, kubeconfig, atau credential ke Git."]}},
{"type":"paragraph","data":{"text":"Perintah configure-vm-services membuat ulang .env.vm berdasarkan .env. Simpan dahulu pengaturan khusus yang hanya berada di .env.vm jika akan menjalankannya ulang. Jika IP VM berubah, jalankan ulang make services-vm-up dan make configure-vm-services, kemudian restart mode aplikasi yang digunakan."}},
{"type":"heading","data":{"level":2,"text":"3. Pilih mode aplikasi"}},
{"type":"ordered_list","data":{"items":["Untuk development di Mac, jalankan make dev-vm. Jika backend lama masih berjalan, jalankan make backend-stop terlebih dahulu agar backend baru memuat konfigurasi VM.","Untuk Docker Compose, jalankan make up-vm. Gunakan make dev-stop untuk menghentikan service development dan Compose yang berjalan.","Untuk K3s dua VM, pastikan kevinside-k3s dan kevinside-k3s-worker berjalan dan siap; dari repository Terraform gunakan make nodes. Dari KevInside jalankan make k8s-two-node dan ikuti prosesnya dengan make k8s-local-logs.","Akses K3s lokal melalui http://localhost:5174 setelah port-forward siap. Hentikan workload dan port-forward dengan make k8s-local-stop; volume database tidak dihapus."]}},
{"type":"heading","data":{"level":2,"text":"4. Memeriksa koneksi dan keamanan"}},
{"type":"paragraph","data":{"text":"Login sebagai admin lalu periksa healthcheck MinIO dan Wazuh di halaman Home. Healthcheck MinIO memeriksa bucket kevinside. Healthcheck Wazuh memeriksa koneksi TCP ke API; status itu saja tidak membuktikan syslog diterima atau diindeks. Periksa arsip Wazuh untuk memastikan log telah diterima."}},
{"type":"paragraph","data":{"text":"Konfigurasi ini ditujukan untuk lab lokal. API MinIO menggunakan HTTP dan pengiriman syslog menggunakan UDP tanpa enkripsi; Wazuh mengizinkan sumber dalam subnet VM yang dikonfigurasi. Untuk lingkungan publik, rancang firewall, TLS, identitas service terbatas, perlindungan credential dan backup sebelum deployment."}},
{"type":"paragraph","data":{"text":"Database development, Compose dan K3s menggunakan volume terpisah. Migrasi dapat konsisten di semua environment, tetapi data pengguna, object storage dan credential tidak otomatis disinkronkan antar environment."}}
]}$content$::jsonb
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM public.pages AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Panduan Menjalankan KevInside dengan VM MinIO dan Wazuh'
  );
