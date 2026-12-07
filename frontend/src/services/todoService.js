// todoService membungkus endpoint To-Do agar halaman tidak mengurus detail HTTP langsung.
import { requestJson } from "./apiClient.js";

const TODO_PAGE_SIZE = 100;

// listTodos mengambil seluruh halaman hasil API karena endpoint memakai pagination.
export async function listTodos() {
  const items = [];
  let offset = 0;
  let total = Number.POSITIVE_INFINITY;

  while (items.length < total) {
    const result = await requestJson(`/todos?limit=${TODO_PAGE_SIZE}&offset=${offset}`);
    const pageItems = Array.isArray(result.items) ? result.items : [];
    items.push(...pageItems);

    // Total dari API menentukan apakah masih ada halaman berikutnya yang harus diminta.
    total = Number(result.total) || 0;
    if (pageItems.length === 0) break;
    offset += pageItems.length;
  }

  return items;
}

// Detail task memakai endpoint berdasarkan ID sehingga bisa dibuka dari luar board.
export function getTodo(todoId) {
  return requestJson(`/todos/${todoId}`);
}

// createTodo membuat task baru atau subtask bila parent_todo_id disertakan.
export function createTodo(body) {
  return requestJson("/todos", { method: "POST", body });
}

// updateTodo mengirim hanya field yang dipilih oleh form edit atau perubahan status.
export function updateTodo(todoId, body) {
  return requestJson(`/todos/${todoId}`, { method: "PATCH", body });
}

// deleteTodo menghapus task; backend juga menghapus seluruh subtask turunannya.
export function deleteTodo(todoId) {
  return requestJson(`/todos/${todoId}`, { method: "DELETE" });
}
