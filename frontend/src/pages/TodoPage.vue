<script setup>
import { can } from "../stores/permissions.js";
// onMounted memuat board dari backend saat user membuka halaman To-Do.
import { computed, onMounted, onUnmounted, reactive, ref, watch } from "vue";
import TodoDetailDialog from "../components/TodoDetailDialog.vue";
import { pageDetailLocation, todoDetailLocation, workspaceItemID } from "../utils/workspaceLinks.js";
import { useRoute, useRouter } from "vue-router";
import { authSession, clearAuthSession } from "../stores/authSession.js";
import { createTodo, deleteTodo, listTodos, updateTodo } from "../services/todoService.js";
import { listPages } from "../services/pageService.js";
import { isTodoVisibleOnBoard } from "../utils/todoVisibility.js";

const router = useRouter();
const route = useRoute();
const todos = ref([]);
const pageOptions = ref([]);
const loading = ref(true);
const saving = ref(false);
const deletingTodoId = ref(null);
const draggedTodoId = ref(null);
const searchText = ref("");
const errorMessage = ref("");
const successMessage = ref("");
const dialogOpen = ref(false);
const editingTodoId = ref(null);
const pageRelationSearch = ref("");
const linksTouched = ref(false);
const showAllDone = ref(false);
const currentTime = ref(Date.now());
let clockTimer;
const detailTodoID = computed(() => workspaceItemID(route.query.todoId));

// Bersihkan hanya ID detail ketika dialog ditutup, supaya filter board tetap berlaku.
function closeTodoDetail() {
  const query = { ...route.query };
  delete query.todoId;
  return router.replace({ name: "dashboard-todo", query });
}

// Isi kolom filter dari hasil pencarian global saat halaman To-Do dibuka lewat hasil pencarian.
watch(() => route.query.q, (value) => { searchText.value = typeof value === "string" ? value : ""; }, { immediate: true });

// Form memuat field yang didukung API CreateTodo dan UpdateTodo.
const form = reactive({
  title: "",
  description: "",
  status: "todo",
  priority: "medium",
  startAt: "",
  dueAt: "",
  parentTodoID: "",
  linksText: "",
  pageIDs: [],
});

const columns = [
  { status: "todo", title: "To do", hint: "Belum dikerjakan", color: "slate" },
  { status: "in_progress", title: "In progress", hint: "Sedang dikerjakan", color: "blue" },
  { status: "blocked", title: "Blocked", hint: "Menunggu atau terhambat", color: "amber" },
  { status: "done", title: "Done", hint: "Sudah selesai", color: "green" },
];

const priorities = [
  { value: "low", label: "Rendah" },
  { value: "medium", label: "Normal" },
  { value: "high", label: "Tinggi" },
  { value: "urgent", label: "Mendesak" },
];

// Susun relasi induk-anak dari daftar flat GET /todos untuk ditampilkan pada board.
const todoByID = computed(() => new Map(todos.value.map((todo) => [todo.todo_id, todo])));
const subtasksByParent = computed(() => {
  const groups = new Map();
  for (const todo of todos.value) {
    if (!todo.parent_todo_id) continue;
    const children = groups.get(todo.parent_todo_id) || [];
    children.push(todo);
    groups.set(todo.parent_todo_id, children);
  }
  return groups;
});
const filteredTodos = computed(() => {
  const query = searchText.value.trim().toLocaleLowerCase("id-ID");
  if (!query) return todos.value;

  return todos.value.filter((todo) => {
    const parentTitle = todo.parent_todo_id ? todoByID.value.get(todo.parent_todo_id)?.title || "" : "";
    return `${todo.title} ${todo.description} ${parentTitle}`.toLocaleLowerCase("id-ID").includes(query);
  });
});
// Filter hanya tampilan board; daftar lengkap tetap dipakai untuk hubungan dan hitungan subtask.
const visibleTodos = computed(() => filteredTodos.value.filter((todo) => isTodoVisibleOnBoard(todo, showAllDone.value, currentTime.value)));
const hiddenDoneCount = computed(() => filteredTodos.value.filter((todo) => !isTodoVisibleOnBoard(todo, false, currentTime.value)).length);

// Hasil pencarian global tetap dapat membuka task selesai yang lebih dari 24 jam.
watch([todos, detailTodoID], ([items, todoID]) => {
  const target = items.find((todo) => todo.todo_id === todoID);
  if (target && !isTodoVisibleOnBoard(target, false, Date.now())) showAllDone.value = true;
}, { immediate: true });
// Filter Pages berdasarkan ID atau judul agar pilihan tetap cepat ditemukan saat jumlahnya banyak.
const filteredPageOptions = computed(() => {
  const query = pageRelationSearch.value.trim().toLocaleLowerCase("id-ID");
  if (!query) return pageOptions.value;
  return pageOptions.value.filter((page) =>
    `#${page.page_id} ${page.title}`.toLocaleLowerCase("id-ID").includes(query),
  );
});
// Ringkas jumlah Pages terpilih di tombol dropdown agar form task tetap pendek.
const pageSelectionLabel = computed(() => {
  const count = form.pageIDs.length;
  return count ? `${count} Pages dipilih` : "Pilih Pages yang terhubung";
});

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

