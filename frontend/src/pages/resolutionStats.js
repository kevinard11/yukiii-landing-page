// Urutan area disimpan sebagai indeks di database. Tambahkan area baru di akhir.
export const areas = [
  ["Kesehatan", "♥", "#df436b"], ["Belajar", "✦", "#7356d9"],
  ["Karier", "↗", "#276bd4"], ["Keuangan", "◈", "#07857d"],
  ["Relasi", "∞", "#c5499e"], ["Spiritual", "☾", "#595ac8"],
  ["Hobi", "♫", "#c46515"], ["Kontribusi", "☀", "#388544"],
];

export function stats(goals) {
  const xp = goals.reduce((total, g) => total + Math.floor(100 * g.done / g.target), 0);
  const level = Math.floor(xp / 100);
  return { xp, level: level + 1, rank: "EDCBAS"[Math.min(5, level)],
    progress: goals.length ? Math.floor(xp / goals.length) : 0,
    complete: goals.filter(g => g.done === g.target).length };
}
