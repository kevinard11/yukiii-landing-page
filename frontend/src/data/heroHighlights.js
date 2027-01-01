// Contoh penggunaan fitur dengan data ilustratif, tanpa membaca data akun.
import { workspaceDemos } from "./featureDemos.js";

const demo = id => workspaceDemos.find(item => item.id === id);

export const newHighlights = [
  {
    eyebrow: "Coba tanpa login · Itinerary",
    title: "Dari perjalanan ke bandara sampai biaya makan siang.",
    description: demo("itinerary").description,
    action: "Coba Itinerary", route: "/try-features?demo=itinerary",
    tone: "blue", icon: demo("itinerary").icon, visualTitle: "Satu hari perjalanan",
    steps: [["05.00", "Berangkat ke bandara"], ["08.00", "Naik pesawat"], ["12.00", "Makan siang dan cek sisa anggaran"]],
  },
  {
    eyebrow: "Resolusi · Kapsul Waktu",
    title: "Satu buku sebulan, dua belas buku setahun.",
    description: "Catat buku yang selesai dibaca. Lalu tulis pesan untuk diri sendiri dan segel di Kapsul Waktu.",
    action: "Coba Resolusi", route: "/try-features?demo=resolusi",
    tone: "lavender", icon: demo("resolusi").icon, visualTitle: "Misi membaca",
    steps: [
      ["Target", "Baca 12 buku tahun ini"],
      ["Progres", "4 buku selesai, tinggal 8 lagi"],
      ["Kapsul Waktu", "Buka pesan di akhir tahun"],
    ],
  },
  {
    eyebrow: "Coba tanpa login · Ujian Soal",
    title: "Seberapa baik kamu mengenal jaringan?",
    description: "Coba satu soal tentang jaringan komputer dan lihat penjelasannya. Setelah masuk, kamu bisa mengikuti ujian yang ditugaskan.",
    action: "Coba soal", route: "/try-features?demo=ujian",
    tone: "blue", icon: demo("ujian").icon, visualTitle: "Latihan jaringan",
    steps: [
      ["Baca", "Kenali fungsi perangkat jaringan"],
      ["Pilih", "Hub, router, atau repeater?"],
      ["Periksa", "Lihat hasil dan coba lagi"],
    ],
  },
  {
    eyebrow: "Playground · Watermark TTE",
    title: "Satu tanda tangan untuk satu dokumen.",
    description: "Tambahkan nama dokumen dan tanggal di atas tanda tanganmu. Gambar diproses di browser tanpa dikirim ke server.",
    action: "Buat watermark", route: "/playground/watermark-tte",
    tone: "peach", icon: "M4 16 16 4l4 4L8 20H4Zm9-9 4 4m-5 9h9", visualTitle: "Watermark TTE",
    steps: [
      ["Siapkan", "Pilih file atau tanda tangani di layar"],
      ["Atur", "Geser tulisan di atas tanda tangan"],
      ["Unduh", "Pilih PNG, JPG, atau JPEG"],
    ],
  },
];

export const heroHighlights = [
  {
    eyebrow: "Sorotan fitur · Dashboard",
    title: "Mulai dari tugas yang paling dekat tenggatnya.",
    description: "Cek tugas yang perlu perhatian, agenda hari ini, dan catatan terakhir dari Dashboard.",
    action: "Buka Dashboard",
    route: "/dashboard",
    tone: "lavender",
    icon: "M3 3h7v10H3ZM14 3h7v6h-7ZM3 17h7v4H3ZM14 13h7v8h-7Z",
    visualTitle: "Pagi di ruang kerja",
    steps: [
      ["To-Do", "Periksa revisi yang jatuh tempo hari ini"],
      ["Kalender", "Cek jadwal presentasi tim"],
      ["Pages", "Buka kembali catatan rapat terakhir"],
    ],
  },
  {
    eyebrow: "Sorotan fitur · Kalender",
    title: "Beri waktu untuk setiap rencana.",
    description: "Pilih hari, atur jam mulai dan selesai, lalu lihat agenda yang sudah kamu buat di Kalender.",
    action: "Buka Kalender",
    route: "/dashboard/calendar",
    tone: "blue",
    icon: "M4 5h16v16H4ZM8 3v4m8-4v4M4 10h16M8 15l3 3 5-5",
    visualTitle: "Agenda hari ini",
    steps: [
      ["08.30", "Susun rencana mingguan"],
      ["13.00", "Diskusi desain dengan tim"],
      ["16.30", "Tinjau hasil pekerjaan"],
    ],
  },
  {
    eyebrow: "Sorotan fitur · Snippet",
    title: "Kode favorit, siap disalin lagi.",
    description: "Simpan potongan kode, beri tanda bintang, lalu temukan kembali lewat pencarian atau filter bahasa.",
    action: "Buka Snippet",
    route: "/dashboard/snippets",
    tone: "peach",
    icon: "m7 7-5 5 5 5m10-10 5 5-5 5M14 4l-4 16",
    visualTitle: "Koleksi kode pribadi",
    steps: [
      ["Simpan", "Beri judul dan pilih bahasa Python"],
      ["Favorit", "Tandai kode yang sering dipakai"],
      ["Salin", "Buka Favorit saya dan salin kodenya"],
    ],
  },
  {
    eyebrow: "Playground · Capsah",
    title: "Siapa yang lebih dulu menghabiskan kartu?",
    description: "Susun kombinasi dari beberapa dek, tantang bot atau buat ruang untuk bermain bersama teman.",
    action: "Main Capsah",
    route: "/playground/capsah",
    tone: "blue",
    icon: "M6 3h12v18H6ZM12 7l4 5-4 5-4-5Z",
    visualTitle: "Mulai satu ronde",
    steps: [
      ["Pilih", "Bot, satu perangkat, atau ruang grup"],
      ["Atur", "Pilih 2–10 pemain dan 1–3 dek"],
      ["Main", "Kalahkan kombinasi di meja atau lewat"],
    ],
  },
  {
    eyebrow: "Playground · Minesweeper",
    title: "Satu ronde pendek di sela kesibukan.",
    description: "Langsung main tanpa login. Masuk dengan akun untuk menyimpan progres dan mencatat hasil di papan peringkat.",
    action: "Main sekarang",
    route: "/playground/minesweeper",
    tone: "blue",
    icon: "M7 6h10q3 0 4 6l1 5q0 4-4 1l-3-3H9l-3 3q-4 3-4-1l1-5q1-6 4-6ZM6 11h4m-2-2v4m7-1h.1M18 10h.1",
    visualTitle: "Cara bermain",
    steps: [
      ["Buka", "Pilih petak dan baca angka petunjuk"],
      ["Tandai", "Pasang bendera di lokasi ranjau"],
      ["Perluas", "Klik angka saat bendera sudah sesuai"],
    ],
  },
];
