import { requestFormData, requestJson } from "./apiClient.js";

const root = "/api/calendar";
const event = (id) => `${root}/events/${id}`;
const files = (id) => `${event(id)}/attachments`;

export const loadAgenda = (from, until) => requestJson(`${root}?${new URLSearchParams({ from, until })}`);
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
  requestJson(`/api/dashboard/calendar?${new URLSearchParams({ from, until })}`);
