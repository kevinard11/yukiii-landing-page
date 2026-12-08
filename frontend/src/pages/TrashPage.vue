<script setup>
import { can } from "../stores/permissions.js";
// TrashPage menampilkan data yang ditandai terhapus serta memberi aksi pemulihan.
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { clearAuthSession } from "../stores/authSession.js";
import { listDeletedCalendarEvents, listDeletedPages, listDeletedTodos, restoreCalendarEvent, restorePage, restoreTodo } from "../services/trashService.js";
import { listDeletedSnippets, restoreDeletedSnippet as restoreDeletedSnippetRequest } from "../services/snippetService.js";

const router = useRouter();
const todos = ref([]);
const pages = ref([]);
const snippets = ref([]);
const calendarEvents = ref([]);
const loading = ref(true);
const todoError = ref("");
const pageError = ref("");
const snippetError = ref("");
const calendarError = ref("");
const restoringEventID = ref(null);
const restoringTodoID = ref(null);
const restoringPageID = ref(null);
const restoringSnippetID = ref(null);
const successMessage = ref("");

// Parent yang masih di Trash harus dipulihkan lebih dulu sebelum subtask tunggal dapat dipulihkan.
const deletedTodoIDs = computed(() => new Set(todos.value.map((todo) => todo.todo_id)));

// Muat tiap kategori secara terpisah agar satu kegagalan tidak menyembunyikan kategori lainnya.
async function loadTrash() {
  loading.value = true;
  todoError.value = "";
  pageError.value = "";
  snippetError.value = "";
  calendarError.value = "";
  const [todoResult, pageResult, snippetResult, calendarResult] = await Promise.allSettled([
    listDeletedTodos(), listDeletedPages(), listDeletedSnippets(), listDeletedCalendarEvents(),
  ]);
  if (todoResult.status === "fulfilled") todos.value = todoResult.value;
  else {
    todoError.value = todoResult.reason?.message || "Trash To-Do belum dapat dimuat.";
    handleUnauthorized(todoResult.reason);
  }
  if (pageResult.status === "fulfilled") pages.value = pageResult.value;
  else {
    pageError.value = pageResult.reason?.message || "Trash Pages belum dapat dimuat.";
    handleUnauthorized(pageResult.reason);
  }
  if (snippetResult.status === "fulfilled") snippets.value = snippetResult.value;
  else {
    snippetError.value = snippetResult.reason?.message || "Trash Snippets belum dapat dimuat.";
    handleUnauthorized(snippetResult.reason);
  }
  if (calendarResult.status === "fulfilled") calendarEvents.value = calendarResult.value;
  else {
    calendarError.value = calendarResult.reason?.message || "Trash Kalender belum dapat dimuat.";
    handleUnauthorized(calendarResult.reason);
  }
  loading.value = false;
}

// Satu penanganan sesi berlaku bagi semua request Trash.
function handleUnauthorized(error) {
  if (error?.status !== 401) return;
  clearAuthSession();
  void router.replace({ name: "login" });
}

// Restore memilih To-Do yang terhapus; untuk task induk backend juga memulihkan turunannya.
async function restoreDeletedTodo(todo) {
  if (!window.confirm(`Pulihkan “${todo.title}” dari Trash?`)) return;
  restoringTodoID.value = todo.todo_id;
  successMessage.value = "";
  todoError.value = "";
  try {
    await restoreTodo(todo.todo_id);
    successMessage.value = "To-Do berhasil dipulihkan.";
    await loadTrash();
  } catch (error) {
    todoError.value = error.message || "To-Do tidak dapat dipulihkan.";
    handleUnauthorized(error);
  } finally {
    restoringTodoID.value = null;
  }
}

// Pemulihan Pages mengembalikan konten, sedangkan blok gambar yang sudah dihapus dari storage dilewati.
async function restoreDeletedPage(page) {
  if (!window.confirm(`Pulihkan “${page.title}” dari Trash? Gambar yang filenya sudah dihapus dari storage tidak dapat dipulihkan.`)) return;
  restoringPageID.value = page.page_id;
  successMessage.value = "";
  pageError.value = "";
  try {
    await restorePage(page.page_id);
    successMessage.value = "Pages berhasil dipulihkan. Gambar yang sudah dihapus dari storage tidak disertakan.";
    await loadTrash();
  } catch (error) {
    pageError.value = error.message || "Pages tidak dapat dipulihkan.";
    handleUnauthorized(error);
  } finally {
    restoringPageID.value = null;
  }
}

