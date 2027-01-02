<script setup>
// Dashboard user merangkum pekerjaan dan catatan tanpa menampilkan panel healthcheck admin.
import { computed, onMounted, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import WorkspaceHighlights from "../components/WorkspaceHighlights.vue";
import DashboardCalendar from "../components/DashboardCalendar.vue";
import { can } from "../stores/permissions.js";
import { requestJson } from "../services/apiClient.js";
import { authSession, clearAuthSession } from "../stores/authSession.js";
import { pageDetailLocation, todoDetailLocation } from "../utils/workspaceLinks.js";

const router = useRouter();
const calendarWidget = ref(null);
const loading = ref(true);
const todoError = ref("");
const pageError = ref("");
const workspace = ref(null);
const todos = ref([]);
const recentPages = ref([]);
const dueSoonDays = 7;
let redirectingToLogin = false;

// Waktu dihitung saat data diterima agar daftar overdue dan mendekati tenggat mengikuti jam lokal.
const overdueTodos = computed(() => {
  const now = Date.now();
  return todos.value
    .filter((todo) => todo.status !== "done" && todo.due_at && new Date(todo.due_at).getTime() < now)
    .sort((first, second) => new Date(first.due_at) - new Date(second.due_at));
});

// Task yang jatuh tempo dalam tujuh hari ke depan ditampilkan terpisah dari yang sudah terlambat.
const upcomingTodos = computed(() => {
  const now = Date.now();
  const deadline = now + dueSoonDays * 24 * 60 * 60 * 1000;
  return todos.value
    .filter((todo) => {
      if (todo.status === "done" || !todo.due_at) return false;
      const dueAt = new Date(todo.due_at).getTime();
      return dueAt >= now && dueAt <= deadline;
    })
    .sort((first, second) => new Date(first.due_at) - new Date(second.due_at));
});

const statusLabels = {
  todo: "Belum dimulai",
  in_progress: "Berlangsung",
  blocked: "Terhambat",
};

// Ringkasan menggunakan izin dan cakupan Dashboard di backend.
async function loadDashboard() {
  loading.value = true;
  todoError.value = "";
  pageError.value = "";

  try {
    if (!can("dashboard")) return;
    const summary = await requestJson("/api/dashboard/summary");
    workspace.value = Array.isArray(summary.workspace) ? summary.workspace : null;
    todos.value = summary.todos;
    recentPages.value = summary.pages;
  } catch (error) {
    todoError.value = pageError.value = error.message;
    handleUnauthorized(error);
  } finally {
    loading.value = false;
  }
}

// Satu tombol memuat ulang ringkasan dan widget yang tersedia untuk role ini.
function refreshDashboard() {
  void loadDashboard();
  void calendarWidget.value?.load();
}

// Sesi yang ditolak backend dibersihkan agar dashboard tidak terus menampilkan error autentikasi.
function handleUnauthorized(error) {
  if (error?.status !== 401 || redirectingToLogin) return;
  redirectingToLogin = true;
  clearAuthSession();
  router.replace({ name: "login" });
}

// formatDate menampilkan tanggal berdasarkan bahasa dan zona waktu browser pengguna.
function formatDate(value, includeTime = false) {
  if (!value) return "Tanpa tenggat";
  const options = includeTime
    ? { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" }
    : { day: "numeric", month: "short", year: "numeric" };
  return new Intl.DateTimeFormat("id-ID", options).format(new Date(value));
}

onMounted(loadDashboard);
</script>

<template>
  <main class="dashboard-page dashboard-overview-page">
    <section class="content-width dashboard-overview-hero">
      <div>
        <p class="dashboard-eyebrow"><span class="dashboard-eyebrow-mark"></span> KEVINSIDE WORKSPACE</p>
        <h1>Halo, {{ authSession.user?.username || "User" }}<span>.</span></h1>
        <p class="dashboard-lead">Cek agenda terdekat, pantau target, atau lanjutkan pekerjaan terakhir Anda.</p>
      </div>
      <div class="dashboard-overview-actions">
        <RouterLink v-if="can('todos')" to="/dashboard/todo">Buka To-Do <span aria-hidden="true">→</span></RouterLink>
        <RouterLink v-if="can('pages')" to="/dashboard/pages">Buka Pages <span aria-hidden="true">→</span></RouterLink>
      </div>
    </section>

    <section class="content-width dashboard-overview-content" aria-label="Ringkasan pekerjaan">
      <div class="dashboard-overview-heading">
        <div>
          <p class="dashboard-eyebrow">RINGKASAN HARI INI</p>
          <h2>Yang perlu Anda perhatikan.</h2>
        </div>
        <button class="dashboard-reload-button" type="button" :disabled="loading" @click="refreshDashboard">
          {{ loading ? "Memuat…" : "Muat ulang" }} <span aria-hidden="true">↻</span>
        </button>
      </div>

      <DashboardCalendar v-if="can('dashboard_calendar')" ref="calendarWidget" @request-error="handleUnauthorized" />

      <p v-if="loading && todos.length === 0 && recentPages.length === 0" class="dashboard-overview-loading" role="status">
        Memuat ringkasan workspace…
      </p>

      <div v-if="can('dashboard')" class="dashboard-overview-grid">
        <section class="dashboard-task-panel" aria-labelledby="overdue-title">
          <div class="dashboard-panel-heading">
            <div><span class="dashboard-panel-mark is-overdue"></span><h3 id="overdue-title">Tugas terlambat</h3></div>
            <span class="dashboard-panel-count is-overdue">{{ overdueTodos.length }}</span>
          </div>
          <p v-if="todoError" class="dashboard-panel-error" role="alert">{{ todoError }}</p>
          <p v-else-if="!loading && overdueTodos.length === 0" class="dashboard-empty-state">Tidak ada tugas yang terlambat. Bagus!</p>
          <ul v-else class="dashboard-task-list">
            <li v-for="todo in overdueTodos.slice(0, 5)" :key="todo.todo_id" class="dashboard-task-item">
              <component :is="can('todos') ? RouterLink : 'div'" :to="can('todos') ? todoDetailLocation(todo.todo_id) : undefined" class="dashboard-task-copy">
                <strong>{{ todo.title }}</strong>
                <span v-if="todo.parent_todo_id" class="dashboard-task-parent">Subtask · #{{ todo.parent_todo_id }}</span>
                <span class="dashboard-task-meta">Tenggat {{ formatDate(todo.due_at, true) }} · {{ statusLabels[todo.status] || todo.status }}</span>
              </component>
              <span class="dashboard-task-id">#{{ todo.todo_id }}</span>
            </li>
          </ul>
          <RouterLink v-if="can('todos') && overdueTodos.length > 5" class="dashboard-view-all" to="/dashboard/todo">Lihat semua {{ overdueTodos.length }} tugas terlambat →</RouterLink>
        </section>

        <section class="dashboard-task-panel" aria-labelledby="upcoming-title">
          <div class="dashboard-panel-heading">
            <div><span class="dashboard-panel-mark is-upcoming"></span><h3 id="upcoming-title">Mendekati tenggat</h3></div>
            <span class="dashboard-panel-count is-upcoming">{{ upcomingTodos.length }}</span>
          </div>
          <p class="dashboard-panel-hint">Dalam {{ dueSoonDays }} hari ke depan</p>
          <p v-if="todoError" class="dashboard-panel-error" role="alert">{{ todoError }}</p>
          <p v-else-if="!loading && upcomingTodos.length === 0" class="dashboard-empty-state">Belum ada tugas dengan tenggat dekat.</p>
          <ul v-else class="dashboard-task-list">
            <li v-for="todo in upcomingTodos.slice(0, 5)" :key="todo.todo_id" class="dashboard-task-item">
              <component :is="can('todos') ? RouterLink : 'div'" :to="can('todos') ? todoDetailLocation(todo.todo_id) : undefined" class="dashboard-task-copy">
                <strong>{{ todo.title }}</strong>
                <span v-if="todo.parent_todo_id" class="dashboard-task-parent">Subtask · #{{ todo.parent_todo_id }}</span>
                <span class="dashboard-task-meta">Tenggat {{ formatDate(todo.due_at, true) }} · {{ statusLabels[todo.status] || todo.status }}</span>
              </component>
              <span class="dashboard-task-id">#{{ todo.todo_id }}</span>
            </li>
          </ul>
          <RouterLink v-if="can('todos') && upcomingTodos.length > 5" class="dashboard-view-all" to="/dashboard/todo">Lihat semua {{ upcomingTodos.length }} tugas →</RouterLink>
        </section>

        <WorkspaceHighlights v-if="workspace && !todoError" :items="workspace" />
        <p v-else-if="!loading && !todoError" class="dashboard-panel-error dashboard-recent-pages" role="status">
          Ringkasan fitur belum tersedia di versi server ini. Muat ulang setelah server diperbarui.
        </p>

        <section class="dashboard-recent-pages" aria-labelledby="recent-pages-title">
          <div class="dashboard-panel-heading">
            <div><span class="dashboard-panel-mark is-pages">▤</span><h3 id="recent-pages-title">Pages yang baru diedit</h3></div>
            <RouterLink v-if="can('pages')" to="/dashboard/pages" class="dashboard-panel-link">Semua Pages →</RouterLink>
          </div>
          <p v-if="pageError" class="dashboard-panel-error" role="alert">{{ pageError }}</p>
          <p v-else-if="!loading && recentPages.length === 0" class="dashboard-empty-state">Belum ada halaman. Catatan baru akan muncul di sini.</p>
          <ul v-else class="dashboard-page-list">
            <li v-for="page in recentPages" :key="page.page_id">
              <component :is="can('pages') ? RouterLink : 'div'" :to="can('pages') ? pageDetailLocation(page.page_id) : undefined" class="dashboard-page-item">
                <span class="dashboard-page-icon" aria-hidden="true">▤</span>
                <span class="dashboard-page-copy"><strong>{{ page.title }}</strong><small>Diperbarui {{ formatDate(page.updated_at, true) }}</small></span>
                <span class="dashboard-page-id">#{{ page.page_id }}</span>
              </component>
            </li>
          </ul>
        </section>
      </div>
    </section>
  </main>
</template>
