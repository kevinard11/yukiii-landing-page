-- Perbarui keterangan snippet bawaan sistem dengan Bahasa Indonesia yang lebih mudah dipahami.
-- Snippet buatan pengguna tidak diubah; deskripsinya tetap mengikuti isian pembuatnya.
UPDATE public.snippets AS snippet
SET description = descriptions.description
FROM (VALUES
    ('go', 'Initialize a Go module', 'Menyiapkan identitas proyek Go dan membuat file go.mod sebagai daftar utama dependensi proyek. Ganti alamat contoh dengan nama modul milik proyek Anda.'),
    ('go', 'Resolve Go dependencies', 'Merapikan daftar library yang dipakai proyek Go: mengunduh yang dibutuhkan dan menghapus catatan dependensi yang sudah tidak digunakan.'),
    ('go', 'Format Go source', 'Merapikan indentasi dan format semua file Go agar konsisten mengikuti standar format resmi Go.'),
    ('go', 'Run Go tests', 'Menjalankan semua pengujian otomatis pada proyek Go. Gunakan ini untuk memastikan perubahan kode tidak merusak fungsi yang sudah ada.'),
    ('go', 'Run the current Go package', 'Menjalankan aplikasi atau program Go dari folder saat ini tanpa membuat file aplikasi hasil build terlebih dahulu.'),
    ('go', 'Build all Go packages', 'Memeriksa dan mengompilasi semua bagian proyek Go. Perintah ini memastikan kode dapat dibangun, tetapi tidak menjalankan aplikasinya.'),
    ('java', 'Run Maven tests', 'Menjalankan pengujian otomatis proyek Java menggunakan Maven Wrapper yang disertakan di proyek.'),
    ('java', 'Package with Maven', 'Membersihkan hasil build lama lalu menyusun aplikasi Java menjadi paket yang siap dijalankan atau dibagikan.'),
    ('java', 'Run Spring Boot with Maven', 'Menyalakan aplikasi Spring Boot menggunakan Maven Wrapper tanpa perlu memasang Maven global di komputer.'),
    ('java', 'Inspect Maven dependencies', 'Menampilkan daftar library yang digunakan aplikasi Java, termasuk library lain yang ikut dibutuhkan oleh library tersebut.'),
    ('java', 'Run a packaged JAR', 'Menjalankan aplikasi Java dari file JAR yang sudah dibuat di folder target. Sesuaikan nama file jika hasil build Anda berbeda.'),
    ('java', 'Run Gradle tests', 'Menjalankan pengujian otomatis proyek Java menggunakan Gradle Wrapper yang tersedia di proyek.'),
    ('docker', 'Build a local image', 'Membuat image Docker dari Dockerfile di folder saat ini dan memberinya nama myapp:local agar dapat dijalankan di komputer Anda.'),
    ('docker', 'Run a container locally', 'Menjalankan aplikasi dalam container dan menghubungkan port 8080 container ke port 8080 komputer Anda.'),
    ('docker', 'Start Compose services', 'Membangun image yang diperlukan lalu menyalakan semua service Docker Compose di latar belakang.'),
    ('docker', 'Follow Compose logs', 'Menampilkan log terbaru secara langsung dari semua service pada proyek Docker Compose yang sedang aktif.'),
    ('docker', 'Open a shell in a container', 'Membuka terminal di dalam container yang sedang berjalan. Ganti <service> dengan nama service pada file Compose Anda.'),
    ('docker', 'Stop Compose services', 'Menghentikan dan menghapus container serta network bawaan Docker Compose. Data di named volume tetap disimpan.'),
    ('terraform', 'Initialize Terraform', 'Menyiapkan folder kerja Terraform dan mengunduh provider yang diperlukan sebelum Anda memeriksa atau mengubah infrastruktur.'),
    ('terraform', 'Format Terraform files', 'Merapikan format semua file Terraform di folder ini dan subfoldernya agar mudah dibaca dan seragam.'),
    ('terraform', 'Validate Terraform configuration', 'Memeriksa apakah konfigurasi Terraform dapat dibaca dan memiliki struktur yang benar, tanpa membuat perubahan infrastruktur.'),
    ('terraform', 'Review an infrastructure plan', 'Menampilkan perkiraan perubahan infrastruktur yang akan dilakukan Terraform. Periksa hasilnya sebelum menjalankan apply.'),
    ('terraform', 'Apply an infrastructure plan', 'Menjalankan perubahan infrastruktur sesuai rencana Terraform. Tinjau rencana perubahan sebelum menyetujuinya.'),
    ('terraform', 'List Terraform state resources', 'Menampilkan daftar resource infrastruktur yang saat ini tercatat dalam state Terraform.'),
    ('javascript', 'Install npm dependencies', 'Mengunduh library yang dicatat dalam package.json agar proyek JavaScript dapat dijalankan di komputer Anda.'),
    ('javascript', 'Start the development server', 'Menjalankan server untuk pengembangan lokal sesuai script dev di package.json. Biasanya perubahan kode langsung terlihat di browser.'),
    ('javascript', 'Build for production', 'Menyusun dan mengoptimalkan file aplikasi untuk dipasang di server produksi, sesuai script build di package.json.'),
    ('javascript', 'Run project tests', 'Menjalankan pengujian otomatis yang disediakan proyek melalui script test di package.json.'),
    ('javascript', 'Run a Node.js file', 'Menjalankan file JavaScript menggunakan Node.js. Contoh ini menjalankan file src/index.js.'),
    ('javascript', 'Watch a Node.js file', 'Menjalankan file JavaScript dan memulai ulang program secara otomatis saat file berubah. Memerlukan versi Node.js yang mendukung opsi --watch.')
) AS descriptions(language, title, description)
WHERE snippet.user_id IS NULL
  AND snippet.is_deleted = FALSE
  AND snippet.language = descriptions.language
  AND snippet.title = descriptions.title;
