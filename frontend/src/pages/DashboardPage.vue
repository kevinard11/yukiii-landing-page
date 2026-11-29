<script setup>
// onMounted memulai healthcheck setelah halaman dashboard tampil di browser.
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { getBackendHealth } from "../services/systemService.js";
import { authSession, clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const backendState = ref("checking");
const backendMessage = ref("Memeriksa koneksi backend Go…");
const checkedAt = ref("");

// Refresh memanggil endpoint health memakai JWT yang baru diterima saat login.
async function refreshHealthcheck() {
  backendState.value = "checking";
  backendMessage.value = "Memeriksa koneksi backend Go…";

  try {
    const result = await getBackendHealth(authSession.token);
    backendState.value = "online";
    backendMessage.value = result.message || "Backend Go berjalan.";
    checkedAt.value = new Intl.DateTimeFormat("id-ID", {
      dateStyle: "medium",
      timeStyle: "short",
    }).format(new Date());
  } catch (error) {
    // Token 401 sudah tidak berlaku; hapus sesi dan minta user login kembali.
    if (error.status === 401) {
      clearAuthSession();
      await router.replace({ name: "login" });
      return;
    }

    backendState.value = "offline";
    backendMessage.value = error.message || "Backend Go belum dapat dihubungi.";
    checkedAt.value = new Intl.DateTimeFormat("id-ID", {
      dateStyle: "medium",
      timeStyle: "short",
    }).format(new Date());
  }
}

// Jalankan pengecekan awal sekali saat dashboard dibuka setelah login.
onMounted(refreshHealthcheck);
</script>

<template>
  <main class="dashboard-page">
    <section class="content-width dashboard-welcome">
      <div>
        <p class="dashboard-eyebrow"><span class="dashboard-eyebrow-mark"></span> KEVINSIDE WORKSPACE</p>
        <h1>Halo, {{ authSession.user?.username || "User" }}<span>.</span></h1>
        <p class="dashboard-lead">Selamat datang di KevInside. Aplikasi siap menemani Anda merencanakan, mencatat, dan mengelola berbagai hal.</p>
      </div>
      <div class="dashboard-welcome-art" aria-hidden="true"><span>K</span><i></i><b>✳</b></div>
    </section>

    <section class="content-width system-status-section" aria-labelledby="system-status-title">
      <div class="system-status-heading">
        <div><p class="dashboard-eyebrow">SYSTEM CHECK</p><h2 id="system-status-title">Semua layanan penting, dalam satu pandangan.</h2></div>
        <button class="health-refresh-button" type="button" :disabled="backendState === 'checking'" @click="refreshHealthcheck">
          {{ backendState === "checking" ? "Memeriksa…" : "Periksa kembali" }} <span aria-hidden="true">↻</span>
        </button>
      </div>

      <div class="health-card-grid">
        <article class="health-card frontend-health-card">
          <div class="health-card-icon frontend-health-icon">V</div>
          <div class="health-card-content"><p class="health-card-label">FRONTEND</p><h3>Vue.js</h3><p>Antarmuka KevInside berhasil dimuat di browser.</p></div>
          <span class="health-status-pill is-online"><i></i> Berjalan</span>
        </article>

        <article class="health-card backend-health-card">
          <div class="health-card-icon backend-health-icon">Go</div>
          <div class="health-card-content"><p class="health-card-label">BACKEND</p><h3>Go API</h3><p>{{ backendMessage }}</p></div>
          <span class="health-status-pill" :class="backendState === 'online' ? 'is-online' : backendState === 'offline' ? 'is-offline' : 'is-checking'"><i></i>{{ backendState === "online" ? "Berjalan" : backendState === "offline" ? "Tidak tersedia" : "Memeriksa" }}</span>
        </article>
      </div>

      <p v-if="checkedAt" class="health-check-time" aria-live="polite">Pengecekan backend terakhir: {{ checkedAt }}</p>
    </section>

    <section class="content-width dashboard-next-step">
      <div class="next-step-mark" aria-hidden="true">✳</div>
      <div><p class="dashboard-eyebrow">RUANG ANDA SUDAH SIAP</p><h2>Mulai dari hal yang ingin Anda kerjakan.</h2><p>Ini adalah halaman pemeriksaan awal. Tampilan utama setelah login akan dikembangkan berikutnya.</p></div>
    </section>
  </main>
</template>
