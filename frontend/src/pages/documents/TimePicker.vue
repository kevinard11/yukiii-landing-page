<script setup>
import { computed } from "vue";
const props = defineProps({ letter: Boolean });
const value = defineModel({ type: String, default: "" });
// Simpan teks agar waktu yang ditulis bebas dan draft lama tetap bisa digunakan.
const times = computed(() => {
  const found = [...value.value.matchAll(/\b([01]?\d|2[0-3])[:.]([0-5]\d)\b/g)];
  return found.map(([, h, m]) => Number(h) * 60 + Number(m));
});
const finished = computed(() => /\bselesai\b/i.test(value.value));
const start = computed(() => times.value[0] ?? 480);
const end = computed(() => times.value[1] ?? (start.value + 60) % 1440);
function clock(minutes) {
  return [Math.floor(minutes / 60), minutes % 60].map((n) => String(n).padStart(2, "0")).join(":");
}
function update(from, to, openEnd) {
  const zone = value.value.match(/\b(WIB|WITA|WIT)\b/i)?.[0] || (props.letter ? "WIB" : "");
  const suffix = zone ? " " + zone : "";
  const first = clock(from).replace(":", ".");
  const last = clock(to).replace(":", ".");
  value.value = openEnd
    ? first + suffix + " s.d. selesai"
    : first + (props.letter ? " s.d. " : " – ") + last + suffix;
}
function change(index, input) {
  if (!input.value) return;
  const minutes = input.type === "time" ? input.valueAsNumber / 60000 : input.valueAsNumber;
  if (index) update(start.value, minutes, false);
  else update(minutes, end.value, finished.value);
}
</script>
<template>
  <details>
    <summary>Atur jam</summary>
    <label
      ><input
        type="checkbox"
        :checked="finished"
        @change="update(start, end, $event.target.checked)"
      />
      Sampai selesai</label
    >
    <div v-for="(minutes, i) in finished ? [start] : [start, end]" :key="i">
      <label
        >{{ i ? "Sampai" : "Mulai"
        }}<input type="time" :value="clock(minutes)" @input="change(i, $event.target)"
      /></label>
      <input
        type="range"
        min="0"
        max="1439"
        :value="minutes"
        :aria-label="i ? 'Geser jam akhir' : 'Geser jam mulai'"
        :aria-valuetext="clock(minutes)"
        @input="change(i, $event.target)"
      />
    </div>
  </details>
</template>
<style scoped>
details {
  margin: 8px 0 12px;
  padding: 10px;
  background: #f1f6fa;
  border-radius: 10px;
  font-size: 13px;
  accent-color: #066d61;
}
summary {
  cursor: pointer;
  font-weight: 650;
  color: #065e57;
}
label {
  display: flex;
  gap: 6px;
  align-items: center;
  margin: 10px 0 4px;
}
input[type="time"] {
  margin-left: auto;
  border: 1px solid #ccdbe5;
  background: white;
  color: #163454;
  border-radius: 7px;
  padding: 5px;
  font: inherit;
}
input[type="range"] {
  width: 100%;
  cursor: ew-resize;
  margin: 5px 0;
}
</style>
