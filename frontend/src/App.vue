<script setup>
// Shell aplikasi menjaga header dan footer tetap sama pada semua route.
import SiteHeader from "./components/SiteHeader.vue";
import SiteFooter from "./components/SiteFooter.vue";
</script>

<template>
  <div class="site-shell" :class="{ 'site-shell-authenticated': $route.meta.requiresAuth }">
    <!-- Route authenticated memakai shell sendiri agar navigasinya berbeda dari landing page. -->
    <RouterView v-if="$route.meta.requiresAuth" />

    <!-- Route publik tetap menggunakan header dan footer landing page. -->
    <template v-else>
      <SiteHeader />
      <main>
        <RouterView />
      </main>
      <SiteFooter />
    </template>
  </div>
</template>
