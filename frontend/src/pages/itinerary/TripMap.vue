<script setup>
import { nextTick, ref, onMounted, onBeforeUnmount, watch } from "vue";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import { dateLabel, money, statuses, stateOf } from "./agenda.js";
const props = defineProps({
  stops: { type: Array, default: () => [] },
  picker: Boolean,
  point: Object,
});
const emit = defineEmits(["pin"]);
const canvas = ref(),
  panel = ref(),
  expanded = ref(false),
  failed = ref(false);
let map, layer, observer;
// Gunakan satu peta agar titik, skala dan posisi tetap sama di kedua ukuran.
async function expand() {
  expanded.value = true;
  await nextTick();
  panel.value.showModal();
  map.invalidateSize();
}
function collapse() {
  panel.value.close();
  expanded.value = false;
}
function render() {
  if (!map) return;
  layer.clearLayers();
  const points = props.picker
    ? props.point
      ? [props.point]
      : []
    : props.stops.map((i) => i.point);
  if (!points.length) return;
  if (points.length > 1)
    L.polyline(points, { color: "#08766c", weight: 4, dashArray: "8 6" }).addTo(layer);
  points.forEach((point, n) => {
    const row = props.stops[n];
    const icon = L.divIcon({ className: "route-pin", html: String(n + 1), iconSize: [30, 30] });
    const marker = L.marker(point, { icon, title: row?.title || "Lokasi pilihan" }).addTo(layer);
    if (!row) return;
    // Tampilkan teks milik pengguna sebagai teks biasa pada popup Leaflet.
    const info = document.createElement("div");
    info.className = "route-info";
    info.textContent = [
      row.title,
      dateLabel(row.date) + " · " + (row.clock || "Waktu bebas"),
      row.place,
      row.transport,
      statuses[stateOf(row)] + (row.cost ? " · " + money(row.cost) : ""),
    ]
      .filter(Boolean)
      .join("\n");
    marker.bindTooltip(info, { direction: "auto", offset: [14, 0] });
    marker.bindPopup(info.cloneNode(true), { minWidth: 145, maxWidth: 180 });
    marker.on("popupopen", () => marker.closeTooltip());
  });
  map.fitBounds(L.latLngBounds(points), { padding: [32, 32], maxZoom: 16, animate: false });
}
onMounted(() => {
  map = L.map(canvas.value, {
    scrollWheelZoom: true,
    zoomAnimation: !window.matchMedia("(prefers-reduced-motion: reduce)").matches,
    zoomSnap: 0.25,
    zoomDelta: 0.5,
    wheelPxPerZoomLevel: 150,
    wheelDebounceTime: 60,
    maxZoom: 19,
  }).setView([-2, 118], 4);
  map.zoomControl.setPosition("bottomleft");
  const tiles = L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
    attribution: '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
    maxZoom: 19,
  });
  tiles
    .on("tileerror", () => (failed.value = true))
    .on("tileload", () => (failed.value = false))
    .addTo(map);
  layer = L.layerGroup().addTo(map);
  if (props.picker)
    map.on("click", (e) => {
      const p = e.latlng.wrap();
      emit("pin", { lat: +p.lat.toFixed(6), lng: +p.lng.toFixed(6) });
    });
  render();
  // Pertahankan pusat dan skala pilihan pengguna ketika panel diperbesar.
  observer = new ResizeObserver(() => map.invalidateSize({ debounceMoveend: true }));
  observer.observe(canvas.value);
});
watch([() => props.point, () => props.stops], render);
onBeforeUnmount(() => {
  observer?.disconnect();
  map?.remove();
});
</script>
<template>
  <section class="route">
    <strong v-if="!picker">Alur itinerary · {{ stops.length }} titik</strong>
    <small>{{
      picker
        ? "Klik untuk menandai lokasi. Gunakan roda mouse, trackpad, atau tombol + dan − untuk zoom."
        : "Arahkan kursor atau ketuk titik untuk detail. Nomor mengikuti waktu agenda. Garis menunjukkan urutan, bukan rute jalan."
    }}</small>
    <div class="frame" :class="{ picker }">
      <dialog
        ref="panel"
        class="map-panel"
        aria-label="Peta itinerary"
        @cancel.prevent.stop="collapse"
      >
        <header>
          <div>
            <strong>{{ picker ? "Pilih lokasi" : "Alur itinerary" }}</strong>
            <small>{{
              picker
                ? "Klik peta untuk memindahkan titik."
                : stops.length + " titik · Ketuk untuk detail."
            }}</small>
          </div>
          <button
            type="button"
            class="resize"
            aria-label="Perkecil peta"
            title="Perkecil peta (Esc)"
            autofocus
            @click="collapse"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M3 9h6V3m6 0v6h6M3 15h6v6m6 0v-6h6" />
            </svg>
          </button>
        </header>
      </dialog>
      <Teleport :to="panel || 'body'" :disabled="!expanded">
        <div ref="canvas" class="map" :class="{ picker }" aria-label="Peta lokasi kegiatan"></div>
      </Teleport>
      <button
        type="button"
        class="resize"
        aria-label="Perbesar peta"
        title="Perbesar peta"
        aria-haspopup="dialog"
        @click="expand"
      >
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M9 3H3v6m18 0V3h-6M3 15v6h6m6 0h6v-6" />
        </svg>
      </button>
    </div>
    <small v-if="failed" role="alert">Peta dasar gagal dimuat. Periksa koneksi internet.</small>
  </section>
