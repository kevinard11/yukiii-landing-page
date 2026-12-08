// Tautan lintas fitur membawa ID resource agar halaman tujuan membuka detail yang sama.
export function todoDetailLocation(id) {
  return { name: "dashboard-todo", query: { todoId: String(id) } };
}

export function pageDetailLocation(id) {
  return { name: "dashboard-pages", query: { pageId: String(id) } };
}

// Tanggal adalah hari yang dipilih pada widget, termasuk untuk acara lintas hari.
export function calendarEventLocation(id, date) {
  return { name: "dashboard-calendar", query: { date, eventId: String(id) } };
}

export function workspaceItemID(value) {
  if (typeof value !== "string" || !/^[1-9]\d*$/.test(value)) return null;
  const id = Number(value);
  return Number.isSafeInteger(id) ? id : null;
}
