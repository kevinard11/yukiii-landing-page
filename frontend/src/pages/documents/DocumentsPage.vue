<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, shallowRef } from "vue";
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from "vue-router";
import { workspaceItemID } from "../../utils/workspaceLinks.js";
import { requestJson, requestFormData } from "../../services/apiClient.js";
import { can } from "../../stores/permissions.js";
import {
  labels,
  lists,
  filename,
  values,
  duplicateDraft,
  separateDate,
  scheduleDays,
  shiftDay,
  addDay,
  removeDay,
  dateText,
} from "./model.js";
import { template, exportWord } from "./word.js";
import CatalogButton from "./CatalogButton.vue";
import DateColor from "./DateColor.vue";
import { dateColor } from "./dateColor.js";
import TimePicker from "./TimePicker.vue";
import { cleanGuest, guestLines } from "./guests.js";
import GuestImport from "./GuestImport.vue";
import F from "./Field.vue";
import Paragraph from "./Paragraph.vue";

const base = "/api/documents/",
  drafts = base + "drafts",
  templates = base + "templates";
// Aktifkan kembali setelah alur unggah template disepakati.
const templateUploadEnabled = false;
const hint = ref(null);
function showHint(event) {
  const button = event.target.closest("button[aria-label]");
  if (!button || (event.type === "focusin" && !button.matches(":focus-visible"))) return;
  const rect = button.getBoundingClientRect();
  const half = Math.min(134, window.innerWidth / 2 - 8);
  hint.value = {
    text: button.dataset.tip || button.getAttribute("aria-label"),
    style: {
      left:
        Math.max(half + 8, Math.min(rect.left + rect.width / 2, window.innerWidth - half - 8)) +
        "px",
      ...(rect.top > 90
        ? { bottom: window.innerHeight - rect.top + 7 + "px" }
        : { top: rect.bottom + 7 + "px" }),
    },
  };
}
const allowed = (action) => can("documents", action);
const library = ref([]),
  recent = ref([]),
  file = shallowRef(),
  doc = ref(),
  record = ref(),
  kind = ref(""),
  error = ref(""),
  status = ref(""),
  busy = ref(false),
  saving = ref(false);
const panel = ref(),
  fit = ref(0.8);
watch(panel, (el, _, cleanup) => {
  if (!el) return;
  const observer = new ResizeObserver(([entry]) => {
    fit.value = Math.min(1, entry.contentRect.width / 796);
  });
  observer.observe(el);
  cleanup(() => observer.disconnect());
});
const selected = ref("opening"),
  zoom = ref(0),
  section = ref("Surat"),
  history = ref([]),
  future = ref([]);
const preview = ref(false),
  expanded = ref("");
const catalog = computed(() => [{ id: 0, kind: "Undangan" }, ...library.value]);
const copyName = ref("");
const vFocus = { mounted: (input) => input.focus() };
function duplicate(source) {
  const title = copyName.value.trim();
  if (!title || title === source.title.trim()) return;
  run(async () => {
    const draft = await requestJson(drafts + "/" + source.id);
    const created = await requestJson(drafts, {
      method: "POST",
      body: duplicateDraft(draft, title),
    });
    const { id, templateId, revision, updated, created: createdAt } = created;
    recent.value.unshift({ id, templateId, revision, updated, created: createdAt, title });
    expanded.value = "";
    copyName.value = "";
  });
}
function toggle(key) {
  if (busy.value) return;
  copyName.value = "";
  expanded.value = expanded.value === key ? "" : key;
}
function displayDate(date) {
  return new Date(date).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}
const editable = computed(() => !preview.value && allowed(record.value?.id ? "edit" : "create"));
const fields = computed(() =>
  file.value?.invitation
    ? Object.entries(labels)
    : [["event", "Nama acara untuk file"], ...file.value.fields],
);
const stacked = computed(() => separateDate(doc.value));
const formatted = computed(() => values(doc.value));
const active = computed(() => doc.value.styles[selected.value] || {});
const sections = computed(() =>
  file.value?.invitation ? ["Surat", "Undangan", "Kegiatan", "Paraf"] : ["Surat"],
);
const dirty = ref(false);
let timer,
  previous = "",
  restoring = false,
  lastChange = 0;
