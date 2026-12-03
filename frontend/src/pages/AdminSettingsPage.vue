<script setup>
import { can } from "../stores/permissions.js";
// onMounted membaca konfigurasi admin dan daftar lock dari endpoint khusus administrator.
import { onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import {
  getLoginSecurityPolicy,
  listLockedAccounts,
  unlockAccount,
  updateLoginSecurityPolicy,
} from "../services/adminSettingsService.js";
import { clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const loading = ref(true);
const saving = ref(false);
const unlockingUserID = ref(null);
const lockedAccounts = ref([]);
const errorMessage = ref("");
const successMessage = ref("");
const policy = reactive({
  max_failed_attempts: 3,
  failure_window_minutes: 1,
  lock_duration_minutes: 5,
});

// formatDate menampilkan waktu lock menggunakan format tanggal lokal.
function formatDate(value) {
  if (!value) return "—";
  return new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" }).format(new Date(value));
}

// isLockExpired memberi konteks bahwa lock lewat durasi tetap tersimpan sampai login benar atau admin membuka.
function isLockExpired(value) {
  return Boolean(value) && new Date(value).getTime() <= Date.now();
}

// handleRequestError menyatukan penanganan sesi kedaluwarsa dan kegagalan API admin.
async function handleRequestError(error) {
  errorMessage.value = error.message || "Permintaan Settings gagal.";
  if (error.status === 401) {
    clearAuthSession();
    await router.replace({ name: "login" });
  }
}

// loadSettings mengambil kebijakan dan daftar lock sekaligus agar halaman siap dari satu pemuatan.
async function loadSettings() {
  loading.value = true;
  errorMessage.value = "";
  try {
    const [currentPolicy, accounts] = await Promise.all([
      getLoginSecurityPolicy(),
      listLockedAccounts(),
    ]);
    Object.assign(policy, {
      max_failed_attempts: currentPolicy.max_failed_attempts,
      failure_window_minutes: currentPolicy.failure_window_minutes,
      lock_duration_minutes: currentPolicy.lock_duration_minutes,
    });
    lockedAccounts.value = accounts;
  } catch (error) {
    await handleRequestError(error);
  } finally {
    loading.value = false;
  }
}

// savePolicy mengirim tiga nilai yang tampil pada form dan menampilkan hasil dari backend.
async function savePolicy() {
  saving.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    const updated = await updateLoginSecurityPolicy({ ...policy });
    Object.assign(policy, {
      max_failed_attempts: updated.max_failed_attempts,
      failure_window_minutes: updated.failure_window_minutes,
      lock_duration_minutes: updated.lock_duration_minutes,
    });
    successMessage.value = "Kebijakan keamanan login berhasil disimpan.";
  } catch (error) {
    await handleRequestError(error);
  } finally {
    saving.value = false;
  }
}

// unlockUser mengonfirmasi tindakan lalu memuat ulang daftar setelah backend menghapus lock.
async function unlockUser(account) {
  if (!window.confirm(`Buka kunci akun ${account.username}?`)) return;
  unlockingUserID.value = account.user_id;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    await unlockAccount(account.user_id);
    lockedAccounts.value = lockedAccounts.value.filter((item) => item.user_id !== account.user_id);
    successMessage.value = `Akun ${account.username} berhasil dibuka.`;
  } catch (error) {
    await handleRequestError(error);
    if (error.status === 409) await loadSettings();
  } finally {
    unlockingUserID.value = null;
  }
}

// Settings admin yang tersedia saat ini hanya policy lockout dan pembukaan akun terkunci.
onMounted(loadSettings);
</script>

