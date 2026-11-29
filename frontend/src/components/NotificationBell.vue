<script setup>
// Lonceng notifikasi menyediakan daftar pesan dan jumlah yang belum dibaca untuk sesi saat ini.
import { onBeforeUnmount, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { listNotifications, markNotificationRead } from "../services/notificationService.js";
import { clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const root = ref(null);
const isOpen = ref(false);
const loading = ref(false);
const updatingID = ref(null);
const unreadCount = ref(0);
const notifications = ref([]);
const errorMessage = ref("");
let refreshTimer;
let redirectingToLogin = false;

// refreshUnreadCount meminta total dari backend tanpa mengunduh seluruh inbox.
async function refreshUnreadCount() {
  try {
    const result = await listNotifications({ unreadOnly: true, limit: 1 });
    unreadCount.value = Number(result.total) || 0;
  } catch (error) {
    handleUnauthorized(error);
  }
}

// loadNotifications mengambil isi inbox sekaligus jumlah unread agar badge selalu sesuai.
async function loadNotifications() {
  loading.value = true;
  errorMessage.value = "";
  const [listResult, unreadResult] = await Promise.allSettled([
    listNotifications({ limit: 20 }),
    listNotifications({ unreadOnly: true, limit: 1 }),
  ]);

  if (listResult.status === "fulfilled") {
    notifications.value = Array.isArray(listResult.value.items) ? listResult.value.items : [];
  } else {
    errorMessage.value = listResult.reason?.message || "Notifikasi tidak dapat dimuat.";
    handleUnauthorized(listResult.reason);
  }
  if (unreadResult.status === "fulfilled") {
    unreadCount.value = Number(unreadResult.value.total) || 0;
  } else {
    handleUnauthorized(unreadResult.reason);
  }
  loading.value = false;
}

// markRead memperbarui satu notifikasi lalu menyegarkan angka badge dari server.
async function markRead(notification) {
  if (notification.read_at || updatingID.value === notification.notification_id) return;
  updatingID.value = notification.notification_id;
  errorMessage.value = "";
  try {
    await markNotificationRead(notification.notification_id);
    notification.read_at = new Date().toISOString();
    unreadCount.value = Math.max(0, unreadCount.value - 1);
  } catch (error) {
    errorMessage.value = error.message || "Notifikasi tidak dapat diperbarui.";
    handleUnauthorized(error);
  } finally {
    updatingID.value = null;
  }
}

// handleUnauthorized menutup sesi lokal bila backend menolak cookie autentikasi.
function handleUnauthorized(error) {
  if (error?.status !== 401 || redirectingToLogin) return;
  redirectingToLogin = true;
  clearAuthSession();
  router.replace({ name: "login" });
}

// formatDate menampilkan waktu notifikasi dengan format lokal browser.
function formatDate(value) {
  if (!value) return "";
  return new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

// closeWhenClickedOutside menjaga popover tetap terbuka saat user berinteraksi di dalamnya.
function closeWhenClickedOutside(event) {
  if (root.value && !root.value.contains(event.target)) isOpen.value = false;
}

// Escape memberi cara keyboard untuk menutup panel notifikasi.
function closeOnEscape(event) {
  if (event.key === "Escape") isOpen.value = false;
}

function toggleNotifications() {
  isOpen.value = !isOpen.value;
  if (isOpen.value) loadNotifications();
}

onMounted(() => {
  refreshUnreadCount();
  refreshTimer = window.setInterval(refreshUnreadCount, 60_000);
  document.addEventListener("pointerdown", closeWhenClickedOutside);
  document.addEventListener("keydown", closeOnEscape);
});

onBeforeUnmount(() => {
  window.clearInterval(refreshTimer);
  document.removeEventListener("pointerdown", closeWhenClickedOutside);
  document.removeEventListener("keydown", closeOnEscape);
});
</script>

<template>
  <div ref="root" class="notification-shell">
    <button
      class="notification-bell-button"
      type="button"
      :aria-expanded="isOpen"
      aria-controls="notification-popover"
      :aria-label="unreadCount ? `${unreadCount} notifikasi belum dibaca` : 'Buka notifikasi'"
      title="Notifikasi"
      @click="toggleNotifications"
    >
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <path d="M18 9a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4" />
      </svg>
      <span v-if="unreadCount" class="notification-unread-badge" aria-hidden="true">{{ unreadCount > 99 ? "99+" : unreadCount }}</span>
    </button>

    <section v-if="isOpen" id="notification-popover" class="notification-popover" aria-label="Daftar notifikasi">
      <header class="notification-popover-header">
        <div><p>INBOX</p><h2>Notifikasi</h2></div>
        <span>{{ unreadCount }} belum dibaca</span>
      </header>
      <p v-if="errorMessage" class="notification-error" role="alert">{{ errorMessage }}</p>
      <p v-else-if="loading && notifications.length === 0" class="notification-empty" role="status">Memuat notifikasi…</p>
      <p v-else-if="notifications.length === 0" class="notification-empty">Belum ada notifikasi.</p>
      <ul v-else class="notification-list">
        <li v-for="notification in notifications" :key="notification.notification_id" :class="{ 'is-unread': !notification.read_at }">
          <div class="notification-item-copy">
            <span class="notification-item-title"><i v-if="!notification.read_at"></i>{{ notification.title }}</span>
            <p>{{ notification.message }}</p>
            <time :datetime="notification.created_at">{{ formatDate(notification.created_at) }}</time>
          </div>
          <button
            v-if="!notification.read_at"
            class="notification-mark-read"
            type="button"
            :disabled="updatingID === notification.notification_id"
            :aria-label="`Tandai ${notification.title} sudah dibaca`"
            title="Tandai sudah dibaca"
            @click="markRead(notification)"
          >✓</button>
        </li>
      </ul>
      <footer class="notification-popover-footer">
        <button type="button" :disabled="loading" @click="loadNotifications">Muat ulang</button>
      </footer>
    </section>
  </div>
</template>
