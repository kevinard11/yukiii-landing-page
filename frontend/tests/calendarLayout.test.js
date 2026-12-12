import assert from "node:assert/strict";
import { test } from "vitest";
import { calendarAgendaItems, layoutTimedCalendarItems } from "../src/utils/calendarLayout.js";

const at = hour => Date.UTC(2026, 11, 8, hour);
const event = (title, start, end, extra = {}) => ({
  title, starts_at: new Date(at(start)).toISOString(), ends_at: new Date(at(end)).toISOString(), ...extra,
});
const layout = items => Object.fromEntries(layoutTimedCalendarItems(items, at(0), at(24)).map(({ item, style }) => [item.title, style]));

test("daily layout preserves duration and reuses lanes for back-to-back events", () => {
  const { Main, Earlier, Next, Separate } = layout([
    event("Next", 9, 10), event("Earlier", 8, 9), event("Main", 8, 10), event("Separate", 10, 11),
  ]);
  assert.equal(Main.top, `${100 / 3}%`);
  assert.equal(Main.height, `${100 / 12}%`);
  assert.equal(Main.width, "50%");
  assert.equal(Earlier.left, "50%");
  assert.equal(Next.left, "50%");
  assert.equal(Separate.width, "100%");
});

test("daily layout clips overnight events and excludes all-day events", () => {
  const rows = layout([event("Night", -2, 2), event("All day", 0, 24, { all_day: true })]);
  assert.deepEqual(Object.keys(rows), ["Night"]);
  assert.equal(rows.Night.top, "0%");
  assert.equal(rows.Night.height, `${100 / 12}%`);
});

test("monthly and widget items list all-day entries first, then by start time", () => {
  const entries = calendarAgendaItems([event("Evening", 17, 19), event("All day", 0, 24, { all_day: true }), event("Morning", 8, 10)], [
    { title: "Deadline", todo_id: 1, due_at: new Date(at(12)).toISOString() },
  ]);
  assert.deepEqual(entries.map(item => item.title), ["All day", "Morning", "Deadline", "Evening"]);
});
