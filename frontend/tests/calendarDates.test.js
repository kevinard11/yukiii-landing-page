import { test } from "vitest";
import assert from "node:assert/strict";
import { addISODate, calendarDateKey, calendarHours, calendarItemOnDay, calendarLocalBoundary, monthGrid, shiftCalendarDay } from "../src/utils/calendarDates.js";

test("bulan menampilkan enam minggu utuh dari Senin", () => {
  const grid = monthGrid(new Date(2026, 11, 7));
  assert.equal(grid.length, 42);
  assert.equal(calendarDateKey(grid[0]), "2026-11-30");
  assert.equal(calendarDateKey(grid.at(-1)), "2027-01-10");
});

test("acara seharian dan acara berjam menghormati batas akhir eksklusif", () => {
  const day = new Date(2026, 11, 7);
  const next = shiftCalendarDay(day, 1);
  const allDay = { all_day: true, starts_at: "2026-12-07T00:00:00Z", ends_at: "2026-12-08T00:00:00Z" };
  const timed = { starts_at: new Date(day.getTime() - 3600000).toISOString(), ends_at: next.toISOString() };
  const task = { kind: "task", starts_at: next.toISOString(), ends_at: next.toISOString() };
  assert.ok(calendarItemOnDay(allDay, day));
  assert.ok(!calendarItemOnDay(allDay, next));
  assert.ok(calendarItemOnDay(timed, day));
  assert.ok(!calendarItemOnDay(timed, next));
  assert.ok(!calendarItemOnDay(task, day));
  assert.ok(calendarItemOnDay(task, next));
  assert.equal(addISODate("2026-12-31", 1), "2027-01-01");
});

test("agenda menangani perubahan DST dan tetap memakai batas hari lokal", () => {
  const previous = process.env.TZ;
  process.env.TZ = "America/New_York";
  try {
    const spring = new Date(2026, 2, 8);
    const fall = new Date(2026, 10, 1);
    assert.equal(calendarHours(spring).length, 23);
    assert.equal(calendarHours(fall).length, 25);
    assert.equal(calendarLocalBoundary(spring), "2026-03-08T00:00:00-05:00");
    assert.equal(calendarLocalBoundary(shiftCalendarDay(spring, 1)), "2026-03-09T00:00:00-04:00");

    process.env.TZ = "America/Sao_Paulo";
    const skippedMidnight = new Date(2018, 10, 4);
    assert.equal(Date.parse(calendarLocalBoundary(skippedMidnight)), skippedMidnight.getTime());
    assert.equal(calendarLocalBoundary(skippedMidnight), "2018-11-04T00:00:00-03:00");
  } finally {
    if (previous === undefined) delete process.env.TZ;
    else process.env.TZ = previous;
  }
});
