<script setup>
import { computed, onUnmounted, ref } from "vue";
import { useRoute } from "vue-router";
import FeatureIcon from "../components/FeatureIcon.vue";
import PageIntro from "../components/PageIntro.vue";
import { featureDemos } from "../data/featureDemos.js";
import { calendarDateKey } from "../utils/calendarDates.js";

const route = useRoute();
const selected = computed(() => featureDemos.find(item => item.id === route.query.demo) || featureDemos[0]);

// Simulasi hanya memakai memori halaman. URL menyimpan pilihan fitur saja.
const task = ref("");
const tasks = ref([]);
const note = ref("");
const image = ref("");
const agenda = ref("");
const date = ref(calendarDateKey(new Date()));
const time = ref("09:00");
const events = ref([]);
const code = ref('print("Halo, KevInside!")');
const copyStatus = ref("");
const summary = computed(() => [
  ["Tugas selesai", tasks.value.filter(item => item.done).length + " / " + tasks.value.length],
  ["Agenda", events.value.length],
  ["Kata di Pages", note.value.trim().split(/\s+/).filter(Boolean).length],
  ["Foto dipilih", image.value ? 1 : 0],
]);

function addTask() {
  if (!task.value.trim()) return;
  tasks.value.push({ title: task.value.trim(), done: false });
  task.value = "";
}

function addEvent() {
  if (!agenda.value.trim() || !date.value || !time.value) return;
  events.value.push({ title: agenda.value.trim(), start: date.value + "T" + time.value });
  events.value.sort((a, b) => a.start.localeCompare(b.start));
  agenda.value = "";
}

const formatEvent = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" });

async function copyCode() {
  try {
    await navigator.clipboard.writeText(code.value);
    copyStatus.value = "Kode tersalin.";
  } catch {
    copyStatus.value = "Pilih teks dan salin secara manual.";
  }
}

function chooseImage(event) {
  if (image.value) URL.revokeObjectURL(image.value);
  const file = event.target.files?.[0];
  image.value = file ? URL.createObjectURL(file) : "";
}

onUnmounted(() => { if (image.value) URL.revokeObjectURL(image.value); });
</script>

<template>
  <div class="inner-page try-page">
    <PageIntro number="05" eyebrow="COBA KEVINSIDE" title="Coba ruang kerja sederhana."
      description="Coba enam fitur tanpa login. Data hanya ada di browser selama simulasi dan hilang saat halaman dimuat ulang atau ditinggalkan." />
    <section class="content-width try-grid">
      <nav aria-label="Simulasi fitur">
        <RouterLink v-for="item in featureDemos" :key="item.id"
          :to="{ name: 'try-features', query: { demo: item.id } }"
          :aria-current-value="selected.id === item.id ? 'page' : 'false'">
          <FeatureIcon :feature="item" />{{ item.title }}
        </RouterLink>
      </nav>
      <article>
        <h2>{{ selected.title }}</h2>
        <div v-show="selected.id === 'todo'">
          <p>Tambahkan tugas, lalu centang yang sudah selesai.</p>
          <form @submit.prevent="addTask">
            <input v-model="task" maxlength="160" placeholder="Contoh: Siapkan presentasi" aria-label="Task baru" required>
            <button :disabled="!task.trim()">Tambah tugas</button>
          </form>
          <ul>
            <li v-for="(item, index) in tasks" :key="index">
              <label :class="{ done: item.done }"><input v-model="item.done" type="checkbox"> {{ item.title }}</label>
            </li>
          </ul>
        </div>
        <div v-show="selected.id === 'pages'">
          <p>Tulis catatan singkat. Jumlah katanya akan muncul di Dashboard.</p>
          <textarea v-model="note" rows="6" placeholder="Tulis catatan di sini" aria-label="Catatan" />
        </div>
        <div v-show="selected.id === 'album'">
          <p>Pilih foto untuk melihat pratinjau tanpa mengunggahnya.</p>
          <input type="file" aria-label="Pilih foto" accept="image/jpeg,image/png,image/gif,image/webp" @change="chooseImage">
          <img v-if="image" :src="image" alt="Pratinjau foto">
        </div>
        <div v-show="selected.id === 'calendar'">
          <p>Buat agenda dan lihat urutannya berdasarkan tanggal dan jam.</p>
          <form @submit.prevent="addEvent">
            <input v-model="agenda" maxlength="120" placeholder="Nama kegiatan" aria-label="Nama kegiatan" required>
            <div class="date-time">
              <input v-model="date" type="date" aria-label="Tanggal" required>
              <input v-model="time" type="time" aria-label="Jam" required>
            </div>
            <button :disabled="!agenda.trim()">Tambah agenda</button>
          </form>
          <ul>
            <li v-for="(item, index) in events" :key="index">
              <time :datetime="item.start">{{ formatEvent.format(new Date(item.start)) }}</time> · {{ item.title }}
            </li>
          </ul>
        </div>
        <div v-show="selected.id === 'snippet'">
          <p>Edit contoh kode Python, lalu salin untuk digunakan di editor Anda.</p>
          <textarea v-model="code" rows="5" aria-label="Potongan kode" spellcheck="false" @input="copyStatus = ''" />
          <button type="button" :disabled="!code.trim()" @click="copyCode">Salin kode</button>
          <span role="status">{{ copyStatus }}</span>
        </div>
        <div v-show="selected.id === 'dashboard'">
          <p>Ringkasan ini mengikuti aktivitas Anda selama simulasi.</p>
          <dl>
            <div v-for="[label, value] in summary" :key="label"><dt>{{ label }}</dt><dd>{{ value }}</dd></div>
          </dl>
        </div>
      </article>
      <footer>
        <RouterLink to="/login">Login →</RouterLink>
        <RouterLink to="/signup">Buat akun →</RouterLink>
        <RouterLink to="/playground/minesweeper">Main Minesweeper →</RouterLink>
      </footer>
    </section>
  </div>
