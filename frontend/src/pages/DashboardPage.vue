<script setup>
// Home user biasa sengaja tidak memuat healthcheck yang hanya ditujukan untuk admin.
import { computed, onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { getBackendHealth, getMinioHealth, getWazuhHealth } from "../services/systemService.js";
import { authSession, clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const checkedAt = ref("");
const isAdmin = computed(() => authSession.user?.role?.role_name === "admin");

// Setiap service menyimpan hasilnya sendiri agar kegagalan satu dependency tidak menutupi hasil lain.
const serviceStates = reactive({
  frontend: { status: "online", message: "Antarmuka KevInside berhasil dimuat di browser." },
  backend: { status: "checking", message: "Memeriksa koneksi backend Go…" },
  minio: { status: "checking", message: "Memeriksa koneksi MinIO…" },
  wazuh: { status: "checking", message: "Memeriksa koneksi Wazuh…" },
});

// Kartu dibentuk dari daftar supaya service tambahan dapat ditampilkan tanpa menggandakan markup.
const healthCards = [
  { key: "frontend", label: "FRONTEND", title: "Vue.js", icon: "V" },
  { key: "backend", label: "BACKEND", title: "Go API", icon: "Go" },
  { key: "minio", label: "OBJECT STORAGE", title: "MinIO", icon: "S3" },
  { key: "wazuh", label: "SECURITY MONITORING", title: "Wazuh", icon: "W" },
];
const isChecking = computed(() => Object.values(serviceStates).some((item) => item.status === "checking"));
let redirectingToLogin = false;

// Refresh menjalankan API healthcheck secara terpisah agar setiap dependency punya endpoint sendiri.
async function refreshHealthcheck() {
  if (!isAdmin.value) return;

  checkedAt.value = "";
  for (const service of ["backend", "minio", "wazuh"]) {
    serviceStates[service].status = "checking";
  }

  await Promise.all([
    loadService("backend", getBackendHealth, "Memeriksa koneksi backend Go…"),
    loadService("minio", getMinioHealth, "Memeriksa koneksi MinIO…"),
    loadService("wazuh", getWazuhHealth, "Memeriksa koneksi Wazuh…"),
  ]);

  // Tampilkan waktu setelah seluruh permintaan selesai, termasuk saat service sedang offline.
  checkedAt.value = new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date());
}

// loadService mengubah kegagalan satu endpoint menjadi status offline tanpa menghentikan pemeriksaan lain.
async function loadService(service, request, checkingMessage) {
  serviceStates[service].message = checkingMessage;

  try {
    const result = await request(authSession.token);
    serviceStates[service].status = result.status === "ok" ? "online" : "offline";
    serviceStates[service].message = result.message || (result.status === "ok" ? "Service berjalan." : "Service tidak tersedia.");
  } catch (error) {
    // Token yang sudah tidak valid mengakhiri sesi dan membawa user kembali ke login.
    if (error.status === 401) {
      if (!redirectingToLogin) {
        redirectingToLogin = true;
        clearAuthSession();
        await router.replace({ name: "login" });
      }
      return;
    }

    serviceStates[service].status = "offline";
    serviceStates[service].message = error.message || "Service tidak dapat dihubungi.";
  }
}

// Healthcheck tidak dijalankan pada Home user agar status dependency tetap khusus admin.
onMounted(() => {
  if (isAdmin.value) refreshHealthcheck();
});
</script>

<template>
  <main v-if="!isAdmin" class="dashboard-page dashboard-page-empty" aria-label="Home"></main>

  <main v-else class="dashboard-page">
    <section class="content-width dashboard-welcome">
      <div>
        <p class="dashboard-eyebrow"><span class="dashboard-eyebrow-mark"></span> KEVINSIDE WORKSPACE</p>
        <h1>Halo, {{ authSession.user?.username || "Admin" }}<span>.</span></h1>
        <p class="dashboard-lead">Ringkasan kondisi aplikasi dan service yang digunakan KevInside.</p>
      </div>
      <div class="dashboard-welcome-art" aria-hidden="true"><span>K</span><i></i><b>✳</b></div>
    </section>

    <section class="content-width system-status-section" aria-labelledby="system-status-title">
      <div class="system-status-heading">
        <div><p class="dashboard-eyebrow">SYSTEM CHECK</p><h2 id="system-status-title">Status service KevInside.</h2></div>
        <button class="health-refresh-button" type="button" :disabled="isChecking" @click="refreshHealthcheck">
          {{ isChecking ? "Memeriksa…" : "Periksa kembali" }} <span aria-hidden="true">↻</span>
        </button>
      </div>

      <div class="health-card-grid">
        <article v-for="card in healthCards" :key="card.key" class="health-card">
          <div class="health-card-icon" :class="`${card.key}-health-icon`">{{ card.icon }}</div>
          <div class="health-card-content">
            <p class="health-card-label">{{ card.label }}</p>
            <h3>{{ card.title }}</h3>
            <p>{{ serviceStates[card.key].message }}</p>
          </div>
          <span class="health-status-pill" :class="`is-${serviceStates[card.key].status}`">
            <i></i>{{ serviceStates[card.key].status === "online" ? "Berjalan" : serviceStates[card.key].status === "offline" ? "Tidak tersedia" : "Memeriksa" }}
          </span>
        </article>
      </div>

      <p v-if="checkedAt" class="health-check-time" aria-live="polite">Pengecekan terakhir: {{ checkedAt }}</p>
    </section>
  </main>
</template>
