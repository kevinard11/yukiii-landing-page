<script setup>
import { computed, onMounted, ref } from "vue";
import CalendarTimePicker from "./CalendarTimePicker.vue";
import * as api from "../services/calendarService.js";
import { addISODate, calendarClockInput, calendarDateKey } from "../utils/calendarDates.js";

const props = defineProps({
  day: { type: Date, required: true },
  event: { type: Object, default: null },
  allowCreate: Boolean,
  allowEdit: Boolean,
  removable: Boolean,
});
const emit = defineEmits(["close", "changed"]);
const colors = { blue: "Biru", teal: "Hijau", violet: "Ungu", rose: "Merah", amber: "Jingga" };
const modal = ref(null);
const eventID = ref(props.event?.event_id ?? null);
const busy = ref(false);
const attaching = ref(false);
const error = ref("");
const fileError = ref("");
const attachmentList = ref([]);
const attachmentInput = ref(null);
const initial = props.event;
const standardStart = new Date(props.day.getFullYear(), props.day.getMonth(), props.day.getDate(), 9);
const standardEnd = new Date(standardStart.getTime() + 3_600_000);
const localStart = initial && !initial.all_day ? new Date(initial.starts_at) : standardStart;
const localEnd = initial && !initial.all_day ? new Date(initial.ends_at) : standardEnd;
const [startHour, startMinute] = calendarClockInput(localStart).split(":");
const [endHour, endMinute] = calendarClockInput(localEnd).split(":");
const form = ref({
  title: initial?.title ?? "",
  description: initial?.description ?? "",
  location: initial?.location ?? "",
  all_day: initial?.all_day ?? false,
  color: initial?.color ?? "blue",
  tags: initial?.tags?.join(", ") ?? "",
  start: initial?.all_day ? initial.starts_at.slice(0, 10) : calendarDateKey(localStart),
  end: initial?.all_day ? addISODate(initial.ends_at.slice(0, 10), -1) : calendarDateKey(localEnd),
  // Dua model terpisah menjaga pilihan jam dan menit saat keduanya diubah berurutan.
  startHour,
  startMinute,
  endHour,
  endMinute,
});
const writable = computed(() => eventID.value ? props.allowEdit : props.allowCreate);
const mayClose = computed(() => !busy.value && !attaching.value);

async function refreshFiles() {
  if (!eventID.value) return;
  try {
    attachmentList.value = await api.listAttachments(eventID.value);
  } catch (cause) { fileError.value = cause.message; }
}

onMounted(() => {
  modal.value.showModal();
  void refreshFiles();
});

async function save() {
  if (!writable.value || busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const { start, end, startHour, startMinute, endHour, endMinute, tags, ...rest } = form.value;
    // Tanggal akhir seharian inklusif di formulir. Acara berjam memakai jam lokal browser.
    const starts_at = rest.all_day ? start + "T00:00:00Z" : new Date(`${start}T${startHour}:${startMinute}`).toISOString();
    const ends_at = rest.all_day ? addISODate(end, 1) + "T00:00:00Z" : new Date(`${end}T${endHour}:${endMinute}`).toISOString();
    if (ends_at <= starts_at) {
      error.value = "Waktu selesai harus setelah waktu mulai.";
      return;
    }
    const saved = await api.saveEvent(eventID.value, {
      ...rest, starts_at, ends_at, tags: tags.split(",").map(tag => tag.trim()).filter(Boolean),
    });
    eventID.value = saved.event_id;
    emit("changed");
  } catch (cause) {
    error.value = cause instanceof RangeError ? "Periksa tanggal dan jam acara." : cause.message;
  } finally { busy.value = false; }
}

async function deleteEvent() {
  if (!window.confirm("Hapus acara ini dari kalender?")) return;
  busy.value = true;
  error.value = "";
  try {
    await api.removeEvent(eventID.value);
    emit("changed");
    emit("close");
  } catch (cause) { error.value = cause.message; }
  finally { busy.value = false; }
}

async function operateOnFile(operation) {
  attaching.value = true;
  fileError.value = "";
  try { await operation(); }
  catch (cause) { fileError.value = cause.message; }
  finally { attaching.value = false; }
}

function upload() {
  const file = attachmentInput.value.files[0];
  if (!file) return;
  void operateOnFile(async () => {
    if (file.size > 10 * 1024 * 1024) throw new Error("Ukuran lampiran maksimal 10 MiB.");
    await api.uploadAttachment(eventID.value, file);
    attachmentInput.value.value = "";
    await refreshFiles();
  });
}

