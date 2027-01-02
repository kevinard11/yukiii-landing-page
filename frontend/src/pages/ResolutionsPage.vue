<script setup>
import { useRoute, useRouter } from "vue-router";
import { computed, defineAsyncComponent, ref, watch } from "vue";
import { requestJson } from "../services/apiClient.js";
import { can } from "../stores/permissions.js";
import CapsuleGuardian from "./CapsuleGuardian.vue";
import { areas, stats, progress, nextValue, goalFromDraft } from "./resolutionStats.js";

const GoalLinks = defineAsyncComponent(() => import("./GoalLinks.vue"));
const linking = ref(-1), initialTab = ref("calendar");
const route = useRoute(), router = useRouter();
const requested = Number(route.query.year);
const year = ref(Number.isInteger(requested) && requested >= 2000 && requested <= 2100 ? requested : Math.max(2027, new Date().getFullYear()));
const plan = ref(null), busy = ref(false), error = ref(""), notice = ref("");
const guardian = ref();
const dialog = ref(), draft = ref({}), editing = ref(-1), letter = ref("");
const editable = computed(() => can("resolutions", "edit"));
const goals = computed(() => plan.value?.goals || []);
const score = computed(() => stats(goals.value));
const aspects = computed(() => areas.map(([name, icon, color], i) => {
  const list = goals.value.filter(g => g.area === i);
  return { name, icon, color, count: list.length, ...stats(list) };
}));

async function sync(body) {
  if (busy.value) return;
  busy.value = true;
  error.value = notice.value = "";
  const before = score.value;
  try {
    plan.value = await requestJson("/api/resolutions/" + year.value, body && {
      method: "PUT", body: { revision: plan.value.revision, goals: goals.value, ...body },
    });
    if (body) {
      dialog.value?.close();
      if (body.letter) { editing.value = -1; guardian.value.showModal(); }
      letter.value = "";
      const gain = score.value.xp - before.xp;
      notice.value = body.letter ? "Surat tersimpan dan tersegel." :
        gain > 0 ? `+${gain} XP ${before.level < score.value.level ? "✦ Naik level!" : ""}` : "Resolusi tersimpan.";
    }
    return true;
  } catch (e) {
    error.value = e.message;
  } finally { busy.value = false; }
}
function load(offset = 0) {
  if (offset) letter.value = "";
  year.value += offset;
  if (offset) void router.replace({ query: { ...route.query, goal: undefined, year: String(year.value) } });
  plan.value = null;
  sync();
}
function edit(index, area = 0) {
  error.value = "";
  editing.value = index;
  draft.value = index < 0 ? { title: "", area, unit: "kali", target: 12, done: "" } : { ...goals.value[index] };
  dialog.value.showModal();
}
function saveGoal() {
  const goal = goalFromDraft(draft.value, goals.value[editing.value]);
  if (goal.start === goal.target) {
    error.value = "Target sudah tercapai. Pilih target yang berbeda untuk memulai misi.";
    return;
  }
  update(editing.value, goal);
}
function update(index, item) {
  const next = [...goals.value];
  if (index < 0) next.push(item);
  else if (item) next[index] = item;
  else if (window.confirm("Hapus target beserta progres dan XP-nya?")) next.splice(index, 1);
  else return;
  return sync({ goals: next });
}
watch(() => route.query.year, value => {
  const next = Number(value);
  if (Number.isInteger(next) && next >= 2000 && next <= 2100 && year.value !== next) {
    letter.value = "";
    year.value = next;
    load();
  }
});
watch([goals, () => route.query.goal], () => {
  if (route.query.goal) document.getElementById("goal-" + Number(route.query.goal))?.scrollIntoView({ block: "center" });
}, { flush: "post" });
load();
</script>