// Satu penanganan error menjaga sesi dan pesan API konsisten untuk seluruh aksi board.
async function handleRequestError(error) {
  errorMessage.value = error.message || "Permintaan To-Do gagal.";
  if (error.status === 401) {
    clearAuthSession();
    await router.replace({ name: "login" });
  }
}

// resetForm mengembalikan nilai input sebelum modal dipakai untuk task berikutnya.
function resetForm() {
  Object.assign(form, {
    title: "",
    description: "",
    status: "todo",
    priority: "medium",
    startAt: "",
    dueAt: "",
    parentTodoID: "",
    linksText: "",
    pageIDs: [],
  });
  linksTouched.value = false;
}

// Buka form kosong; parent yang dipilih menjadikan task baru sebagai subtask.
function openCreateForm(parentTodo = null, status = "todo") {
  resetForm();
  editingTodoId.value = null;
  form.status = status;
  form.parentTodoID = parentTodo ? String(parentTodo.todo_id) : "";
  dialogOpen.value = true;
}

// Ubah tanggal ISO dari API menjadi format tanggal lokal yang diminta input browser.
function toDateInput(value) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

// Edit memuat data saat ini, termasuk relasi Pages supaya tidak hilang ketika field lain diubah.
function openEditForm(todo) {
  resetForm();
  editingTodoId.value = todo.todo_id;
  form.title = todo.title;
  form.description = todo.description || "";
  form.status = todo.status;
  form.priority = todo.priority;
  form.startAt = toDateInput(todo.start_at);
  form.dueAt = toDateInput(todo.due_at);
  form.parentTodoID = todo.parent_todo_id ? String(todo.parent_todo_id) : "";

  const urls = (todo.links || []).filter((link) => link.type === "url");
  form.pageIDs = (todo.links || [])
    .filter((link) => link.type === "page" && link.page_id)
    .map((link) => Number(link.page_id));
  form.linksText = urls.map((link) => link.url).filter(Boolean).join("\n");
  dialogOpen.value = true;
}

// API menerima RFC3339; tanggal mulai disimpan di awal hari dan tenggat di akhir hari lokal.
function dateTimeForAPI(value, endOfDay = false) {
  if (!value) return null;
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day, endOfDay ? 23 : 0, endOfDay ? 59 : 0).toISOString();
}

// Gabungkan Pages terpilih dan URL publik ke bentuk TodoLinkInput yang diterima backend.
function linksForAPI() {
  const urls = form.linksText
    .split("\n")
    .map((url) => url.trim())
    .filter(Boolean)
    .map((url) => ({ type: "url", url }));
  const pageLinks = form.pageIDs.map((pageID) => ({ type: "page", page_id: Number(pageID) }));
  return [...pageLinks, ...urls];
}

// Simpan memakai POST saat membuat task dan PATCH saat mengedit task.
async function submitForm() {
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
  if (!editingTodoId.value || linksTouched.value) body.links = linksForAPI();

  try {
    if (editingTodoId.value) {
      await updateTodo(editingTodoId.value, body);
      successMessage.value = "Task berhasil diperbarui.";
    } else {
      await createTodo(body);
      successMessage.value = "Task berhasil dibuat.";
    }
    dialogOpen.value = false;
    await loadTodos();
  } catch (error) {
    await handleRequestError(error);
  } finally {
    saving.value = false;
  }
}

