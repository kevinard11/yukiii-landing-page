<script setup>
// ref menyimpan nilai form signup dan status yang ditampilkan kepada user.
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import BrandMark from "../components/BrandMark.vue";
import { signup } from "../services/authService.js";

const router = useRouter();
const username = ref("");
const email = ref("");
const password = ref("");
const confirmPassword = ref("");
const isSubmitting = ref(false);
const errorMessage = ref("");

// computed menerangkan aturan password backend sebelum form dikirim.
const passwordMeetsPolicy = computed(() => {
  const value = password.value;
  return (
    Array.from(value).length >= 8 &&
    new TextEncoder().encode(value).length <= 72 &&
    /\p{Ll}/u.test(value) &&
    /\p{Lu}/u.test(value) &&
    /\p{N}/u.test(value) &&
    /[\p{P}\p{S}]/u.test(value)
  );
});

// Submit memvalidasi password dan mengirim payload yang sesuai kontrak POST /signup.
async function submitSignup() {
  errorMessage.value = "";

  if (!passwordMeetsPolicy.value) {
    errorMessage.value = "Password minimal 8 karakter dan harus berisi huruf kecil, huruf besar, angka, serta simbol.";
    return;
  }

  if (password.value !== confirmPassword.value) {
    errorMessage.value = "Konfirmasi password belum sama.";
    return;
  }

  isSubmitting.value = true;
  try {
    await signup({ username: username.value.trim(), email: email.value.trim(), password: password.value });
    // Signup tidak membuat sesi otomatis; user diarahkan ke halaman login setelah akun dibuat.
    await router.replace({ name: "login", query: { signup: "success" } });
  } catch (error) {
    errorMessage.value = error.message || "Pendaftaran gagal. Silakan coba kembali.";
  } finally {
    // Pulihkan form setelah request selesai agar user dapat mencoba lagi bila gagal.
    isSubmitting.value = false;
  }
}
</script>

<template>
  <main class="auth-page auth-page-signup">
    <section class="auth-card auth-card-signup" aria-labelledby="signup-title">
      <RouterLink class="auth-brand-link" to="/" aria-label="Kembali ke Home"><BrandMark /></RouterLink>
      <p class="auth-eyebrow">MULAI DI SINI</p>
      <h1 id="signup-title">Buat ruang Anda.</h1>
      <p class="auth-description">Daftar dengan username, email, dan password. Setelah akun dibuat, Anda akan login terlebih dahulu.</p>
      <div v-if="errorMessage" class="auth-error" role="alert">{{ errorMessage }}</div>

      <form class="auth-form" @submit.prevent="submitSignup">
        <label class="auth-field-label" for="signup-username">Username</label>
        <input id="signup-username" v-model="username" class="auth-input" type="text" autocomplete="username" maxlength="100" placeholder="Username Anda" required />

        <label class="auth-field-label" for="signup-email">Email</label>
        <input id="signup-email" v-model="email" class="auth-input" type="email" autocomplete="email" placeholder="nama@email.com" required />

        <label class="auth-field-label" for="signup-password">Password</label>
        <input id="signup-password" v-model="password" class="auth-input" type="password" autocomplete="new-password" required />
        <p class="password-guidance" :class="{ 'password-guidance-valid': passwordMeetsPolicy }">Minimal 8 karakter, huruf kecil dan besar, angka, serta simbol.</p>

        <label class="auth-field-label" for="signup-confirm-password">Konfirmasi password</label>
        <input id="signup-confirm-password" v-model="confirmPassword" class="auth-input" type="password" autocomplete="new-password" required />

        <button class="primary-button auth-submit" type="submit" :disabled="isSubmitting">
          {{ isSubmitting ? "Memeriksa backend…" : "Buat akun" }} <span aria-hidden="true">↗</span>
        </button>
      </form>

      <p class="auth-switch">Sudah punya akun? <RouterLink to="/login">Login</RouterLink></p>
    </section>
  </main>
</template>
