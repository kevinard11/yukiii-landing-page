<script setup>
import { computed } from "vue";

const props = defineProps({ rows: { type: Array, required: true } });

// Cabang dari sumber yang sama berbagi simpul jika barisnya berurutan.
const groups = computed(() => {
  const result = [];
  props.rows.slice(1).forEach(([source, link, target], index) => {
    if (result.at(-1)?.source !== source) result.push({ source, index, routes: [] });
    result.at(-1).routes.push({ link, target });
  });
  return result;
});
</script>

<template>
  <figure class="topology">
    <figcaption>{{ rows[0][0] }}</figcaption>
    <div class="diagram" tabindex="0" aria-label="Diagram koneksi, geser untuk melihat semua tujuan">
      <svg viewBox="0 0 720 44" aria-hidden="true">
        <text x="126" y="28">ASAL</text>
        <text x="370" y="28">KONEKSI</text>
        <text x="594" y="28">TUJUAN</text>
      </svg>
      <svg v-for="group in groups" :key="group.index"
        :viewBox="'0 0 720 ' + group.routes.length * 60" role="img"
        :aria-label="group.routes.map(r => [group.source, r.link, r.target].join(' → ')).join('. ')">
        <g :transform="'translate(0 ' + (group.routes.length - 1) * 30 + ')'">
          <rect x="12" y="8" width="228" height="44" rx="10" fill="#e5edff" />
          <text x="126" y="35" fill="#21479a">{{ group.source }}</text>
          <path d="M240 30h20" />
        </g>
        <path :d="'M260 30v' + (group.routes.length - 1) * 60" />
        <g v-for="(route, i) in group.routes" :key="i" :transform="'translate(0 ' + i * 60 + ')'">
          <path d="M260 30H470m-7-6 7 6-7 6" />
          <text x="364" y="23" class="link">{{ route.link }}</text>
          <rect x="480" y="8" width="228" height="44" rx="10" fill="#d5f5ed" />
          <text x="594" y="35" fill="#075d54">{{ route.target }}</text>
        </g>
      </svg>
    </div>
  </figure>
</template>

<style scoped>
.topology { margin: 20px 0; border: 1px solid #d6e0ed; border-radius: 14px; overflow: hidden; background: #f8faff; }
figcaption { padding: 14px 18px; background: #182e56; color: white; font-size: 15px; font-weight: 650; }
.diagram { overflow-x: auto; padding-bottom: 8px; }
svg { display: block; width: 100%; min-width: 620px; max-width: 850px; margin: auto; text-anchor: middle; font: 650 15px system-ui, sans-serif; }
svg:first-child { font-size: 11px; letter-spacing: 2px; fill: #596883; }
svg + svg + svg { border-top: 1px dashed #d6e0ed; }
path { stroke: #7188ad; stroke-width: 2; fill: none; }
.link { fill: #475771; font-size: 13px; font-weight: 500; }
@media print {
  svg { min-width: 0; break-inside: avoid; }
  figcaption { color: #182e56; }
}
</style>
