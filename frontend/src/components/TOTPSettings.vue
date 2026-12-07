<script setup>
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { listTOTPUsers, setUserTOTP } from "../services/rbacService.js";
import { authSession, clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const users = ref([]);
const selectedID = ref("");
const enabled = ref(false);
const busy = ref(false);
const error = ref("");
const message = ref("");
const selected = computed(() => users.value.find(user => user.user_id === selectedID.value));
const canSave = computed(() => selected.value && (
  selected.value.required !== enabled.value || (enabled.value && !selected.value.admin_required)
));
const labels = { off: "Nonaktif", pending: "Menunggu penyiapan", enrolled: "Aktif" };

function selectUser() {
  enabled.value = selected.value?.required ?? false;
  message.value = "";
}

async function loadUsers() {
  busy.value = true;
  try {
    users.value = await listTOTPUsers();
    selectUser();
  } catch (cause) {
    error.value = cause.message;
  } finally {
    busy.value = false;
  }
}

async function save() {
  if (!canSave.value) return;
  if (!window.confirm(`${enabled.value ? "Wajibkan" : "Nonaktifkan"} TOTP untuk ${selected.value.username}? Semua sesi akun ini akan dicabut.`)) return;
  busy.value = true;
  error.value = "";
  message.value = "";
  try {
    await setUserTOTP(selected.value.user_id, enabled.value);
    // Mengubah pengaturan akun sendiri mencabut cookie sesi di server.
    if (selected.value.user_id === authSession.user?.user_id) {
      clearAuthSession();
      await router.replace({ name: "login", query: { totpChanged: "1" } });
      return;
    }
    await loadUsers();
    message.value = "Kebijakan TOTP akun berhasil diperbarui.";
  } catch (cause) {
    error.value = cause.message;
  } finally {
    busy.value = false;
  }
}

onMounted(loadUsers);
</script>

<template>
  <section class="admin-settings-card roles-card" aria-labelledby="totp-settings-title">
    <header class="roles-card-heading">
      <div><h2 id="totp-settings-title">TOTP</h2><p>Atur verifikasi dua langkah per akun, termasuk Administrator.</p></div>
    </header>
    <p v-if="error" class="admin-settings-alert is-error" role="alert">{{ error }}</p>
    <p v-if="message" class="admin-settings-alert is-success" role="status">{{ message }}</p>
    <form @submit.prevent="save">
      <div class="roles-field-grid">
        <label>Pengguna
          <select v-model.number="selectedID" class="roles-select" :disabled="busy" required @change="selectUser">
            <option value="" disabled>Pilih pengguna</option>
            <option v-for="user in users" :key="user.user_id" :value="user.user_id">{{ user.username }} ({{ user.role_name }})</option>
          </select>
        </label>
        <label>Kebijakan TOTP
          <select v-model="enabled" class="roles-select" :disabled="!selected || busy">
            <option :value="false">Nonaktif</option>
            <option :value="true">Wajibkan saat login</option>
          </select>
        </label>
      </div>
      <p v-if="selected" class="roles-note" role="status">
        Status saat ini · {{ labels[selected.enrolled ? 'enrolled' : selected.required ? 'pending' : 'off'] }}{{ selected.admin_required ? ' (wajib dari RBAC)' : '' }}
      </p>
      <footer class="roles-card-actions">
        <button class="roles-button roles-button-primary" type="submit" :disabled="!canSave || busy">Simpan kebijakan TOTP</button>
      </footer>
    </form>
  </section>
</template>
