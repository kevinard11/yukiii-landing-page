# Pedoman database dan environment KevInside

- Pertimbangkan setiap perubahan schema, migrasi, dan seed untuk semua mode yang didukung: development lokal, Docker Compose, dan Kubernetes/K3s; rancang juga pemisahan untuk environment lain yang akan ditambahkan.
- Gunakan satu sumber migrasi yang terurut dan pastikan setiap jalur startup atau deployment yang didukung menjalankan migrasi yang diperlukan sebelum backend siap melayani request. Dokumentasikan pengecualian seperti target yang hanya menyalakan backend atau database.
- Jangan mengubah isi migrasi yang sudah diterapkan. Buat file migrasi baru dan pertahankan pemeriksaan checksum serta riwayat `schema_scripts` pada setiap database.
- Jaga seed yang diperlukan agar schema, konfigurasi bawaan, dan data referensi konsisten di environment yang relevan. Buat seed aman untuk dijalankan ulang dan jangan menimpa data pengguna yang sudah diubah tanpa instruksi eksplisit.
- Pisahkan seed development, akun uji, token, password contoh, dan data dummy dari seed yang dibutuhkan production. Migrasi lama saat ini masih mencakup data development; jangan menyatakan production siap sebelum kebijakan seed production diterapkan dan diverifikasi.
- Database dan volume tiap environment terpisah. Konsistensi migrasi/seed tidak berarti sinkronisasi data pengguna, foto, object storage, atau credential; perpindahan data harus direncanakan dan diotorisasi secara terpisah.
- Untuk perubahan database, verifikasi urutan, checksum, jalur migrasi, integritas data, dan pengulangan yang aman pada environment yang tersedia. Laporkan environment yang belum bisa diverifikasi serta risiko perubahan data.
- Jangan menyimpan credential, kubeconfig, state Terraform, atau data pribadi dalam migrasi, dokumentasi, dan Git. Sertakan komentar berbahasa Indonesia pada logika penting untuk membantu pembelajaran.
