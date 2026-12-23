// Simpan sebagai tabel agar panduan tetap bisa diedit dan dibaca klien lama.
export function isCommandTable(rows) {
  return Array.isArray(rows) && rows.length > 1
    && rows.every(row => Array.isArray(row) && row.length === 2
      && row.every(cell => typeof cell === "string" && cell.trim() && !/[\r\n]/.test(cell)))
    && ["Terminal · Laptop", "Terminal · VPS"].includes(rows[0][0])
    && rows[0][1] === "Perintah";
}
