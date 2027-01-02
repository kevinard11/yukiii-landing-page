import { expect, it } from "vitest";
import { workspaceLocation, workspaceDetail } from "../src/utils/workspaceItems.js";
import { calendarDateKey } from "../src/utils/calendarDates.js";

it("membedakan itinerary dan agenda di dalamnya", () => {
  const item = { id: 7, feature: "trips", moment: "2027-03-05" };
  expect(workspaceLocation(item).query).toEqual({ id: "7" });
  const agenda = { ...item, feature: "activities", position: 3, moment: "2027-03-05 15:45" };
  expect(workspaceLocation(agenda).query).toEqual({ id: "7", item: "3" });
  expect(workspaceDetail(agenda)).toContain("15:45");
});

it("membuka tanggal kalender sesuai zona waktu perangkat", () => {
  const moment = "2027-01-01T23:30:00Z";
  expect(workspaceLocation({ feature: "calendar", id: 35, moment }).query)
    .toEqual({ date: calendarDateKey(new Date(moment)), eventId: "35" });
});

it("menautkan hasil berdasarkan identitas tanpa menyertakan isi pribadi di URL", () => {
  const item = { id: 2027, position: 2, title: "Pribadi" };
  for (const [feature, query] of Object.entries({
    documents: { draftId: "2027" }, snippets: { snippetId: "2027" },
    resolutions: { year: "2027", goal: "2" }, todos: { todoId: "2027" }, pages: { pageId: "2027" },
  })) expect(workspaceLocation({ ...item, feature }).query).toEqual(query);
});
