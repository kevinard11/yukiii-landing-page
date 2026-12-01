// Daftar karya dipisahkan dari tampilan agar judul, ringkasan, dan teknologi mudah diperbarui.
export const projects = [
  {
    number: "01",
    name: "Dwi Trail",
    githubUrl: "https://github.com/kevinard11/yukiii-dwi-trail",
    category: "PROTOTYPE · DIGITAL TWIN",
    title: "Dwi Trail — Digital twin simpang Dago",
    description:
      "Prototype digital twin persimpangan lalu lintas. Menggunakan Python dan machine learning untuk menghitung objek pada gambar, serta AI untuk memperkirakan durasi lalu lintas.",
    contribution: "Membangun prototype, menghitung objek pada gambar, dan memperkirakan durasi lalu lintas.",
    result: "Prototype digital twin untuk eksplorasi kondisi simpang Dago.",
    technologies: ["Python", "Machine Learning", "Computer Vision", "AI"],
    visual: "project-dago",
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
      "Landing page dan platform KevInside dikembangkan dengan Docker. Aplikasi memiliki fitur To-Do, Pages, Albums, terhubung ke object storage S3-compatible dan SIEM Wazuh.",
    contribution: "Mengembangkan frontend, backend, integrasi storage, dan monitoring.",
    result: "Platform personal dengan To-Do, Pages, Album, dan integrasi SIEM.",
    technologies: ["Vue.js", "Go", "PostgreSQL", "Docker", "MinIO / S3", "Wazuh / SIEM"],
    visual: "project-kevinside",
    symbol: "K",
    status: "Berjalan",
  },
];

// Roadmap memisahkan rencana belajar mendatang dari project yang sudah dikerjakan.
export const nextSteps = ["Kubernetes", "Terraform"];
