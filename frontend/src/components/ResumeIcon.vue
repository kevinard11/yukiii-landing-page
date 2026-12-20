<script setup>
defineProps({ name: { type: String, required: true } });

// Jalur SVG lokal menjaga ikon tetap tajam saat CV disimpan sebagai PDF.
const paths = {
  flask: "M8 3h8m-6 0v7L4 19q-1 2 2 2h12q3 0 2-2l-6-9V3M8 14h8",
  gauge: "M4 19a10 10 0 1 1 16 0ZM12 15l5-6M6 12h1m5-6v1",
  coffee: "M3 9h14v6q0 4-4 4H7q-4 0-4-4ZM17 10h2a3 3 0 0 1 0 6h-2M7 6c-2-2 2-2 0-4m5 4c-2-2 2-2 0-4M3 22h15",
  network: "M9 2h6v6H9ZM2 16h6v6H2Zm14 0h6v6h-6ZM12 8v4M5 16v-4h14v4",
  server: "M3 3h18v7H3Zm0 11h18v7H3ZM7 6.5h1M7 17.5h1",
  chat: "M3 4h18v13H9l-6 4ZM7 9h10M7 13h6",
  chart: "M3 3v18h18M7 15l5-6 3 3 6-7m-5 0h5v5",
  laptop: "M4 17V4h16v13M2 17h20l-2 3H4Zm8-10-3 3 3 3m4-6 3 3-3 3",
  bolt: "M14 2 4 14h7l-1 8 10-13h-7Z",
  medal: "M3 2h6l4 7m-5 1L3 2m9 6 3-6h6l-5 8M19 15a7 7 0 1 1-14 0 7 7 0 1 1 14 0ZM12 13v4",
  megaphone: "M3 9h6l10-5v16L9 15H3ZM9 9v6m-4 0 2 6h4l-2-6m13-5v4",
  leaf: "M4 18C-2 4 14 7 21 3c0 15-8 21-17 15Zm-2 4 13-12",
  power: "M12 2v10M7 5a9 9 0 1 0 10 0",
  exchange: "M3 7h18l-4-4m4 14H3l4 4",
  cubes: "m12 2 5 3v6l-5 3-5-3V5ZM7 11l-5 3v5l5 3 5-3v-5m5-3 5 3v5l-5 3-5-3",
  database: "M4 6a8 3 0 1 0 16 0 8 3 0 1 0-16 0Zm0 0v12a8 3 0 0 0 16 0V6M4 12a8 3 0 0 0 16 0",
  python: "M4 6V4q0-2 3-2h6q3 0 3 3v4q0 3-3 3H8q-5 0-5 5M20 18v2q0 2-3 2h-6q-3 0-3-3v-4q0-3 3-3h5q5 0 5-5M8 6h.1M16 18h.1",
};
</script>

<template>
  <svg class="resume-icon" viewBox="0 0 24 24" aria-hidden="true">
    <path :d="paths[name]" />
  </svg>
</template>

<style scoped>
.resume-icon {
  flex: none;
  width: 1.35em;
  height: 1.35em;
  min-width: 16px;
  min-height: 16px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.8;
  stroke-linecap: round;
  stroke-linejoin: round;
  color: var(--blue);
}
.education-item .resume-icon { color: #087b76; }
.award-card .resume-icon { color: #ad6200; }
.volunteer-card .resume-icon { color: #8750bc; }
@media screen {
  [data-public-theme="dark"] .resume-icon { color: var(--blue); }
}
</style>
