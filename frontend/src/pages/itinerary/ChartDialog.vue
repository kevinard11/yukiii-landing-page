<script setup>
import { computed, ref } from "vue";
import { categories, money, percentage } from "./agenda.js";
import { composition } from "./breakdown.js";

const props = defineProps({
  stats: { type: Object, required: true },
  budget: { type: Number, required: true },
});
const dialog = ref();
const mode = ref("cost");
const modes = { cost: "Biaya", count: "Kegiatan", duration: "Durasi selesai" };
const chart = computed(() => composition(props.stats, mode.value));
const amount = (n) =>
  mode.value === "cost" ? money(n) : n + (mode.value === "duration" ? " menit" : " kegiatan");
const rings = computed(() => {
  const { done, rows, paid, total } = props.stats;
  return [
    ["Kegiatan selesai", done, rows.length, "#0d8274", done + " dari " + rows.length],
    ["Biaya lunas", paid, total, "#6951bd", money(paid)],
    [
      "Anggaran terpakai",
      total,
      props.budget,
      total > props.budget ? "#b53645" : "#2869be",
      props.budget ? money(total) + " / " + money(props.budget) : "Belum diatur",
    ],
  ];
});
defineExpose({ open: () => dialog.value.showModal() });
</script>
<template>
  <dialog ref="dialog" aria-labelledby="chart-title">
    <header>
      <h2 id="chart-title">Grafik itinerary</h2>
      <button aria-label="Tutup grafik" @click="dialog.close()">×</button>
    </header>
    <div class="rings">
      <div class="metric" v-for="[label, value, max, color, caption] in rings" :key="label">
        <div
          class="ring"
          :style="{
            '--angle': (max ? Math.min(1, value / max) * 360 : 0) + 'deg',
            '--tone': max ? color : '#657489',
          }"
        >
          <b>{{ percentage(value, max) }}</b>
        </div>
        <div>
          <strong>{{ label }}</strong
          ><small>{{ caption }}</small>
        </div>
      </div>
    </div>
    <h3>Komposisi per kategori</h3>
    <div class="switches" role="group" aria-label="Jenis grafik">
      <button v-for="(name, key) in modes" :key="key" :aria-pressed="mode === key" @click="mode = key">
        {{ name }}
      </button>
    </div>
    <p v-if="mode === 'duration'">Jumlah menit yang diisi pada kegiatan berstatus Selesai.</p>
    <p v-if="!chart.total">Belum ada data untuk grafik ini.</p>
    <div v-for="[key, n] in chart.rows" :key="key" class="bar">
      <div>
        <strong>{{ categories[key][0] }}</strong
        ><span>{{ amount(n) }} · {{ percentage(n, chart.total) }}</span>
      </div>
      <div class="track">
        <i :style="{ width: (100 * n) / chart.total + '%', background: categories[key][1] }" />
      </div>
    </div>
  </dialog>
</template>
<style scoped>
dialog {
  margin: auto;
  width: min(710px, 94vw);
  max-height: 90dvh;
  border: 0;
  border-radius: 20px;
  background: white;
  color: #163547;
  padding: 0 24px 24px;
  box-sizing: border-box;
  font-variant-numeric: tabular-nums;
}
dialog::backdrop {
  background: #10273e8c;
}
header,
.bar > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 5px;
}
header {
  position: sticky;
  top: 0;
  background: white;
  padding: 16px 0;
  z-index: 1;
}
h2,
h3 {
  margin: 0;
  letter-spacing: -0.03em;
}
h2 {
  font-size: 22px;
}
h3 {
  font-size: 17px;
  margin: 20px 0 10px;
}
button {
  background: #edf3f8;
  border: none;
  color: #24415a;
  border-radius: 10px;
  cursor: pointer;
  font: inherit;
  font-weight: 650;
}
button:hover {
  background: #d7e9ed;
}
header button {
  width: 36px;
  height: 36px;
  font-size: 23px;
}
.rings,
.switches {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
.metric {
  background: #f5f8fb;
  border-radius: 16px;
  text-align: center;
  padding: 16px 6px;
  font-size: 14px;
}
.ring {
  width: 106px;
  aspect-ratio: 1;
  background: conic-gradient(var(--tone) var(--angle), #dfe8f0 0);
  margin: 0 auto 10px;
  display: grid;
  place-items: center;
  border-radius: 50%;
}
.ring b {
  color: var(--tone);
  display: grid;
  place-items: center;
  width: 78%;
  aspect-ratio: 1;
  border-radius: 50%;
  background: white;
  font-size: 17px;
}
small,
p {
  display: block;
  font-size: 12px;
  color: #52647c;
  margin-top: 4px;
}
.switches button {
  font-size: 14px;
  padding: 9px 3px;
}
.switches button[aria-pressed="true"] {
  background: #08675f;
  color: white;
}
.bar {
  margin-top: 15px;
  font-size: 14px;
}
.track {
  height: 9px;
  border-radius: 9px;
  overflow: hidden;
  background: #e7eef5;
  margin-top: 5px;
}
.track i {
  height: 100%;
  border-radius: 9px;
}
@media (max-width: 570px) {
  dialog {
    padding: 0 14px 16px;
  }
  .rings {
    grid-template-columns: 1fr;
  }
  .metric {
    display: flex;
    align-items: center;
    text-align: left;
    gap: 13px;
    padding: 8px 10px;
  }
  .ring {
    width: 68px;
    flex: none;
    margin: 0;
  }
  .ring b {
    font-size: 12px;
  }
  .switches button {
    font-size: 12px;
  }
}
</style>
