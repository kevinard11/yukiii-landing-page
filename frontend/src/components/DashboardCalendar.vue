<script setup>
import { computed, onMounted, ref } from "vue";
import { loadDashboardAgenda } from "../services/calendarService.js";
import { can } from "../stores/permissions.js";
import { calendarDateKey, calendarItemOnDay, calendarLocalBoundary, shiftCalendarDay } from "../utils/calendarDates.js";
import { calendarAgendaItems, calendarItemTime } from "../utils/calendarLayout.js";
import { calendarEventLocation, todoDetailLocation } from "../utils/workspaceLinks.js";

const emit = defineEmits(["request-error"]);
const anchor = ref(shiftCalendarDay(new Date(), 0));
const entries = ref([]);
const loading = ref(true);
const error = ref("");
const truncated = ref(false);
const formatDate = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short" });

// Gunakan hari sipil browser agar agenda di sekitar tengah malam masuk ke kolom yang tepat.
const groups = computed(() => [
  ["Hari ini", 0], ["Besok", 1], ["Kemarin", -1],
].map(([label, offset]) => {
  const date = shiftCalendarDay(anchor.value, offset);
  return { label, date, key: calendarDateKey(date), items: entries.value.filter(item => calendarItemOnDay(item, date)) };
}));

async function load() {
  loading.value = true;
  error.value = "";
  anchor.value = shiftCalendarDay(new Date(), 0);
  try {
    const from = calendarLocalBoundary(shiftCalendarDay(anchor.value, -1));
    const until = calendarLocalBoundary(shiftCalendarDay(anchor.value, 2));
    const agenda = await loadDashboardAgenda(from, until);
    entries.value = calendarAgendaItems(agenda.events, agenda.tasks);
    truncated.value = agenda.truncated;
  } catch (cause) {
    error.value = cause.message;
    emit("request-error", cause);
  } finally {
    loading.value = false;
  }
}

defineExpose({ load });
onMounted(load);
</script>

<template>
  <section class="dashboard-task-panel dashboard-calendar-widget" aria-labelledby="dashboard-calendar-title">
    <div class="dashboard-panel-heading">
      <h3 id="dashboard-calendar-title">Agenda Kalender</h3>
      <RouterLink v-if="can('calendar')" :to="{ name: 'dashboard-calendar' }" class="dashboard-panel-link">Buka Kalender →</RouterLink>
    </div>
    <p v-if="error" class="dashboard-panel-error" role="alert">{{ error }}</p>
    <p v-else-if="loading" class="dashboard-empty-state" role="status">Memuat agenda…</p>
    <template v-else>
      <div class="dashboard-calendar-days">
        <section v-for="{ label, date, key, items } in groups" :key="key">
          <h4><RouterLink v-if="can('calendar')" :to="{ name: 'dashboard-calendar', query: { date: key } }">{{ label }}</RouterLink><span v-else>{{ label }}</span> <small class="dashboard-task-meta">{{ formatDate.format(date) }}</small></h4>
          <p v-if="!items.length" class="dashboard-empty-state">Tidak ada agenda.</p>
          <ul v-else class="dashboard-task-list">
            <li v-for="item in items.slice(0, 5)" :key="item.key" class="dashboard-task-item">
              <div class="dashboard-task-copy">
                <RouterLink v-if="item.kind === 'task' && can('todos')" :to="todoDetailLocation(item.todo_id)"><strong>{{ item.title }}</strong></RouterLink>
                <RouterLink v-else-if="item.itinerary" :to="item.itinerary"><strong>{{ item.title }}</strong></RouterLink>
                <RouterLink v-else-if="item.kind === 'event' && can('calendar')" :to="calendarEventLocation(item.event_id, key)"><strong>{{ item.title }}</strong></RouterLink>
                <strong v-else>{{ item.title }}</strong>
                <span class="dashboard-task-meta">{{ calendarItemTime(item) }}<template v-if="item.kind === 'task'"> · {{ item.status === "done" ? "Tugas selesai" : "Tenggat To-Do" }}</template></span>
              </div>
            </li>
          </ul>
          <p v-if="items.length > 5" class="dashboard-panel-hint">+{{ items.length - 5 }} agenda</p>
        </section>
      </div>
      <p v-if="truncated" class="dashboard-panel-hint" role="status">Sebagian agenda tidak dimuat karena melebihi batas tampilan.</p>
    </template>
  </section>
</template>

<style scoped>
.dashboard-calendar-widget { margin-bottom: 1rem; }
.dashboard-calendar-days { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 13rem), 1fr)); gap: .85rem; }
.dashboard-calendar-days section { min-width: 0; padding: .7rem; border: 1px solid #dce5ef; border-radius: .55rem; }
.dashboard-calendar-days h4 { margin: 0 0 .45rem; color: #273b55; font-size: 11px; font-weight: 650; }
.dashboard-calendar-days h4 a { color: #24528c; }
.dashboard-task-copy a { color: inherit; text-decoration: none; }
.dashboard-task-copy a:hover { text-decoration: underline; }
.dashboard-calendar-days h4 small { margin-inline-start: .35rem; font-weight: 500; }
</style>
