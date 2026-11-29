<script setup>
// Props membuat judul halaman konsisten tanpa menggandakan markup pada setiap route.
defineProps({
  number: { type: String, required: true },
  eyebrow: { type: String, required: true },
  title: { type: String, required: true },
  description: { type: String, required: true },
});
</script>

<template>
  <section class="page-intro content-width">
    <div class="section-label"><span>{{ number }}</span> {{ eyebrow }}</div>
    <div class="page-intro-grid">
      <h1>{{ title }}</h1>
      <p>{{ description }}</p>
    </div>
  </section>
</template>
