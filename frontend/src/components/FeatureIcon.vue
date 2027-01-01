<script setup>
defineProps({ feature: { type: Object, required: true } });
</script>

<template>
  <svg class="demo-icon" :data-feature="feature.id" viewBox="0 0 24 24" aria-hidden="true">
    <path :d="feature.icon" />
  </svg>
</template>

<style scoped>
.demo-icon {
  width: 42px;
  height: 42px;
  flex: none;
  padding: 10px;
  border-radius: 13px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.8;
  stroke-linejoin: round;
  stroke-linecap: round;
}
[data-feature="ujian"], [data-feature="todo"] { background: #e5ebff; color: #3854b9; }
[data-feature="resolusi"], [data-feature="pages"] { background: #efe5ff; color: #7843bc; }
[data-feature="album"] { background: #ffe8df; color: #b94b29; }
[data-feature="itinerary"], [data-feature="calendar"] { background: #d4f6ed; color: #087562; }
[data-feature="snippet"] { background: #ffefbd; color: #945802; }
[data-feature="dashboard"] { background: #d8efff; color: #1065a1; }
</style>
