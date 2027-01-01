<script setup>
import { ref, onMounted, onBeforeUnmount, watch } from "vue";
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
  expanded = ref(false),
  failed = ref(false);
let map, layer, observer;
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
    <div class="frame">
      <div
        ref="canvas"
        class="map"
        :class="{ picker, expanded }"
        aria-label="Peta lokasi kegiatan"
      ></div>
      <button
        type="button"
        class="resize"
        :aria-label="expanded ? 'Perkecil peta' : 'Perbesar peta'"
        :title="expanded ? 'Perkecil peta' : 'Perbesar peta'"
        :aria-expanded="expanded"
        @click="expanded = !expanded"
      >
        <svg
          viewBox="0 0 24 24"
          width="19"
          height="19"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path v-if="expanded" d="M3 9h6V3m6 0v6h6M3 15h6v6m6 0v-6h6" />
          <path v-else d="M9 3H3v6m18 0V3h-6M3 15v6h6m6 0h6v-6" />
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
}
.resize {
  position: absolute;
  top: 10px;
  right: 10px;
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
  height: clamp(260px, 35vh, 390px);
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
.picker {
  height: 230px;
}
.map.expanded {
  height: clamp(330px, 58dvh, 560px);
}
.map.picker.expanded {
  height: clamp(300px, 48dvh, 420px);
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
