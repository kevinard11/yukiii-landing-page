<script setup>
// ref menyimpan input dan state request tanpa membuat state global yang tidak diperlukan.
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import BrandMark from "../components/BrandMark.vue";
import LoginTOTPForm from "../components/LoginTOTPForm.vue";
import { login, readLoginSession, verifyLoginTOTP } from "../services/authService.js";
import { saveAuthSession } from "../stores/authSession.js";

const route = useRoute();
const router = useRouter();
const identityType = ref("username");
const identifier = ref("");
const password = ref("");
const isSubmitting = ref(false);
const errorMessage = ref("");
const challenge = ref(null);
const recoveryCodes = ref([]);

async function openWorkspace(user) {
  // Cookie HttpOnly sudah dibuat backend. Simpan hanya profil akun di memori Vue.
  saveAuthSession(user);
  const requestedRoute = route.query.redirect;
  const nextRoute =
    typeof requestedRoute === "string" &&
    requestedRoute.startsWith("/") &&
    !requestedRoute.startsWith("//")
      ? requestedRoute
      : "/dashboard";
  await router.push(nextRoute);
}

async function submitTOTP(code) {
  errorMessage.value = "";
  isSubmitting.value = true;
  try {
    const result = await verifyLoginTOTP(challenge.value.challenge_token, code);
    // Segera hapus QR, setup key, dan challenge dari state saat verifikasi selesai.
    challenge.value = null;
    if (result.recovery_codes?.length) {
      recoveryCodes.value = result.recovery_codes;
      return;
    }
    await continueLogin();
  } catch (error) {
    errorMessage.value = error.message || "Verifikasi tidak berhasil.";
  } finally {
    isSubmitting.value = false;
  }
}

async function continueLogin() {
  isSubmitting.value = true;
  errorMessage.value = "";
  try {
    const session = await readLoginSession();
    await openWorkspace(session.user);
    recoveryCodes.value = [];
  } catch (error) {
    errorMessage.value = error.message || "Sesi tidak dapat dibuka.";
  } finally {
    isSubmitting.value = false;
  }
}

function restartLogin() {
  challenge.value = null;
  password.value = "";
  errorMessage.value = "";
}

// Submit memeriksa backend lewat service, lalu menyimpan profil sementara setelah backend membuat cookie.
async function submitLogin() {
  errorMessage.value = "";
  isSubmitting.value = true;

  try {
    const result = await login({
      identityType: identityType.value,
      identifier: identifier.value.trim(),
      password: password.value,
    });

    password.value = "";
    if (result.challenge_token) {
      challenge.value = result;
      return;
    }
    await openWorkspace(result.user);
  } catch (error) {
    errorMessage.value = error.message || "Login gagal. Silakan coba kembali.";
  } finally {
    // Pastikan tombol aktif lagi, baik request berhasil maupun gagal.
    isSubmitting.value = false;
  }
}
</script>

<template>
  <main class="auth-page">
    <section class="auth-card" aria-labelledby="login-title">
      <RouterLink class="auth-brand-link" to="/" aria-label="Kembali ke Home"><BrandMark /></RouterLink>
      <p class="auth-eyebrow">SELAMAT DATANG KEMBALI</p>
      <h1 id="login-title">{{ recoveryCodes.length ? "Simpan kode pemulihan" : challenge ? challenge.setup_required ? "Aktifkan TOTP" : "Verifikasi dua langkah" : "Masuk ke ruang Anda." }}</h1>
      <p v-if="!challenge && !recoveryCodes.length" class="auth-description">Gunakan username atau email yang terdaftar untuk melanjutkan.</p>

      <div v-if="route.query.signup === 'success'" class="auth-success" role="status">
        Akun berhasil dibuat. Silakan login dengan username atau email dan password Anda.
      </div>
      <div v-if="route.query.passwordChanged === '1'" class="auth-success" role="status">
        Password berhasil diganti. Silakan masuk kembali dengan password baru.
      </div>
      <div v-if="route.query.totpChanged === '1' && !challenge && !recoveryCodes.length" class="auth-success" role="status">
        Kebijakan TOTP berubah. Masuk kembali untuk melanjutkan.
      </div>
      <div v-if="errorMessage" class="auth-error" role="alert">{{ errorMessage }}</div>

      <LoginTOTPForm
        v-if="challenge" :challenge="challenge" :busy="isSubmitting"
        @verify="submitTOTP" @restart="restartLogin"
      />
      <section v-else-if="recoveryCodes.length" class="auth-recovery">
        <p class="auth-description">Simpan kode ini di tempat aman untuk saat Anda kehilangan akses ke Authenticator. Setiap kode hanya bisa dipakai sekali.</p>
        <ul class="auth-recovery-codes">
          <li v-for="code in recoveryCodes" :key="code"><code>{{ code.match(/.{4}/g).join('-') }}</code></li>
        </ul>
        <button class="primary-button auth-submit" type="button" :disabled="isSubmitting" @click="continueLogin">Saya sudah menyimpan kode <span aria-hidden="true">↗</span></button>
      </section>

      <form v-else class="auth-form" @submit.prevent="submitLogin">
        <fieldset class="identity-choice">
          <legend>Login menggunakan</legend>
          <label :class="{ selected: identityType === 'username' }">
            <input v-model="identityType" type="radio" value="username" /> Username
          </label>
          <label :class="{ selected: identityType === 'email' }">
            <input v-model="identityType" type="radio" value="email" /> Email
          </label>
        </fieldset>

        <label class="auth-field-label" for="login-identifier">{{ identityType === "username" ? "Username" : "Email" }}</label>
        <input
          id="login-identifier"
          v-model="identifier"
          class="auth-input"
          :type="identityType === 'email' ? 'email' : 'text'"
          :autocomplete="identityType === 'email' ? 'email' : 'username'"
          :placeholder="identityType === 'email' ? 'nama@email.com' : 'Username Anda'"
          required
        />

        <label class="auth-field-label" for="login-password">Password</label>
        <input id="login-password" v-model="password" class="auth-input" type="password" autocomplete="current-password" placeholder="Masukkan password" required />

        <button class="primary-button auth-submit" type="submit" :disabled="isSubmitting">
          {{ isSubmitting ? "Memeriksa backend…" : "Login" }} <span aria-hidden="true">↗</span>
        </button>
      </form>

      <p v-if="!challenge && !recoveryCodes.length" class="auth-switch">Belum punya akun? <RouterLink to="/signup">Buat akun</RouterLink></p>
    </section>
  </main>
</template>
