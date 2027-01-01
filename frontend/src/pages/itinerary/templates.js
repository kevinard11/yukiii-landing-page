// Nomor pada biaya mengacu ke urutan kegiatan asli, bukan urutan jam di layar.
export const templates = {
  general: {
    name: "✦ Umum",
    items: [
      ["Persiapan", "08:00", 30, "work"],
      ["Pembukaan", "08:30", 30, "event"],
      ["Kegiatan utama", "09:00", 150, "event"],
      ["Istirahat dan makan siang", "11:30", 60, "food"],
      ["Evaluasi dan penutupan", "12:30", 30, "work"],
    ],
    costs: [
      ["Perlengkapan", 50000, 1],
      ["Dekorasi", 75000, 2],
      ["Sewa alat", 100000, 3],
      ["Konsumsi", 60000, 4],
      ["Dokumentasi", 50000, 5],
    ],
  },
  travel: {
    name: "✈ Perjalanan",
    items: [
      ["Menuju bandara", "05:00", 60, "transport", "Taksi"],
      ["Check-in dan naik pesawat", "06:00", 120, "event"],
      ["Penerbangan", "08:00", 120, "transport", "Pesawat"],
      ["Menuju hotel", "10:30", 45, "transport", "Mobil"],
      ["Makan siang", "12:00", 60, "food"],
    ],
    costs: [
      ["Taksi ke bandara", 150000, 1],
      ["Tol", 25000, 1],
      ["Tiket pesawat", 950000, 3],
      ["Antar ke hotel", 80000, 4],
      ["Makan siang", 60000, 5],
    ],
  },
  campus: {
    name: "◆ Acara kampus",
    items: [
      ["Registrasi peserta", "07:30", 30, "work"],
      ["Pembukaan", "08:00", 30, "event"],
      ["Seminar utama", "08:30", 120, "event"],
      ["Diskusi dan tanya jawab", "10:30", 60, "work"],
      ["Penutupan dan makan siang", "11:30", 60, "food"],
    ],
    costs: [
      ["Kartu peserta", 50000, 1],
      ["Spanduk", 100000, 2],
      ["Honor pembicara", 500000, 3],
      ["Hadiah diskusi", 75000, 4],
      ["Konsumsi peserta", 300000, 5],
    ],
  },
  blank: { name: "＋ Kosong", items: [], costs: [] },
};
export function fromTemplate(key, date, includeCosts) {
  const t = templates[key];
  return {
    items: t.items.map(([title, clock, minutes, category, transport = ""]) => ({
      title,
      clock,
      minutes,
      category,
      transport,
      date,
    })),
    expenses: includeCosts
      ? t.costs.map(([title, cost, activity]) => ({ title, cost, activity, paid: false }))
      : [],
  };
}
