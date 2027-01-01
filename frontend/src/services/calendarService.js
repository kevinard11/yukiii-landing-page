import { requestFormData, requestJson } from "./apiClient.js";

import { can } from "../stores/permissions.js";
import { addISODate } from "../utils/calendarDates.js";

// Agenda berasal dari itinerary asli. Mengubah atau menghapus kegiatan tidak menyisakan salinan.
export function tripEvent(row) {
  const start = new Date(row.date + "T" + (row.clock || "00:00"));
  const end = row.clock ? new Date(+start + (row.minutes || 30) * 60000).toISOString() : addISODate(row.date, 1);
  return {
    event_id: "trip-" + row.id + "-" + row.position,
    itinerary: { name: "dashboard-trips", query: { id: row.id, item: row.position } },
    title: (row.pause==="hold"?"Ditunda · ":row.pause==="skip"?"Dilewati · ":row.done ? "✓ " : "✦ ") + row.title + " · " + row.plan,
    tags: ["Itinerary"], color: row.pause==="hold"?"amber":row.pause==="skip"?"slate":"violet", all_day: !row.clock,
    starts_at: row.clock ? start.toISOString() : row.date,
    ends_at: end,
  };
}

async function withTrips(path, from, until) {
  const calendar = requestJson(path + "?" + new URLSearchParams({ from, until }));
  if (!can("trips")) return calendar;
  const range = new URLSearchParams({ from: from.slice(0, 10), until: until.slice(0, 10) });
  const [result, rows] = await Promise.all([calendar, requestJson("/api/trips/agenda?" + range).catch(() => null)]);
  if (!rows) return { ...result, tripError: true };
  result.events.push(...rows.slice(0, 1000).map(tripEvent));
  result.truncated ||= rows.length > 1000;
  return result;
}

const root = "/api/calendar";
const event = (id) => `${root}/events/${id}`;
const files = (id) => `${event(id)}/attachments`;

export const loadAgenda = (from, until) => withTrips(root, from, until);
export const saveEvent = (id, body) => requestJson(id ? event(id) : `${root}/events`, { method: id ? "PUT" : "POST", body });
export const removeEvent = (id) => requestJson(event(id), { method: "DELETE" });
export const listAttachments = (id) => requestJson(files(id));
export const attachmentAccess = (id, fileID) => requestJson(`${files(id)}/${fileID}`);
export const removeAttachment = (id, fileID) => requestJson(`${files(id)}/${fileID}`, { method: "DELETE" });

export function uploadAttachment(id, file) {
  const body = new FormData();
  body.append("file", file);
  return requestFormData(files(id), { method: "POST", body });
}

// Widget memakai izin sendiri dan format agenda yang sama dengan Kalender.
export const loadDashboardAgenda = (from, until) =>
  withTrips("/api/dashboard/calendar", from, until);
