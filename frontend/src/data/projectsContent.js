// Daftar karya dipisahkan dari tampilan agar judul, ringkasan, dan teknologi mudah diperbarui.
export const projects = [
  {
    number: "01",
    name: "OPIMS",
    category: "BACKEND APPLICATION",
    title: "Backend aplikasi kebun sawit",
    description: "Mengembangkan backend untuk aplikasi OPIMS yang digunakan pada konteks operasional kebun sawit.",
    contribution: "Backend development",
    technologies: ["Java", "Backend", "Application"],
    visual: "project-opims",
    symbol: "OP",
    status: "Pengembangan",
  },
  {
    number: "02",
    name: "Yukiii Dwi Trail",
    category: "PROTOTYPE · DIGITAL TWIN",
    title: "Digital twin simpang Dago",
    description: "Prototype digital twin persimpangan Dago. Menggunakan Python dan machine learning untuk menghitung objek pada gambar, serta AI untuk memperkirakan durasi lalu lintas.",
    contribution: "Prototype & machine learning",
    technologies: ["Python", "Machine Learning", "Computer Vision", "AI"],
    visual: "project-dago",
    symbol: "DAGO",
    status: "Prototype",
  },
  {
    number: "03",
    name: "Yukiii Smartest",
    category: "SOURCE CODE ANALYSIS",
    title: "Pengukuran arsitektur microservice",
    description: "Menganalisis source code menggunakan Python untuk menghasilkan pengukuran nilai arsitektur microservice.",
    contribution: "Python development",
    technologies: ["Python", "Microservices", "Source code analysis"],
    visual: "project-smartest",
    symbol: "01 / 04",
    status: "Tool analisis",
  },
  {
    number: "04",
    name: "Yukiii Landing Page",
    category: "PERSONAL PLATFORM",
    title: "KevInside — ruang digital personal",
    description: "Landing page dan platform KevInside dikembangkan dengan Docker. Aplikasi memiliki fitur To-Do, Pages, Albums, terhubung ke object storage S3-compatible dan SIEM Wazuh.",
    contribution: "Frontend, backend & infrastructure",
    technologies: ["Vue.js", "Go", "Docker", "MinIO / S3", "Wazuh / SIEM"],
    visual: "project-kevinside",
    symbol: "K",
    status: "Berjalan",
  },
];

// Roadmap memisahkan rencana belajar mendatang dari project yang sudah dikerjakan.
export const nextSteps = ["Kubernetes", "Terraform"];
