<script setup>
import { computed, ref, onMounted, nextTick } from "vue";
import { requestJson } from "../../services/apiClient.js";
import { can } from "../../stores/permissions.js";
import { useRoute, useRouter } from "vue-router";
import ChartDialog from "./ChartDialog.vue";
import ProgressChart from "./ProgressChart.vue";
import MissionPanel from "./MissionPanel.vue";
import { templates, fromTemplate } from "./templates.js";
import {
  percentage,
  statuses,
  stateOf,
  withStatus,
  expensesFor,
  removeActivity,
  categories,
  money,
  dateLabel,
  summary,
} from "./agenda.js";

const route = useRoute(),
  router = useRouter();
const template = ref("general"),
  includeCosts = ref(true),
  billing = ref(false);
const list = ref([]),
  trip = ref(null),
  tab = ref("Agenda"),
  more = ref(false);
const busy = ref(false),
  error = ref(""),
  dialog = ref(),
  draft = ref({}),
  editing = ref(null);
const charts = ref();
const plan = computed(() => trip.value?.plan);
const stats = computed(() => summary(plan.value?.items || [], plan.value?.expenses));
const editable = computed(() => can("trips", "edit"));
const api = "/api/trips";
async function run(action) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await action();
  } catch (e) {
    error.value = e.message;
  } finally {
    busy.value = false;
  }
}
async function load(append = false) {
  const rows = await requestJson(api + "?offset=" + (append ? list.value.length : 0));
  list.value = append ? [...list.value, ...rows] : rows;
  more.value = rows.length === 30;
}
async function open(id) {
  const result = await requestJson(api + "/" + id);
  const p = result.plan;
  p.expenses = expensesFor(p.items, p.expenses);
  p.items.forEach((i) => {
    i.cost = 0;
    i.paid = false;
  });
  trip.value = result;
  if (route.query.item) {
    await nextTick();
    document.getElementById("agenda-" + Number(route.query.item))?.scrollIntoView({ block: "center" });
  }
}
onMounted(() => run(() => (/^\d+$/.test(route.query.id) ? open(route.query.id) : load())));
function exportFile() {
  run(async () => {
    const { download } = await import("./excel.js");
    await download(plan.value, stats.value, trip.value.createdAt);
  });
}
function bill(index = -1) {
  billing.value = true;
  editing.value = index;
  draft.value =
    index < 0 ? { title: "", cost: "", paid: false, activity: 0 } : { ...plan.value.expenses[index] };
  error.value = "";
  dialog.value.showModal();
}

