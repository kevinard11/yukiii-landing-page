<script setup>
// Route metadata memberi judul dan ikon untuk placeholder setiap halaman fitur.
import { useRoute } from "vue-router";

const route = useRoute();
</script>

<template>
  <main class="dashboard-placeholder-page">
    <section class="content-width dashboard-placeholder-card">
      <span class="dashboard-placeholder-icon" aria-hidden="true">{{ route.meta.sectionIcon }}</span>
      <p class="dashboard-eyebrow">KEVINSIDE WORKSPACE</p>
      <h1>{{ route.meta.sectionTitle }}</h1>
      <p>Halaman {{ route.meta.sectionTitle }} akan disiapkan pada tahap pengembangan berikutnya.</p>
      <RouterLink class="dashboard-placeholder-link" to="/dashboard">Kembali ke Home <span aria-hidden="true">→</span></RouterLink>
    </section>
  </main>
</template>