async function run(fn) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await fn();
  } catch (e) {
    error.value = e.message || "Dokumen tidak dapat diproses.";
  } finally {
    busy.value = false;
  }
}
async function load() {
  [library.value, recent.value] = await Promise.all([requestJson(templates), requestJson(drafts)]);
}
function open(id, kind, draftId, readOnly = false) {
  return run(async () => {
    const data = draftId ? await requestJson(drafts + "/" + draftId) : { templateId: id };
    const t = await template(data.templateId);
    const model = data.state || t.seed(kind);
    if (t.invitation)
      for (const key of ["internal", "external"])
        model[key] = model[key].map(([name]) => [cleanGuest(name)]);
    dayIndex.value = 0;
    preview.value = readOnly;
    expanded.value = "";
    file.value = t;
    record.value = data;
    previous = JSON.stringify(model);
    history.value = [];
    future.value = [];
    selected.value = t.invitation ? "opening" : "event";
    section.value = "Surat";
    status.value = readOnly ? "Pratinjau" : data.id ? "Tersimpan" : "Draft baru";
    dirty.value = false;
    doc.value = model;
    lastChange = 0;
  });
}
watch(
  doc,
  () => {
    if (!doc.value || !editable.value) return;
    const snap = JSON.stringify(doc.value);
    if (previous === snap) return;
    if (!restoring) {
      if (Date.now() - lastChange > 450) {
        history.value.push(previous);
        if (history.value.length > 30) history.value.shift();
      }
      future.value = [];
    }
    restoring = false;
    lastChange = Date.now();
    previous = snap;
    dirty.value = true;
    status.value = "Belum disimpan";
    clearTimeout(timer);
    if (doc.value.fields.event.trim()) timer = setTimeout(save, 1200);
  },
  { deep: true },
);
function undo(from, to) {
  if (!from.length) return;
  to.push(previous);
  restoring = true;
  doc.value = JSON.parse(from.pop());
  dayIndex.value = Math.min(dayIndex.value, days.value.length - 1);
}
async function save() {
  clearTimeout(timer);
  if (!doc.value || !editable.value || saving.value) return;
  const title = doc.value.fields.event.trim();
  if (!title || title.length > 120) {
    error.value = "Isi nama acara maksimal 120 karakter.";
    return;
  }
  const { id, revision, templateId } = record.value;
  const state = JSON.parse(JSON.stringify(doc.value));
  saving.value = true;
  status.value = "Menyimpan…";
  error.value = "";
  try {
    record.value = await requestJson(drafts + (id ? "/" + id : ""), {
      method: id ? "PUT" : "POST",
      body: { id, revision, templateId, title, state },
    });
    dirty.value = previous !== JSON.stringify(state);
    status.value = dirty.value ? "Belum disimpan" : "Tersimpan";
    if (dirty.value && editable.value) timer = setTimeout(save, 1200);
  } catch (e) {
    error.value = e.message;
    status.value = "Gagal menyimpan";
  } finally {
    saving.value = false;
  }
}
function leave() {
  return !saving.value && (!dirty.value || confirm("Tinggalkan perubahan yang belum tersimpan?"));
}
const route = useRoute(), router = useRouter();
function back() {
  if (route.query.draftId) return router.replace({ name: "dashboard-documents" });
  if (!leave()) return;
  clearTimeout(timer);
  doc.value = null;
  release();
  run(load);
}
function release() {
  if (file.value?.logo) URL.revokeObjectURL(file.value.logo);
  file.value = null;
}
function warn(e) {
  if (dirty.value || saving.value) {
    e.preventDefault();
    e.returnValue = true;
  }
}
onMounted(() => {
  window.addEventListener("beforeunload", warn);
});
onBeforeRouteUpdate(() => !busy.value && leave());
watch(() => route.query.draftId, value => {
  clearTimeout(timer);
  doc.value = null;
  dirty.value = false;
  release();
  const id = workspaceItemID(value);
  if (id) open(0, "", id, true);
  else run(load);
}, { immediate: true });
onBeforeRouteLeave(leave);
onBeforeUnmount(() => {
  clearTimeout(timer);
  release();
  window.removeEventListener("beforeunload", warn);
});
function upload(e) {
  const input = e.target.querySelector("input[type=file]");
  if (!kind.value.trim() || !input.files.length) return;
  run(async () => {
    const body = new FormData();
    body.set("kind", kind.value.trim());
    body.set("file", input.files[0]);
    await requestFormData(templates, { body });
    expanded.value = "";
    kind.value = "";
    input.value = "";
    await load();
  });
}
function remove(url) {
  if (confirm("Hapus dari daftar pribadi Anda?"))
    run(async () => {
      await requestJson(url, { method: "DELETE" });
      await load();
    });
}
function move(rows, i, delta) {
  if (delta) rows.splice(i + delta, 0, ...rows.splice(i, 1));
  else rows.splice(i, 1);
}
function format(key, value) {
  doc.value.styles[selected.value] = { ...active.value, [key]: value };
}
function download(print) {
  if (!doc.value.fields.event.trim()) {
    error.value = "Isi nama acara sebelum mengunduh.";
    section.value = "Surat";
    return;
  }
  const name = filename(doc.value.kind, doc.value.created, doc.value.fields.event);
  if (print) {
    const old = document.title;
    document.title = name;
    window.print();
    document.title = old;
    return;
  }
  run(async () => {
    const bytes = exportWord(file.value, doc.value);
    const a = document.createElement("a");
    a.href = URL.createObjectURL(
      new Blob([bytes], {
        type: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
      }),
    );
    a.download = name + ".docx";
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 30000);
  });
}
function select(name) {
  selected.value = name;
}
const guestLists = computed(() => ({
  internal: guestLines(doc.value.internal),
  external: guestLines(doc.value.external),
}));
const dayIndex = ref(0);
const days = computed(() => scheduleDays(doc.value));
const activeDay = computed(() => days.value[dayIndex.value] || days.value[0]);
const listOwner = computed(() => (section.value === "Kegiatan" ? activeDay.value : doc.value));
function appendDay() {
  addDay(doc.value);
  dayIndex.value = days.value.length - 1;
}
function deleteDay(index) {
  const date = dateText(days.value[index].fields.day, true);
  if (!confirm("Hapus tanggal " + date + " beserta seluruh kegiatannya dari Surat dan Kegiatan?"))
    return;
  removeDay(doc.value, index);
  dayIndex.value = Math.min(dayIndex.value - Number(index < dayIndex.value), days.value.length - 1);
}
function dateBounds(index) {
  const list = days.value;
  return {
    min: index ? shiftDay(list[index - 1].fields.day) : undefined,
    max: list[index + 1] ? shiftDay(list[index + 1].fields.day, -1) : undefined,
  };
}
function toggleManualDay(manual) {
  if (manual) doc.value.fields.dayText = formatted.value.day;
  else delete doc.value.fields.dayText;
  select("day");
}
function changeDay(input, index) {
  if (input.value && input.validity.valid) days.value[index].fields.day = input.value;
  else input.value = days.value[index].fields.day;
}
const visibleLists = computed(() =>
  section.value === "Paraf"
    ? ["sign", ...(doc.value.shared ? [] : ["second"])]
    : section.value === "Undangan"
      ? ["internal", "external"]
      : ["agenda"],
);

