// Klien lama tetap menampilkan tabel. Pertahankan juga tabel asli bila
// isi hasil suntingan terlalu panjang untuk dimuat dalam diagram.
export function isTopologyTable(rows) {
  if (!Array.isArray(rows) || rows.length < 2 || rows.length > 21) return false;
  const [title, link, target] = rows[0];
  return typeof title === "string" && title.startsWith("Topologi · ") && link === "Koneksi" && target === "Tujuan"
    && rows.every(row => row.length === 3 && row.every(cell => typeof cell === "string" && cell.length > 0 && cell.length <= 25));
}
