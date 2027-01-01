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
