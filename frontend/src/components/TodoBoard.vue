<script setup>
import { computed, ref } from "vue";
import { can } from "../stores/permissions.js";
import { pageDetailLocation, todoDetailLocation } from "../utils/workspaceLinks.js";
import { groupByStatus, priorities } from "../utils/todoBoard.js";

const props = defineProps({
  progress: { type: Map, required: true },
  visibleTodos: { type: Array, required: true },
  todoByID: { type: Map, required: true },
  hiddenDoneCount: Number,
  deletingTodoId: Number,
  detailTodoID: Number,
});
const showAllDone = defineModel("showAllDone", { type: Boolean, required: true });
const emit = defineEmits(["move", "create", "edit", "remove"]);
const draggedTodoId = ref(null);
const board = computed(() => groupByStatus(props.visibleTodos));

function drop(status) {
  const todo = props.todoByID.get(draggedTodoId.value);
  draggedTodoId.value = null;
  emit("move", todo, status);
}

// Format due date dengan zona waktu browser agar label tanggal konsisten dengan input pengguna.
function formatDueDate(value) {
  if (!value) return "";
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" }).format(new Date(value));
}

// Status done tetap menampilkan tanggal, sedangkan task yang lewat tenggat diberi penanda merah.
function isOverdue(todo) {
  return Boolean(todo.due_at && todo.status !== "done" && new Date(todo.due_at).getTime() < Date.now());
}
</script>

<template>
  <section class="todo-board" aria-label="Papan To-Do">
    <div
      v-for="column in board"
      :key="column.status"
      class="todo-column"
      :class="`todo-column-${column.color}`"
      @dragover.prevent
      @drop.prevent="drop(column.status)"
    >
      <header class="todo-column-header">
        <div class="todo-column-title-row"><span class="todo-column-indicator"></span><h2>{{ column.title }}</h2><span class="todo-column-count">{{ column.items.length }}</span></div>
        <p>{{ column.hint }}</p>
        <button v-if="column.status === 'done'" class="todo-done-toggle" type="button" :aria-pressed="showAllDone" @click="showAllDone = !showAllDone">
          {{ showAllDone ? 'Tampilkan 24 jam terakhir' : 'Tampilkan semua task selesai' }}<span v-if="!showAllDone && hiddenDoneCount"> ({{ hiddenDoneCount }} tersembunyi)</span>
        </button>
      </header>

      <div class="todo-column-cards">
        <!-- Tombol selalu muncul sebelum daftar kartu pada setiap kolom status. -->
        <button v-if="can('todos', 'create')" class="todo-add-card" type="button" @click="emit('create', null, column.status)">＋ Tambah task</button>
        <article
          v-for="todo in column.items"
          :key="todo.todo_id"
          class="todo-card"
          :class="{ 'todo-card-subtask': todo.parent_todo_id, 'todo-card-dragging': draggedTodoId === todo.todo_id, 'todo-card-search-target': detailTodoID === todo.todo_id }"
          :draggable="can('todos', 'edit')"
          @dragstart="draggedTodoId = todo.todo_id"
          @dragend="draggedTodoId = null"
        >
          <div class="todo-card-topline">
            <span class="todo-priority" :class="`priority-${todo.priority}`">{{ priorities.find((item) => item.value === todo.priority)?.label || todo.priority }}</span>
            <span class="todo-card-id">#{{ todo.todo_id }}</span>
          </div>

          <p v-if="todo.parent_todo_id" class="todo-parent-label">↳ {{ todoByID.get(todo.parent_todo_id)?.title || "Task induk" }}</p>
          <h3><RouterLink :to="todoDetailLocation(todo.todo_id)" class="todo-card-title-link" draggable="false" @dragstart.stop>{{ todo.title }}</RouterLink></h3>
          <p v-if="todo.description" class="todo-card-description">{{ todo.description }}</p>

          <div v-if="todo.due_at || (todo.links || []).length" class="todo-card-details">
            <span v-if="todo.due_at" class="todo-due-date" :class="{ 'is-overdue': isOverdue(todo) }">◷ {{ formatDueDate(todo.due_at) }}</span>
            <a v-for="link in todo.links.filter((item) => item.type === 'url')" :key="link.todo_link_id" class="todo-card-link" :href="link.url" target="_blank" rel="noopener noreferrer">↗ {{ link.title || link.url }}</a>
            <!-- pageId memilih dokumen yang tepat saat membuka workspace Pages. -->
            <RouterLink v-for="link in todo.links.filter((item) => item.type === 'page' && item.page_id)" :key="link.todo_link_id" class="todo-card-page-link" :to="pageDetailLocation(link.page_id)" draggable="false" @dragstart.stop>▤ {{ link.title || `Page ${link.page_id}` }}</RouterLink>
          </div>

          <div v-if="!todo.parent_todo_id && progress.has(todo.todo_id)" class="todo-subtask-summary">
            <span>Subtask {{ progress.get(todo.todo_id).done }}/{{ progress.get(todo.todo_id).total }} selesai</span>
            <div class="todo-subtask-progress"><span :style="{ width: `${progress.get(todo.todo_id).done / progress.get(todo.todo_id).total * 100}%` }"></span></div>
          </div>

          <footer class="todo-card-actions">
            <button v-if="can('todos', 'edit')" type="button" @click="emit('edit', todo)">Edit</button>
            <button v-if="can('todos', 'create') && (!todo.parent_todo_id)" type="button" @click="emit('create', todo)">＋ Subtask</button>
            <button v-if="can('todos', 'delete')" class="todo-delete-action" type="button" :disabled="deletingTodoId === todo.todo_id" @click="emit('remove', todo)">{{ deletingTodoId === todo.todo_id ? "Menghapus…" : "Hapus" }}</button>
            <span class="todo-drag-hint" aria-label="Seret untuk memindahkan task">⠿</span>
          </footer>
        </article>
      </div>
    </div>
  </section>
</template>
