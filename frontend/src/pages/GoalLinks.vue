<script setup>
import { computed, onMounted, ref } from "vue";
import { requestJson } from "../services/apiClient.js";
import { saveEvent } from "../services/calendarService.js";
import { createPage } from "../services/pageService.js";
import { can } from "../stores/permissions.js";
import { calendarDateKey } from "../utils/calendarDates.js";
import { calendarEventLocation, pageDetailLocation } from "../utils/workspaceLinks.js";

// Muat metadata hanya saat panel dibuka. Judul dan waktu mengikuti perubahan di fitur asal.
const props = defineProps({
  goal: Object,
  year: Number,
  initialTab: String,
  editable: Boolean,
  save: Function,
  saveError: String,
});
defineEmits(["close"]);
const modal = ref(),
  tab = ref(props.initialTab),
  mode = ref("linked");
const calendar = computed(() => tab.value === "calendar");
const field = computed(() => (calendar.value ? "events" : "pages"));
const ids = computed(() => props.goal[field.value] || []);
const items = ref([]),
  busy = ref(false),
  error = ref(""),
  status = ref(""),
  search = ref(""),
  more = ref(false);
const title = ref(""),
  note = ref(""),
  duration = ref(30);
const today = new Date();
const day = ref(today.getFullYear() === props.year ? calendarDateKey(today) : props.year + "-01-01"),
  clock = ref("07:00");
const path = computed(() => "/api/resolutions/links/" + tab.value);
const visible = computed(() =>
  items.value.filter((row) => !search.value || row.title?.toLowerCase().includes(search.value.toLowerCase())),
);
const dateKey = (row) =>
  row.all_day ? row.starts_at.slice(0, 10) : calendarDateKey(new Date(row.starts_at));
const when = (row) =>
  new Date(row.starts_at).toLocaleString(
    "id-ID",
    row.all_day ? { dateStyle: "medium", timeZone: "UTC" } : { dateStyle: "medium", timeStyle: "short" },
  );
const destination = (row) =>
  calendar.value ? calendarEventLocation(row.id, dateKey(row)) : pageDetailLocation(row.id);

async function load(next = "linked", append = false) {
  mode.value = next;
  error.value = "";
  if (!append) {
    items.value = [];
    search.value = "";
    more.value = false;
  }
  if (next === "new") {
    title.value = props.goal.title;
    note.value = "";
    return;
  }
  if (next === "linked" && !ids.value.length) return;
  busy.value = true;
  try {
    const linked = next === "linked";
    const rows = await requestJson(
      path.value + (linked ? "?ids=" + ids.value.join(",") : "?offset=" + items.value.length),
    );
    if (linked) {
      // Acara yang berganti waktu tetap terhubung. Tautan yang telah dihapus bisa dilepas.
      const existing = new Set(rows.map((r) => r.id));
      items.value = [
        ...(calendar.value ? rows.reverse() : rows),
        ...ids.value.filter((id) => !existing.has(id)).map((id) => ({ id })),
      ];
    } else {
      items.value.push(...rows);
      more.value = rows.length === 100;
    }
  } catch (e) {
    error.value = e.message;
  } finally {
    busy.value = false;
  }
}
function change(next, kind = tab.value) {
  tab.value = kind;
  status.value = "";
  load(next);
}
async function link(id, remove = false) {
  if (busy.value) return;
  if (remove && !window.confirm("Lepaskan tautan dari misi? Data asli tetap tersimpan.")) return;
  busy.value = true;
  error.value = status.value = "";
  let created = false;
  try {
    if (!id) {
      if (!title.value.trim()) throw Error("Isi judul terlebih dahulu.");
      if (calendar.value) {
        const start = new Date(day.value + "T" + clock.value);
        if (start.getFullYear() !== props.year) throw Error("Pilih tanggal dalam tahun misi.");
        const event = await saveEvent(null, {
          title: title.value.trim(),
          starts_at: start.toISOString(),
          ends_at: new Date(+start + duration.value * 60000).toISOString(),
          color: "violet",
          tags: ["Resolusi"],
          description: note.value.trim(),
        });
        id = event.event_id;
      } else {
        const blocks = note.value.trim() ? [{ type: "paragraph", data: { text: note.value.trim() } }] : [];
        const page = await createPage({
          title: title.value.trim(),
          content: { version: 1, blocks },
          todo_ids: [],
        });
        id = page.page_id;
      }
      created = true;
    }
    const values = remove ? ids.value.filter((n) => n !== id) : [...ids.value, id];
    if (!(await props.save({ ...props.goal, [field.value]: values }))) {
      if (created) mode.value = "linked";
      throw Error(
        (created ? "Data sudah dibuat. Muat ulang dan pilih dari daftar untuk menautkannya. " : "") +
          (props.saveError || "Gagal menyimpan tautan."),
      );
    }
    status.value = remove
      ? "Tautan dilepas."
      : calendar.value
        ? "Jadwal terhubung ke misi."
        : "Catatan terhubung ke misi.";
    await load();
  } catch (e) {
    error.value = e.message;
  } finally {
    busy.value = false;
  }
}
onMounted(() => {
  modal.value.showModal();
  load();
});
</script>

