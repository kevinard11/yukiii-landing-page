// trashService membungkus endpoint daftar dan pemulihan data To-Do, Pages, dan Kalender.
import { fetchAll, requestJson } from "./apiClient.js";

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
