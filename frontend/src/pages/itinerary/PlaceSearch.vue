<script setup>
import { computed, ref } from "vue";
import { knownPlaces } from "./location.js";
const props = defineProps({ items: { type: Array, required: true } });
const emit = defineEmits(["pick"]);
const query = ref("");
const matches = computed(() => (query.value.trim() ? knownPlaces(props.items, query.value) : []));
function pick(row) {
  query.value = "";
  emit("pick", row);
}
</script>
<template>
  <div class="search">
    <div class="bar">
      <input
        type="search"
        v-model="query"
        maxlength="120"
        placeholder="Nama tempat, kota"
        aria-label="Cari nama tempat"
        @keydown.enter.prevent="matches.length && pick(matches[0])"
      />
    </div>
    <small aria-live="polite">{{
      query.trim() && !matches.length
        ? "Belum ada lokasi yang cocok. Pilih titik langsung di peta."
        : "Cari lokasi yang pernah digunakan di itinerary ini."
    }}</small>
    <div v-if="matches.length" class="results">
      <button type="button" v-for="(row, n) in matches" :key="n" @click="pick(row)">
        <b>{{ row.name }}</b><small>{{ row.address }}</small>
      </button>
    </div>
  </div>
</template>
<style scoped>
.bar {
  display: flex;
  gap: 6px;
}
input,
button {
  padding: 9px;
  border: 1px solid #c3d4da;
  border-radius: 9px;
  background: white;
  color: #153547;
  font: inherit;
}
input {
  flex: 1;
  min-width: 0;
}
button {
  cursor: pointer;
}
small {
  display: block;
  margin-top: 3px;
  color: #52647c;
}
.results {
  max-height: 155px;
  overflow: auto;
}
.results button {
  width: 100%;
  text-align: left;
  margin-top: 4px;
}
.results button:hover,
.results button:focus-visible {
  background: #e2f5f1;
}
</style>
