<script setup>
// ref mengelola menu mobile, sedangkan daftar link menjadi satu sumber konfigurasi navigasi.
import { ref } from "vue";
import BrandMark from "./BrandMark.vue";

const emit = defineEmits(["login-requested"]);

const menuOpen = ref(false);
const navigationItems = [
  { label: "Home", route: "/" },
  { label: "Profile", route: "/profile" },
  { label: "Project", route: "/projects" },
  { label: "Portofolio", route: "/portfolio" },
  { label: "Feature", route: "/features" },
];

// Tutup menu setelah navigasi agar drawer mobile tidak menutupi halaman tujuan.
function closeMenu() {
  menuOpen.value = false;
}

// Kirim event ke App.vue supaya shell dapat menampilkan modal login bersama.
function requestLogin() {
  closeMenu();
  emit("login-requested");
}
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <BrandMark />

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

      <nav class="main-nav" :class="{ 'is-open': menuOpen }" aria-label="Navigasi utama">
        <RouterLink
          v-for="item in navigationItems"
          :key="item.route"
          :to="item.route"
          @click="closeMenu"
        >
          {{ item.label }}
        </RouterLink>
        <button class="login-button" type="button" @click="requestLogin">
          Login <span aria-hidden="true">↗</span>
        </button>
      </nav>
    </div>
  </header>
</template>
