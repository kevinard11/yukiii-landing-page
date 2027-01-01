import { it, expect } from "vitest";
import { summary } from "../src/pages/itinerary/agenda.js";
it("mengurutkan kegiatan tanpa mengubah posisi data untuk edit", () => {
  const a = { date: "2027-01-04", category: "visit", cost: 100 };
  const s = summary([a, { ...a, clock: "11:00" }, { ...a, date: "2027-01-03", done: true }]);
  expect(s.rows.map((i) => i.index)).toEqual([2, 1, 0]);
  expect(s.days.size).toBe(2);
  expect(s.next.index).toBe(1);
});
it("memisahkan pembayaran dari penyelesaian kegiatan", () => {
  const s = summary([
    { category: "stay", cost: 300, paid: true },
    { category: "food", cost: 120, done: true },
    { category: "stay", cost: 20 },
  ]);
  expect(s).toMatchObject({ paid: 300, total: 440, done: 1, costs: { stay: 320, food: 120 } });
  expect(summary([]).total).toBe(0);
});

import { fromTemplate } from "../src/pages/itinerary/templates.js";
import { removeActivity } from "../src/pages/itinerary/agenda.js";
import { tripEvent } from "../src/services/calendarService.js";

it("menyiapkan lima kegiatan dan biaya opsional", () => {
  for (const key of ["general", "travel", "campus"]) {
    const p = fromTemplate(key, "2027-05-01", true);
    expect(p.items).toHaveLength(5);
    expect(p.expenses).toHaveLength(5);
    expect(fromTemplate(key, "2027-05-01", false).expenses).toEqual([]);
  }
});
it("menjaga pengeluaran saat kegiatan dihapus dan menggeser relasi lain", () => {
  const p = fromTemplate("travel", "2027-01-01", true);
  const before = summary(p.items, p.expenses);
  expect(before.rows[0].cost).toBe(175000);
  const next = removeActivity(p, 0);
  expect(next.expenses.map((e) => e.activity)).toEqual([0, 0, 2, 3, 4]);
  expect(summary(next.items, next.expenses).total).toBe(before.total);
});
it("membentuk agenda seharian dan lintas malam", () => {
  const a = { date: "2027-01-01", title: "Tes", plan: "Kampus", position: 1, id: 5 };
  expect(tripEvent(a).ends_at).toBe("2027-01-02");
  const timed = tripEvent({ ...a, clock: "23:30", minutes: 90 });
  expect(new Date(timed.ends_at).getHours()).toBe(1);
  expect(timed.itinerary.query).toEqual({ id: 5, item: 1 });
});

import { fileName } from "../src/pages/itinerary/agenda.js";
it("menamai Excel menurut waktu pembuatan, membersihkan karakter dan menandai data lama", () => {
  const date = new Date(2027, 0, 2, 12);
  expect(fileName("Seminar / Kampus: A", date)).toBe("Itinerary-2027-01-02-Seminar Kampus A.xlsx");
  expect(fileName("Festival", null, date)).toBe("Itinerary-diunduh-2027-01-02-Festival.xlsx");
});

import { breakdown } from "../src/pages/itinerary/breakdown.js";
it("merangkum kegiatan berdasarkan tanggal dan menjaga urutan jam", () => {
  const items = [
    { title: "B", date: "2027-01-02" },
    { title: "A", date: "2027-01-01", done: true },
    { title: "C", date: "2027-01-02", clock: "08:00", done: true },
  ];
  const { rows, peak } = breakdown(summary(items), [], "agenda");
  expect(rows.map((r) => [r.total, r.complete])).toEqual([
    [1, 1],
    [2, 1],
  ]);
  expect(rows[1].entries[0].name).toBe("08:00 · C");
  expect(peak).toBe(2);
});
it("menjaga total tiap grafik saat satu kegiatan dibayar sebagian dan ada biaya umum", () => {
  const p = fromTemplate("travel", "2027-04-02", true);
  p.items[0].done = true;
  p.items[0].date = "2027-04-03";
  p.expenses[0].paid = true;
  p.expenses.push({ title: "Parkir", cost: 5000, activity: 0, paid: false });
  const stats = summary(p.items, p.expenses);
  for (const mode of ["category", "date", "activity"]) {
    const { rows } = breakdown(stats, p.expenses, mode);
    expect(rows.reduce((n, r) => n + r.total, 0)).toBe(stats.total);
    expect(rows.reduce((n, r) => n + r.complete, 0)).toBe(150000);
    expect(rows.find((r) => r.key === "general").total).toBe(5000);
  }
  expect(breakdown(stats, p.expenses, "date").rows[1]).toMatchObject({
    key: "2027-04-03",
    total: 175000,
    complete: 150000,
  });
  expect(breakdown(summary([]), [], "date")).toEqual({ peak: 1, rows: [] });
});

