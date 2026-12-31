// Urutan area disimpan sebagai indeks di database. Tambahkan area baru di akhir.
export const areas = [
  ["Kesehatan", "♥", "#df436b"], ["Belajar", "✦", "#7356d9"],
  ["Karier", "↗", "#276bd4"], ["Keuangan", "◈", "#07857d"],
  ["Relasi", "∞", "#c5499e"], ["Spiritual", "☾", "#595ac8"],
  ["Hobi", "♫", "#c46515"], ["Kontribusi", "☀", "#388544"],
];

// Selisih pertama menjadi acuan sampai pengguna mengganti sasaran.
export function goalFromDraft(draft, previous) {
  const start = previous?.target === draft.target ? previous.start ?? 0 : draft.done;
  return { ...draft, start };
}

// Misi lama dimulai dari nol. Melewati sasaran tidak memberi XP tambahan.
export function progress({start = 0, done, target}) {
  const ratio = (done - start) / (target - start);
  if (ratio >= 1) return 100;
  return Math.max(0, Math.min(99, Math.floor(100 * ratio + 1e-8)));
}

export function nextValue({start = 0, done, target}) {
  const remaining = target - done;
  const step = Math.sign(target - start) * Math.min(1, Math.abs(remaining));
  return Number((done + step).toFixed(2));
}

export function stats(goals) {
  const xp = goals.reduce((total, g) => total + progress(g), 0);
  const level = Math.floor(xp / 100);
  return { xp, level: level + 1, rank: "EDCBAS"[Math.min(5, level)],
    progress: goals.length ? Math.floor(xp / goals.length) : 0,
    complete: goals.filter(g => progress(g) === 100).length };
}
