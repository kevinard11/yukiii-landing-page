// ID dipakai di tautan Home dan pemilih simulasi agar keduanya selalu sesuai.
export const workspaceDemos = [
  {
    id: "itinerary", title: "Itinerary", symbol: "↝", tone: "mint",
    description: "Susun agenda per hari, pantau biaya, dan lihat urutan lokasi di peta. Hubungkan ke Kalender atau unduh sebagai Excel.",
    icon: "M3 5l6-2 6 2 6-2v16l-6 2-6-2-6 2ZM9 3v16m6-14v16",
  },
  {
    id: "resolusi", title: "Resolusi", symbol: "◎", tone: "lilac",
    description: "Pantau target tahunan, kaitkan kegiatan dengan Kalender dan Pages, lalu simpan pesan untuk diri sendiri di Kapsul Waktu.",
    icon: "M21 12a9 9 0 1 1-9-9M17 12a5 5 0 1 1-5-5m0 5L21 3m-5 0h5v5",
  },
  {
    id: "ujian", title: "Ujian Soal", symbol: "✎", tone: "blue",
    description: "Kerjakan ujian yang ditugaskan dan lihat hasilnya. Admin mengatur bank soal serta peserta.",
    icon: "M5 3h14v18H5ZM9 8h6M9 12h6m-6 4 2 2 4-4",
  },
];
export const featureDemos = [
  {
    id: "todo", title: "To-Do", description: "Pecah pekerjaan menjadi tugas kecil dan tandai yang sudah selesai.",
    icon: "M9 5h11v16H4V5h5M9 3h6v4H9ZM8 14l3 3 5-6",
  },
  ...workspaceDemos,
  {
    id: "pages", title: "Pages", description: "Tuangkan ide, catatan rapat, dan referensi dalam satu halaman.",
    icon: "M5 3h9l5 5v13H5ZM14 3v6h5M9 13h6M9 17h4",
  },
  {
    id: "album", title: "Album", description: "Kumpulkan foto dan lihat kembali momen pilihan Anda.",
    icon: "M3 4h18v16H3ZM3 17l6-6 5 5 3-3 4 4M17 8a1.5 1.5 0 1 1-3 0 1.5 1.5 0 1 1 3 0",
  },
  {
    id: "calendar", title: "Kalender", description: "Atur tanggal dan jam kegiatan agar agenda mudah dipantau.",
    icon: "M4 5h16v16H4ZM8 3v4m8-4v4M4 10h16M8 15l3 3 5-5",
  },
  {
    id: "snippet", title: "Snippet", description: "Simpan potongan kode dan salin kembali saat dibutuhkan.",
    icon: "m7 7-5 5 5 5m10-10 5 5-5 5M14 4l-4 16",
  },
  {
    id: "dashboard", title: "Dashboard", description: "Lihat progres tugas, catatan, dan agenda dalam satu ringkasan.",
    icon: "M3 3h7v10H3ZM14 3h7v6h-7ZM3 17h7v4H3ZM14 13h7v8h-7Z",
  },
];