// Hapus task meminta konfirmasi karena backend juga menghapus semua subtasks turunannya.
async function removeTodo(todo) {
  const hasChildren = (subtasksByParent.value.get(todo.todo_id) || []).length > 0;
  const detail = hasChildren ? " Semua subtask di dalamnya juga akan terhapus." : "";
  if (!window.confirm(`Hapus task “${todo.title}”?${detail}`)) return;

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
  draggedTodoId.value = null;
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

// Format due date dengan zona waktu browser agar label tanggal konsisten dengan input pengguna.
function formatDueDate(value) {
  if (!value) return "";
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" }).format(new Date(value));
}

// Status done tetap menampilkan tanggal, sedangkan task yang lewat tenggat diberi penanda merah.
function isOverdue(todo) {
  return Boolean(todo.due_at && todo.status !== "done" && new Date(todo.due_at).getTime() < Date.now());
}

onMounted(() => {
  loadTodos();
  loadPageOptions();
  // Perbarui batas 24 jam saat board tetap terbuka tanpa harus refresh halaman.
  clockTimer = window.setInterval(() => { currentTime.value = Date.now(); }, 60_000);
});
// Bersihkan timer saat pengguna berpindah halaman.
onUnmounted(() => window.clearInterval(clockTimer));
</script>

<template>
  <main class="todo-page">
    <header class="todo-page-header">
      <div>
        <p class="todo-eyebrow">KEVINSIDE WORKSPACE</p>
        <h1>To-Do <span>board</span></h1>
        <p class="todo-page-description">Atur pekerjaan, pecah menjadi subtask, dan gerakkan task sesuai progresnya.</p>
      </div>
      <button v-if="can('todos', 'create')" class="todo-primary-button" type="button" @click="openCreateForm()">
        <span aria-hidden="true">＋</span> Buat task
      </button>
    </header>

    <div class="todo-toolbar">
      <label class="todo-search">
        <span aria-hidden="true">⌕</span>
        <input v-model="searchText" type="search" placeholder="Cari task atau deskripsi" aria-label="Cari task" />
      </label>
      <div class="todo-toolbar-meta">
        <span>{{ visibleTodos.length }} task ditampilkan</span>
        <button class="todo-refresh-button" type="button" :disabled="loading" @click="loadTodos">{{ loading ? "Memuat…" : "↻ Refresh" }}</button>
      </div>
    </div>

    <p v-if="errorMessage" class="todo-alert todo-alert-error" role="alert">{{ errorMessage }}</p>
    <p v-if="successMessage" class="todo-alert todo-alert-success" role="status">{{ successMessage }}</p>

    <div v-if="loading && todos.length === 0" class="todo-loading" role="status">
      <span class="todo-loading-spinner" aria-hidden="true"></span> Memuat task Anda…
    </div>

    <div v-else-if="todos.length === 0" class="todo-empty-state">
      <div class="todo-empty-icon" aria-hidden="true">✓</div>
      <h2>Board Anda masih kosong</h2>
      <p>Buat task pertama, lalu tambahkan subtask bila perlu.</p>
      <button v-if="can('todos', 'create')" class="todo-primary-button" type="button" @click="openCreateForm()">＋ Buat task pertama</button>
    </div>

    <div v-else-if="filteredTodos.length === 0" class="todo-empty-search">Tidak ada task yang cocok dengan pencarian.</div>

    <section v-else class="todo-board" aria-label="Papan To-Do">
      <div
        v-for="column in columns"
        :key="column.status"
        class="todo-column"
        :class="`todo-column-${column.color}`"
        @dragover.prevent
        @drop.prevent="moveTodo(todos.find((todo) => todo.todo_id === draggedTodoId), column.status)"
      >
        <header class="todo-column-header">
          <div class="todo-column-title-row"><span class="todo-column-indicator"></span><h2>{{ column.title }}</h2><span class="todo-column-count">{{ visibleTodos.filter((todo) => todo.status === column.status).length }}</span></div>
          <p>{{ column.hint }}</p>
          <button v-if="column.status === 'done'" class="todo-done-toggle" type="button" :aria-pressed="showAllDone" @click="showAllDone = !showAllDone">
            {{ showAllDone ? 'Tampilkan 24 jam terakhir' : 'Tampilkan semua task selesai' }}<span v-if="!showAllDone && hiddenDoneCount"> ({{ hiddenDoneCount }} tersembunyi)</span>
          </button>
        </header>

        <div class="todo-column-cards">
          <!-- Tombol selalu muncul sebelum daftar kartu pada setiap kolom status. -->
          <button v-if="can('todos', 'create')" class="todo-add-card" type="button" @click="openCreateForm(null, column.status)">＋ Tambah task</button>
          <article
            v-for="todo in visibleTodos.filter((item) => item.status === column.status)"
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

            <div v-if="!todo.parent_todo_id && subtasksByParent.get(todo.todo_id)?.length" class="todo-subtask-summary">
              <span>Subtask {{ subtasksByParent.get(todo.todo_id).filter((item) => item.status === 'done').length }}/{{ subtasksByParent.get(todo.todo_id).length }} selesai</span>
              <div class="todo-subtask-progress"><span :style="{ width: `${subtasksByParent.get(todo.todo_id).filter((item) => item.status === 'done').length / subtasksByParent.get(todo.todo_id).length * 100}%` }"></span></div>
            </div>

            <footer class="todo-card-actions">
              <button v-if="can('todos', 'edit')" type="button" @click="openEditForm(todo)">Edit</button>
              <button v-if="can('todos', 'create') && (!todo.parent_todo_id)" type="button" @click="openCreateForm(todo)">＋ Subtask</button>
              <button v-if="can('todos', 'delete')" class="todo-delete-action" type="button" :disabled="deletingTodoId === todo.todo_id" @click="removeTodo(todo)">{{ deletingTodoId === todo.todo_id ? "Menghapus…" : "Hapus" }}</button>
              <span class="todo-drag-hint" aria-label="Seret untuk memindahkan task">⠿</span>
            </footer>
          </article>
        </div>
      </div>
    </section>

    <TodoDetailDialog
      v-if="detailTodoID" :key="detailTodoID" :todo-id="detailTodoID"
      @close="closeTodoDetail" @unauthorized="handleRequestError"
    />

    <div v-if="dialogOpen" class="todo-dialog-backdrop" @click.self="dialogOpen = false" @keydown.esc="dialogOpen = false">
      <section class="todo-dialog" role="dialog" aria-modal="true" :aria-labelledby="editingTodoId ? 'todo-dialog-edit-title' : 'todo-dialog-create-title'">
        <header class="todo-dialog-header">
          <div><p class="todo-eyebrow">KEVINSIDE TASK</p><h2 :id="editingTodoId ? 'todo-dialog-edit-title' : 'todo-dialog-create-title'">{{ editingTodoId ? "Edit task" : form.parentTodoID ? "Buat subtask" : "Buat task" }}</h2></div>
          <button class="todo-dialog-close" type="button" aria-label="Tutup form" @click="dialogOpen = false">×</button>
        </header>

        <form class="todo-form" @submit.prevent="submitForm">
          <!-- Field task berada di kiri; pemilih Pages berada di kanan pada layar lebar. -->
          <div class="todo-form-layout">
            <div class="todo-form-fields">
            <label class="todo-form-field todo-form-field-wide"><span>Judul task <b>*</b></span><input v-model="form.title" maxlength="200" required autofocus placeholder="Contoh: Siapkan materi presentasi" /></label>
            <label class="todo-form-field todo-form-field-wide"><span>Deskripsi</span><textarea v-model="form.description" rows="3" maxlength="10000" placeholder="Tambahkan konteks atau catatan singkat"></textarea></label>

            <label class="todo-form-field"><span>Status</span><select v-model="form.status"><option v-for="column in columns" :key="column.status" :value="column.status">{{ column.title }}</option></select></label>
            <label class="todo-form-field"><span>Prioritas</span><select v-model="form.priority"><option v-for="priority in priorities" :key="priority.value" :value="priority.value">{{ priority.label }}</option></select></label>

            <label class="todo-form-field"><span>Tanggal mulai</span><input v-model="form.startAt" type="date" /></label>
            <label class="todo-form-field"><span>Tenggat</span><input v-model="form.dueAt" type="date" /></label>
            <label class="todo-form-field"><span>Task induk</span><select v-model="form.parentTodoID"><option value="">Tanpa induk</option><option v-for="parent in todos.filter((item) => !item.parent_todo_id && item.todo_id !== editingTodoId)" :key="parent.todo_id" :value="String(parent.todo_id)">{{ parent.title }}</option></select></label>

            <label class="todo-form-field todo-form-field-wide"><span>Link URL publik</span><textarea v-model="form.linksText" rows="3" placeholder="Satu URL http/https per baris" @input="linksTouched = true"></textarea><small>Masukkan URL publik, satu alamat per baris.</small></label>
            </div>

            <fieldset class="todo-page-links-fieldset">
              <legend>Hubungkan Pages <small>(opsional)</small></legend>
              <details class="todo-page-picker">
                <summary>{{ pageSelectionLabel }}</summary>
                <div class="todo-page-picker-options">
                  <input v-model="pageRelationSearch" class="todo-page-picker-search" type="search" placeholder="Cari Pages atau ID…" aria-label="Cari Pages untuk dihubungkan" />
                  <p v-if="pageOptions.length === 0" class="todo-page-links-empty">Belum ada Pages. Buat halaman terlebih dahulu di menu Pages.</p>
                  <p v-else-if="filteredPageOptions.length === 0" class="todo-page-links-empty">Pages tidak ditemukan.</p>
                  <label v-for="page in filteredPageOptions" :key="page.page_id" class="todo-page-link-option">
                    <input v-model="form.pageIDs" type="checkbox" :value="page.page_id" @change="linksTouched = true" />
                    <span><strong>{{ page.title }}</strong><small>/pages/{{ page.page_id }}</small></span>
                  </label>
                </div>
              </details>
            </fieldset>
          </div>

          <p v-if="errorMessage" class="todo-alert todo-alert-error todo-form-error" role="alert">{{ errorMessage }}</p>
          <footer class="todo-form-actions">
            <button class="todo-secondary-button" type="button" @click="dialogOpen = false">Batal</button>
            <button class="todo-primary-button" type="submit" :disabled="saving">{{ saving ? "Menyimpan…" : editingTodoId ? "Simpan perubahan" : "Buat task" }}</button>
          </footer>
        </form>
      </section>
    </div>
  </main>
</template>
