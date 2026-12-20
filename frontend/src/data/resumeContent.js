// Isi CV dipisahkan dari komponen agar detail pengalaman dapat diperbarui dengan mudah.
export const resumeContent = {
  summary:
    "Backend engineer dengan pengalaman profesional membangun layanan menggunakan Java, Spring, dan Tibco untuk kebutuhan teknologi finansial, perbankan, serta asuransi. Memiliki latar belakang teknik elektro dan informatika, serta pengalaman tambahan di bidang kontrol, Python, dan analisis sistem.",
  skills: [
    { name: "Java", icon: "coffee" },
    { name: "Spring Framework", icon: "leaf" },
    { name: "Spring Boot", icon: "power" },
    { name: "Tibco", icon: "network" },
    { name: "RESTful API", icon: "exchange" },
    { name: "Microservices", icon: "cubes" },
    { name: "MySQL", icon: "database" },
    { name: "Python", icon: "python" },
    { name: "Backend development", icon: "server" },
  ],
  education: [
    {
      icon: "laptop",
      degree: "Magister of Informatics",
      institution: "Institut Teknologi Bandung (ITB)",
      period: "2023 — 2025",
      gpa: "3.86",
    },
    {
      icon: "bolt",
      degree: "Bachelor of Electrical Engineering",
      institution: "Sriwijaya University",
      period: "2015 — 2019",
      gpa: "3.45",
    },
  ],
  // Urutan pengalaman dipertahankan sesuai urutan yang diberikan Kevin.
  experience: [
    {
      icon: "flask",
      role: "Laboratory Assistant",
      company: "Control & Computer Laboratory, UNSRI",
      duration: "",
      points: [
        "Membantu kepala laboratorium menyiapkan materi dan tugas untuk modul control engineering dalam kurikulum laboratorium.",
      ],
    },
    {
      icon: "gauge",
      role: "Control Engineer Intern",
      company: "PT. Pupuk Sriwidjaja",
      duration: "2 months",
      points: [
        "Memelihara komponen yang digunakan dalam proses produksi, seperti valve, sensor, dan pipe.",
        "Memeriksa fungsi sensor berdasarkan beberapa parameter, termasuk temperatur dan vibrasi.",
      ],
    },
    {
      icon: "coffee",
      role: "Java Backend Engineer",
      company: "DANA Indonesia",
      duration: "3 months",
      points: [
        "Mengikuti pelatihan backend Java bersama mentor G2Lab Academy selama 1,5 bulan dan mentor DANA Indonesia selama 1,5 bulan.",
        "Membangun aplikasi contoh dengan RESTful API berbasis microservice, database relasional MySQL, dan Spring Framework.",
      ],
    },
    {
      icon: "network",
      role: "Middleware Staff",
      company: "Bank KB Bukopin",
      duration: "12 months",
      points: [
        "Membangun layanan middleware untuk menjembatani sistem client dengan layanan core banking menggunakan Tibco dan Java.",
      ],
    },
    {
      icon: "server",
      role: "Backend Developer",
      company: "PT. Kreigan Sentral Teknologi",
      duration: "6 months",
      points: [
        "Merancang database relasional dan membangun backend service menggunakan Java Spring Boot.",
        "Mengintegrasikan backend dengan frontend, aplikasi Android, dan layanan SAP client.",
      ],
    },
    {
      icon: "chat",
      role: "Jr. Consultant",
      company: "Midas Teknologi",
      duration: "15 months",
      points: [
        "Bekerja pada project client di bidang financial technology.",
        "Membangun backend microservice menggunakan Java.",
      ],
    },
    {
      icon: "chart",
      role: "Sr. Consultant",
      company: "Accord Innovation",
      duration: "18 months",
      points: [
        "Bekerja pada project client di bidang insurance technology.",
        "Membangun aplikasi berdasarkan kebutuhan user dan menyiapkan dokumentasi untuk mendukung project serta manajemen.",
      ],
    },
  ],
  award: {
    title: "2nd Place — Robot Soccer Wheeled Contest",
    organization: "Robot Contest Indonesia",
    year: "2017",
  },
  volunteer: {
    role: "Media & Public Relations Volunteer",
    organization: "INASGOC · Asian Games",
    year: "2018",
  },
};
