<script setup>
// Shell aplikasi menjaga header dan footer tetap sama pada semua route.
import SiteHeader from "./components/SiteHeader.vue";
import SiteFooter from "./components/SiteFooter.vue";
</script>

<template>
  <div class="site-shell">
    <!-- Header dan footer dipakai bersama oleh semua halaman melalui Vue Router. -->
    <SiteHeader />
    <main>
      <RouterView />
    </main>
    <SiteFooter />

  </div>
</template>