const bind = computed(() => ({
  doc: doc.value,
  editable: editable.value,
  onFocus: select,
  onEdit: (name, value) => {
    doc.value.fields[name === "day" ? "dayText" : name] = value;
  },
}));
</script>
<template>
  <main
    class="studio"
    @pointerover="showHint"
    @pointerout="hint = null"
    @focusin="showHint"
    @focusout="hint = null"
    @click="hint = null"
    @keydown.esc="hint = null"
    @scroll.capture="hint = null"
  >
    <Teleport to="body">
      <div v-if="hint" role="tooltip" class="studio-tip" :style="hint.style">{{ hint.text }}</div>
    </Teleport>
    <header class="heading">
      <h1>{{ doc && preview ? record.title : "Draft Dokumen" }}</h1>
      <div v-if="doc" class="actions">
        <span role="status">{{ status }}</span>
        <button
          class="icon"
          type="button"
          :disabled="saving"
          aria-label="Kembali ke daftar draft"
          @click="back"
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path d="M20 12H4m7-7-7 7 7 7" />
          </svg>
        </button>
        <button class="icon" v-if="editable" :disabled="saving" @click="save" aria-label="Simpan">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path
              fill="currentColor"
              d="M4 2h13l5 5v13a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2"
            />
            <path fill="white" d="M6 3h10v6H6zM6 13h12v8H6z" />
            <path fill="currentColor" d="M12 4h2v4h-2zM8 15h8v1H8zm0 3h8v1H8z" />
          </svg>
        </button>
        <button
          v-for="format in ['PDF', 'Word']"
          :key="format"
          class="icon"
          :class="{ pdf: format === 'PDF' }"
          :aria-label="format === 'PDF' ? 'Cetak / PDF' : 'Unduh DOCX'"
          :data-tip="format === 'PDF' ? 'Cetak / PDF' : 'Unduh Word (.docx)'"
          @click="download(format === 'PDF')"
        >
          <svg viewBox="0 0 28 28" aria-hidden="true">
            <path
              fill="currentColor"
              d="M6 1h11l7 7v17a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V3a2 2 0 0 1 2-2"
            />
            <path fill="#fff" opacity=".65" d="M17 1v7h7z" />
            <text
              x="14"
              y="21"
              text-anchor="middle"
              font-family="Arial,sans-serif"
              font-weight="bold"
              :font-size="format === 'PDF' ? 9 : 15"
              fill="white"
            >
              {{ format === "PDF" ? "PDF" : "W" }}
            </text>
          </svg>
        </button>
      </div>
    </header>
    <p class="privacy">
      <strong
        >Server KevInside tidak menerima atau menyimpan file DOCX dan PDF hasil unduhan
        Anda.</strong
      >
      Browser Anda membuat file tersebut di perangkat Anda. KevInside menyimpan isi draft di server,
      termasuk nama penerima dan jadwal, agar Anda dapat membuka, mengedit, dan menduplikasi draft.
    </p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <p v-if="busy" role="status">Memuat dokumen…</p>
    <template v-if="!doc">
      <section class="catalog" v-if="allowed('create') || allowed('templates')">
        <div class="catalog-title">
          <h2>Template</h2>
          <CatalogButton
            v-if="allowed('templates')"
            icon="plus"
            label="Tambah template baru"
            :disabled="!templateUploadEnabled"
            :data-tip="templateUploadEnabled ? null : 'Tambah template baru (belum tersedia)'"
            :aria-expanded="expanded === 'upload'"
            @click="toggle('upload')"
          />
        </div>
        <div
          v-if="templateUploadEnabled && allowed('templates') && expanded === 'upload'"
          class="description"
        >
          <p>
            Untuk nota dinas, surat tugas atau jenis lain, tandai teks di Word dengan
            <code v-text="'{{nama_penerima}}'"></code>. Nama yang sama diisi sekali. Tanpa penanda,
            paragraf isi dan sel tabel menjadi bidang teks. Kop di header Word tetap mengikuti file
            asli.
          </p>
          <p>
            Unggah template TOK PKI asli untuk memakai daftar penerima asli. File disimpan di akun
            Anda. Batas 5 MiB, tanpa makro dan field aktif.
          </p>
          <form @submit.prevent="upload" class="actions">
            <input
              aria-label="Jenis draft"
              placeholder="Jenis draft, misalnya Nota Dinas"
              required
              maxlength="60"
              v-model="kind"
            /><input type="file" required accept=".docx" aria-label="File DOCX" /><button
              class="primary"
              :disabled="busy"
            >
              Tambah template
            </button>
          </form>
        </div>
        <ol>
          <li v-for="(item, index) in catalog" :key="item.id">
            <div class="catalog-line">
              <span class="index">{{ index + 1 }}.</span>
              <strong>{{ item.kind }}</strong>
              <div class="controls">
                <CatalogButton
                  icon="detail"
                  :label="'Detail template ' + item.kind"
                  :aria-expanded="expanded === 't' + item.id"
                  @click="toggle('t' + item.id)"
                />
                <CatalogButton
                  v-if="allowed('create')"
                  icon="plus"
                  :label="'Buat draft ' + item.kind + ' baru'"
                  :disabled="busy"
                  @click="open(item.id, item.kind)"
                />
              </div>
            </div>
            <div class="description" v-if="expanded === 't' + item.id">
              <b>{{ item.id ? "Template pribadi · DOCX" : "Template bawaan · DOCX" }}</b>
              <p v-if="!item.id">
                Surat undangan dengan kop, paraf dan dua lampiran opsional untuk daftar penerima dan
                susunan kegiatan.
              </p>
              <p v-else>Bidang isian mengikuti dokumen Word yang Anda unggah.</p>
              <span
                >{{ recent.filter((d) => d.templateId === item.id).length }} draft tersimpan</span
              >
              <CatalogButton
                v-if="item.id && allowed('templates')"
                icon="remove"
                :label="'Hapus template ' + item.kind"
                @click="remove(templates + '/' + item.id)"
              />
            </div>
          </li>
        </ol>
      </section>
      <section class="catalog">
        <div class="catalog-title">
          <h2>Draft tersimpan</h2>
          <span>{{ recent.length }}</span>
        </div>
        <p v-if="!recent.length && !busy">
          {{
            allowed("create")
              ? "Klik + di sebelah nama template untuk membuat draft pertama."
              : "Belum ada draft tersimpan."
          }}
        </p>
        <ol>
          <li v-for="d in recent" :key="d.id">
            <div class="catalog-line">
              <div class="draft-name">
                <strong>{{ d.title }}</strong>
                <small
                  >{{ catalog.find((t) => t.id === d.templateId)?.kind || "Template diarsipkan" }} ·
                  {{ displayDate(d.updated) }}</small
                >
              </div>
              <div class="controls">
                <CatalogButton
                  v-if="allowed('edit')"
                  icon="edit"
                  :label="'Edit ' + d.title"
                  :disabled="busy"
                  @click="open(d.templateId, '', d.id)"
                />
                <CatalogButton
                  v-if="allowed('create') && catalog.some((t) => t.id === d.templateId)"
                  icon="copy"
                  :label="'Duplikat ' + d.title"
                  :disabled="busy"
                  :aria-expanded="expanded === 'copy' + d.id"
                  @click="toggle('copy' + d.id)"
                />
                <CatalogButton
                  icon="detail"
                  :label="'Detail ' + d.title"
                  :aria-expanded="expanded === 'd' + d.id"
                  @click="toggle('d' + d.id)"
                />
                <CatalogButton
                  icon="preview"
                  :label="'Pratinjau ' + d.title"
                  :disabled="busy"
                  @click="open(d.templateId, '', d.id, true)"
                />
              </div>
            </div>
            <form
              v-if="expanded === 'copy' + d.id && allowed('create')"
              class="description"
              @submit.prevent="duplicate(d)"
              @keydown.esc="toggle('')"
            >
              <label :for="'copy-' + d.id">Nama draft baru</label>
              <div class="actions">
                <input
                  v-focus
                  :id="'copy-' + d.id"
                  v-model="copyName"
                  placeholder="Masukkan nama baru"
                  maxlength="120"
                  required
                  :disabled="busy"
                />
                <button
                  class="primary"
                  :disabled="busy || !copyName.trim() || copyName.trim() === d.title.trim()"
                >
                  Buat salinan
                </button>
                <button type="button" :disabled="busy" @click="toggle('')">Batal</button>
              </div>
              <small v-if="copyName.trim() === d.title.trim()"
                >Gunakan nama yang berbeda dari draft asal.</small
              >
            </form>
            <div class="description" v-if="expanded === 'd' + d.id">
              <b>Revisi {{ d.revision }}</b>
              <p>
                Dibuat {{ displayDate(d.created) }} · Terakhir diubah {{ displayDate(d.updated) }}
              </p>
              <CatalogButton
                v-if="allowed('delete')"
                icon="remove"
                :label="'Hapus ' + d.title"
                @click="remove(drafts + '/' + d.id + '?revision=' + d.revision)"
              />
            </div>
          </li>
        </ol>
      </section>
    </template>
    <template v-else>
      <div class="workspace" :class="{ preview }">
        <aside v-if="!preview">
          <nav>
            <button
              v-for="name in sections"
              :key="name"
              :aria-pressed="section === name"
              @click="section = name"
            >
              {{ name }}
            </button>
          </nav>
          <fieldset :disabled="!editable">
            <template v-if="section === 'Surat'">
              <template v-for="[k, label] in fields" :key="k">
                <div v-if="k === 'day'" class="letter-days">
                  <strong>{{ label }} · {{ days.length }} hari</strong>
                  <div v-for="(day, i) in days" :key="i" class="letter-date">
                    <span>{{ i + 1 }}.</span>
                    <input
                      type="date"
                      :value="day.fields.day"
                      :aria-label="'Tanggal hari ke-' + (i + 1)"
                      v-bind="dateBounds(i)"
                      @focus="
                        dayIndex = i;
                        select(k);
                      "
                      @change="changeDay($event.target, i)"
                    />
                    <CatalogButton
                      v-if="days.length > 1"
                      icon="remove"
                      :label="'Hapus hari ke-' + (i + 1)"
                      @click="deleteDay(i)"
                    />
                  </div>
                  <button class="primary" @click="appendDay" :disabled="!days.at(-1).fields.day">
                    ＋ Tambah hari
                  </button>
                </div>
                <label v-else
                  >{{ label }}
                  <textarea
                    v-if="['opening', 'closing'].includes(k) || k.startsWith('custom_')"
                    v-model="doc.fields[k]"
                    rows="3"
                    @focus="select(k)"
                  />
                  <input
                    v-else
                    v-model="doc.fields[k]"
                    :type="['date', 'day'].includes(k) ? 'date' : 'text'"
                    :maxlength="k === 'event' ? 120 : 300"
                    @focus="select(k)"
                    :placeholder="k === 'attachment' ? formatted.attachment : ''"
                  />
                </label>
                <template v-if="k === 'day'">
                  <label
                    ><input
                      type="checkbox"
                      :checked="doc.fields.dayText != null"
                      @change="toggleManualDay($event.target.checked)"
                    />
                    Tulis manual hari dan tanggal</label
                  >
                  <template v-if="doc.fields.dayText != null">
                    <label
                      >Hari, tanggal pada surat
                      <textarea
                        rows="3"
                        v-model="doc.fields.dayText"
                        @focus="select('day')"
                        :placeholder="formatted.day"
                      />
                    </label>
                    <small
                      >Hanya untuk surat utama. Kosongkan untuk mengikuti jadwal kegiatan.</small
                    >
                  </template>
                </template>
                <TimePicker v-if="k === 'time'" v-model="doc.fields.time" letter />
              </template>
              <label v-if="file.invitation"
                >Ruang tanda tangan · {{ doc.space }} baris<input
                  type="range"
                  v-model.number="doc.space"
                  min="1"
                  max="8"
              /></label>
            </template>
            <template v-else>
              <label v-if="section === 'Undangan'"
                ><input type="checkbox" v-model="doc.guests" /> Sertakan daftar undangan</label
              >
              <label v-if="section === 'Kegiatan'"
                ><input type="checkbox" v-model="doc.schedule" /> Sertakan susunan kegiatan</label
              >
              <template v-if="section === 'Kegiatan'">
                <div class="row">
                  <label class="day-select"
                    >Hari kegiatan
                    <select v-model.number="dayIndex">
                      <option v-for="(day, i) in days" :key="i" :value="i">
                        {{ i + 1 }} · {{ dateText(day.fields.day, true) }}
                      </option>
                    </select>
                  </label>
                  <button class="primary" @click="appendDay" :disabled="!days.at(-1).fields.day">
                    ＋ Tambah hari
                  </button>
                  <button v-if="days.length > 1" @click="deleteDay(dayIndex)">Hapus hari</button>
                </div>
                <label
                  >Tanggal hari ke-{{ dayIndex + 1 }}
                  <input
                    type="date"
                    :value="activeDay.fields.day"
                    v-bind="dateBounds(dayIndex)"
                    @change="changeDay($event.target, dayIndex)"
                  />
                </label>
                <DateColor v-if="doc.schedule" :key="dayIndex" v-model="activeDay.dateInk" />
              </template>
              <template v-if="section === 'Paraf'">
                <label><input type="checkbox" v-model="doc.showSign" /> Paraf surat</label>
                <label><input type="checkbox" v-model="doc.showSecond" /> Paraf lampiran</label>
                <label
                  ><input type="checkbox" v-model="doc.shared" /> Gunakan daftar yang sama</label
                >
              </template>
              <section v-for="key in visibleLists" :key="key + (key === 'agenda' ? dayIndex : '')">
                <h3>{{ lists[key][0] }} · {{ listOwner[key].length }}</h3>
                <GuestImport
                  v-if="section === 'Undangan'"
                  v-model:rows="listOwner[key]"
                  :label="lists[key][0]"
                />
                <div class="entry" v-for="(row, i) in listOwner[key]" :key="i">
                  <div class="row">
                    <b>{{ i + 1 }}</b>
                    <button :disabled="!i" @click="move(listOwner[key], i, -1)" aria-label="Naik">
                      ↑
                    </button>
                    <button
                      :disabled="i === listOwner[key].length - 1"
                      @click="move(listOwner[key], i, 1)"
                      aria-label="Turun"
                    >
                      ↓
                    </button>
                    <button @click="move(listOwner[key], i, 0)">Hapus</button>
                  </div>
                  <input
                    v-for="(v, j) in row"
                    :key="j"
                    v-model="row[j]"
                    @blur="section === 'Undangan' && (row[j] = cleanGuest(row[j]))"
                    :placeholder="lists[key][j + 1]"
                    :aria-label="lists[key][j + 1]"
                  />
                  <TimePicker v-if="key === 'agenda'" v-model="row[0]" />
                </div>
                <button @click="listOwner[key].push(lists[key].slice(1).map(() => ''))">
                  ＋ Tambah {{ lists[key][0] }}
                </button>
              </section>
            </template>
          </fieldset>
        </aside>
        <div class="right">
          <div class="actions tools">
            <template v-if="editable"
              ><button :disabled="!history.length" @click="undo(history, future)">↶ Urungkan</button
              ><button :disabled="!future.length" @click="undo(future, history)">↷ Ulangi</button>
              <button
                v-for="k in ['b', 'i', 'u']"
                :key="k"
                :aria-label="{ b: 'Tebal', i: 'Miring', u: 'Garis bawah' }[k]"
                :aria-pressed="!!active[k]"
                @click="format(k, !active[k])"
              >
                {{ k.toUpperCase() }}
              </button>
              <select
                aria-label="Perataan"
                :value="active.align || 'left'"
                @change="format('align', $event.target.value)"
              >
                <option value="left">Kiri</option>
                <option value="center">Tengah</option>
                <option value="right">Kanan</option>
                <option value="both">Rata penuh</option>
              </select></template
            >
            <select aria-label="Zoom" v-model.number="zoom">
              <option :value="0">Pas lebar</option>
              <option v-for="z in [50, 65, 85, 100, 125]" :key="z" :value="z">{{ z }}%</option>
            </select>
          </div>
          <small v-if="editable"
            >{{ labels[selected] || selected.replace("custom_", "") }} · Format berlaku per bidang.
            PDF melalui Simpan sebagai PDF di dialog cetak.</small
          >
          <div class="papers" ref="panel">
            <div :style="{ zoom: zoom / 100 || fit }">
              <template v-if="file.invitation">
                <article
                  v-for="page in [0, ...(doc.guests ? [1] : []), ...(doc.schedule ? [2] : [])]"
                  :key="page"
                >
                  <template v-if="!page">
                    <div class="letterhead">
                      <img v-if="file.logo" :src="file.logo" alt="" />
                      <div>
                        <div>KEMENTERIAN KOMUNIKASI DAN DIGITAL RI</div>
                        <div>DIREKTORAT JENDERAL TEKNOLOGI PEMERINTAH DIGITAL</div>
                        <div>DIREKTORAT INFRASTRUKTUR PEMERINTAH DIGITAL</div>
                        <small
                          >Jl. Medan Merdeka Barat No. 9, Jakarta 10110 Telp./Fax. (021) 3503735
                          <u>www.komdigi.go.id</u></small
                        >
                      </div>
                    </div>
                    <div class="stamp" :class="{ stacked }"><F v-bind="bind" name="city" />, {{ formatted.date }}</div>
                    <div v-for="k in ['number', 'nature', 'attachment', 'subject']" :key="k">
                      <span class="key">{{ k === "number" ? "Nomor" : labels[k] }}</span> :
                      <F
                        v-if="k !== 'attachment' || doc.fields.attachment"
                        v-bind="bind"
                        :name="k"
                      /><template v-else>{{ formatted.attachment }}</template>
                    </div>
                    <p>
                      Kepada Yth. <F v-bind="bind" name="recipient" /><br />di
                      <F v-bind="bind" name="address" />
                    </p>
                    <p><F v-bind="bind" name="opening" /></p>
                    <div
                      class="line"
                      v-for="[k, title] in [
                        ['day', 'Hari, tanggal'],
                        ['time', 'Waktu'],
                        ['place', 'Tempat'],
                        ['event', 'Acara'],
                      ]"
                      :key="k"
                    >
                      <span>{{ title }}</span><span>:</span
                      ><F
                        v-bind="bind"
                        :name="k"
                        :value="k === 'day' ? formatted.day : undefined"
                        :label="k === 'day' ? 'Hari, tanggal' : undefined"
                      />
                    </div>
                    <p><F v-bind="bind" name="closing" /></p>
                  </template>
                  <template v-else>
                    <div class="annex" :class="{ shifted: stacked && (page === 1 || !doc.guests) }">
                      Lampiran {{ page === 1 || !doc.guests ? "I" : "II" }} :
                      <F v-bind="bind" name="subject" /><br />Nomor :
                      <F v-bind="bind" name="number" /><br />Tanggal : {{ formatted.date }}
                    </div>
                    <h3>
                      {{
                        page === 1 ? "Daftar Pejabat / Pegawai yang Diundang" : "Susunan Kegiatan"
                      }}
                    </h3>
                    <template v-if="page === 1">
                      <section v-for="(names, key) in guestLists" :key="key">
                        <template v-if="names.length"
                          ><b>{{ lists[key][0] }}</b>
                          <ol>
                            <li v-for="(name, i) in names" :key="i">{{ name }}</li>
                          </ol></template
                        >
                      </section></template
                    >
                    <table v-else>
                      <thead>
                        <tr>
                          <th>Waktu</th>
                          <th>Kegiatan</th>
                          <th>Keterangan</th>
                        </tr>
                      </thead>
                      <tbody v-for="(day, index) in days" :key="index">
                        <tr class="day-heading">
                          <th
                            scope="rowgroup"
                            colspan="3"
                            class="date-row"
                            :style="dateColor(day.dateInk)"
                          >
                            {{ dateText(day.fields.day, true) }}
                          </th>
                        </tr>
                        <tr v-for="(r, i) in day.agenda" :key="i">
                          <td v-for="(v, j) in r" :key="j">{{ v }}</td>
                        </tr>
                      </tbody>
                    </table>
                  </template>
                  <div v-if="page !== 2" class="signature">
                    <table
                      v-if="
                        (page ? doc.showSecond : doc.showSign) &&
                        (page && !doc.shared ? doc.second : doc.sign).length
                      "
                    >
                      <thead>
                        <tr>
                          <th>Nama Jabatan</th>
                          <th>Paraf</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(r, i) in page && !doc.shared ? doc.second : doc.sign" :key="i">
                          <td>{{ r[0] }}</td>
                          <td>{{ r[1] }}</td>
                        </tr>
                      </tbody>
                    </table>
                    <div>
                      <F v-bind="bind" name="position" />,
                      <div :style="{ height: doc.space + 'em' }"></div>
                      <F v-bind="bind" name="signer" />
                    </div>
                  </div>
                </article>
              </template>
              <article v-else>
                <template v-for="(block, i) in file.blocks" :key="i">
                  <Paragraph v-if="block.parts" :parts="block.parts" :bind="bind" />
                  <table v-else>
                    <tbody>
                      <tr v-for="(row, n) in block.rows" :key="n">
                        <td v-for="(cell, j) in row" :key="j">
                          <Paragraph
                            v-for="(parts, k) in cell"
                            :key="k"
                            :parts="parts"
                            :bind="bind"
                          />
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </template>
              </article>
            </div>
          </div>
        </div>
      </div>
    </template>
  </main>
</template>
<style scoped src="./studio.css"></style>
