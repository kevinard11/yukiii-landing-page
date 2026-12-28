<script setup>
import TodoBoard from "../components/TodoBoard.vue";
import { columns, priorities, subtaskProgress } from "../utils/todoBoard.js";
import { dateTimeForAPI, linksForAPI, toDateInput } from "../utils/todoForm.js";
import { can } from "../stores/permissions.js";
// onMounted memuat board dari backend saat user membuka halaman To-Do.
import { computed, onMounted, onUnmounted, reactive, ref, watch } from "vue";
import TodoDetailDialog from "../components/TodoDetailDialog.vue";
import { workspaceItemID } from "../utils/workspaceLinks.js";
import { useRoute, useRouter } from "vue-router";
import { clearAuthSession } from "../stores/authSession.js";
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

// Susun relasi induk-anak dari daftar flat GET /todos untuk ditampilkan pada board.
const progress = computed(() => subtaskProgress(todos.value));
const todoByID = computed(() => new Map(todos.value.map((todo) => [todo.todo_id, todo])));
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
  if (!editingTodoId.value || linksTouched.value) body.links = linksForAPI(form);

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
  const hasChildren = progress.value.has(todo.todo_id);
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

    <TodoBoard v-else v-model:show-all-done="showAllDone"
      :progress="progress" :visible-todos="visibleTodos" :todoByID="todoByID"
      :detailTodoID="detailTodoID" :deleting-todo-id="deletingTodoId" :hidden-done-count="hiddenDoneCount"
      @create="openCreateForm" @edit="openEditForm" @remove="removeTodo" @move="moveTodo" />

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
