<script setup>
// Sidebar menyimpan state terbuka atau ringkas untuk tampilan menu setelah login.
import { ref } from "vue";
import { useRouter } from "vue-router";
import { authSession, clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const sidebarExpanded = ref(window.innerWidth > 760);

// Menu dashboard memiliki route sendiri agar fiturnya terpisah dari navigasi landing page.
const menuItems = [
  { label: "Home", route: "/dashboard", icon: "⌂" },
  { label: "To-Do", route: "/dashboard/todo", icon: "✓" },
  { label: "Pages", route: "/dashboard/pages", icon: "▤" },
  { label: "Album", route: "/dashboard/album", icon: "▧" },
  { label: "Settings", route: "/dashboard/settings", icon: "⚙" },
];

// Toggle mengubah sidebar antara mode logo saja dan logo beserta label menu.
function toggleSidebar() {
  sidebarExpanded.value = !sidebarExpanded.value;
}

// Logout menghapus sesi browser sebelum kembali ke halaman landing publik.
function logout() {
  clearAuthSession();
  router.replace("/");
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
        <RouterLink
          v-for="item in menuItems"
          :key="item.route"
          :to="item.route"
          class="authenticated-nav-link"
          exact-active-class="is-active"
          :title="item.label"
        >
          <span class="authenticated-nav-icon" aria-hidden="true">{{ item.icon }}</span>
          <span v-if="sidebarExpanded" class="authenticated-nav-label">{{ item.label }}</span>
        </RouterLink>
      </nav>

      <div class="authenticated-sidebar-bottom">
        <div class="authenticated-user">
          <span class="authenticated-user-avatar" aria-hidden="true">{{ authSession.user?.username?.slice(0, 1).toUpperCase() || "U" }}</span>
          <span v-if="sidebarExpanded" class="authenticated-user-name">{{ authSession.user?.username || "User" }}</span>
        </div>
        <button class="authenticated-nav-link authenticated-logout" type="button" title="Logout" @click="logout">
          <span class="authenticated-nav-icon" aria-hidden="true">↪</span>
          <span v-if="sidebarExpanded" class="authenticated-nav-label">Logout</span>
        </button>
      </div>
    </aside>

    <div class="authenticated-main">
      <RouterView />
      <footer class="authenticated-footer">
        <div class="authenticated-footer-main">
          <RouterLink class="authenticated-footer-brand" to="/dashboard" aria-label="Yukiii, kembali ke Home">
            <img src="/assets/yukiii-logo.svg" alt="Yukiii" />
            <span>Yukiii</span>
          </RouterLink>
          <div class="authenticated-footer-support">
            <span>SUPPORT</span>
            <!-- Alamat support mengikuti footer landing page dan dapat diganti saat alamat resmi tersedia. -->
            <a href="mailto:support@kevinside.local">Hubungi support</a>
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