import { withStatus, stateOf } from "../src/pages/itinerary/agenda.js";
it("melewati agenda tertunda dan dilewati tanpa mengubah biaya atau memberi XP", () => {
  const p = fromTemplate("travel", "2027-01-02", true);
  const before = summary(p.items, p.expenses);
  p.items[0] = withStatus(p.items[0], "skip", " Hujan ");
  p.items[1] = withStatus(p.items[1], "hold", "");
  const s = summary(p.items, p.expenses);
  expect(s).toMatchObject({
    skip: 1,
    hold: 1,
    planned: 3,
    done: 0,
    total: before.total,
    next: { index: 2 },
  });
  expect(breakdown(s, p.expenses, "agenda").rows[0]).toMatchObject({
    hold: 1,
    skip: 1,
    complete: 0,
    total: 5,
  });
  expect(p.items[0].reason).toBe("Hujan");
  expect(tripEvent(p.items[0]).title).toContain("Dilewati");
  expect(tripEvent(p.items[1]).title).toContain("Ditunda");
  expect(withStatus(p.items[0], "planned", "Hujan")).toMatchObject({
    pause: "",
    reason: "",
    done: false,
  });
  expect(stateOf(withStatus(p.items[1], "done"))).toBe("done");
  expect(summary(p.items.slice(0, 2)).next).toBeUndefined();
});

import { composition } from "../src/pages/itinerary/breakdown.js";
it("memisahkan durasi kegiatan selesai dari jumlah agenda dan biaya", () => {
  const p = fromTemplate("travel", "2027-01-02", true);
  p.items[0].done = true;
  p.items[1].done = true;
  p.items[1].minutes = 0;
  p.items[2].pause = "hold";
  const stats = summary(p.items, p.expenses);
  expect(composition(stats, "count").total).toBe(5);
  expect(composition(stats, "duration")).toEqual({ rows: [["transport", 60]], total: 60 });
  expect(composition(stats, "cost").total).toBe(stats.total);
  expect(composition(summary([]), "duration")).toEqual({ rows: [], total: 0 });
});

import { dailyView } from "../src/pages/itinerary/agenda.js";
it("mempertahankan indeks dan total biaya per hari saat agenda diurutkan atau dipindah", () => {
  const plan = fromTemplate("travel", "2027-04-02", true);
  plan.items[0].date = "2027-04-03";
  plan.items[0].done = true;
  plan.expenses[0].paid = true;
  plan.expenses.push({ title: "Parkir", cost: 5000, activity: 0 });
  const stats = summary(plan.items, plan.expenses);
  const day = dailyView(stats, plan.expenses, "2027-04-03", true);
  expect(day).toMatchObject({
    done: 1,
    cost: 175000,
    paid: 150000,
    days: ["2027-04-02", "2027-04-03", "general"],
  });
  expect(day.bills.map((b) => b.index)).toEqual([0, 1]);
  expect(day.items[0].index).toBe(0);
  expect(dailyView(stats, plan.expenses, "general", true).cost).toBe(5000);
  expect(dailyView(stats, plan.expenses, "general", false).date).toBe("2027-04-02");
  expect(
    day.days.reduce((sum, key) => sum + dailyView(stats, plan.expenses, key, true).cost, 0),
  ).toBe(stats.total);
});
it("menangani itinerary kosong dan biaya umum tanpa agenda", () => {
  const empty = summary([]);
  expect(dailyView(empty, [], "", false).items).toEqual([]);
  expect(dailyView(empty, [{ cost: 5000, activity: 0 }], "", true).date).toBe("general");
});

import { coordinates } from "../src/pages/itinerary/location.js";
it("menyatukan semua tanggal sesuai urutan agenda, lalu biaya umum", () => {
  const p = fromTemplate("travel", "2027-04-02", true);
  p.items[0].date = "2027-04-03";
  p.expenses.push({ activity: 0, title: "Parkir", cost: 3000 });
  const stats = summary(p.items, p.expenses);
  const all = dailyView(stats, p.expenses, "all", true);
  expect(all.cost).toBe(stats.total);
  expect(all.items.at(-1).index).toBe(0);
  expect(all.bills.slice(-3).map((e) => e.index)).toEqual([0, 1, p.expenses.length - 1]);
});
it("membaca titik lokasi dan menolak URL tanpa koordinat tujuan", () => {
  for (const value of [
    "-6, 107",
    "https://maps.google.com/?q=-6%2C107",
    "https://google.com/maps/@1,2,3z/data=!3d-6!4d107",
  ])
    expect(coordinates(value)).toEqual({ lat: -6, lng: 107 });
  for (const value of ["-91,10", "1,181", "https://maps.app.goo.gl/abc", "1,", ""])
    expect(coordinates(value)).toBeNull();
});

import { knownPlaces } from "../src/pages/itinerary/location.js";
it("mencari titik itinerary dengan nama dan judul tanpa duplikat", () => {
  const point = { lat: -6.17, lng: 106.82 };
  const item = { point, title: "Makan siang", place: "Gambir" };
  expect(knownPlaces([item, item, { title: "Gambir" }], "GAMBIR siang")).toEqual([
    { name: "Gambir", address: "Makan siang", point },
  ]);
  expect(knownPlaces([item], "Solo")).toEqual([]);
});