// Pemulihan snippet hanya tersedia bagi pemilik yang menghapus data tersebut.
async function restoreDeletedSnippet(snippet) {
  if (!window.confirm(`Pulihkan “${snippet.title}” dari Trash?`)) return;
  restoringSnippetID.value = snippet.snippet_id;
  successMessage.value = "";
  snippetError.value = "";
  try {
    await restoreDeletedSnippetRequest(snippet.snippet_id);
    successMessage.value = "Snippet berhasil dipulihkan.";
    await loadTrash();
  } catch (error) {
    snippetError.value = error.message || "Snippet tidak dapat dipulihkan.";
    handleUnauthorized(error);
  } finally {
    restoringSnippetID.value = null;
  }
}

// Acara dikembalikan ke Kalender bersama lampiran yang masih tersimpan.
async function restoreDeletedEvent(event) {
  if (!window.confirm(`Pulihkan “${event.title}” dari Trash?`)) return;
  restoringEventID.value = event.event_id;
  successMessage.value = "";
  calendarError.value = "";
  try {
    await restoreCalendarEvent(event.event_id);
    successMessage.value = "Acara berhasil dipulihkan.";
    await loadTrash();
  } catch (error) {
    calendarError.value = error.message || "Acara tidak dapat dipulihkan.";
    handleUnauthorized(error);
  } finally {
    restoringEventID.value = null;
  }
}

// Format timestamp mengikuti zona waktu browser supaya tanggal penghapusan mudah dibaca.
function formatDate(value) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "Tanggal tidak tersedia" : date.toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

onMounted(loadTrash);
</script>

