<script setup>
// ref menyimpan modal login di shell aplikasi agar dapat dibuka dari menu mana pun.
import { ref } from "vue";
import SiteHeader from "./components/SiteHeader.vue";
import SiteFooter from "./components/SiteFooter.vue";
import LoginModal from "./components/LoginModal.vue";

const isLoginOpen = ref(false);
</script>

<template>
  <div class="site-shell">
    <!-- Header dan footer dipakai bersama oleh semua halaman melalui Vue Router. -->
    <SiteHeader @login-requested="isLoginOpen = true" />
    <main>
      <RouterView />
    </main>
    <SiteFooter />

    <!-- Modal tetap di shell supaya tombol Login selalu membuka tampilan yang sama. -->
    <LoginModal v-model="isLoginOpen" />
  </div>
</template>
