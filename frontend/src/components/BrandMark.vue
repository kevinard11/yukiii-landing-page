<script setup>
// Props memungkinkan header dan footer memakai identitas brand berbeda.
const props = defineProps({
  footer: {
    type: Boolean,
    default: false,
  },
  brandName: {
    type: String,
    default: "KevInside",
  },
});

// Setiap posisi memakai aset logo yang berbeda sesuai identitas brand-nya.
const logoSource = props.footer ? "/assets/yukiii-logo.svg" : "/assets/kevinside-logo.svg";
</script>

<template>
  <RouterLink :class="['brand', { 'footer-brand': footer }]" to="/" :aria-label="`${brandName}, kembali ke Home`">
    <!-- Aset publik dipanggil dari root URL agar bisa digunakan di semua route. -->
    <img class="brand-logo" :src="logoSource" :alt="`${brandName} logo`" />
    <span class="brand-name">{{ brandName }}</span>
  </RouterLink>
</template>
