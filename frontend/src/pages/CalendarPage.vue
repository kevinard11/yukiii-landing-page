<script setup>
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import CalendarEventDialog from "../components/CalendarEventDialog.vue";
import { loadAgenda } from "../services/calendarService.js";
import { can } from "../stores/permissions.js";
import { calendarDateKey, calendarHours, calendarItemOnDay, calendarLocalBoundary, monthGrid, shiftCalendarDay } from "../utils/calendarDates.js";
import { calendarAgendaItems, calendarItemTime, layoutTimedCalendarItems } from "../utils/calendarLayout.js";
import { todoDetailLocation, workspaceItemID } from "../utils/workspaceLinks.js";
import "../styles/calendar.css";

const route = useRoute();
const router = useRouter();
const active = ref(shiftCalendarDay(new Date(), 0));
const mode = ref("month");
const today = calendarDateKey(new Date());
const events = ref([]);
const tasks = ref([]);
const loading = ref(false);
const error = ref("");
const tripError = ref(false);
const truncated = ref(false);
const selectedTag = ref("");
const editor = ref(false);
const pendingEventID = ref(null);
const linkedEventUnavailable = ref(false);
const weekdays = ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"];
const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
const monthFormat = new Intl.DateTimeFormat("id-ID", { month: "long", year: "numeric" });
const dayFormat = new Intl.DateTimeFormat("id-ID", { dateStyle: "full" });
const clock = new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
const grid = computed(() => monthGrid(active.value));
const heading = computed(() => mode.value === "month" ? monthFormat.format(active.value) : dayFormat.format(active.value));
const tags = computed(() => [...new Set(events.value.flatMap(event => event.tags ?? []))].sort((a, b) => a.localeCompare(b, "id")));
const items = computed(() => calendarAgendaItems(
  events.value.filter(event => !selectedTag.value || event.tags.includes(selectedTag.value)),
  selectedTag.value ? [] : tasks.value,
));

const cells = computed(() => grid.value.map(day => ({
  day, key: calendarDateKey(day), items: items.value.filter(item => calendarItemOnDay(item, day)),
})));
const dayItems = computed(() => items.value.filter(item => calendarItemOnDay(item, active.value)));
const hours = computed(() => calendarHours(active.value));
const timed = computed(() => layoutTimedCalendarItems(
  dayItems.value, active.value.getTime(), shiftCalendarDay(active.value, 1).getTime(),
));
const allDay = computed(() => dayItems.value.filter(item => item.all_day));
let request = 0;

async function reload() {
  const version = ++request;
  loading.value = true;
  error.value = "";
  truncated.value = false;
  const from = mode.value === "month" ? grid.value[0] : active.value;
  const until = shiftCalendarDay(from, mode.value === "month" ? 42 : 1);
  try {
    const result = await loadAgenda(calendarLocalBoundary(from), calendarLocalBoundary(until));
    if (version !== request) return;
    tripError.value = result.tripError;
    events.value = result.events;
    tasks.value = result.tasks;
    truncated.value = result.truncated;
  } catch (cause) {
    if (version === request) error.value = cause.message;
  } finally {
    if (version === request) loading.value = false;
  }
}

// Tautan Dashboard memilih hari dan meminta detail berdasarkan ID setelah agenda yang diizinkan dimuat.
watch([() => route.query.date, () => route.query.eventId], ([date, eventID]) => {
  pendingEventID.value = null;
  linkedEventUnavailable.value = false;
  if (typeof date !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(date)) return;
  const day = new Date(date + "T00:00:00");
  if (calendarDateKey(day) !== date) return;
  if (mode.value !== "day" || calendarDateKey(active.value) !== date) openDay(day);
  pendingEventID.value = workspaceItemID(eventID);
  if (pendingEventID.value) editor.value = false;
}, { immediate: true });

// Cegah respons lambat dari bulan sebelumnya menimpa rentang yang sedang dibuka.
watch([active, mode], () => {
  events.value = [];
  tasks.value = [];
  selectedTag.value = "";
  void reload();
}, { immediate: true });

// Gunakan hasil agenda agar URL dengan ID buatan tidak dapat membuka acara di luar cakupan RBAC.
watch([events, pendingEventID, loading], () => {
  if (!pendingEventID.value || loading.value || error.value) return;
  const event = events.value.find(item => item.event_id === pendingEventID.value && calendarItemOnDay(item, active.value));
  pendingEventID.value = null;
  if (event) openEvent(event);
  else linkedEventUnavailable.value = true;
}, { flush: "post" });

function closeEvent() {
  editor.value = false;
  if (!route.query.eventId) return;
  // Pertahankan hari yang sedang dibuka saat detail ditutup.
  const query = { ...route.query };
  delete query.eventId;
  void router.replace({ query });
}

function step(delta) {
  active.value = mode.value === "month"
    ? new Date(active.value.getFullYear(), active.value.getMonth() + delta, 1)
    : shiftCalendarDay(active.value, delta);
}

function openDay(day) {
  active.value = day;
  mode.value = "day";
}

function openEvent(item) { if (item?.itinerary) return router.push(item.itinerary); editor.value = item ? { ...item } : null; }
</script>

