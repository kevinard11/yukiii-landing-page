// Nomor berasal dari daftar Word/HTML. Tanda akhir hanya untuk tampilan dan ekspor.
export function cleanGuest(name) {
  return name
    .trim()
    .replace(/^(?:\(\d+\)|\d+\s*[.)]|\d+\s+)\s*/, "")
    .replace(/[;\s]+$/, "");
}

export function guestLines(rows) {
  return rows
    .map(([name]) => cleanGuest(name))
    .filter(Boolean)
    .map((name) => name + ";");
}

// Satu baris mewakili satu penerima. Koma pada gelar tetap utuh saat ditempel.
export function guestNames(text, csv = false) {
  const lines = text
    .split(/\r\n?|\n/)
    .map((s) => s.trim())
    .filter(Boolean);
  if (!csv || !lines.length || lines.every((line) => /^\d+[.)].*;$/.test(line)))
    return lines.map(cleanGuest).filter(Boolean);
  const delimiter = lines[0].replace(/"(?:[^"]|"")*"/g, "").match(/[;\t,]/)?.[0] || ",";
  const rows = lines.map((line) => {
    const cells = [];
    let field = "",
      quoted = false;
    for (let i = 0; i < line.length; i++) {
      const c = line[i];
      if (c === '"' && quoted && line[i + 1] === '"') {
        field += '"';
        i++;
      } else if (c === '"' && (quoted || !field.trim())) quoted = !quoted;
      else if (!quoted && c === delimiter) {
        cells.push(field.trim());
        field = "";
      } else field += c;
    }
    if (quoted) throw Error("Periksa tanda kutip CSV. Gunakan satu baris per nama.");
    return [...cells, field.trim()];
  });
  let column = rows[0].findIndex((s) => /^(nama(?: lengkap| penerima| undangan)?|name)$/i.test(s));
  if (column < 0) column = rows[0].findIndex((s) => /^(jabatan|instansi)$/i.test(s));
  if (column < 0 && rows.some((row) => row.length > 1))
    throw Error("Untuk CSV beberapa kolom, gunakan judul kolom Nama.");
  return rows
    .slice(column < 0 ? 0 : 1)
    .map((row) => cleanGuest(row[Math.max(0, column)] || ""))
    .filter(Boolean);
}

export function appendGuests(rows, names) {
  const kept = rows.filter(([name]) => name.trim());
  if (!names.length) throw Error("Belum ada nama yang bisa ditambahkan.");
  if (kept.length + names.length > 500) throw Error("Maksimal 500 penerima per daftar saat impor.");
  return [...kept, ...names.map((name) => [name])];
}
