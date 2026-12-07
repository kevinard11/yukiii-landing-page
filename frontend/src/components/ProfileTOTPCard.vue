<script setup>
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { requestJson } from "../services/apiClient.js";
import { getOwnTOTP, setOwnTOTP } from "../services/userService.js";
import { authSession, clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const status = ref(null);
const password = ref("");
const code = ref("");
const busy = ref(false);
const error = ref("");
const editing = ref(false);

const fixedByAdmin = computed(() => status.value?.admin_required && authSession.user?.role?.role_name !== "admin");
const action = computed(() => status.value?.required ? "Nonaktifkan TOTP" : "Aktifkan TOTP");
const needsCode = computed(() => status.value?.enrolled);

async function load() {
  busy.value = true;
  error.value = "";
  try {
    status.value = await getOwnTOTP();
  } catch (cause) {
    error.value = cause.message || "Status TOTP tidak dapat dimuat.";
  } finally {
    busy.value = false;
  }
}

function cancel() {
  password.value = "";
  code.value = "";
  error.value = "";
  editing.value = false;
}

async function save() {
  if (busy.value || !status.value || fixedByAdmin.value) return;
  busy.value = true;
  error.value = "";
  try {
    const result = await setOwnTOTP(!status.value.required, password.value, code.value);
    cancel();
    if (result.changed) {
      // Perubahan faktor mencabut sesi ini dan sesi lain. Kembali ke Profil setelah login.
      clearAuthSession();
      await router.replace({ name: "login", query: { redirect: "/dashboard/profile", totpChanged: "1" } });
    } else {
      await load();
    }
  } catch (cause) {
    error.value = cause.message || "Pengaturan TOTP tidak dapat disimpan.";
    if (cause.status === 401) {
      // Password atau kode yang salah juga memakai 401. Cek sesi sebelum mengalihkan pengguna.
      try {
        await requestJson("/session");
      } catch (sessionError) {
        if (sessionError.status === 401) {
          clearAuthSession();
          await router.replace({ name: "login", query: { redirect: "/dashboard/profile" } });
        }
      }
    }
  } finally {
    busy.value = false;
  }
}

onMounted(load);
</script>

<template>
  <section class="user-profile-card profile-password" aria-labelledby="profile-totp-title">
    <h2 id="profile-totp-title">Verifikasi dua langkah (TOTP)</h2>
    <p v-if="status" role="status">
      {{ status.enrolled ? "Aktif." : status.required ? "Menunggu penyiapan saat login berikutnya." : "Nonaktif." }}
      {{ fixedByAdmin ? "TOTP diwajibkan oleh administrator." : "" }}
    </p>
    <p v-else-if="busy" role="status">Memuat status TOTP…</p>

    <form v-if="editing" @submit.prevent="save">
      <p>{{ status.required ? "Kode pemulihan lama dan seluruh sesi akan dicabut." : "Seluruh sesi akan dicabut. Pindai QR saat login berikutnya." }}</p>
      <fieldset :disabled="busy">
        <label for="profile-totp-password">Password saat ini</label>
        <input id="profile-totp-password" v-model="password" type="password" autocomplete="current-password" required>
        <template v-if="needsCode">
          <label for="profile-totp-code">Kode Authenticator atau kode pemulihan</label>
          <input id="profile-totp-code" v-model.trim="code" type="text" autocomplete="one-time-code" maxlength="29" required>
        </template>
        <div class="user-profile-form-actions">
          <button type="submit">{{ busy ? "Menyimpan…" : action }}</button>
          <button type="button" class="user-profile-action" @click="cancel">Batal</button>
        </div>
      </fieldset>
    </form>
    <button v-else-if="status && !fixedByAdmin" class="user-profile-action" type="button" :disabled="busy" @click="editing = true">{{ action }}</button>
    <button v-else-if="!status && error" class="user-profile-action" type="button" :disabled="busy" @click="load">Coba lagi</button>
    <p v-if="error" class="profile-password-error" role="alert">{{ error }}</p>
  </section>
</template>
