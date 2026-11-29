// todoService membungkus endpoint To-Do agar halaman tidak mengurus detail HTTP langsung.
import { requestJson } from "./apiClient.js";

const TODO_PAGE_SIZE = 100;

// listTodos mengambil seluruh halaman hasil API karena endpoint memakai pagination.
export async function listTodos(token) {
  const items = [];
  let offset = 0;
  let total = Number.POSITIVE_INFINITY;

  while (items.length < total) {
    const result = await requestJson(`/todos?limit=${TODO_PAGE_SIZE}&offset=${offset}`, { token });
    const pageItems = Array.isArray(result.items) ? result.items : [];
    items.push(...pageItems);

    // Total dari API menentukan apakah masih ada halaman berikutnya yang harus diminta.
    total = Number(result.total) || 0;
    if (pageItems.length === 0) break;
    offset += pageItems.length;
  }

  return items;
}

// createTodo membuat task baru atau subtask bila parent_todo_id disertakan.
export function createTodo(token, body) {
  return requestJson("/todos", { method: "POST", token, body });
}

// updateTodo mengirim hanya field yang dipilih oleh form edit atau perubahan status.
export function updateTodo(token, todoId, body) {
  return requestJson(`/todos/${todoId}`, { method: "PATCH", token, body });
}

// deleteTodo menghapus task; backend juga menghapus seluruh subtask turunannya.
export function deleteTodo(token, todoId) {
  return requestJson(`/todos/${todoId}`, { method: "DELETE", token });
}
