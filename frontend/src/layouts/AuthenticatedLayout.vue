<script setup>
// Sidebar menyimpan state terbuka atau ringkas untuk tampilan menu setelah login.
import { computed, onBeforeUnmount, ref } from "vue";
import { useRouter } from "vue-router";
import { sources } from "../utils/workspaceItems.js";
import GlobalSearch from "../components/GlobalSearch.vue";
import NotificationBell from "../components/NotificationBell.vue";
import { authSession, clearAuthSession } from "../stores/authSession.js";
import { canOpen } from "../stores/permissions.js";
import { navigationFor } from "../router/privateNavigation.js";
import { logoutSession } from "../services/authService.js";

const router = useRouter();
const logoutError = ref("");
const narrow = window.matchMedia("(max-width: 760px)");
const sidebarExpanded = ref(!narrow.matches);
function collapseOnMobile() {
  if (narrow.matches) sidebarExpanded.value = false;
}
narrow.addEventListener("change", collapseOnMobile);
onBeforeUnmount(() => narrow.removeEventListener("change", collapseOnMobile));
const expandedMenuGroups = ref({ Home: true, Game: true, Fitur: true, Admin: true });

// Perubahan izin mengubah menu karena canOpen membaca store reaktif.
const menuGroups = computed(() => navigationFor(canOpen));

// Toggle mengubah sidebar antara mode logo saja dan logo beserta label menu.
function toggleSidebar() {
  sidebarExpanded.value = !sidebarExpanded.value;
}

// Toggle membuka atau meringkas satu kelompok menu tanpa mengubah kelompok lainnya.
function toggleMenuGroup(groupLabel) {
  expandedMenuGroups.value[groupLabel] = !expandedMenuGroups.value[groupLabel];
}

// Gulirkan konten halaman ke bagian paling atas dari tautan footer.
function scrollToTop() {
  window.scrollTo({ top: 0, behavior: "smooth" });
}

// Logout menghapus cookie di backend dan profil sementara sebelum kembali ke halaman publik.
async function logout() {
  logoutError.value = "";
  try {
    await logoutSession();
  } catch (error) {
    if (error.status !== 401) {
      logoutError.value = "Logout belum berhasil. Silakan coba lagi.";
      return;
    }
  }
  clearAuthSession();
  await router.replace("/");
}
</script>

<template>
  <div class="authenticated-layout" :class="sidebarExpanded ? 'sidebar-expanded' : 'sidebar-collapsed'">
    <aside class="authenticated-sidebar" aria-label="Navigasi aplikasi setelah login">
      <div class="sidebar-brand-row">
        <RouterLink class="authenticated-brand" to="/dashboard" title="KevInside Home">
          <img src="/assets/kevinside-logo.svg" alt="" />
          <span v-if="sidebarExpanded">KevInside</span>
        </RouterLink>
        <button
          class="sidebar-toggle"
          type="button"
          :aria-label="sidebarExpanded ? 'Ciutkan menu' : 'Tampilkan nama menu'"
          :aria-expanded="sidebarExpanded"
          :title="sidebarExpanded ? 'Ciutkan menu' : 'Tampilkan nama menu'"
          @click="toggleSidebar"
        >
          <span aria-hidden="true">{{ sidebarExpanded ? "‹" : "☰" }}</span>
        </button>
      </div>

      <nav class="authenticated-nav" aria-label="Menu utama">
        <section v-for="group in menuGroups" :key="group.label" class="authenticated-nav-group" :aria-label="group.label">
          <button
            v-if="sidebarExpanded"
            class="authenticated-nav-group-toggle"
            type="button"
            :aria-expanded="expandedMenuGroups[group.label]"
            @click="toggleMenuGroup(group.label)"
          >
            <span>{{ group.label }}</span><span aria-hidden="true">{{ expandedMenuGroups[group.label] ? "⌄" : "›" }}</span>
          </button>
          <div v-if="expandedMenuGroups[group.label] || !sidebarExpanded" class="authenticated-nav-group-items">
            <RouterLink
              v-for="item in group.items"
              :key="item.route"
              :to="item.route"
              class="authenticated-nav-link"
              exact-active-class="is-active"
              :title="item.label"
            >
              <span class="authenticated-nav-icon" aria-hidden="true">{{ item.icon }}</span>
              <span v-if="sidebarExpanded" class="authenticated-nav-label">{{ item.label }}</span>
            </RouterLink>
          </div>
        </section>
      </nav>

      <div class="authenticated-sidebar-bottom">
        <RouterLink class="authenticated-user" to="/dashboard/profile" title="Lihat profil saya" aria-label="Lihat profil saya">
          <span class="authenticated-user-avatar" aria-hidden="true">{{ authSession.user?.username?.slice(0, 1).toUpperCase() || "U" }}</span>
          <span v-if="sidebarExpanded" class="authenticated-user-name">{{ authSession.user?.username || "User" }}</span>
        </RouterLink>
      </div>
    </aside>

    <div class="authenticated-main">
      <header class="authenticated-topbar">
        <GlobalSearch v-if="Object.keys(sources).some(canOpen)" />
        <span class="authenticated-topbar-user">Masuk sebagai <strong>{{ authSession.user?.username || "User" }}</strong></span>
        <RouterLink class="topbar-action public-switch" to="/" aria-label="Beranda publik">
          <svg aria-hidden="true" viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.7">
            <circle cx="12" cy="12" r="9" />
            <ellipse cx="12" cy="12" rx="4" ry="9" />
            <path d="M3 12h18" />
          </svg>
        </RouterLink>
        <button class="topbar-action authenticated-logout" type="button" aria-label="Logout" @click="logout">
          <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M14 3h6v18h-6M15 12H3m5-5-5 5 5 5" />
          </svg>
        </button>
        <NotificationBell />
      </header>
      <p v-if="logoutError" class="profile-password-error" role="alert">{{ logoutError }}</p>
      <RouterView />
      <footer class="authenticated-footer">
        <div class="authenticated-footer-main">
          <div class="authenticated-footer-brand-column">
            <RouterLink class="authenticated-footer-brand" to="/dashboard" aria-label="Yukiii, kembali ke Home">
              <img src="/assets/yukiii-logo.svg" alt="Yukiii" />
              <span>Yukiii</span>
            </RouterLink>
            <p class="authenticated-footer-tagline">Ruang mengembangkan ide</p>
          </div>
          <div class="authenticated-footer-support">
            <span>SUPPORT</span>
            <a href="mailto:kevinard710@gmail.com">Hubungi support</a>
            <a href="#top" @click.prevent="scrollToTop">Kembali ke atas ↑</a>
          </div>
        </div>
        <div class="authenticated-footer-bottom">
          <span>© 2026 Yukiii</span>
          <span>Made with intention <b aria-hidden="true">✳</b></span>
        </div>
      </footer>
    </div>
  </div>
</template>
