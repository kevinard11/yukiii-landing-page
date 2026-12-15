<script setup>
// Tampilkan kartu sesuai izin tiap service.
import { computed, onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { can } from "../stores/permissions.js";
import { requestJson } from "../services/apiClient.js";
import { authSession, clearAuthSession } from "../stores/authSession.js";

const statusLabels = {
  idle: "Memeriksa",
  checking: "Memeriksa",
  online: "Berjalan",
  offline: "Tidak tersedia",
  unconfigured: "Belum dikonfigurasi",
};
const probeStatuses = { ok: "online", not_configured: "unconfigured" };
const router = useRouter();
const checkedAt = ref("");


// Setiap service menyimpan hasilnya sendiri agar kegagalan satu dependency tidak menutupi hasil lain.
const cards = [
  { key: "frontend", label: "FRONTEND", title: "Vue.js", icon: "V" },
  { key: "backend", label: "BACKEND", title: "Go API", icon: "Go" },
  { key: "minio", label: "OBJECT STORAGE", title: "MinIO", icon: "S3" },
  { key: "wazuh", label: "SECURITY MONITORING", title: "Wazuh", icon: "W" },
  { key: "minesweeper", label: "GAME", title: "Minesweeper", icon: "✷" },
  { key: "traefik", label: "REVERSE PROXY", title: "Traefik", icon: "T" },
  { key: "nginx", label: "GATEWAY ROLLBACK", title: "Nginx", icon: "N" },
];
const healthCards = computed(() => cards.filter(({ key }) => can(`healthcheck_${key}`)));
const serviceStates = reactive(Object.fromEntries(cards.map(({key}) => [key, {status: "idle", message: ""}])));
const isChecking = computed(() => healthCards.value.some(({key}) => serviceStates[key].status === "checking"));
let redirectingToLogin = false;

// Refresh menjalankan API healthcheck secara terpisah agar setiap dependency punya endpoint sendiri.
async function refreshHealthcheck() {
  checkedAt.value = "";
  await Promise.all(healthCards.value.map(({key, title}) => {
    serviceStates[key].status = "checking";
    const path = key === "backend" ? "/api/health" : `/api/health/${key}`;
    return loadService(key, () => requestJson(path), `Memeriksa ${title}…`);
  }));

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
    const result = await request();
    serviceStates[service].status = probeStatuses[result.status] ?? "offline";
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

onMounted(refreshHealthcheck);
</script>

<template>
  <main class="dashboard-page healthcheck-page">
    <section class="content-width dashboard-welcome">
      <div>
        <p class="dashboard-eyebrow"><span class="dashboard-eyebrow-mark"></span> SYSTEM HEALTH</p>
        <h1>Halo, {{ authSession.user?.username || "Admin" }}<span>.</span></h1>
        <p class="dashboard-lead">Status aplikasi, reverse proxy, penyimpanan, dan layanan pendukung KevInside.</p>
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
            <i></i>{{ statusLabels[serviceStates[card.key].status] }}
          </span>
        </article>
      </div>

      <p v-if="checkedAt" class="health-check-time" aria-live="polite">Pengecekan terakhir: {{ checkedAt }}</p>
    </section>
  </main>
</template>