<template>
  <main class="admin-settings-page">
    <div class="admin-settings-content">
      <header class="admin-settings-heading">
        <div>
          <p class="dashboard-eyebrow">ADMINISTRATION</p>
          <h1>Settings</h1>
          <p>Atur perlindungan login dan kelola akun yang sedang terkunci.</p>
        </div>
        <button class="admin-settings-refresh" type="button" :disabled="loading" @click="loadSettings">
          {{ loading ? "Memuat…" : "Muat ulang" }} <span aria-hidden="true">↻</span>
        </button>
      </header>

      <p v-if="errorMessage" class="admin-settings-alert is-error" role="alert">{{ errorMessage }}</p>
      <p v-if="successMessage" class="admin-settings-alert is-success" role="status">{{ successMessage }}</p>
      <p v-if="loading" class="admin-settings-state" role="status">Memuat pengaturan admin…</p>

      <template v-else>
        <section class="admin-settings-card" aria-labelledby="login-policy-title">
          <header class="admin-settings-card-heading">
            <div>
              <p class="admin-settings-overline">LOGIN SECURITY</p>
              <h2 id="login-policy-title">Kebijakan percobaan login</h2>
              <p>Pengaturan ini berlaku global untuk semua akun dan diterapkan pada percobaan berikutnya.</p>
            </div>
          </header>

          <form class="admin-policy-form" @submit.prevent="savePolicy">
            <label>
              <span>Batas salah login</span>
              <div class="admin-number-input"><input v-model.number="policy.max_failed_attempts" type="number" min="1" max="20" required /><small>percobaan</small></div>
              <small class="admin-field-hint">Rentang yang diizinkan: 1–20.</small>
            </label>
            <label>
              <span>Jendela perhitungan</span>
              <div class="admin-number-input"><input v-model.number="policy.failure_window_minutes" type="number" min="1" max="1440" required /><small>menit</small></div>
              <small class="admin-field-hint">Rentang yang diizinkan: 1–1440 menit.</small>
            </label>
            <label>
              <span>Durasi akun terkunci</span>
              <div class="admin-number-input"><input v-model.number="policy.lock_duration_minutes" type="number" min="1" max="10080" required /><small>menit</small></div>
              <small class="admin-field-hint">Rentang yang diizinkan: 1–10080 menit.</small>
            </label>
            <footer class="admin-policy-actions">
              <p>Durasi lock dimulai saat akun dikunci. Setelah durasi lewat, akun terbuka otomatis pada login dengan password yang benar.</p>
              <button v-if="can('system', 'edit')" type="submit" :disabled="saving">{{ saving ? "Menyimpan…" : "Simpan kebijakan" }}</button>
            </footer>
          </form>
        </section>

        <section class="admin-settings-card" aria-labelledby="locked-accounts-title">
          <header class="admin-settings-card-heading admin-locked-heading">
            <div>
              <p class="admin-settings-overline">ACCOUNT ACCESS</p>
              <h2 id="locked-accounts-title">Akun terkunci <span>{{ lockedAccounts.length }}</span></h2>
              <p>Akun dengan lock yang sudah melewati durasi tetap tercantum sampai ada login berhasil atau dibuka admin.</p>
            </div>
          </header>

          <div v-if="lockedAccounts.length === 0" class="admin-settings-empty">Tidak ada akun yang sedang terkunci.</div>
          <div v-else class="admin-locked-table-wrap">
            <table class="admin-locked-table">
              <thead><tr><th>Akun</th><th>Percobaan gagal</th><th>Dikunci</th><th>Durasi berakhir</th><th>Tindakan</th></tr></thead>
              <tbody>
                <tr v-for="account in lockedAccounts" :key="account.user_id">
                  <td><strong>{{ account.username }}</strong><small>User ID {{ account.user_id }}</small></td>
                  <td>{{ account.failed_attempts }}</td>
                  <td>{{ formatDate(account.locked_at) }}</td>
                  <td><span :class="isLockExpired(account.lock_expires_at) ? 'admin-lock-expired' : ''">{{ formatDate(account.lock_expires_at) }}</span><small v-if="isLockExpired(account.lock_expires_at)">Durasi lewat; menunggu login benar</small></td>
                  <td><button v-if="can('system', 'edit')" type="button" :disabled="unlockingUserID === account.user_id" @click="unlockUser(account)">{{ unlockingUserID === account.user_id ? "Membuka…" : "Buka kunci" }}</button></td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </template>
    </div>
  </main>
</template>
