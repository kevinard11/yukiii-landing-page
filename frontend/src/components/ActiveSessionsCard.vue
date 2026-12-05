<script setup>
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { requestJson } from "../services/apiClient.js";
import { clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const sessions = ref([]);
const loading = ref(true);
const pending = ref(false);
const error = ref("");
const dateFormat = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" });

async function returnToLogin() {
  clearAuthSession();
  await router.replace({ name: "login" });
}

async function loadSessions() {
  loading.value = true;
  error.value = "";
  try {
    const result = await requestJson("/sessions");
    sessions.value = result.sessions || [];
  } catch (cause) {
    if (cause.status === 401) {
      await returnToLogin();
      return;
    }
    error.value = cause.message;
  } finally {
    loading.value = false;
  }
}

// Pemilik sesi dapat mencabut perangkat lain tanpa mengakhiri sesi yang sedang dipakai.
async function revoke(session) {
  const prompt = session ? "Cabut sesi ini?" : "Logout dari semua perangkat?";
  if (pending.value || !window.confirm(prompt)) return;
  pending.value = true;
  error.value = "";
  try {
    const path = session ? "/sessions/" + encodeURIComponent(session.session_id) : "/sessions";
    await requestJson(path, { method: "DELETE" });
    if (!session || session.current) {
      await returnToLogin();
      return;
    }
    await loadSessions();
  } catch (cause) {
    if (cause.status === 401) {
      await returnToLogin();
      return;
    }
    error.value = cause.message;
  } finally {
    pending.value = false;
  }
}

onMounted(loadSessions);
</script>

<template>
  <section class="user-profile-card profile-password active-sessions" aria-labelledby="active-sessions-title">
    <h2 id="active-sessions-title">Sesi aktif</h2>
    <p v-if="loading" role="status">Memuat sesi…</p>
    <p v-if="error" class="profile-password-error" role="alert">{{ error }}</p>
    <button v-if="error && !loading" type="button" @click="loadSessions">Muat ulang</button>
    <p v-if="!loading && !error && !sessions.length">Tidak ada sesi aktif yang tercatat.</p>
    <ul v-if="sessions.length">
      <li v-for="session in sessions" :key="session.session_id">
        <div>
          <strong>{{ session.current ? "Perangkat ini" : "Perangkat lain" }}</strong>
          <p>{{ session.user_agent || "Browser tidak diketahui" }}</p>
          <small>{{ session.source_ip || "IP tidak diketahui" }} · Terakhir aktif {{ dateFormat.format(new Date(session.last_seen_at)) }}</small>
        </div>
        <button type="button" :disabled="pending || loading" @click="revoke(session)">Cabut sesi</button>
      </li>
    </ul>
    <button v-if="sessions.length" type="button" :disabled="pending || loading" @click="revoke(null)">Logout semua perangkat</button>
  </section>
</template>

<style scoped>
.active-sessions ul {
  display: grid;
  gap: 1rem;
  margin: 1rem 0;
  padding: 0;
  list-style: none;
}

.active-sessions li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: .75rem;
  padding-bottom: .75rem;
  border-bottom: 1px solid currentColor;
  overflow-wrap: anywhere;
}

.active-sessions li p {
  margin: .25rem 0;
}
</style>
