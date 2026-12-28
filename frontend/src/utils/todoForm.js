// Ubah tanggal ISO dari API menjadi format tanggal lokal yang diminta input browser.
export function toDateInput(value) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

// API menerima RFC3339; tanggal mulai disimpan di awal hari dan tenggat di akhir hari lokal.
export function dateTimeForAPI(value, endOfDay = false) {
  if (!value) return null;
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day, endOfDay ? 23 : 0, endOfDay ? 59 : 0).toISOString();
}

// Gabungkan Pages terpilih dan URL publik ke bentuk TodoLinkInput yang diterima backend.
export function linksForAPI(form) {
  const urls = form.linksText
    .split("\n")
    .map((url) => url.trim())
    .filter(Boolean)
    .map((url) => ({ type: "url", url }));
  const pageLinks = form.pageIDs.map((pageID) => ({ type: "page", page_id: Number(pageID) }));
  return [...pageLinks, ...urls];
}