</template>
<style scoped>
.route {
  margin-bottom: 12px;
  display: grid;
  gap: 6px;
  min-width: 0;
  grid-template-columns: minmax(0, 1fr);
  background: white;
  border: 1px solid #dae5ec;
  padding: 12px;
  border-radius: 16px;
  color: #163547;
}
.frame {
  position: relative;
  height: clamp(260px, 35vh, 390px);
}
.frame.picker {
  height: 230px;
}
.map-panel {
  position: fixed;
  inset: 0;
  margin: auto;
  width: min(1120px, 95vw);
  height: min(840px, 90dvh);
  max-width: none;
  max-height: none;
  box-sizing: border-box;
  background: #f7fbfc;
  color: #14384a;
  border: 1px solid #c9dce2;
  padding: 0 10px 10px;
  border-radius: 20px;
  box-shadow: 0 24px 70px #031a3355;
  overflow: hidden;
}
.map-panel[open] {
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
}
.map-panel::backdrop {
  background: #081c30a6;
}
.map-panel header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 2px 10px 6px;
}
.map-panel strong,
.map-panel small {
  display: block;
}
.map-panel strong {
  font-size: 17px;
}
.map-panel small {
  font-size: 12px;
  color: #486675;
}
.map-panel .resize {
  background: #08675f;
  color: white;
  width: 42px;
  height: 42px;
  flex: none;
}
.map-panel .resize:hover {
  background: #054e48;
}
.resize svg {
  width: 20px;
  height: 20px;
  fill: none;
  stroke: currentColor;
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.frame > .resize {
  position: absolute;
  top: 10px;
  right: 10px;
  z-index: 1;
}
.resize {
  padding: 0;
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  background: white;
  color: #075b54;
  border: 1px solid #bccfd3;
  border-radius: 9px;
  box-shadow: 0 2px 6px #1233;
  cursor: pointer;
}
.resize:hover,
.resize:focus-visible {
  background: #08675f;
  color: white;
}
.map {
  height: 100%;
  min-height: 0;
  border-radius: 10px;
  isolation: isolate;
  overflow-wrap: normal;
  cursor: crosshair;
}
.map:hover {
  cursor: grab;
}
.map:active,
.map.leaflet-drag-target {
  cursor: grabbing;
}
.map :deep(.route-pin) {
  background: #076961;
  color: white;
  border: 2px solid white;
  box-shadow: 0 2px 6px #1235;
  border-radius: 50%;
  font: bold 13px/26px system-ui;
  text-align: center;
  box-sizing: border-box;
}
.map :deep(.route-pin:hover),
.map :deep(.route-pin:focus) {
  background: #a44411;
}
.map:has(.leaflet-popup) :deep(.leaflet-tooltip) {
  display: none;
}
.map :deep(.leaflet-tooltip .route-info) {
  width: 150px;
}
.map :deep(.route-info) {
  white-space: pre-line;
  overflow-wrap: anywhere;
  max-width: 170px;
  color: #243f51;
  font: 13px/1.5 system-ui;
}
.map :deep(.route-info::first-line) {
  font-weight: 700;
  color: #076961;
}
</style>
