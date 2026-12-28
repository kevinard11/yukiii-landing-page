<script setup>
import PageCommands from "./PageCommands.vue";
import { isCommandTable } from "../utils/pageCommands.js";
import PageTopology from "./PageTopology.vue";
import { isTopologyTable } from "../utils/pageTopology.js";

defineProps({ rows: { type: Array, required: true }, tableKey: String });
</script>

<template>
  <PageCommands v-if="isCommandTable(rows)" :key="tableKey" :rows="rows" />
  <PageTopology v-else-if="isTopologyTable(rows)" :rows="rows" />
  <div v-else class="page-content-table-wrap"><table class="page-content-table"><tbody><tr v-for="(row, rowIndex) in rows" :key="rowIndex"><template v-for="(cell, cellIndex) in row" :key="cellIndex"><th v-if="rowIndex === 0">{{ cell }}</th><td v-else>{{ cell }}</td></template></tr></tbody></table></div>
</template>