<template>
  <dialog
    ref="modal"
    aria-labelledby="mission-name"
    @cancel="busy && $event.preventDefault()"
    @close="$emit('close')"
  >
    <header>
      <button class="close" aria-label="Tutup" :disabled="busy" @click="modal.close()">×</button>
      <small>RESOLUSI · {{ year }}</small>
      <h2 id="mission-name">{{ goal.title }}</h2>
      <span>{{ goal.done }} / {{ goal.target }} {{ goal.unit }}</span>
    </header>
    <div class="body">
      <nav>
        <button
          v-if="can('calendar')"
          :disabled="busy"
          :aria-pressed="calendar"
          @click="change('linked', 'calendar')"
        >
          ▦ Jadwal
        </button>
        <button
          v-if="can('pages')"
          :disabled="busy"
          :aria-pressed="!calendar"
          @click="change('linked', 'pages')"
        >
          ▤ Pages
        </button>
      </nav>
      <div v-if="editable && mode === 'linked' && ids.length < 100" class="row">
        <button v-if="can(tab, 'create')" class="primary" :disabled="busy" @click="change('new')">
          ＋ {{ calendar ? "Buat jadwal" : "Buat catatan" }}
        </button>
        <button :disabled="busy" @click="change('pick')">Pilih yang sudah ada</button>
      </div>
      <button v-if="mode !== 'linked'" :disabled="busy" @click="change('linked')">← Kembali</button>
      <p v-if="error" role="alert">{{ error }}</p>
      <p v-if="status" role="status">{{ status }}</p>
      <form v-if="mode === 'new'" @submit.prevent="link()">
        <label
          >{{ calendar ? "Nama kegiatan" : "Judul Pages" }}<input v-model="title" required maxlength="150"
        /></label>
        <div v-if="calendar" class="dates">
          <label
            >Tanggal<input v-model="day" type="date" :min="year + '-01-01'" :max="year + '-12-31'" required
          /></label>
          <label>Jam lokal<input v-model="clock" type="time" required /></label>
          <label
            >Durasi<select v-model="duration">
              <option v-for="n in [15, 30, 45, 60, 90, 120]" :key="n" :value="n">{{ n }} menit</option>
            </select></label
          >
        </div>
        <label
          >Catatan (opsional)<textarea
            v-model="note"
            rows="3"
            maxlength="1000"
            :placeholder="
              calendar ? 'Misalnya, jalan pagi di taman' : 'Tulis ringkasan atau refleksi hari ini…'
            "
          />
        </label>
        <button class="primary" :disabled="busy">
          Simpan ke {{ calendar ? "Kalender" : "Pages" }} &amp; tautkan
        </button>
      </form>
      <template v-else>
        <input
          v-if="mode === 'pick'"
          v-model.trim="search"
          type="search"
          placeholder="Cari judul dari daftar…"
          aria-label="Cari judul"
        />
        <p v-if="busy">Memproses…</p>
        <div v-else-if="!visible.length && !error" class="empty">
          <strong>{{
            mode === "pick"
              ? "Belum ada hasil"
              : calendar
                ? "Kapan mau mulai?"
                : "Simpan cerita di balik progresmu"
          }}</strong>
          <p v-if="mode === 'linked'">
            {{
              calendar
                ? "Hubungkan sesi membaca, olahraga, atau kegiatan lain ke Kalender."
                : "Buat jurnal atau tautkan halaman pribadi dari Pages."
            }}
          </p>
        </div>
        <article v-for="row in visible" :key="row.id">
          <div>
            <small v-if="row.starts_at">{{ when(row) }} {{ row.all_day ? "· Seharian" : "" }}</small>
            <RouterLink v-if="row.title && mode === 'linked'" :to="destination(row)"
              >{{ row.title }} ↗</RouterLink
            >
            <strong v-else>{{ row.title || "Tidak tersedia" }}</strong>
          </div>
          <button v-if="mode === 'pick'" :disabled="busy || ids.includes(row.id)" @click="link(row.id)">
            {{ ids.includes(row.id) ? "Tertaut" : "Tautkan" }}
          </button>
          <button v-else-if="editable" :disabled="busy" @click="link(row.id, true)">Lepas</button>
        </article>
        <button v-if="more" :disabled="busy" @click="load('pick', true)">Muat lebih banyak</button>
        <p v-if="mode === 'linked' && ids.length >= 100">
          Batas 100 tautan tercapai. Lepaskan satu untuk menambah yang baru.
        </p>
        <p v-if="mode === 'linked' && calendar">
          Jadwal tidak mengubah progres otomatis. Perbarui nilai misi setelah kegiatan selesai.
        </p>
      </template>
    </div>
  </dialog>