async function back() {
  if (route.query.id) await router.replace({ name: "dashboard-trips" });
  trip.value = null;
  list.value = [];
  more.value = false;
  tab.value = "Agenda";
  return load();
}
// Salin hanya biaya kegiatan ini. Batal tidak boleh mengubah nilai atau status di tab Biaya.
const charges = ref([]);
const activityNumber = computed(() =>
  editing.value === -1 ? plan.value.items.length + 1 : editing.value + 1,
);
const totalCharges = computed(() => charges.value.reduce((total, e) => total + Number(e.cost || 0), 0));
function addCharge() {
  charges.value.push({ title: "", cost: "", paid: false, activity: activityNumber.value });
  nextTick(() => {
    const row = dialog.value.querySelectorAll(".charge")[charges.value.length - 1];
    row?.querySelector("input")?.focus();
    row?.scrollIntoView({ block: "center" });
  });
}
function edit(index = null) {
  billing.value = false;
  template.value = "general";
  includeCosts.value = true;
  error.value = "";
  editing.value = index;
  const p = plan.value;
  charges.value =
    index === null
      ? []
      : p.expenses.filter((e) => e.activity === activityNumber.value).map((e) => ({ ...e }));
  draft.value =
    index === null
      ? {
          ...(p || { title: "", destination: "", start: "", end: "", items: [], hideCalendar: false }),
          budget: p?.budget || "",
        }
      : index === -1
        ? {
            date: stats.value.rows.at(-1)?.date || p.start,
            category: "visit",
            title: "",
            minutes: "",
            clock: "",
            transport: "",
            place: "",
            note: "",
            paid: false,
            done: false,
          }
        : { ...p.items[index], minutes: p.items[index].minutes || "" };
  dialog.value.showModal();
}
function save(p) {
  return run(async () => {
    const current = trip.value;
    trip.value = await requestJson(current ? api + "/" + current.id : api, {
      method: current ? "PUT" : "POST",
      body: { ...current, plan: p },
    });
    dialog.value.close();
    statusDialog.value.close();
  });
}
function change(index, item, expenses = plan.value.expenses) {
  const items = plan.value.items.slice();
  if (item) items[index] = item;
  else return save(removeActivity(plan.value, index));
  return save({ ...plan.value, items, expenses });
}
function submit() {
  const d = draft.value;
  if (billing.value) {
    const expenses = plan.value.expenses.slice();
    expenses[editing.value < 0 ? expenses.length : editing.value] = {
      ...d,
      cost: d.cost || 0,
      paid: !!d.cost && d.paid,
    };
    return save({ ...plan.value, expenses });
  }
  if (editing.value === null) {
    if (d.items.some((i) => i.date < d.start || i.date > d.end)) {
      error.value = "Ada kegiatan di luar rentang ini. Ubah tanggal kegiatannya terlebih dahulu.";
      return;
    }
    return save({
      ...d,
      budget: d.budget || 0,
      ...(!plan.value ? fromTemplate(template.value, d.start, includeCosts.value) : {}),
    });
  }
  const expenses = plan.value.expenses.filter((e) => e.activity !== activityNumber.value);
  if (expenses.length + charges.value.length > 600) {
    error.value = "Maksimal 600 biaya per itinerary.";
    return;
  }
  const first = plan.value.expenses.findIndex((e) => e.activity === activityNumber.value);
  expenses.splice(
    first < 0 ? expenses.length : first,
    0,
    ...charges.value.map((e) => ({ ...e, title: e.title || d.title, paid: !!e.cost && e.paid })),
  );
  return change(
    activityNumber.value - 1,
    {
      ...d,
      minutes: d.clock ? d.minutes || 0 : 0,
    },
    expenses,
  );
}
function remove() {
  if (
    !window.confirm(
      "Hapus " +
        (billing.value
          ? "biaya"
          : editing.value === null
            ? "itinerary beserta seluruh agenda dan biaya"
            : "kegiatan (biaya terkait akan menjadi biaya umum)") +
        " ini?",
    )
  )
    return;
  if (billing.value)
    return save({ ...plan.value, expenses: plan.value.expenses.filter((_, i) => i !== editing.value) });
  if (editing.value !== null) return change(editing.value);
  run(async () => {
    await requestJson(api + "/" + trip.value.id + "?revision=" + trip.value.revision, { method: "DELETE" });
    dialog.value.close();
    await back();
  });
}
function pay(index) {
  const expenses = plan.value.expenses.map((e, i) => (i === index ? { ...e, paid: !e.paid } : e));
  save({ ...plan.value, expenses });
}
const statusDialog = ref(),
  statusDraft = ref({});
function chooseStatus(item) {
  error.value = "";
  statusDraft.value = { index: item.index, state: stateOf(item), reason: item.reason || "" };
  statusDialog.value.showModal();
}
function applyStatus(index, state, reason = "") {
  return change(index, withStatus(plan.value.items[index], state, reason));
}
</script>

