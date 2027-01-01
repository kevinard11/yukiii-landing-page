<script setup>
import { computed } from "vue";
const props = defineProps({ stats: { type: Object, required: true } });
const percent = computed(() => Math.floor((100 * props.stats.done) / (props.stats.rows.length || 1)));
const chapters = ["Sketsa awal", "Langkah pertama", "Menembus batas", "Babak akhir", "Legenda tinta"];
const chapter = computed(() =>
  percent.value === 100 ? 4 : !props.stats.done ? 0 : percent.value >= 75 ? 3 : percent.value >= 50 ? 2 : 1,
);
</script>
<template>
  <aside aria-live="polite">
    <svg viewBox="0 0 114 100" aria-hidden="true">
      <path
        fill="#ffcf54"
        d="M12 89 26 58 6 54 38 42 31 7 55 30 85 4 79 36 110 30 93 57 112 70 76 74 68 97 45 77Z"
      />
      <g stroke="#171535" stroke-width="4" stroke-linejoin="round">
        <path fill="#fcf9ef" d="M24 47 20 16 45 33Q59 28 72 33L93 14 89 49Q100 83 57 83T24 47Z" />
        <path fill="#242341" d="m29 49 26 6-15 11Zm56 0L59 55l14 11Z" />
        <path stroke="#fb5c61" d="m22 39 60-5-1 8-57 5Z" />
        <path d="m49 69 7 4 8-4" fill="none" />
      </g>
    </svg>
    <div>
      <small>KRONIK TINTA · BAB {{ chapter + 1 }} / 5</small><strong>{{ chapters[chapter] }}</strong>
      <span>{{ stats.done * 20 }} XP · {{ percent }}% selesai</span>
      <div class="panels"><i v-for="n in 5" :key="n" :class="{ lit: n <= chapter + 1 }" /></div>
    </div>
    <p>
      {{
        chapter === 4
          ? "Semua misi tuntas!"
          : "Tandai kegiatan selesai untuk mendapatkan 20 XP dan membuka bab berikutnya."
      }}
    </p>
  </aside>
</template>
<style scoped>
aside {
  margin: 16px 0;
  display: flex;
  align-items: center;
  gap: 18px;
  flex-wrap: wrap;
  padding: 16px 22px;
  border-radius: 18px;
  background:
    radial-gradient(#ffffff18 1px, transparent 1px) 0 0/7px 7px,
    linear-gradient(110deg, #191733, #473888);
  color: white;
}
svg {
  width: 86px;
  transform: rotate(-6deg);
}
aside > div {
  flex: 1 1 160px;
}
small {
  letter-spacing: 0.1em;
  font-weight: 800;
  color: #fcd765;
  font-size: 11px;
}
strong {
  display: block;
  font-size: 22px;
  line-height: 1.3;
}
span,
p {
  font-size: 14px;
  color: #ede9ff;
}
p {
  flex: 1 1 190px;
  margin: 0;
}
.panels {
  display: flex;
  gap: 5px;
  transform: skewX(-20deg);
  margin: 7px 0;
}
i {
  height: 7px;
  flex: 1;
  background: #ffffff38;
}
.lit {
  background: #ffce5c;
}
@media (max-width: 560px) {
  svg {
    width: 54px;
  }
  aside {
    gap: 10px;
    padding: 14px;
  }
  strong {
    font-size: 18px;
  }
}
</style>
