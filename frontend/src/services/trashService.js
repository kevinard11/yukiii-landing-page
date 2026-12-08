// trashService membungkus endpoint daftar dan pemulihan data To-Do, Pages, dan Kalender.
import { requestJson } from "./apiClient.js";

const PAGE_SIZE = 100;

// fetchAll mengumpulkan seluruh halaman respons agar daftar Trash tidak berhenti di 100 item.
async function fetchAll(path) {
  const items = [];
  let offset = 0;
  let total = Number.POSITIVE_INFINITY;
  while (items.length < total) {
    const result = await requestJson(`${path}?limit=${PAGE_SIZE}&offset=${offset}`);
    const nextItems = Array.isArray(result.items) ? result.items : [];
    items.push(...nextItems);
    total = Number(result.total) || 0;
    if (nextItems.length === 0) break;
    offset += nextItems.length;
  }
  return items;
}

// listDeletedTodos mengambil task terhapus, termasuk subtask, milik user.
export function listDeletedTodos() {
  return fetchAll("/trash/todos");
}

// listDeletedPages mengambil halaman terhapus milik user.
export function listDeletedPages() {
  return fetchAll("/trash/pages");
}

// restoreTodo meminta backend mengaktifkan task dan subtask yang ikut terhapus bersamanya.
export function restoreTodo(todoID) {
  return requestJson(`/trash/todos/${todoID}/restore`, { method: "POST" });
}

// restorePage memulihkan teks halaman dan relasi aktifnya.
export function restorePage(pageID) {
  return requestJson(`/trash/pages/${pageID}/restore`, { method: "POST" });
}


// Kalender memakai paginasi dan aksi pemulihan yang sama seperti kategori Trash lain.
export function listDeletedCalendarEvents() {
  return fetchAll("/trash/calendar");
}

export function restoreCalendarEvent(eventID) {
  return requestJson(`/trash/calendar/${eventID}/restore`, { method: "POST" });
}