function openFile(attachment) {
  // Siapkan tab dari aksi klik; URL sementara hanya diminta saat akan dibuka.
  const tab = window.open("", "_blank");
  if (!tab) {
    fileError.value = "Izinkan tab baru untuk membuka lampiran.";
    return;
  }
  tab.opener = null;
  void operateOnFile(async () => {
    try {
      const access = await api.attachmentAccess(eventID.value, attachment.attachment_id);
      const url = new URL(access.url);
      if (!["http:", "https:"].includes(url.protocol)) throw new Error("Alamat lampiran tidak valid.");
      tab.location.replace(url.href);
    } catch (cause) {
      tab.close();
      throw cause;
    }
  });
}
</script>

<template>
  <dialog ref="modal" class="calendar-dialog" aria-labelledby="calendar-dialog-title" @cancel.prevent="mayClose && emit('close')">
    <header class="calendar-dialog-heading">
      <h2 id="calendar-dialog-title">{{ eventID ? "Detail acara" : "Acara baru" }}</h2>
      <button type="button" class="cal-icon" aria-label="Tutup acara" :disabled="!mayClose" @click="emit('close')">×</button>
    </header>
    <form class="calendar-event-form" @submit.prevent="save">
      <fieldset :disabled="busy || !writable">
        <label class="cal-wide">Judul<input v-model="form.title" required maxlength="160" autofocus></label>
        <label class="cal-check cal-wide"><input v-model="form.all_day" type="checkbox"> Sepanjang hari</label>
        <div class="calendar-date-field">
          <label>Tanggal mulai<input v-model="form.start" type="date" required></label>
          <CalendarTimePicker v-if="!form.all_day" v-model:hour="form.startHour" v-model:minute="form.startMinute" label="mulai" />
        </div>
        <div class="calendar-date-field">
          <label>{{ form.all_day ? "Hari terakhir" : "Tanggal selesai" }}<input v-model="form.end" type="date" :min="form.start" required></label>
          <CalendarTimePicker v-if="!form.all_day" v-model:hour="form.endHour" v-model:minute="form.endMinute" label="selesai" />
        </div>
        <label>Lokasi<input v-model="form.location" maxlength="160"></label>
        <label>Warna<select v-model="form.color"><option v-for="(label, value) in colors" :key="value" :value="value">{{ label }}</option></select></label>
        <label class="cal-wide">Tag <small>Maks. 8, pisahkan dengan koma</small><input v-model="form.tags" maxlength="280" placeholder="Contoh: kerja, rapat"></label>
        <label class="cal-wide">Catatan<textarea v-model="form.description" rows="3" maxlength="4000" /></label>
      </fieldset>
      <p v-if="error" role="alert" class="cal-error">{{ error }}</p>
      <div v-if="writable || (removable && eventID)" class="calendar-dialog-actions">
        <button v-if="removable && eventID" type="button" class="cal-danger" :disabled="!mayClose" @click="deleteEvent">Hapus acara</button>
        <button v-if="writable" class="cal-primary" :disabled="busy || attaching">{{ busy ? "Menyimpan…" : "Simpan acara" }}</button>
      </div>
    </form>
    <section v-if="eventID" class="cal-files" aria-label="Lampiran acara">
      <h3>Lampiran</h3>
      <ul v-if="attachmentList.length">
        <li v-for="attachment in attachmentList" :key="attachment.attachment_id">
          <button type="button" :disabled="attaching" @click="openFile(attachment)">{{ attachment.filename }} ↗</button>
          <button
            v-if="removable" type="button" class="cal-icon cal-danger" :disabled="attaching"
            :aria-label="'Hapus lampiran ' + attachment.filename"
            @click="operateOnFile(async () => { await api.removeAttachment(eventID, attachment.attachment_id); await refreshFiles(); })"
          >×</button>
        </li>
      </ul>
      <p v-else>Belum ada lampiran.</p>
      <form v-if="writable" @submit.prevent="upload">
        <input ref="attachmentInput" aria-label="Pilih gambar atau PDF" type="file" accept=".pdf,.jpg,.jpeg,.png,.gif,.webp" required>
        <button type="submit" :disabled="attaching || busy">{{ attaching ? "Memproses…" : "Tambahkan" }}</button>
      </form>
      <p v-if="fileError" role="alert" class="cal-error">{{ fileError }}</p>
    </section>
    <p v-else-if="writable" class="cal-hint">Simpan acara untuk menambahkan gambar atau PDF.</p>
  </dialog>
</template>