</template>
<style scoped>
dialog {
  width: min(540px, 94vw);
  max-height: 88dvh;
  overflow: auto;
  margin: auto;
  padding: 0;
  border: 0;
  border-radius: 22px;
  color: #1b2d50;
  background: white;
  box-shadow: 0 20px 60px #11234a30;
}
dialog::backdrop {
  background: #121c3c80;
}
header {
  background:
    radial-gradient(circle at 90% 130%, #48bac5, transparent 44%), linear-gradient(120deg, #172555, #5545b8);
  color: white;
  padding: 24px;
}
small {
  display: block;
  font-weight: 700;
  letter-spacing: 0.05em;
  margin-bottom: 5px;
}
h2 {
  font-size: 22px;
  margin: 6px 0;
  overflow-wrap: anywhere;
}
.close {
  float: right;
  color: white;
  background: #ffffff21;
  font-size: 21px;
  padding: 3px 12px;
}
.body {
  padding: 20px;
}
nav,
.row,
article,
.dates {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
  flex-wrap: wrap;
}
nav {
  background: #f1f3fb;
  border-radius: 14px;
  padding: 4px;
}
nav button {
  flex: 1;
  border: 0;
  background: transparent;
}
button,
input,
textarea,
select {
  color: inherit;
  font: inherit;
  background: white;
  border: 1px solid #dce1ef;
  padding: 10px 12px;
  border-radius: 11px;
  min-width: 0;
  box-sizing: border-box;
}
button {
  cursor: pointer;
  font-size: 14px;
  font-weight: 650;
}
button[aria-pressed="true"] {
  background: white;
  color: #5240be;
  box-shadow: 0 2px 7px #1b31541a;
}
.primary {
  background: #5144bd;
  color: white;
}
button:hover {
  filter: brightness(0.92);
}
button:disabled {
  opacity: 0.55;
  cursor: default;
}
label {
  display: grid;
  gap: 6px;
  margin: 12px 0;
  font-weight: 600;
  font-size: 14px;
  min-width: 0;
}
input,
textarea,
select {
  width: 100%;
  font-weight: 400;
}
.dates label {
  flex: 1 1 100px;
  margin: 0;
}
.dates label:first-child {
  flex-basis: 155px;
}
.empty {
  padding: 26px 16px;
  background: #f5f7ff;
  border-radius: 16px;
  text-align: center;
}
p {
  color: #5b6986;
  font-size: 14px;
  line-height: 1.55;
  margin: 10px 0;
}
[role="alert"] {
  color: #ae2540;
}
[role="status"] {
  color: #05715f;
}
article {
  padding: 14px 0;
  border-bottom: 1px solid #e5e8f5;
  margin: 0;
  justify-content: space-between;
}
article div {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}
article small {
  color: #217871;
}
a {
  color: #4135a6;
  font-weight: 650;
}
</style>
