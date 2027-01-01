export const categories = {
  transport: ["Transportasi", "#11766d"],
  stay: ["Penginapan", "#7161cc"],
  food: ["Kuliner", "#da7835"],
  visit: ["Wisata", "#3274cf"],
  event: ["Acara", "#b24f87"],
  work: ["Persiapan", "#4962ae"],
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
// Konversi biaya versi awal saat dibuka. Data baru ditulis hanya saat pengguna menyimpan.
export function expensesFor(items, expenses) {
  const all = [...(expenses || [])];
  items.forEach((i, index) => {
    if (i.cost) all.push({ title: i.title, cost: i.cost, paid: !!i.paid, activity: index + 1 });
  });
  return all;
}
export function removeActivity(plan, index) {
  return {
    ...plan,
    items: plan.items.filter((_, i) => i !== index),
    expenses: plan.expenses.map((e) => ({
      ...e,
      activity: e.activity === index + 1 ? 0 : e.activity > index + 1 ? e.activity - 1 : e.activity,
    })),
  };
}
export const statuses = {
  planned: "Terjadwal",
  done: "Selesai",
  hold: "Ditunda",
  skip: "Dilewati",
};
export function stateOf(item) {
  return item.done ? "done" : item.pause || "planned";
}
export function withStatus(item, state, reason) {
  const pause = state === "hold" || state === "skip" ? state : "";
  return { ...item, done: state === "done", pause, reason: pause ? reason.trim() : "" };
}
export function summary(items, expenses) {
  const days = new Map(),
    costs = {};
  let total = 0,
    paid = 0,
    done = 0,
    hold = 0,
    skip = 0;
  // Indeks asli dipakai saat mengedit, meski tampilan diurutkan berdasarkan waktu.
  const rows = items
    .map((item, index) => ({ ...item, index }))
    .sort((a, b) => (a.date + (a.clock || "24:00")).localeCompare(b.date + (b.clock || "24:00")));
  for (const item of rows) {
    if (!days.has(item.date)) days.set(item.date, []);
    days.get(item.date).push(item);

    if (item.done) done++;
    if (item.pause === "skip") skip++;
    if (item.pause === "hold") hold++;
    item.cost = 0;
    item.paid = true;
  }
  const byIndex = new Map(rows.map((i) => [i.index + 1, i]));
  for (const e of expensesFor(items, expenses)) {
    const activity = byIndex.get(e.activity);
    if (activity) {
      activity.cost += e.cost;
      activity.paid &&= e.paid;
    }
    const category = activity?.category || "other";
    costs[category] = (costs[category] || 0) + e.cost;
    total += e.cost;
    if (e.paid) paid += e.cost;
  }
  return {
    days,
    rows,
    total,
    paid,
    done,
    hold,
    skip,
    planned: rows.length - done - hold - skip,
    costs,
    next: rows.find((i) => !i.done && !i.pause),
  };
}

// Gunakan tanggal lokal pembuat file. Baris lama tidak memiliki waktu pembuatan.
export function fileName(title, createdAt, today = new Date()) {
  const date = createdAt ? new Date(createdAt) : today;
  const stamp = [
    date.getFullYear(),
    String(date.getMonth() + 1).padStart(2, "0"),
    String(date.getDate()).padStart(2, "0"),
  ].join("-");
  const safe = Array.from(
    title
      .normalize("NFC")
      .replace(/[<>:"/\\|?*]/g, " ")
      .replace(/\p{Cc}/gu, " ")
      .replace(/\s+/g, " ")
      .trim(),
  )
    .slice(0, 55)
    .join("")
    .replace(/[. ]+$/, "");
  return (
    "Itinerary-" + (createdAt ? "" : "diunduh-") + stamp + "-" + (safe || "Tanpa nama") + ".xlsx"
  );
}

export function percentage(n, total) {
  if (!total) return "—";
  if (n > 0 && n * 100 < total) return "<1%";
  if (n > total * 999) return ">99.900%";
  return Math.floor((n * 100) / total).toLocaleString("id-ID") + "%";
}

// Kelompokkan dari relasi kegiatan agar perubahan tanggal langsung memindahkan biaya.
// Pertahankan indeks asli untuk aksi edit dan bayar di daftar yang sudah difilter.
export function dailyView(stats, expenses, selected, billing) {
  const days = [...stats.days.keys()];
  if (billing && expenses.some((e) => !e.activity)) days.push("general");
  const date = selected === "all" || days.includes(selected) ? selected : days[0];
  const items = date === "all" ? stats.rows : stats.days.get(date) || [];
  const bills = [];
  let cost = 0,
    paid = 0;
  const lookup = new Map(items.map((i) => [i.index + 1, i]));
  expenses.forEach((expense, index) => {
    const item = lookup.get(expense.activity);
    if (!item && !((date === "general" || date === "all") && !expense.activity)) return;
    bills.push({ ...expense, index, item });
    cost += expense.cost;
    if (expense.paid) paid += expense.cost;
  });
  if (date === "all") {
    const order = new Map(items.map((item, n) => [item.index + 1, n]));
    bills.sort((a, b) => (order.get(a.activity) ?? Infinity) - (order.get(b.activity) ?? Infinity));
  }
  return { days, date, items, bills, cost, paid, done: items.filter((i) => i.done).length };
}
