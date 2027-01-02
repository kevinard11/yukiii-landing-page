<script setup>
import { ref, watch } from "vue";
import { defaultInk, dateColor, inkFromHex } from "./dateColor.js";
const ink = defineModel({ type: Array, default: () => [...defaultInk] });
const hex = ref(dateColor(ink.value).backgroundColor);
watch(ink, (value) => {
  hex.value = dateColor(value).backgroundColor;
});
function editHex(value) {
  hex.value = value;
  const next = inkFromHex(value);
  if (next) ink.value = next;
}
function restoreHex() {
  hex.value = dateColor(ink.value).backgroundColor;
}
function update(index, value) {
  if (Number.isFinite(value))
    ink.value = ink.value.map((v, i) => (i === index ? Math.min(100, Math.max(0, value)) : v));
}
</script>
<template>
  <details>
    <summary>Warna baris tanggal <span :style="dateColor(ink)">CMYK</span></summary>
    <label
      >HEX
      <input
        type="text"
        :value="hex"
        placeholder="#00AFEF"
        spellcheck="false"
        autocomplete="off"
        :aria-invalid="!inkFromHex(hex)"
        @input="editHex($event.target.value)"
        @keydown.enter.prevent="$event.target.blur()"
        @keydown.esc="restoreHex"
        @blur="restoreHex"
      />
    </label>
    <small v-if="!inkFromHex(hex)">Gunakan enam digit, misalnya #00AFEF.</small>
    <div v-for="(name, i) in ['Cyan', 'Magenta', 'Yellow', 'Black']" :key="name">
      <b>{{ "CMYK"[i] }}</b>
      <input
        type="range"
        :aria-label="'Geser ' + name"
        :style="{ accentColor: ['#008eae', '#bc2074', '#d5a000', '#242e38'][i] }"
        min="0"
        max="100"
        step="0.1"
        :value="ink[i]"
        @input="update(i, $event.target.valueAsNumber)"
      />
      <input
        type="number"
        :aria-label="name + ' persen'"
        min="0"
        max="100"
        step="0.1"
        :value="ink[i]"
        @input="update(i, $event.target.valueAsNumber)"
        @blur="$event.target.value = ink[i]"
      />%
    </div>
    <button type="button" @click="ink = [...defaultInk]">Kembali ke biru asli</button>
  </details>
</template>
<style scoped>
details {
  padding: 10px;
  background: #f1f6fa;
  border-radius: 10px;
  font-size: 13px;
}
summary,
button {
  cursor: pointer;
  font-weight: 650;
  color: #065e57;
}
span {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 6px;
}
div {
  display: grid;
  grid-template-columns: 14px 1fr 65px auto;
  gap: 5px;
  align-items: center;
  margin: 8px 0;
}
input {
  min-width: 0;
}
label {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 12px;
  font-weight: 650;
}
input[type="text"] {
  flex: 1;
  font: 15px monospace;
  color: #163454;
}
small {
  color: #a52529;
}
input[type="text"],
input[type="number"],
button {
  padding: 5px;
  border-radius: 6px;
  background: white;
  border: 1px solid #ccdbe5;
}
</style>