<template>
  <main class="journey">
    <header>
      <div><small>RUANG PRIBADI</small><h1>Resolusi tahunan</h1></div>
      <div class="year"><button :disabled="busy || year <= 2000" aria-label="Tahun sebelumnya" @click="load(-1)">‹</button>
        <strong>{{ year }}</strong><button :disabled="busy || year >= 2100" aria-label="Tahun berikutnya" @click="load(1)">›</button>
      </div>
    </header>
    <p v-if="error" role="alert">{{ error }} <button :disabled="busy" @click="load()">Muat ulang</button></p>
    <p v-if="!plan && busy">Memuat resolusi…</p>
    <template v-if="plan">
      <section class="summit">
        <svg viewBox="0 0 500 210" aria-hidden="true">
          <circle cx="330" cy="116" r="97" fill="none" stroke="#b7caff" stroke-dasharray="2 6"/>
          <circle cx="330" cy="116" r="77" fill="#bdefff" opacity=".17"/>
          <path fill="#6171d7" d="M0 210 146 85 236 165 391 65 500 152V210Z"/>
          <path fill="#344794" d="m100 210 100-71 55 18 75-83 112 109 58-36v63Z"/>
          <path fill="#a7eeff" d="m280 129 50-55 48 47-43-24-9 13-5-7Z"/>
          <path fill="#162255" d="m0 210 158-38 78 26 106-63 52 23 106-60v112Z"/>
          <path stroke="#9ef5ff" stroke-width="2" fill="#71e9ff" d="M330 73V32l31 9-31 10"/>
        </svg>
        <div class="badge"><small>RANK</small>{{ score.rank }}</div>
        <div class="level">
          <small>SEASON {{ year }} / {{ score.xp }} XP</small>
          <h2>Level {{ score.level }}</h2>
          <progress :value="score.xp % 100" max="100" aria-label="Progres level"/>
          <div>{{ 100 - score.xp % 100 }} XP menuju level berikutnya</div>
        </div>
      </section>
      <div class="strip">
        <span><b>{{ score.progress }}%</b> progres</span>
        <span><b>{{ score.complete }}/{{ goals.length }}</b> misi selesai</span>
        <span><b>{{ aspects.filter(a => a.count).length }}/8</b> aspek aktif</span>
      </div>
      <div class="columns">
        <section class="panel">
          <header><h2>Misi saya</h2><button v-if="editable" class="primary" :disabled="busy || goals.length >= 40" @click="edit(-1)">＋ Tambah misi</button></header>
          <p role="status">{{ notice || "Setiap misi bernilai 100 XP. Raih rank S dengan 500 XP." }}</p>
          <div v-if="!goals.length" class="start">
            <h3>Mulai dari satu langkah kecil</h3>
            <p>Misalnya, baca 12 buku atau jalan pagi 3 kali seminggu dengan target 156 kali setahun.</p>
            <button v-if="editable" :disabled="busy" @click="edit(-1, 1); draft.title='Baca buku'; draft.unit='buku'">Coba misi baca buku ↗</button>
          </div>
          <article v-for="(g,i) in goals" :key="i" :id="'goal-' + (i + 1)" :class="{ targeted: Number(route.query.goal) === i + 1 }" :style="{ '--tone': areas[g.area][2] }">
            <header>
              <small>{{ areas[g.area][1] }} {{ areas[g.area][0] }} · {{ progress(g) }} XP</small>
              <button v-if="editable" :disabled="busy" @click="edit(i)">Edit</button>
            </header>
            <h3>{{ g.title }}</h3>
            <progress :aria-label="g.title" :value="progress(g)" max="100"/>
            <header><span>{{ g.done }} / {{ g.target }} {{ g.unit }}</span>
              <strong v-if="progress(g) === 100">✓ Selesai</strong>
              <button v-else-if="editable" :disabled="busy" @click="update(i, {...g, done:nextValue(g)})">{{ g.start > g.target ? "−" : "+" }}{{ Number(Math.abs(nextValue(g)-g.done).toFixed(2)) }} {{ g.unit }}</button>
            </header>
            <div v-if="can('calendar') || can('pages')" class="mission-links">
              <button v-if="can('calendar')" :disabled="busy" @click="linking = i; initialTab = 'calendar'">▦ Jadwal · {{ g.events?.length || 0 }}</button>
              <button v-if="can('pages')" :disabled="busy" @click="linking = i; initialTab = 'pages'">▤ Pages · {{ g.pages?.length || 0 }}</button>
            </div>
          </article>
        </section>
        <aside>
          <section class="panel">
            <h2>Peta kehidupan</h2>
            <div v-for="a in aspects" :key="a.name" class="aspect" :style="{ '--tone': a.color }">
              <span><b>{{ a.icon }}</b> {{ a.name }}</span>
              <progress :aria-label="a.name" :value="a.progress" max="100"/>
              {{ a.count ? a.progress + '%' : '—' }}
            </div>
          </section>
          <section class="panel capsule">
            <small>✉ 31 DESEMBER {{ year }}</small>
            <h2><button type="button" class="guardian-title" title="Lihat penjaga kapsul" @click="guardian.showModal()">Kapsul waktu</button></h2>
            <p v-if="plan.open" class="message">{{ plan.letter || "Tahun ini berakhir tanpa surat." }}</p>
            <p v-else-if="plan.sealed">Suratmu tersegel. Kembali pada 31 Desember {{ year }} pukul 00.00 WIB untuk membacanya.</p>
            <template v-else-if="editable">
              <p>Apa yang ingin kamu katakan kepada dirimu di akhir tahun?</p>
              <button :disabled="busy" @click="editing=-2; error=''; dialog.showModal()">Tulis surat ↗</button>
            </template>
          </section>
        </aside>
      </div>
    </template>
    <GoalLinks v-if="goals[linking]" :goal="goals[linking]" :year="year" :initial-tab="initialTab"
      :editable="editable" :save="item => update(linking, item)" :save-error="error" @close="linking = -1"/>
    <dialog ref="guardian" aria-label="Penjaga kapsul">
      <CapsuleGuardian v-if="plan" :year="year" :plan="plan" :score="score"/>
      <button @click="guardian.close()">Tutup</button>
    </dialog>
    <dialog ref="dialog" aria-labelledby="form-title" @cancel="busy && $event.preventDefault()">
      <form @submit.prevent="editing === -2 ? sync({letter}) : saveGoal()">
        <h2 id="form-title">{{ editing === -2 ? "Surat untuk diriku" : editing < 0 ? "Misi baru" : "Edit misi" }}</h2>
        <template v-if="editing === -2">
          <CapsuleGuardian v-if="plan" :year="year" :plan="plan" :score="score"/>
          <label>Pesan pribadi<textarea v-model.trim="letter" maxlength="1200" rows="7" required/></label>
          <p>Setelah disegel, surat tidak bisa diedit dan baru bisa dibaca pada 31 Desember {{ year }} WIB.</p>
        </template>
        <template v-else>
          <label>Nama misi<input v-model.trim="draft.title" required maxlength="90" placeholder="Contoh: Lari pagi"></label>
          <label>Aspek<select v-model="draft.area"><option v-for="([name],i) in areas" :key="i" :value="i">{{ name }}</option></select></label>
          <label>Satuan<input v-model.trim="draft.unit" required maxlength="20"></label>
          <label>Target tahunan<input v-model.number="draft.target" type="number" min="0" step="0.01" max="1000000" required></label>
          <label>Nilai saat ini<input v-model.number="draft.done" type="number" min="0" max="1000000" step="0.01" placeholder="0" required></label>
          <small v-if="draft.done !== '' && draft.target !== ''">
            Selisih {{ Number(Math.abs(draft.target - draft.done).toFixed(2)) }} {{ draft.unit }}.
            <template v-if="editing >= 0 && goals[editing]?.target !== draft.target">Mengganti target akan menghitung ulang progres dari nilai saat ini.</template>
          </small>
        </template>
        <p v-if="error" role="alert">{{ error }}</p>
        <header>
          <button v-if="editing >= 0" type="button" :disabled="busy" @click="update(editing)">Hapus</button>
          <button type="button" :disabled="busy" @click="dialog.close()">Batal</button>
          <button class="primary" :disabled="busy">{{ editing === -2 ? "Segel surat" : "Simpan" }}</button>
        </header>
      </form>
    </dialog>
  </main>
</template>

<style scoped>article.targeted { outline: 2px solid var(--tone); outline-offset: 3px; }</style>
<style scoped src="./resolutions.css"></style>
