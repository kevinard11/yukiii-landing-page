// todoService membungkus endpoint To-Do agar halaman tidak mengurus detail HTTP langsung.
import { fetchAll, requestJson } from "./apiClient.js";

// listTodos mengambil seluruh halaman hasil API karena endpoint memakai pagination.
export function listTodos() {
  return fetchAll("/todos");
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
