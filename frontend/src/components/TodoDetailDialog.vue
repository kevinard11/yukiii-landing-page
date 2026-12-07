<script setup>
import { onMounted, ref } from "vue";
import { getTodo } from "../services/todoService.js";
import { pageDetailLocation, todoDetailLocation } from "../utils/workspaceLinks.js";

const props = defineProps({ todoId: { type: Number, required: true } });
const emit = defineEmits(["close", "unauthorized"]);
const modal = ref(null);
const todo = ref(null);
const error = ref("");
const dateTime = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" });
const statuses = { todo: "To do", in_progress: "In progress", blocked: "Blocked", done: "Done" };
const priorities = { low: "Rendah", medium: "Normal", high: "Tinggi", urgent: "Mendesak" };

onMounted(async () => {
  modal.value.showModal();
  // Detail dibaca lewat API berdasarkan ID, termasuk ketika kartu tersembunyi oleh filter board.
  try {
    todo.value = await getTodo(props.todoId);
  } catch (cause) {
    if (cause.status === 401) emit("unauthorized", cause);
    else error.value = cause.message || "Detail task tidak dapat dimuat.";
  }
});
</script>

<template>
  <dialog ref="modal" class="todo-dialog todo-detail-dialog" aria-labelledby="todo-detail-title" @cancel.prevent="emit('close')">
    <header class="todo-dialog-header">
      <div>
        <p class="todo-eyebrow">TASK #{{ todoId }}</p>
        <h2 id="todo-detail-title">{{ todo?.title || "Detail task" }}</h2>
      </div>
      <button type="button" class="todo-dialog-close" aria-label="Tutup detail task" @click="emit('close')">×</button>
    </header>

    <p v-if="error" role="alert">{{ error }}</p>
    <p v-else-if="!todo" role="status">Memuat detail task…</p>
    <template v-else>
      <dl class="todo-detail-meta">
        <div><dt>Status</dt><dd>{{ statuses[todo.status] || todo.status }}</dd></div>
        <div><dt>Prioritas</dt><dd>{{ priorities[todo.priority] || todo.priority }}</dd></div>
        <div v-if="todo.start_at"><dt>Mulai</dt><dd>{{ dateTime.format(new Date(todo.start_at)) }}</dd></div>
        <div v-if="todo.due_at"><dt>Tenggat</dt><dd>{{ dateTime.format(new Date(todo.due_at)) }}</dd></div>
      </dl>
      <p v-if="todo.description" class="todo-detail-description">{{ todo.description }}</p>
      <section v-if="todo.links?.length" class="todo-detail-links" aria-label="Tautan task">
        <h3>Tautan</h3>
        <ul>
          <li v-for="link in todo.links" :key="link.todo_link_id">
            <RouterLink v-if="link.type === 'page' && link.page_id" :to="pageDetailLocation(link.page_id)">
              {{ link.title || `Page ${link.page_id}` }}
            </RouterLink>
            <a v-else-if="link.type === 'url'" :href="link.url" target="_blank" rel="noopener noreferrer">{{ link.title || link.url }}</a>
          </li>
        </ul>
      </section>
      <section v-if="todo.subtasks?.length" class="todo-detail-links" aria-label="Subtask">
        <h3>Subtask ({{ todo.completed_subtask_count }}/{{ todo.subtask_count }} selesai)</h3>
        <ul>
          <li v-for="subtask in todo.subtasks" :key="subtask.todo_id">
            <RouterLink :to="todoDetailLocation(subtask.todo_id)">{{ subtask.title }}</RouterLink>
          </li>
        </ul>
      </section>
    </template>
  </dialog>
</template>
