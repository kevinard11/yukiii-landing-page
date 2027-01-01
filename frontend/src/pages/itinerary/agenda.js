export const categories = {
  transport: ["Transportasi", "#11766d"],
  stay: ["Penginapan", "#7161cc"],
  food: ["Kuliner", "#da7835"],
  visit: ["Wisata", "#3274cf"],
  other: ["Lainnya", "#a64e80"],
};
export const money = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
}).format;
export function dateLabel(date) {
  return new Date(date + "T00:00:00").toLocaleDateString("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}
export function summary(items) {
  const days = new Map(),
    costs = {};
  let total = 0,
    paid = 0,
    done = 0;
  // Indeks asli dipakai saat mengedit, meski tampilan diurutkan berdasarkan waktu.
  const rows = items
    .map((item, index) => ({ ...item, index }))
    .sort((a, b) => (a.date + (a.clock || "24:00")).localeCompare(b.date + (b.clock || "24:00")));
  for (const item of rows) {
    if (!days.has(item.date)) days.set(item.date, []);
    days.get(item.date).push(item);
    total += item.cost;
    if (item.paid) paid += item.cost;
    if (item.done) done++;
    costs[item.category] = (costs[item.category] || 0) + item.cost;
  }
  return { days, rows, total, paid, done, costs, next: rows.find((i) => !i.done) };
}
