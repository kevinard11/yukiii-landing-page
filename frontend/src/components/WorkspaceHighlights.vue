<script setup>
import { computed } from "vue";
import { can } from "../stores/permissions.js";
import { workspaceDetail, workspaceLocation } from "../utils/workspaceItems.js";

const props = defineProps({ items: { type: Array, required: true } });
const sections = [
  ["activities", "trips", "Agenda Itinerary", "Buka Itinerary", "Belum ada agenda aktif dalam tujuh hari ke depan."],
  ["resolutions", "resolutions", "Resolusi tahun ini", "Buka Resolusi", "Tidak ada target yang belum tercapai tahun ini."],
  ["documents", "documents", "Draft Dokumen yang baru dibuat", "Semua draft", "Belum ada draft dokumen."],
];
const lists = computed(() => sections.filter(([, feature]) => can(feature)).map(
  ([key, feature, title, link, empty]) => ({
    key, title, link, empty, to: { name: "dashboard-" + feature },
    rows: props.items.filter(row => row.feature === key),
  }),
));
const created = new Intl.DateTimeFormat("id-ID", {
  day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit",
});
</script>

<template>
  <section v-for="list in lists" :key="list.key" :aria-labelledby="'summary-' + list.key"
    class="dashboard-task-panel" :class="{ 'dashboard-recent-pages': list.key === 'documents' || lists.length === 1 }">
    <div class="dashboard-panel-heading">
      <h3 :id="'summary-' + list.key">{{ list.title }}</h3>
      <RouterLink class="dashboard-panel-link" :to="list.to">{{ list.link }} →</RouterLink>
    </div>
    <p v-if="!list.rows.length" class="dashboard-empty-state">{{ list.empty }}</p>
    <ul v-else-if="list.key === 'documents'" class="dashboard-page-list">
      <li v-for="draft in list.rows" :key="draft.id">
        <RouterLink class="dashboard-page-item" :to="workspaceLocation(draft)">
          <span class="dashboard-page-icon" aria-hidden="true">▤</span>
          <span class="dashboard-page-copy">
            <strong>{{ draft.title }}</strong>
            <small>Dibuat {{ created.format(new Date(draft.moment)) }} · {{ draft.detail }}</small>
          </span>
          <span class="dashboard-page-id">#{{ draft.id }}</span>
        </RouterLink>
      </li>
    </ul>
    <ul v-else class="dashboard-task-list">
      <li v-for="row in list.rows" :key="[row.id, row.position].join('-')" class="dashboard-task-item">
        <RouterLink class="dashboard-task-copy" :to="workspaceLocation(row)">
          <strong>{{ row.title }}</strong>
          <span class="dashboard-task-meta">{{ workspaceDetail(row) }}</span>
        </RouterLink>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.dashboard-panel-link { flex: none; }
.dashboard-task-copy, .dashboard-page-copy { overflow-wrap: anywhere; }
</style>
