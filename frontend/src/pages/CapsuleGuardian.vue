<script setup>
import { computed, ref } from "vue";
const props = defineProps({ year: Number, plan: Object, score: Object });
const flipped = ref(false);
const seals = computed(() => [
  [props.plan.sealed, "Segel surat"],
  [props.plan.sealed && props.score.xp >= 50, "Raih 50 XP"],
  [props.plan.sealed && props.score.complete > 0, "Tuntaskan satu misi"],
  [props.plan.open && props.plan.sealed, "Buka surat akhir tahun"],
]);
const stage = computed(() => seals.value.filter(([done]) => done).length);
const titles = ["Benih langit", "Rubah kecil", "Pelari awan", "Penjaga senja", "Legenda fajar"];
</script>

<template>
  <div class="spirit">
    <button type="button" :aria-pressed="flipped" @click="flipped = !flipped">
      <span>PENJAGA KAPSUL · {{ year }}</span>
      <template v-if="!flipped">
        <svg viewBox="0 0 240 112" aria-hidden="true">
          <circle cx="120" cy="54" r="48" fill="#ffe7aa"/>
          <path fill="#7870cb" d="M0 100 42 55 72 86 130 49 174 83 213 62 240 100V112H0Z"/>
          <g fill="#fff4ba"><path v-for="i in stage" :key="i" :transform="`translate(${i%2 ? 40:200} ${i<3?25:54})`" d="M0-10 3-3 10 0 3 3 0 10-3 3-10 0-3-3Z"/></g>
          <g v-if="stage" class="fox">
            <path fill="#fa8150" d="M82 53 78 9 108 29 Q120 25 132 29 L162 9 158 53 Q171 86 120 100 Q69 86 82 53Z"/>
            <path fill="#fff5db" d="M80 62 Q108 59 120 80 Q132 59 160 62 Q159 90 120 100 Q81 90 80 62"/>
            <path stroke="#331f43" stroke-linecap="round" stroke-width="5" fill="none" d="M96 56q5 7 10 0m28 0q5 7 10 0m-26 22h4"/>
            <path v-if="stage>=2" fill="#ffeb97" d="m120 35 6 10-6 10-6-10Z"/>
            <path v-if="stage>=3" fill="#6741bd" d="M90 90q30 12 60 0l38 10-28 9-16-8q-24 10-54 0Z"/>
          </g>
          <ellipse v-else cx="120" cy="66" rx="25" ry="34" fill="#ee9f59"/>
        </svg>
        <strong>{{ titles[stage] }} · {{ stage }}/4 ✦</strong>
        <span>Ketuk kartu untuk melihat misi</span>
      </template>
      <template v-else>
        <span v-for="[done, label] in seals" :key="label">{{ done ? '✦' : '◇' }} {{ label }}</span>
        <span>Kembali ke penjaga ↩</span>
      </template>
    </button>
    <p>Segel surat untuk menetaskan rubah. Kumpulkan bintang untuk mengubah wujudnya. Ketuk judul Kapsul waktu untuk melihatnya lagi.</p>
  </div>
</template>

<style scoped>
button { display:grid; width:100%; gap:5px; padding:14px; border:0; border-radius:18px; cursor:pointer; color:white; background:linear-gradient(155deg,#21204d,#5a4bb1 60%,#9a619b); font-size:13px; }
svg { width:100%; height:110px; }
strong { font-size:18px; }
span:first-child { font-weight:700; letter-spacing:.1em; color:#ffe7aa; }
p { margin:8px 0 12px; font-size:13px; line-height:1.45; }
@media(prefers-reduced-motion:no-preference) {
  .fox { animation: float 3s ease-in-out infinite alternate; }
  @keyframes float { to { transform:translateY(-5px); } }
}
</style>
