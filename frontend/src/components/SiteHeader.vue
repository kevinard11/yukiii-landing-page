<script setup>
// ref mengelola menu mobile; isAuthenticated membuat label header mengikuti status login.
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import BrandMark from "./BrandMark.vue";
import SiteThemeToggle from "./SiteThemeToggle.vue";
import { clearAuthSession, isAuthenticated } from "../stores/authSession.js";
import { logoutSession } from "../services/authService.js";

defineProps({ dark: Boolean });
defineEmits(["toggle-theme"]);

const menuOpen = ref(false);
const router = useRouter();
const logoutError = ref("");
const menuItems = [
  { label: "Home", route: "/", icon: "M3 10 12 3l9 7v10H15v-7H9v7H3Z" },
  { label: "Profile", route: "/profile", icon: "M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0ZM4 21a8 7 0 0 1 16 0" },
  { label: "Project", route: "/projects", icon: "M3 19V5h7l2 3h9v11ZM10 11l-2 2 2 2m4-4 2 2-2 2" },
  { label: "Portofolio", route: "/portfolio", icon: "M3 7h18v13H3ZM8 7V4h8v3M3 12q9 4 18 0m-9 1v3" },
  { label: "Feature", route: "/features", child: "try-features", icon: "M3 3h7v7H3ZM14 14h7v7h-7ZM3 14h7v7H3ZM17.5 3v7M14 6.5h7" },
  { label: "Playground", route: "/playground", child: "playground-minesweeper", icon: "M7 6h10q3 0 4 6l1 5q0 4-4 1l-3-3H9l-3 3q-4 3-4-1l1-5q1-6 4-6ZM6 11h4m-2-2v4m7-1h.1M18 10h.1" },
];
const loginItem = { label: "Login", route: "/login", icon: "M14 3h6v18h-6M3 12h12m-5-5 5 5-5 5" };
const navigationItems = computed(() => isAuthenticated.value ? menuItems : [...menuItems, loginItem]);

// Tutup menu setelah navigasi agar drawer mobile tidak menutupi halaman tujuan.
function closeMenu() {
  menuOpen.value = false;
}

// Logout meminta backend menghapus cookie, lalu mengembalikan header ke status publik.
async function logout() {
  closeMenu();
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
  // Kembali ke landing page publik agar user tidak tertahan di dashboard setelah logout.
  await router.push("/");
}
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <div class="site-brand-group">
        <BrandMark />
        <SiteThemeToggle :dark="dark" @toggle="$emit('toggle-theme')" />
      </div>

      <!-- Tombol ini hanya tampil pada layar kecil untuk membuka daftar navigasi. -->
      <button
        class="menu-toggle"
        type="button"
        :aria-expanded="menuOpen"
        :aria-label="menuOpen ? 'Tutup menu navigasi' : 'Buka menu navigasi'"
        aria-controls="public-navigation"
        @click="menuOpen = !menuOpen"
      >
        <span></span>
        <span></span>
      </button>

      <nav
        id="public-navigation"
        class="main-nav"
        :class="{ 'is-open': menuOpen }"
        aria-label="Navigasi utama"
      >
        <RouterLink
          v-for="item in navigationItems"
          :key="item.route"
          :to="item.route"
          class="nav-icon"
          :class="{ 'is-active': (item.child && item.child === $route.name) || (item.route === '/playground' && $route.name === 'playground-capsah'), 'login-button': item === loginItem }"
          :aria-label="item.label"
          exact-active-class="is-active"
          @click="closeMenu"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="item.icon" /></svg>
        </RouterLink>
        <template v-if="isAuthenticated">
          <RouterLink class="nav-icon workspace-switch" to="/dashboard" aria-label="Ruang kerja" @click="closeMenu">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M3 3h7v10H3zM14 3h7v6h-7zM3 17h7v4H3zM14 13h7v8h-7z" />
            </svg>
          </RouterLink>
          <button class="login-button" type="button" @click="logout">Logout</button>
        </template>
      </nav>
      <p v-if="logoutError" class="auth-error" role="alert">{{ logoutError }}</p>
    </div>
  </header>
</template>
