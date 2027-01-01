import { stateOf, categories, dateLabel } from "./agenda.js";

// Jadwal memakai tanggal kegiatan. Biaya umum tidak mempunyai tanggal transaksi.
export function breakdown(stats, expenses, mode) {
  const activities = mode === "agenda";
  const groups = new Map();
  function add(key, label, name, amount, complete, item) {
    if (!groups.has(key))
      groups.set(key, { key, label, total: 0, complete: 0, hold: 0, skip: 0, entries: [] });
    const group = groups.get(key);
    group.entries.push({ name, amount, complete, state: item ? stateOf(item) : null, reason: item?.reason });
    if (item?.pause === "hold") group.hold++;
    if (item?.pause === "skip") group.skip++;
    group.total += amount;
    if (complete) group.complete += amount;
  }
  if (activities) {
    for (const row of stats.rows) {
      add(
        row.date,
        dateLabel(row.date),
        [row.clock, row.title].filter(Boolean).join(" · "),
        1,
        row.done,
        row,
      );
    }
  } else {
    const items = new Map(stats.rows.map((row) => [row.index + 1, row]));
    for (const expense of expenses) {
      if (!expense.cost) continue;
      const item = items.get(expense.activity);
      const name = expense.title;
      if (!item) add("general", "Umum", name, expense.cost, expense.paid);
      else if (mode === "date") add(item.date, dateLabel(item.date), name, expense.cost, expense.paid);
      else if (mode === "activity") add(expense.activity, item.title, name, expense.cost, expense.paid);
      else add(item.category, categories[item.category][0], name, expense.cost, expense.paid);
    }
  }
  const rows = [...groups.values()];
  if (!activities) rows.sort((a, b) => (mode === "date" ? a.key.localeCompare(b.key) : b.total - a.total));
  return { rows, peak: Math.max(1, ...rows.map((row) => row.total)) };
}