<template>
  <main class="trash-page">
    <header class="trash-header">
      <div>
        <p class="trash-eyebrow">PEMULIHAN DATA</p>
        <h1>Trash</h1>
        <p class="trash-intro">Data yang dihapus tetap disimpan dan bisa dipulihkan. Album dan foto tidak ditampilkan di sini.</p>
      </div>
      <button class="trash-refresh-button" type="button" :disabled="loading" @click="loadTrash">{{ loading ? "Memuat…" : "Muat ulang" }}</button>
    </header>

    <p v-if="successMessage" class="trash-alert is-success" role="status">{{ successMessage }}</p>
    <section class="trash-section">
      <header class="trash-section-header">
        <div><span class="trash-section-icon">✓</span><div><h2>To-Do</h2><p>Task dan subtask yang ditandai terhapus</p></div></div>
        <span class="trash-count">{{ todos.length }}</span>
      </header>
      <p v-if="todoError" class="trash-alert is-error" role="alert">{{ todoError }}</p>
      <div v-if="loading && todos.length === 0 && !todoError" class="trash-empty">Memuat To-Do…</div>
      <div v-else-if="!todos.length && !todoError" class="trash-empty">Tidak ada To-Do di Trash.</div>
      <ul v-else class="trash-list">
        <li v-for="todo in todos" :key="todo.todo_id" class="trash-item">
          <div class="trash-item-main">
            <span class="trash-item-id">#{{ todo.todo_id }}</span>
            <div class="trash-item-copy">
              <strong>{{ todo.title }}</strong>
              <p>{{ todo.parent_todo_id ? `Subtask dari #${todo.parent_todo_id}` : "Task utama" }} · {{ todo.status.replaceAll("_", " ") }} · Dihapus {{ formatDate(todo.deleted_at) }}</p>
            </div>
          </div>
          <button v-if="can('trash', 'restore')"
            class="trash-restore-button"
            type="button"
            :disabled="restoringTodoID === todo.todo_id || (todo.parent_todo_id && deletedTodoIDs.has(todo.parent_todo_id))"
            :title="todo.parent_todo_id && deletedTodoIDs.has(todo.parent_todo_id) ? 'Pulihkan task induk terlebih dahulu' : 'Pulihkan To-Do'"
            @click="restoreDeletedTodo(todo)"
          >{{ restoringTodoID === todo.todo_id ? "Memulihkan…" : "Pulihkan" }}</button>
        </li>
      </ul>
    </section>

    <section class="trash-section">
      <header class="trash-section-header">
        <div><span class="trash-section-icon is-page">▤</span><div><h2>Pages</h2><p>Dokumen dan relasinya yang ditandai terhapus</p></div></div>
        <span class="trash-count">{{ pages.length }}</span>
      </header>
      <p v-if="pageError" class="trash-alert is-error" role="alert">{{ pageError }}</p>
      <p class="trash-image-note">Blok teks dan relasi dapat dipulihkan. Gambar yang filenya sudah dihapus dari storage tidak dapat dipulihkan.</p>
      <div v-if="loading && pages.length === 0 && !pageError" class="trash-empty">Memuat Pages…</div>
      <div v-else-if="!pages.length && !pageError" class="trash-empty">Tidak ada Pages di Trash.</div>
      <ul v-else class="trash-list">
        <li v-for="page in pages" :key="page.page_id" class="trash-item">
          <div class="trash-item-main">
            <span class="trash-item-id">#{{ page.page_id }}</span>
            <div class="trash-item-copy"><strong>{{ page.title }}</strong><p>Dihapus {{ formatDate(page.deleted_at) }}</p></div>
          </div>
          <button v-if="can('trash', 'restore')" class="trash-restore-button" type="button" :disabled="restoringPageID === page.page_id" @click="restoreDeletedPage(page)">{{ restoringPageID === page.page_id ? "Memulihkan…" : "Pulihkan" }}</button>
        </li>
      </ul>
    </section>

    <section class="trash-section">
      <header class="trash-section-header">
        <div><span class="trash-section-icon is-page">⌘</span><div><h2>Snippets</h2><p>Snippet milikmu yang dipindahkan ke Trash</p></div></div>
        <span class="trash-count">{{ snippets.length }}</span>
      </header>
      <p v-if="snippetError" class="trash-alert is-error" role="alert">{{ snippetError }}</p>
      <div v-if="loading && snippets.length === 0 && !snippetError" class="trash-empty">Memuat Snippets…</div>
      <div v-else-if="!snippets.length && !snippetError" class="trash-empty">Tidak ada Snippets di Trash.</div>
      <ul v-else class="trash-list">
        <li v-for="snippet in snippets" :key="snippet.snippet_id" class="trash-item">
          <div class="trash-item-main">
            <span class="trash-item-id">#{{ snippet.snippet_id }}</span>
            <div class="trash-item-copy"><strong>{{ snippet.title }}</strong><p>{{ snippet.language }} · {{ snippet.visibility === "shared" ? "Shared" : "Pribadi" }} · Dihapus {{ formatDate(snippet.deleted_at) }}</p></div>
          </div>
          <button v-if="can('trash', 'restore')" class="trash-restore-button" type="button" :disabled="restoringSnippetID === snippet.snippet_id" @click="restoreDeletedSnippet(snippet)">{{ restoringSnippetID === snippet.snippet_id ? "Memulihkan…" : "Pulihkan" }}</button>
        </li>
      </ul>
    </section>
    <section class="trash-section">
      <header class="trash-section-header">
        <div><span class="trash-section-icon is-page">▦</span><div><h2>Kalender</h2><p>Acara yang dipindahkan ke Trash</p></div></div>
        <span class="trash-count">{{ calendarEvents.length }}</span>
      </header>
      <p v-if="calendarError" class="trash-alert is-error" role="alert">{{ calendarError }}</p>
      <div v-else-if="loading && !calendarEvents.length" class="trash-empty">Memuat Kalender…</div>
      <div v-else-if="!calendarEvents.length" class="trash-empty">Tidak ada acara di Trash.</div>
      <ul v-else class="trash-list">
        <li v-for="event in calendarEvents" :key="event.event_id" class="trash-item">
          <div class="trash-item-main">
            <span class="trash-item-id">#{{ event.event_id }}</span>
            <div class="trash-item-copy"><strong>{{ event.title }}</strong><p>Dihapus {{ formatDate(event.deleted_at) }}</p></div>
          </div>
          <button v-if="can('trash', 'restore')" class="trash-restore-button" type="button"
            :disabled="restoringEventID === event.event_id" @click="restoreDeletedEvent(event)">{{ restoringEventID === event.event_id ? "Memulihkan…" : "Pulihkan" }}</button>
        </li>
      </ul>
    </section>
  </main>
</template>
