<script setup>
// ref mengelola menu mobile; authSession membuat label header mengikuti status login.
import { ref } from "vue";
import { useRouter } from "vue-router";
import BrandMark from "./BrandMark.vue";
import SiteThemeToggle from "./SiteThemeToggle.vue";
import { authSession, clearAuthSession, isAuthenticated } from "../stores/authSession.js";
import { logoutSession } from "../services/authService.js";

defineProps({ dark: Boolean });
defineEmits(["toggle-theme"]);

const menuOpen = ref(false);
const router = useRouter();
const logoutError = ref("");
const navigationItems = [
  { label: "Home", route: "/" },
  { label: "Profile", route: "/profile" },
  { label: "Project", route: "/projects" },
  { label: "Portofolio", route: "/portfolio" },
  { label: "Feature", route: "/features" },
  { label: "Enjoy", route: "/enjoy" },
];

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
        aria-label="Buka menu navigasi"
        @click="menuOpen = !menuOpen"
      >
        <span></span>
        <span></span>
      </button>

      <nav
        class="main-nav"
        :class="{ 'is-open': menuOpen }"
        aria-label="Navigasi utama"
      >
        <RouterLink
          v-for="item in navigationItems"
          :key="item.route"
          :to="item.route"
          exact-active-class="is-active"
          @click="closeMenu"
        >
          {{ item.label }}
        </RouterLink>
        <template v-if="!isAuthenticated">
          <RouterLink class="login-button" to="/login" @click="closeMenu">Login <span aria-hidden="true">↗</span></RouterLink>
        </template>
        <template v-else>
          <span class="signed-in-name">{{ authSession.user?.username }}</span>
          <button class="login-button" type="button" @click="logout">Logout</button>
        </template>
      </nav>
      <p v-if="logoutError" class="auth-error" role="alert">{{ logoutError }}</p>
    </div>
  </header>
</template>
