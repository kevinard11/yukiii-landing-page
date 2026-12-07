<script setup>
// AuditLogPage menampilkan metadata aktivitas untuk admin KevInside.
import { onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { clearAuthSession } from "../stores/authSession.js";
import { listAuditLogs } from "../services/auditLogService.js";

const router = useRouter();
const entries = ref([]);
const total = ref(0);
const offset = ref(0);
const loading = ref(false);
const errorMessage = ref("");
const pageSize = 50;
const filters = reactive({ actor: "", ip: "", action: "", status: "", from: "", to: "" });
const rangePreset = ref("all");
const customRange = reactive({ fromDate: "", fromTime: "", toDate: "", toTime: "" });

// loadAuditLogs fetches one bounded page and leaves credentials out of the query.
async function loadAuditLogs() {
  loading.value = true;
  errorMessage.value = "";
  try {
    const result = await listAuditLogs({ ...filters, limit: pageSize, offset: offset.value });
    entries.value = Array.isArray(result.items) ? result.items : [];
    total.value = Number(result.total) || 0;
  } catch (error) {
    errorMessage.value = error.message || "Audit log tidak dapat dimuat.";
    if (error.status === 401) {
      clearAuthSession();
      await router.replace({ name: "login" });
    }
  } finally {
    loading.value = false;
  }
}

// applyFilters returns to the first page before requesting matching audit entries.
function applyFilters() {
  offset.value = 0;
  const now = new Date();
  const presetDurations = { "5m": 5 * 60_000, "30m": 30 * 60_000, "1h": 60 * 60_000, "24h": 24 * 60 * 60_000, "7d": 7 * 24 * 60 * 60_000 };
  if (rangePreset.value === "custom") {
    const from = new Date(`${customRange.fromDate}T${customRange.fromTime}`);
    const to = new Date(`${customRange.toDate}T${customRange.toTime}`);
    if (!customRange.fromDate || !customRange.fromTime || !customRange.toDate || !customRange.toTime || Number.isNaN(from.getTime()) || Number.isNaN(to.getTime()) || from > to) {
      errorMessage.value = "Pilih rentang waktu yang valid; waktu mulai harus sebelum waktu akhir.";
      return;
    }
    filters.from = from.toISOString();
    filters.to = to.toISOString();
  } else if (presetDurations[rangePreset.value]) {
    filters.from = new Date(now.getTime() - presetDurations[rangePreset.value]).toISOString();
    filters.to = now.toISOString();
  } else {
    filters.from = "";
    filters.to = "";
  }
  void loadAuditLogs();
}

// resetFilters clears every visible and custom filter before reloading the full audit list.
function resetFilters() {
  filters.actor = "";
  filters.ip = "";
  filters.action = "";
  filters.status = "";
  filters.from = "";
  filters.to = "";
  rangePreset.value = "all";
  customRange.fromDate = "";
  customRange.fromTime = "";
  customRange.toDate = "";
  customRange.toTime = "";
  offset.value = 0;
  void loadAuditLogs();
}

// formatDate shows event times in the browser's local timezone for easier review.
function formatDate(value) {
  return new Date(value).toLocaleString("id-ID", { dateStyle: "short", timeStyle: "medium" });
}

// actorLabel uses a username for authenticated actions or the attempted identifier on failed login.
function actorLabel(entry) {
  return entry.actor_username || entry.actor_identifier || "Pengguna tidak teridentifikasi";
}

// entityLabel combines available resource metadata without implying an ID when none was returned.
function entityLabel(entry) {
  if (!entry.entity_type) return "—";
  const labels = { user_totp: "TOTP pengguna", calendar: "Kalender", todos: "To-Do", todo: "To-Do", pages: "Pages", page: "Pages", snippets: "Snippet", snippet: "Snippet", albums: "Album", album: "Album", photos: "Foto", photo: "Foto", users: "Pengguna", user: "Pengguna" };
  const label = labels[entry.entity_type] || entry.entity_type.replaceAll("_", " ");
  return entry.entity_id ? `${label} #${entry.entity_id}` : label;
}

// actionDescription translates technical action keys into a sentence that is quick to understand.
function actionDescription(entry) {
  const object = entry.entity_type ? entityLabel(entry) : "data";
  const descriptions = {
    login: "Mencoba masuk ke akun",
    verify_totp: "Memverifikasi kode TOTP",
    update_totp_policy: `Mengubah kebijakan ${object}`,
    logout: "Mengakhiri sesi akun",
    signup: "Membuat akun baru",
    read: `Melihat ${object}`,
    create: `Membuat ${object}`,
    update: `Memperbarui ${object}`,
    delete: `Menghapus ${object}`,
    restore: `Memulihkan ${object}`,
    revoke_session: "Mencabut sesi pengguna",
    revoke_all_sessions: "Keluar dari semua perangkat",
    change_password: "Mengganti password akun",
    request_password_reset: "Meminta tautan reset password",
    reset_password: "Menyelesaikan reset password",
  };
  const description = descriptions[entry.action] || `Melakukan aktivitas ${entry.action || "request"}`;
  return `${description}${entry.outcome === "success" ? " berhasil." : " gagal."}`;
}

// actionLabel replaces backend action codes with labels that make sense in the activity list.
function actionLabel(action) {
  const labels = {
    login: "Login", logout: "Logout", signup: "Pendaftaran", read: "Melihat data",
    create: "Membuat data", update: "Memperbarui data", delete: "Menghapus data",
    revoke_session: "Cabut sesi", revoke_all_sessions: "Cabut semua sesi",
    restore: "Memulihkan data", change_password: "Ganti password",
    request_password_reset: "Permintaan reset password", reset_password: "Reset password",
  };
  return labels[action] || action || "Aktivitas";
}

onMounted(loadAuditLogs);
</script>

<template>
  <main class="audit-page">
    <header class="audit-page-header">
      <div>
        <p class="audit-eyebrow">KEAMANAN & AKUNTABILITAS</p>
        <h1>Audit Log</h1>
        <p>Riwayat aktivitas penting pengguna di KevInside.</p>
      </div>
      <span class="audit-count">{{ total.toLocaleString("id-ID") }} aktivitas</span>
    </header>

    <form class="audit-filters" @submit.prevent="applyFilters">
      <label class="audit-filter-actor">Username atau identifier<input v-model="filters.actor" maxlength="160" placeholder="Cari aktor" /></label>
      <label>IP sumber<input v-model="filters.ip" maxlength="45" inputmode="text" placeholder="Contoh: 192.168.1.10" /></label>
      <label>Aksi
        <select v-model="filters.action">
          <option value="">Semua aksi</option>
          <option value="login">Login</option><option value="logout">Logout</option><option value="signup">Signup</option>
          <option value="read">Melihat data</option><option value="create">Membuat data</option>
          <option value="update">Memperbarui data</option><option value="delete">Menghapus data</option>
          <option value="restore">Memulihkan data</option><option value="change_password">Mengganti password</option>
          <option value="revoke_session">Cabut sesi</option><option value="revoke_all_sessions">Cabut semua sesi</option>
          <option value="request_password_reset">Meminta reset password</option><option value="reset_password">Reset password</option>
        </select>
      </label>
      <label>Rentang waktu
        <select v-model="rangePreset">
          <option value="all">Semua waktu</option>
          <option value="5m">5 menit terakhir</option>
          <option value="30m">30 menit terakhir</option>
          <option value="1h">1 jam terakhir</option>
          <option value="24h">24 jam terakhir</option>
          <option value="7d">Seminggu terakhir</option>
          <option value="custom">Rentang khusus</option>
        </select>
      </label>
      <div v-if="rangePreset === 'custom'" class="audit-custom-range">
        <label>Dari
          <span class="audit-range-inputs">
            <input v-model="customRange.fromDate" aria-label="Tanggal mulai" type="date" />
            <input v-model="customRange.fromTime" aria-label="Jam mulai" type="time" />
          </span>
        </label>
        <label>Sampai
          <span class="audit-range-inputs">
            <input v-model="customRange.toDate" aria-label="Tanggal akhir" type="date" />
            <input v-model="customRange.toTime" aria-label="Jam akhir" type="time" />
          </span>
        </label>
      </div>
      <label>Status HTTP<input v-model="filters.status" inputmode="numeric" pattern="[1-5][0-9][0-9]" placeholder="Semua" /></label>
      <button type="submit" :disabled="loading">{{ loading ? "Memuat…" : "Terapkan filter" }}</button>
      <button class="audit-reset-button" type="button" :disabled="loading" @click="resetFilters">Reset filter</button>
    </form>

    <p v-if="errorMessage" class="audit-error" role="alert">{{ errorMessage }}</p>
    <div class="audit-table-wrap">
      <table class="audit-table">
        <thead><tr><th>Waktu</th><th>Pengguna</th><th>Aktivitas</th><th>URL</th><th>Objek</th><th>IP sumber</th><th>Hasil</th></tr></thead>
        <tbody>
          <tr v-for="entry in entries" :key="entry.audit_log_id">
            <td class="audit-date">{{ formatDate(entry.occurred_at) }}</td>
            <td><strong>{{ actorLabel(entry) }}</strong><small v-if="entry.actor_user_id">ID {{ entry.actor_user_id }}</small></td>
            <td><strong>{{ actionLabel(entry.action) }}</strong><small class="audit-description">{{ actionDescription(entry) }}</small></td>
            <td class="audit-url">{{ entry.http_method }} {{ entry.request_path }}</td>
            <td>{{ entityLabel(entry) }}</td>
            <td class="audit-ip">{{ entry.source_ip }}</td>
            <td><span class="audit-status" :class="entry.outcome === 'success' ? 'is-success' : 'is-failure'">{{ entry.response_status }} · {{ entry.outcome === "success" ? "Berhasil" : "Gagal" }}</span></td>
          </tr>
          <tr v-if="!loading && entries.length === 0"><td colspan="7" class="audit-empty">Belum ada aktivitas yang cocok dengan filter.</td></tr>
          <tr v-if="loading && entries.length === 0"><td colspan="7" class="audit-empty">Memuat audit log…</td></tr>
        </tbody>
      </table>
    </div>

    <footer class="audit-pagination">
      <span>Menampilkan {{ total === 0 ? 0 : offset + 1 }}–{{ Math.min(offset + entries.length, total) }} dari {{ total }}</span>
      <div><button type="button" :disabled="offset === 0 || loading" @click="offset = Math.max(0, offset - pageSize); loadAuditLogs()">Sebelumnya</button><button type="button" :disabled="offset + pageSize >= total || loading" @click="offset += pageSize; loadAuditLogs()">Berikutnya</button></div>
    </footer>
    <p class="audit-privacy-note">Audit menyimpan metadata request. Isi body, password, token, dan cookie tidak direkam.</p>
  </main>
</template>
