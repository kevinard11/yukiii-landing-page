// Konten profil dipusatkan di file ini agar mudah Anda ganti tanpa mengubah layout.
export const profileContent = {
  // Nama panggilan dipakai pada halaman Profile; nama lengkap khusus untuk CV.
  name: "Kevin",
  fullName: "Muhammad Kevin Ardela",
  role: "Freelance",
  location: "Indonesia",
  email: "drlobsterard@gmail.com",
  githubUrl: "https://github.com/kevinard11",
  // Biarkan kosong untuk menampilkan placeholder; isi path setelah foto profil tersedia.
  imageSrc: "",
  headline: "Membangun KevInside dari aplikasi hingga deployment.",
  biography: [
    "Halo, saya Kevin. Saya punya pengalaman membangun backend dengan Java dan Python. Di KevInside, saya memperluas praktik itu dengan membuat portal Vue, API Go, dan database PostgreSQL untuk produktivitas sehari-hari.",
    "Saya juga mencoba membuat game untuk belajar Python. Game pertama saya adalah Minesweeper, dengan Python untuk logika permainan dan Vue untuk tampilannya. Saya membawanya ke halaman Playground agar bisa dimainkan tanpa login, dengan opsi menyimpan progres dan mencatat hasil setelah masuk.",
    "Saya menggunakan KevInside untuk mempelajari operasi aplikasi secara langsung, mulai dari Docker dan Traefik, integrasi penyimpanan dan log dengan MinIO dan Wazuh, hingga lab K3s dua node yang dikelola lewat Terraform dan Multipass. GitHub Actions dan GHCR mendukung alur rilis ke Codespaces.",
  ],
  interests: [
    "Vue dan Go",
    "Python dan FastAPI",
    "PostgreSQL",
    "Docker dan Traefik",
    "K3s, Terraform, dan Multipass",
    "GitHub Actions dan GHCR",
    "Object storage dan SIEM",
  ],
  workingStyle: [
    {
      number: "01",
      title: "Mulai dari kebutuhan",
      description:
        "Memahami tujuan dan konteks sebelum menentukan solusi yang akan dibuat.",
    },
    {
      number: "02",
      title: "Belajar lewat praktik",
      description:
        "Mengembangkan kemampuan dengan mencoba, mengevaluasi, dan memperbaiki hasil.",
    },
    {
      number: "03",
      title: "Menjaga komunikasi",
      description:
        "Berbagi progres dan menyelaraskan ekspektasi selama proses kerja.",
    },
  ],
};
