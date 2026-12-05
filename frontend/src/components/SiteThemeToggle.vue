<script setup>
defineProps({ dark: Boolean });
defineEmits(["toggle"]);
</script>

<template>
  <button
    class="site-theme-toggle"
    type="button"
    aria-label="Tema gelap"
    :aria-pressed="dark"
    :title="dark ? 'Gunakan tema terang' : 'Gunakan tema gelap'"
    @click="$emit('toggle')"
  >
    <svg v-if="dark" viewBox="0 0 24 24" aria-hidden="true">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2m0 16v2M2 12h2m16 0h2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4m0-14.2-1.4 1.4M6.3 17.7l-1.4 1.4" />
    </svg>
    <svg v-else viewBox="0 0 24 24" aria-hidden="true">
      <path d="M20.8 14.2A8.8 8.8 0 0 1 9.8 3.2a8.8 8.8 0 1 0 11 11Z" />
    </svg>
  </button>
</template>
