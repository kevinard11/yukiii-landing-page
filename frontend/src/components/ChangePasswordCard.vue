<script setup>
import { reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { requestJson } from "../services/apiClient.js";
import { changePassword } from "../services/passwordService.js";
import { clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const fields = reactive({ current: "", next: "", confirm: "" });
const saving = ref(false);
const error = ref("");
const message = ref("");

// API memakai 401 untuk password lama yang salah dan sesi yang kedaluwarsa.
// Cek sesi terpisah agar salah ketik password tidak membuat pengguna logout.
async function handleFailure(cause) {
  error.value = cause.message || "Password belum berhasil diganti.";
  if (cause.status !== 401) return;

  try {
    await requestJson("/session");
  } catch (sessionError) {
    if (sessionError.status !== 401) return;
    clearAuthSession();
    await router.replace({ name: "login", query: { redirect: "/dashboard/profile" } });
  }
}

async function submit() {
  if (saving.value) return;
  error.value = "";
  message.value = "";
  // Konfirmasi hanya dipakai di browser. Kebijakan password tetap diperiksa backend.
  if (fields.next !== fields.confirm) {
    error.value = "Konfirmasi password baru belum cocok.";
    return;
  }

  saving.value = true;
  try {
    const result = await changePassword(fields.current, fields.next);
    Object.assign(fields, { current: "", next: "", confirm: "" });
    message.value = result.message || "Password berhasil diganti.";
  } catch (cause) {
    await handleFailure(cause);
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <section class="user-profile-card profile-password" aria-labelledby="profile-password-title">
    <h2 id="profile-password-title">Ganti password</h2>
    <p id="profile-password-rules">Gunakan minimal 8 karakter, dengan huruf besar, huruf kecil, angka, dan simbol. Batasnya 72 byte.</p>

    <form @submit.prevent="submit">
      <fieldset :disabled="saving">
        <label for="profile-password-current">Password saat ini</label>
        <input id="profile-password-current" v-model="fields.current" name="current-password" type="password" autocomplete="current-password" required />

        <label for="profile-password-new">Password baru</label>
        <input id="profile-password-new" v-model="fields.next" name="new-password" type="password" autocomplete="new-password" aria-describedby="profile-password-rules" minlength="8" required />

        <label for="profile-password-confirm">Ulangi password baru</label>
        <input id="profile-password-confirm" v-model="fields.confirm" name="confirm-password" type="password" autocomplete="new-password" required />

        <button type="submit">{{ saving ? "Menyimpan…" : "Simpan password" }}</button>
      </fieldset>
      <p v-if="error" class="profile-password-error" role="alert">{{ error }}</p>
      <p v-if="message" class="profile-password-success" role="status">{{ message }}</p>
    </form>
  </section>
</template>