<template>
  <main class="trips" :class="{ compact: !!plan }" :aria-busy="busy">
    <button v-if="plan" class="back" :disabled="busy" @click="run(back)">← Semua itinerary</button>

    <header class="cover">
      <button
        v-if="plan"
        class="excel"
        title="Unduh Excel"
        aria-label="Unduh Excel"
        :disabled="busy"
        @click="exportFile"
      >
        <svg
          viewBox="0 0 36 36"
          aria-hidden="true"
          fill="none"
          stroke="currentColor"
          stroke-width="2.4"
          stroke-linejoin="round"
          stroke-linecap="round"
        >
          <path d="M10 7V4h14l6 6v9M24 4v7h6M10 27v4h7" />
          <rect x="2" y="9" width="18" height="17" rx="3" fill="currentColor" stroke="none" />
          <path d="m8 14 6 7m0-7-6 7" stroke="white" />
          <path d="M27 21v11m-5-5 5 5 5-5" />
        </svg>
      </button>
      <svg class="landscape" viewBox="0 0 360 180" aria-hidden="true">
        <circle cx="243" cy="79" r="48" fill="#ffce83" />
        <path d="M0 180L125 58L196 130L290 41L360 110V180Z" fill="#489998" />
        <path d="M0 180L175 92L246 154L360 77V180Z" fill="#145765" />
        <path d="M0 172Q100 98 180 157T360 127V180H0" fill="#113e52" />
        <path
          d="M24 129C180 102 80 6 57 65S179 71 197 20"
          fill="none"
          stroke="#fff"
          stroke-width="2"
          stroke-dasharray="5 6"
        />
      </svg>
      <div>
        <small>{{ plan ? "ITINERARY" : "RENCANA PRIBADI" }}</small>
        <h1>{{ plan?.title || "Itinerary" }}</h1>
        <p v-if="plan">
          {{ plan.destination }} {{ plan.destination ? " · " : "" }}{{ dateLabel(plan.start)
          }}<template v-if="plan.start !== plan.end"> – {{ dateLabel(plan.end) }}</template>
        </p>
        <p v-else>Susun kegiatan, pantau biaya, dan tuntaskan agenda satu per satu.</p>
        <button v-if="!plan && can('trips', 'create')" :disabled="busy" @click="edit()">
          ＋ Buat itinerary
        </button>
        <button v-else-if="plan && (editable || can('trips', 'delete'))" :disabled="busy" @click="edit()">
          Atur itinerary
        </button>
      </div>
    </header>
    <p v-if="error && !dialog?.open && !statusDialog?.open" role="alert">
      {{ error }} <button v-if="!plan" @click="run(back)">Coba lagi</button>
    </p>
    <template v-if="!plan">
      <h2>Daftar itinerary</h2>
      <p v-if="!list.length && !error">
        {{ busy ? "Memuat…" : "Pilih Buat itinerary untuk mulai dari contoh atau lembar kosong." }}
      </p>
      <div class="cards">
        <button
          v-for="t in list"
          :key="t.id"
          :disabled="busy"
          @click="
            run(async () => {
              await open(t.id);
            })
          "
        >
          <small
            >{{ dateLabel(t.plan.start)
            }}<template v-if="t.plan.start !== t.plan.end"> – {{ dateLabel(t.plan.end) }}</template></small
          >
          <h3>{{ t.plan.title }}</h3>
          <span class="arrow" aria-hidden="true">↗</span>
          {{ t.plan.destination }}
        </button>
      </div>
      <button v-if="more" :disabled="busy" @click="run(() => load(true))">Tampilkan lagi</button>
    </template>
    <template v-else>
      <div class="tabs" role="group" aria-label="Tampilan itinerary">
        <button
          v-for="name in ['Agenda', 'Biaya', 'Ringkasan']"
          :key="name"
          :aria-pressed="tab === name"
          @click="tab = name"
        >
          {{ name }}
        </button>
        <button
          v-if="editable && tab === 'Biaya'"
          class="primary"
          :disabled="busy || plan.expenses.length >= 600"
          @click="bill()"
        >
          ＋ Biaya
        </button>
        <button
          v-else-if="editable && tab === 'Agenda'"
          class="primary"
          :disabled="busy || plan.items.length >= 300"
          @click="edit(-1)"
        >
          ＋ Kegiatan
        </button>
        <button
          v-else-if="tab === 'Ringkasan'"
          type="button"
          class="primary"
          aria-label="Grafik"
          title="Grafik"
          aria-haspopup="dialog"
          @click="charts.open()"
        >
          <svg
            width="22"
            height="22"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            aria-hidden="true"
          >
            <path d="M10 3a9 9 0 1 0 11 11H10zM14 2v8h8a9 9 0 0 0-8-8Z" />
          </svg>
        </button>
      </div>
      <p v-if="plan.items.length >= 300">Batas 300 kegiatan tercapai.</p>
      <div class="metrics" v-if="tab !== 'Ringkasan'">
        <section>
          Kegiatan selesai
          <h3>{{ stats.done }} / {{ stats.rows.length }}</h3>
          <progress :value="stats.done" :max="stats.rows.length || 1" />
        </section>
        <section>
          Total biaya
          <h3>{{ money(stats.total) }}</h3>
          Sudah dibayar {{ money(stats.paid) }}
        </section>
        <section :class="{ warn: plan.budget && stats.total > plan.budget }">
          {{ plan.budget && stats.total > plan.budget ? "Melebihi anggaran" : "Sisa anggaran" }}
          <h3>{{ plan.budget ? money(Math.abs(plan.budget - stats.total)) : "Belum diatur" }}</h3>
          <span v-if="plan.budget">dari {{ money(plan.budget) }}</span
          ><span v-else>Opsional di Atur itinerary</span>
        </section>
      </div>
      <template v-if="tab === 'Agenda'">
        <MissionPanel :stats="stats" />
        <p v-if="can('calendar') && !plan.hideCalendar">
          Agenda otomatis tampil di
          <RouterLink :to="{ name: 'dashboard-calendar', query: { date: plan.start } }">Kalender ↗</RouterLink
          >. Jam mengikuti waktu lokal. Tanpa jam, kegiatan tampil seharian.
        </p>
        <section v-if="!stats.rows.length">
          <h3>Mulai dari satu kegiatan</h3>
          <p>Masukkan nama dan tanggal. Jam, lokasi, dan durasi bisa diisi nanti.</p>
        </section>
        <div v-for="[day, rows] in stats.days" :key="day">
          <h2 class="day">
            {{ dateLabel(day) }} <small>{{ rows.length }} kegiatan</small>
          </h2>
          <article
            :id="'agenda-' + (a.index + 1)"
            :class="{ focused: Number(route.query.item) === a.index + 1 }"
            v-for="a in rows"
            :key="a.index"
            :style="{ '--cat': categories[a.category][1] }"
          >
            <time
              >{{ a.clock || "Bebas" }}<small v-if="a.minutes"><br />{{ a.minutes }} menit</small></time
            >
            <div class="grow">
              <small>{{ categories[a.category][0] }} {{ a.transport }}</small>
              <h3>{{ a.title }}</h3>
              <div v-if="a.place">⌖ {{ a.place }}</div>
              <p v-if="a.pause" :class="a.pause">
                <b>{{ statuses[a.pause] }}</b> {{ a.reason }}
              </p>
              <p v-if="a.note">{{ a.note }}</p>
              <b v-if="a.cost">{{ money(a.cost) }} · {{ a.paid ? "Lunas" : "Belum dibayar" }}</b>
            </div>
            <div class="line">
              <button
                :aria-pressed="a.done"
                :disabled="busy || !editable"
                @click="applyStatus(a.index, a.done ? 'planned' : 'done')"
              >
                {{ a.done ? "✓ Selesai" : "Tandai selesai" }}
              </button>
              <button v-if="editable" :disabled="busy" @click="chooseStatus(a)">Status ▾</button>
              <button v-if="editable" :disabled="busy" @click="edit(a.index)">Edit</button>
            </div>
          </article>
        </div>
      </template>
      <section v-else-if="tab === 'Biaya'">
        <h2>Belum dibayar · {{ money(stats.total - stats.paid) }}</h2>
        <p v-if="!plan.expenses.length">
          Biaya opsional. Tambahkan biaya umum atau kaitkan ke kegiatan tertentu.
        </p>
        <p v-if="plan.expenses.length >= 600">Batas 600 biaya tercapai.</p>
        <div v-for="(e, index) in plan.expenses" :key="index" class="line bill">
          <div class="grow">
            <small>{{ plan.items[e.activity - 1]?.title || "Umum" }}</small>
            <h3>{{ e.title }}</h3>
          </div>
          <b>{{ money(e.cost) }}</b>
          <button :aria-pressed="e.paid" :disabled="busy || !editable || !e.cost" @click="pay(index)">
            {{ e.paid ? "✓ Lunas" : "Tandai lunas" }}
          </button>
          <button v-if="editable" :disabled="busy" @click="bill(index)">Edit</button>
        </div>
      </section>
      <template v-else>
        <ChartDialog ref="charts" :stats="stats" :budget="plan.budget" />
        <div class="overview">
          <div>
            <small>BERIKUTNYA</small>
            <strong>{{
              stats.next?.title ||
              (stats.hold
                ? "Menunggu jadwal baru"
                : stats.done === stats.rows.length && stats.done
                  ? "Semua kegiatan selesai"
                  : "Tidak ada agenda aktif")
            }}</strong>
            <span v-if="stats.next">{{ dateLabel(stats.next.date) }} {{ stats.next.clock }}</span>
          </div>
          <div>
            <small>TOTAL BIAYA</small><strong>{{ money(stats.total) }}</strong>
            <span>{{
              plan.budget
                ? percentage(stats.total, plan.budget) + " dari " + money(plan.budget)
                : "Tanpa anggaran"
            }}</span>
          </div>
          <div :class="{ warn: plan.budget && stats.total > plan.budget }">
            <small>{{
              plan.budget && stats.total > plan.budget ? "MELEBIHI ANGGARAN" : "SISA ANGGARAN"
            }}</small><strong>{{ plan.budget ? money(Math.abs(plan.budget - stats.total)) : "—" }}</strong>
            <progress
              v-if="plan.budget"
              aria-label="Pemakaian anggaran"
              :value="Math.min(plan.budget, stats.total)"
              :max="plan.budget"
            />
          </div>
        </div>
        <div class="insights">
          <ProgressChart agenda :stats="stats" :expenses="plan.expenses" />
          <ProgressChart :stats="stats" :expenses="plan.expenses" />
        </div>
      </template>
    </template>

    <dialog ref="statusDialog" @close="error = ''" @cancel="busy && $event.preventDefault()">
      <form
        v-if="plan"
        @submit.prevent="applyStatus(statusDraft.index, statusDraft.state, statusDraft.reason)"
      >
        <h2>{{ plan.items[statusDraft.index]?.title }}</h2>
        <label
          >Status kegiatan<select v-model="statusDraft.state">
            <option v-for="(name, key) in statuses" :key="key" :value="key">{{ name }}</option>
          </select></label
        >
        <template v-if="['hold', 'skip'].includes(statusDraft.state)">
          <label
            >Alasan (opsional)<textarea
              v-model="statusDraft.reason"
              rows="3"
              maxlength="300"
              placeholder="Misalnya hujan atau jadwal berubah"
            />
          </label>
          <span>Biaya tetap tercatat. Pilih Terjadwal untuk mengaktifkan kembali kegiatan.</span>
        </template>
        <p v-if="error" role="alert">{{ error }}</p>
        <div class="line">
          <button type="button" :disabled="busy" @click="statusDialog.close()">Batal</button
          ><button class="primary" :disabled="busy">Simpan status</button>
        </div>
      </form>
    </dialog>

    <dialog ref="dialog" @close="error = ''" @cancel="busy && $event.preventDefault()">
      <form autocomplete="off" @submit.prevent="submit">
        <h2>
          {{
            billing
              ? editing === -1
                ? "Tambah biaya"
                : "Edit biaya"
              : editing === null
                ? plan
                  ? "Atur itinerary"
                  : "Buat itinerary"
                : editing === -1
                  ? "Tambah kegiatan"
                  : "Edit kegiatan"
          }}
        </h2>
        <label
          >{{ billing ? "Nama biaya" : editing === null ? "Nama itinerary" : "Kegiatan"
          }}<input
            v-model.trim="draft.title"
            required
            autofocus
            maxlength="120"
            :placeholder="billing ? 'Sewa alat' : editing === null ? 'Festival seni' : 'Pembukaan'"
        /></label>
        <template v-if="billing">
          <label
            >Biaya (Rp)<input v-model.number="draft.cost" required type="number" min="0" max="1000000000000"
          /></label>
          <label
            >Kegiatan terkait<select v-model="draft.activity">
              <option :value="0">Umum</option>
              <option v-for="a in stats.rows" :key="a.index" :value="a.index + 1">
                {{ a.date }} {{ a.clock }} · {{ a.title }}
              </option>
            </select></label
          >
          <label class="line"><input v-model="draft.paid" type="checkbox" /> Sudah dibayar</label>
        </template>
        <template v-else-if="editing === null">
          <div v-if="!plan" class="samples">
            <small>PILIH TEMPLATE</small>
            <div class="pair">
              <button
                v-for="(t, key) in templates"
                :key="key"
                type="button"
                :aria-pressed="template === key"
                @click="template = key"
              >
                {{ t.name }}
              </button>
            </div>
            <template v-if="template !== 'blank'">
              <p>
                5 kegiatan pada tanggal mulai, dari {{ templates[template].items[0][0] }} hingga
                {{ templates[template].items[4][0] }}. Semua bisa diedit.
              </p>
              <label class="line"
                ><input v-model="includeCosts" type="checkbox" /> Sertakan 5 contoh biaya (estimasi)</label
              >
            </template>
          </div>
          <label
            >Lokasi atau tujuan (opsional)<input
              v-model.trim="draft.destination"
              maxlength="120"
              placeholder="Boleh dikosongkan"
          /></label>
          <div class="pair">
            <label
              >Mulai<input
                v-model="draft.start"
                type="date"
                required
                @change="!draft.end || draft.end < draft.start ? (draft.end = draft.start) : null"
            /></label>
            <label>Selesai<input v-model="draft.end" type="date" required :min="draft.start" /></label>
          </div>
          <label
            >Anggaran (Rp)<input
              v-model.number="draft.budget"
              type="number"
              min="0"
              max="1000000000000"
              placeholder="Opsional"
          /></label>
          <label v-if="can('calendar')" class="line"
            ><input type="checkbox" v-model="draft.hideCalendar" :true-value="false" :false-value="true" />
            Tampilkan otomatis di Kalender</label
          >
        </template>
        <template v-else-if="plan">
          <div class="pair">
            <label
              >Tanggal<input v-model="draft.date" type="date" required :min="plan.start" :max="plan.end"
            /></label>
            <label>Jam<input v-model="draft.clock" type="time" /></label>
          </div>
          <label
            >Jenis<select v-model="draft.category">
              <option v-for="([name], key) in categories" :key="key" :value="key">{{ name }}</option>
            </select></label
          >
          <label>Lokasi atau tujuan<input v-model.trim="draft.place" maxlength="120" /></label>
          <label v-if="draft.category === 'transport' || draft.transport"
            >Transportasi<input
              v-model.trim="draft.transport"
              maxlength="120"
              placeholder="Kereta, mobil, jalan kaki…"
          /></label>
          <label v-if="draft.clock"
            >Durasi (menit)<input
              v-model.number="draft.minutes"
              min="1"
              max="1440"
              type="number"
              placeholder="30 menit di Kalender jika kosong"
          /></label>
          <div class="charges">
            <div class="line">
              <strong class="grow">Biaya kegiatan</strong
              ><button type="button" @click="addCharge">＋ Biaya</button>
            </div>
            <div v-for="(e, i) in charges" :key="i" class="charge">
              <label
                >Nama biaya<input
                  v-model.trim="e.title"
                  maxlength="120"
                  :placeholder="draft.title || 'Nama kegiatan'"
              /></label>
              <label
                >Nominal (Rp)<input
                  v-model.number="e.cost"
                  type="number"
                  min="0"
                  max="1000000000000"
                  required
                  placeholder="0"
              /></label>
              <label class="line"><input type="checkbox" v-model="e.paid" :disabled="!e.cost" /> Lunas</label>
              <button
                type="button"
                class="warn"
                :aria-label="'Hapus biaya ' + (i + 1)"
                @click="charges.splice(i, 1)"
              >
                ×
              </button>
            </div>
            <div v-if="charges.length" class="line subtotal">
              Total <b>{{ money(totalCharges) }}</b>
            </div>
          </div>
          <label>Catatan<textarea v-model.trim="draft.note" maxlength="500" rows="2" /></label>
        </template>
        <p v-if="error" role="alert">{{ error }}</p>
        <div class="line actions">
          <button
            v-if="editing === null ? plan && can('trips', 'delete') : editing >= 0"
            class="warn"
            type="button"
            :disabled="busy"
            @click="remove"
          >
            Hapus
          </button>
          <button type="button" :disabled="busy" @click="dialog.close()">Batal</button>
          <button v-if="plan ? editable : can('trips', 'create')" class="primary" :disabled="busy">
            Simpan
          </button>
        </div>
      </form>
    </dialog>
  </main>
</template>
<style scoped src="./itinerary.css"></style>