</template>

<style scoped>
.try-grid { display: grid; grid-template-columns: 240px minmax(0, 1fr); gap: 22px; padding-bottom: 80px; }
nav { display: grid; gap: 6px; align-content: start; }
nav a { display: flex; align-items: center; gap: 12px; padding: 8px 12px; border-radius: 12px; }
a { color: var(--blue-dark); font-size: 14px; font-weight: 650; }
nav [aria-current="page"] { background: var(--action-tint); outline: 1px solid var(--blue); }
article { padding: clamp(18px, 4vw, 42px); border: 1px solid var(--line); border-radius: 18px; background: #fff; overflow-wrap: anywhere; }
h2 { margin: 0; color: var(--ink); font-size: 26px; }
p, dt { color: var(--muted); line-height: 1.6; font-size: 14px; }
input:not([type=checkbox]), textarea { display: block; width: 100%; min-width: 0; padding: 12px; border: 1px solid #cbd5e4; border-radius: 9px; font-size: 14px; }
textarea { resize: vertical; font-family: inherit; }
textarea[spellcheck=false] { font-family: monospace; }
button { margin: 12px 12px 0 0; padding: 12px 18px; border: 0; border-radius: 10px; color: white; background: #3158d4; cursor: pointer; }
button:disabled { opacity: .6; cursor: default; }
img { display: block; max-width: 100%; max-height: 240px; margin-top: 15px; object-fit: contain; }
ul { list-style: none; padding: 0; }
li { padding: 12px 0; border-bottom: 1px solid var(--line); font-size: 14px; }
.done { text-decoration: line-through; color: var(--muted); }
.date-time, dl { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; margin-top: 10px; }
dl div { background: var(--paper); border-radius: 12px; padding: 16px; }
dd { margin: 6px 0 0; font-size: 24px; font-weight: 700; color: var(--blue-dark); }
footer { grid-column: 2; display: flex; flex-wrap: wrap; gap: 18px; }
@media (max-width: 720px) {
  .try-grid { grid-template-columns: minmax(0, 1fr); }
  nav { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  nav a { flex-direction: column; gap: 5px; padding: 8px 0; font-size: 12px; }
  footer { grid-column: 1; }
}
@media (max-width: 420px) {
  .date-time { grid-template-columns: 1fr; }
}
</style>
