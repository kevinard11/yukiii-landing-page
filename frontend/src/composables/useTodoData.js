import { computed, ref } from "vue";
import { useWorkspaceFeedback } from "./useWorkspaceFeedback.js";
import { subtaskProgress } from "../utils/todoBoard.js";
import { dateTimeForAPI, linksForAPI } from "../utils/todoForm.js";
import { createTodo, deleteTodo, listTodos, updateTodo } from "../services/todoService.js";
import { listPages } from "../services/pageService.js";

export function useTodoData(router) {
  const { errorMessage, successMessage, handleRequestError } =
    useWorkspaceFeedback(router, "Permintaan To-Do gagal.");
  const todos = ref([]);
  const pageOptions = ref([]);
  const loading = ref(true);
  const saving = ref(false);
  const deletingTodoId = ref(null);
  const progress = computed(() => subtaskProgress(todos.value));

  // Load daftar task dan subtask milik user yang sedang login.
  async function loadTodos() {
    loading.value = true;
    errorMessage.value = "";
    try {
      todos.value = await listTodos();
    } catch (error) {
      await handleRequestError(error);
    } finally {
      loading.value = false;
    }
  }

  // loadPageOptions exposes the user's Pages to the task form for two-way relationship editing.
  async function loadPageOptions() {
    try {
      pageOptions.value = await listPages();
    } catch (error) {
      if (error.status === 401) await handleRequestError(error);
      else errorMessage.value = "Daftar Pages belum dapat dimuat.";
    }
  }

  async function submitForm(form, editingTodoId, linksTouched, closeDialog) {
    if (!form.title.trim()) {
      errorMessage.value = "Judul task wajib diisi.";
      return;
    }

    saving.value = true;
    errorMessage.value = "";
    successMessage.value = "";

    const body = {
      title: form.title.trim(),
      description: form.description.trim(),
      status: form.status,
      priority: form.priority,
      parent_todo_id: form.parentTodoID ? Number(form.parentTodoID) : null,
      start_at: dateTimeForAPI(form.startAt),
      due_at: dateTimeForAPI(form.dueAt, true),
    };
    // Link hanya dikirim saat task baru dibuat atau user mengubah input link.
    if (!editingTodoId || linksTouched) body.links = linksForAPI(form);

    try {
      if (editingTodoId) {
        await updateTodo(editingTodoId, body);
        successMessage.value = "Task berhasil diperbarui.";
      } else {
        await createTodo(body);
        successMessage.value = "Task berhasil dibuat.";
      }
      closeDialog();
      await loadTodos();
    } catch (error) {
      await handleRequestError(error);
    } finally {
      saving.value = false;
    }
  }

  async function deleteTask(todo) {
    deletingTodoId.value = todo.todo_id;
    errorMessage.value = "";
    successMessage.value = "";
    try {
      await deleteTodo(todo.todo_id);
      successMessage.value = "Task berhasil dihapus.";
      await loadTodos();
    } catch (error) {
      await handleRequestError(error);
    } finally {
      deletingTodoId.value = null;
    }
  }

  // Drag memindahkan task ke kolom status baru dan menyimpannya lewat PATCH.
  async function moveTodo(todo, nextStatus) {
    if (!todo || todo.status === nextStatus) return;

    errorMessage.value = "";
    successMessage.value = "";
    try {
      await updateTodo(todo.todo_id, { status: nextStatus });
      await loadTodos();
    } catch (error) {
      await handleRequestError(error);
    }
  }

  return {
    todos, pageOptions, loading, saving, deletingTodoId, progress, errorMessage, successMessage,
    loadTodos, loadPageOptions, handleRequestError, submitForm, deleteTask, moveTodo,
  };
}
