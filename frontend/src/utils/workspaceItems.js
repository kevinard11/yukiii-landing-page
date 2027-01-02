import { calendarDateKey } from "./calendarDates.js";
import { calendarEventLocation, pageDetailLocation, todoDetailLocation } from "./workspaceLinks.js";

// Gunakan tujuan yang sama untuk kartu dashboard dan hasil pencarian.
export const sources = {
  calendar: ["Kalender", "◷"],
  activities: ["Agenda Itinerary", "◇"],
  documents: ["Draft Dokumen", "▧"],
  resolutions: ["Resolusi", "◎"],
  trips: ["Itinerary", "↝"],
  snippets: ["Snippets", "</>"],
  todos: ["To-Do", "✓"],
  pages: ["Pages", "▤"],
};

export function workspaceLocation({ feature, id, position, moment }) {
  const key = String(id);
  switch (feature) {
    case "calendar": return calendarEventLocation(id, calendarDateKey(new Date(moment)));
    case "trips": return { name: "dashboard-trips", query: { id: key } };
    case "activities": return { name: "dashboard-trips", query: { id: key, item: String(position) } };
    case "documents": return { name: "dashboard-documents", query: { draftId: key } };
    case "resolutions": return { name: "dashboard-resolutions", query: { year: key, goal: String(position) } };
    case "snippets": return { name: "dashboard-snippets", query: { snippetId: key } };
    case "todos": return todoDetailLocation(id);
    case "pages": return pageDetailLocation(id);
  }
}

export function workspaceDetail({ feature, id, moment, detail }) {
  let label = feature === "resolutions" ? id : "";
  if (moment) {
    const [date, clock] = moment.split(" ");
    const local = date.includes("T") ? new Date(date) : new Date(date + "T00:00");
    const time = feature === "calendar" ? { hour: "2-digit", minute: "2-digit" } : {};
    label = local.toLocaleString("id-ID", { day: "numeric", month: "short", year: "numeric", ...time });
    if (clock) label += " " + clock;
    if (feature === "documents") label = "Diedit " + label;
  }
  return [label, detail].filter(Boolean).join(" · ");
}
