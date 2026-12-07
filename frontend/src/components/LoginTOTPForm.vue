<script setup>
import { nextTick, onMounted, ref } from "vue";

defineProps({
  challenge: { type: Object, required: true },
  busy: Boolean,
});
const emit = defineEmits(["verify", "restart"]);
const code = ref("");
const recovery = ref(false);
const codeField = ref(null);

onMounted(() => codeField.value?.focus());

async function toggleRecovery() {
  recovery.value = !recovery.value;
  code.value = "";
  await nextTick();
  codeField.value?.focus();
}
</script>

<template>
  <form class="auth-form auth-totp" @submit.prevent="emit('verify', code)">
    <template v-if="challenge.setup_required">
      <p class="auth-description">Pindai QR dengan Google Authenticator atau aplikasi TOTP lain, lalu masukkan kode dari aplikasi.</p>
      <img class="auth-totp-qr" :src="'data:image/png;base64,' + challenge.qr_code_png" width="184" height="184" alt="QR penyiapan akun TOTP">
      <details class="auth-totp-key">
        <summary>Tampilkan kunci penyiapan manual</summary>
        <code>{{ challenge.setup_key }}</code>
      </details>
    </template>
    <p v-else class="auth-description">Masukkan kode {{ recovery ? "pemulihan sekali pakai" : "6 digit dari aplikasi Authenticator" }}.</p>

    <label class="auth-field-label" for="login-totp-code">{{ recovery ? "Kode pemulihan" : "Kode verifikasi" }}</label>
    <input
      id="login-totp-code" ref="codeField" v-model.trim="code" class="auth-input auth-totp-code" type="text"
      :inputmode="recovery ? 'text' : 'numeric'" :autocomplete="recovery ? 'off' : 'one-time-code'"
      :maxlength="recovery ? 29 : 6" :pattern="recovery ? '(?:[0-9a-fA-F]{4}-?){5}[0-9a-fA-F]{4}' : '[0-9]{6}'" required
    >
    <button class="primary-button auth-submit" type="submit" :disabled="busy">
      {{ busy ? "Memverifikasi…" : "Verifikasi" }} <span aria-hidden="true">↗</span>
    </button>
    <div class="auth-totp-actions">
      <button type="button" :disabled="busy" @click="emit('restart')">Kembali ke login</button>
      <button v-if="!challenge.setup_required" type="button" :disabled="busy" @click="toggleRecovery">
        {{ recovery ? "Gunakan Authenticator" : "Gunakan kode pemulihan" }}
      </button>
    </div>
  </form>
</template>
