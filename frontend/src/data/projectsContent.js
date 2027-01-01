// Daftar karya dipisahkan dari tampilan agar judul, ringkasan, dan teknologi mudah diperbarui.
export const projects = [
  {
    number: "01",
    name: "Dwi Trail",
    githubUrl: "https://github.com/kevinard11/yukiii-dwi-trail",
    category: "PROTOTYPE · DIGITAL TWIN",
    title: "Dwi Trail — Digital twin lalu lintas",
    description:
      "Prototype digital twin persimpangan lalu lintas. Menggunakan Python dan machine learning untuk menghitung objek pada gambar, serta AI untuk memperkirakan durasi lalu lintas.",
    contribution:
      "Membangun prototype, menghitung objek pada gambar, dan memperkirakan durasi lalu lintas.",
    result: "Prototype digital twin untuk eksplorasi kondisi lalu lintas.",
    technologies: ["Python", "Machine Learning", "Computer Vision", "AI"],
    visual: "project-traffic",
    symbol: "Lalu Lintas",
    status: "Prototype",
  },
  {
    number: "02",
    name: "Smartest",
    githubUrl: "https://github.com/kevinard11/yukiii-smartest",
    category: "SOURCE CODE ANALYSIS",
    title: "Smartest — Pengukuran arsitektur microservice",
    description:
      "Menganalisis source code menggunakan Python untuk menghasilkan pengukuran nilai arsitektur microservice.",
    contribution: "Mengembangkan analisis source code menggunakan Python.",
    result: "Tool untuk mengeksplorasi pengukuran arsitektur microservice.",
    technologies: ["Python", "Microservices", "Source code analysis"],
    visual: "project-smartest",
    symbol: "01 / 04",
    status: "Tool analisis",
  },
  {
    number: "03",
    name: "Yukiii Landing Page",
    githubUrl: "https://github.com/kevinard11/yukiii-landing-page",
    category: "PERSONAL PLATFORM",
    title: "KevInside — ruang digital personal",
    description:
      "Rencanakan acara di Itinerary, ikuti ujian, dan pantau resolusi dari Kalender. Lengkapi kegiatan dengan To-Do, Pages, Album, dan Snippet.",
    contribution:
      "Menghubungkan agenda dengan peta interaktif, laporan Excel, serta layanan ujian dan game.",
    result:
      "Ruang kerja pribadi dengan akses sesuai peran dan simulasi publik yang memakai data contoh.",
    technologies: [
      "Vue.js",
      "Go",
      "PostgreSQL",
      "Docker",
      "GitHub Actions",
      "GHCR",
    ],
    visual: "project-kevinside",
    symbol: "K",
    status: "Berjalan",
  },
  {
    number: "04",
    name: "Capsah",
    githubUrl: "https://github.com/kevinard11/yukiii-capsah",
    category: "GAME · MULTIPLAYER",
    title: "Capsah — satu meja untuk 2–10 pemain",
    description: "Main melawan bot, bergantian di satu perangkat, atau buka ruang bersama teman. Atur 1–3 dek, durasi giliran, serta aturan BOM dan WARIS.",
    contribution: "Membangun mesin aturan dan validasi giliran di server, tampilan kartu pribadi, serta sinkronisasi meja melalui WebSocket.",
    result: "Pemain bisa menyusun kartu, menawarkan kartu, mengobrol, dan meninjau ulang jalannya pertandingan.",
    technologies: ["Vue", "TypeScript", "FastAPI", "WebSocket", "PostgreSQL"],
    visual: "project-capsah",
    symbol: "♠",
    status: "Berjalan",
    play: "/playground/capsah",
  },
];

const github = "https://github.com/kevinard11";

export const kevinsideRepositories = [
  {
    name: "yukiii-landing-page",
    role: "Aplikasi utama",
    summary:
      "Portfolio publik dan workspace Vue. API Go menangani sesi, izin, data PostgreSQL, dan integrasi game.",
  },
  {
    name: "yukiii-capsah",
    role: "Game multiplayer",
    summary: "Meja Capsah dengan ruang grup, permainan bot dan lokal, chat, serta tayangan ulang pertandingan.",
  },
  {
    name: "yukiii-minesweeper",
    role: "Game",
    summary:
      "Game Python/FastAPI dan Vue dengan timer, flag, pembukaan petak otomatis, progres akun, dan ranking.",
  },
  {
    name: "yukiii-traefic",
    role: "Gateway",
    summary:
      "Routing dan TLS untuk profil DEV, Compose, dan K3s. Dashboard Traefik menampilkan status router dan layanan.",
  },
  {
    name: "yukiii-terraform",
    role: "Infrastruktur lab",
    summary:
      "Provisioning VM Multipass untuk K3s dua node, gateway, MinIO, dan Wazuh, serta perintah lifecycle lab.",
  },
  {
    name: "yukiii-minio",
    role: "Object storage",
    summary:
      "Penyimpanan S3-compatible untuk foto album dan lampiran yang ditangani KevInside.",
  },
  {
    name: "yukiii-wazuh",
    role: "Monitoring",
    summary:
      "SIEM untuk menerima syslog aplikasi dan menelusuri kejadian melalui dashboard.",
  },
  {
    name: "yukiii-kevinside-codespace-infra",
    role: "Lab Codespaces",
    summary:
      "Menjalankan image GHCR dengan Compose, Traefik, dan satu PostgreSQL dengan database terpisah untuk tiap aplikasi.",
  },
  {
    name: "yukiii-nginx",
    role: "Gateway backup",
    summary:
      "Profil TLS dan UI konfigurasi Nginx yang didokumentasikan sebagai jalur rollback lab.",
  },
].map((repo) => ({ ...repo, url: `${github}/${repo.name}` }));