<template>
  <section class="calendar-page" aria-labelledby="calendar-heading">
    <header class="calendar-page-heading">
      <div><h1 id="calendar-heading">Kalender</h1><p>Acara, itinerary dan tenggat To-Do dalam satu agenda.</p></div>
      <button v-if="can('calendar', 'create')" class="cal-primary" type="button" @click="openEvent(null)">＋ Acara baru</button>
    </header>

    <p v-if="tripError" role="status">Itinerary belum dapat dimuat. <button @click="reload">Coba lagi</button></p>
    <div class="calendar-toolbar">
      <div class="calendar-date-navigation" aria-label="Navigasi tanggal">
        <button type="button" class="cal-icon" aria-label="Sebelumnya" @click="step(-1)">‹</button>
        <button type="button" class="cal-icon" aria-label="Berikutnya" @click="step(1)">›</button>
        <button type="button" @click="active = shiftCalendarDay(new Date(), 0)">Hari ini</button>
      </div>
      <h2>{{ heading }}</h2>
      <div class="calendar-options">
        <select v-if="tags.length" v-model="selectedTag" aria-label="Filter tag">
          <option value="">Semua tag</option>
          <option v-for="tag in tags" :key="tag" :value="tag">{{ tag }}</option>
        </select>
        <div class="calendar-mode" aria-label="Tampilan kalender">
          <button type="button" :aria-pressed="mode === 'month'" @click="mode = 'month'">Bulan</button>
          <button type="button" :aria-pressed="mode === 'day'" @click="mode = 'day'">Hari</button>
        </div>
      </div>
    </div>

    <p v-if="loading" role="status" class="cal-hint">Memuat agenda…</p>
    <p v-if="error" role="alert" class="cal-error">{{ error }} <button type="button" @click="reload">Coba lagi</button></p>
    <p v-if="linkedEventUnavailable" role="status" class="cal-hint">Acara dari tautan ini tidak tersedia pada tanggal tersebut.</p>
    <p v-if="truncated" role="status" class="cal-hint">Agenda melebihi batas tampilan. Buka tampilan harian untuk mempersempit rentang.</p>

    <div v-if="mode === 'month'" class="calendar-month-scroll">
      <div class="calendar-month">
        <div v-for="weekday in weekdays" :key="weekday" class="calendar-weekday">{{ weekday }}</div>
        <div v-for="{ day, key, items: entries } in cells" :key="key" class="calendar-cell" :class="{ 'outside-month': day.getMonth() !== active.getMonth() }">
          <button type="button" class="calendar-cell-date" :class="{ 'is-today': key === today }" :aria-label="dayFormat.format(day)" @click="openDay(day)">{{ day.getDate() }}</button>
          <template v-for="item in entries.slice(0, 3)" :key="item.key">
            <RouterLink v-if="item.kind === 'task'" class="cal-entry" data-color="slate" :title="item.title" :to="todoDetailLocation(item.todo_id)"><span class="cal-entry-time">{{ calendarItemTime(item) }}</span>{{ item.status === "done" ? "✓" : "•" }} {{ item.title }}</RouterLink>
            <button v-else type="button" class="cal-entry" :title="`${calendarItemTime(item)} · ${item.title}`" :data-color="item.color" @click="openEvent(item)">
              <span v-if="!item.all_day" class="cal-entry-time">{{ calendarItemTime(item) }}</span>{{ item.title }}
            </button>
          </template>
          <button v-if="entries.length > 3" type="button" class="cal-more" @click="openDay(day)">+{{ entries.length - 3 }} lagi</button>
        </div>
      </div>
    </div>

    <div v-else class="calendar-day">
      <p class="calendar-time-zone">Zona waktu {{ zone }}</p>
      <div class="calendar-hour">
        <span>Seharian</span>
        <div class="calendar-hour-items">
          <button v-for="item in allDay" :key="item.key" type="button" class="cal-entry" :data-color="item.color" @click="openEvent(item)">{{ item.title }}</button>
          <span v-if="!allDay.length" class="cal-hint">—</span>
        </div>
      </div>
      <div class="calendar-timeline">
        <div v-for="hour in hours" :key="hour.start" class="calendar-hour calendar-time-row"
          :style="{ height: `calc(var(--cal-hour-height) * ${(hour.end - hour.start) / 3600000})` }">
          <time :datetime="new Date(hour.start).toISOString()">{{ clock.format(new Date(hour.start)) }}</time>
          <div class="calendar-hour-items" aria-hidden="true"></div>
        </div>
        <div class="calendar-timed-events">
          <div v-for="{ item, compact, style } in timed" :key="item.key" class="calendar-timed-event" :class="{ 'is-compact': compact }" :style="style">
            <RouterLink v-if="item.kind === 'task'" class="cal-entry" data-color="slate" :title="`${calendarItemTime(item)} · Tenggat · ${item.title}`"
              :to="todoDetailLocation(item.todo_id)"><span class="cal-entry-time">{{ calendarItemTime(item) }}</span>{{ item.title }}</RouterLink>
            <button v-else type="button" class="cal-entry" :data-color="item.color" :title="`${calendarItemTime(item)} · ${item.title}`" @click="openEvent(item)">
              <span class="cal-entry-time">{{ calendarItemTime(item) }}</span>{{ item.title }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <CalendarEventDialog
      v-if="editor !== false" :key="editor?.event_id ?? 'new'" :event="editor" :day="active"
      :allow-create="can('calendar', 'create')" :allow-edit="can('calendar', 'edit')" :removable="can('calendar', 'delete')"
      @close="closeEvent" @changed="reload"
    />
  </section>
</template>
