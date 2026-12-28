<script setup>
import { computed } from "vue";
import PageCommands from "./PageCommands.vue";
import { isCommandTable } from "../utils/pageCommands.js";
import PageTopology from "./PageTopology.vue";
import { isTopologyTable } from "../utils/pageTopology.js";

const props = defineProps({
  selectedPage: { type: Object, required: true },
  imageURLs: { type: Object, required: true },
});
const emit = defineEmits(["image-error"]);

const guideSections = computed(() => {
  const blocks = props.selectedPage?.content?.blocks || [];
  if (!blocks.some(block => block.type === "table" && isCommandTable(block.data.rows))) return [];
  return blocks.flatMap((block, index) => block.type === "heading" && block.data.level === 2
    ? [{ index, title: block.data.text }] : []);
});

function goToSection(index) {
  const heading = document.getElementById("page-section-" + index);
  heading?.focus({ preventScroll: true });
  heading?.scrollIntoView({ block: "start" });
}
</script>

<template>
  <div class="page-document-content">
    <details v-if="guideSections.length > 1" class="guide-sections">
      <summary>Daftar isi · Pilih langkah</summary>
      <div>
        <button v-for="section in guideSections" :key="section.index" type="button"
          @click="goToSection(section.index)">{{ section.title }}</button>
      </div>
    </details>
    <template v-for="(block, index) in selectedPage.content?.blocks || []" :key="`${block.type}-${index}`">
      <component v-if="block.type === 'heading'" :is="`h${block.data.level}`" :id="'page-section-' + index" tabindex="-1" class="page-content-heading">{{ block.data.text }}</component>
      <p v-else-if="block.type === 'paragraph'" class="page-content-paragraph">{{ block.data.text }}</p>
      <blockquote v-else-if="block.type === 'quote'" class="page-content-quote">{{ block.data.text }}</blockquote>
      <aside v-else-if="block.type === 'callout'" class="page-content-callout" :class="`callout-${block.data.variant || 'info'}`">{{ block.data.text }}</aside>
      <ul v-else-if="block.type === 'bullet_list'" class="page-content-list"><li v-for="(item, itemIndex) in block.data.items" :key="itemIndex">{{ item }}</li></ul>
      <ol v-else-if="block.type === 'ordered_list'" class="page-content-list"><li v-for="(item, itemIndex) in block.data.items" :key="itemIndex">{{ item }}</li></ol>
      <PageCommands v-else-if="block.type === 'table' && isCommandTable(block.data.rows)" :key="selectedPage.page_id + '-' + index" :rows="block.data.rows" />
      <PageTopology v-else-if="block.type === 'table' && isTopologyTable(block.data.rows)" :rows="block.data.rows" />
      <div v-else-if="block.type === 'table'" class="page-content-table-wrap"><table class="page-content-table"><tbody><tr v-for="(row, rowIndex) in block.data.rows" :key="rowIndex"><template v-for="(cell, cellIndex) in row" :key="cellIndex"><th v-if="rowIndex === 0">{{ cell }}</th><td v-else>{{ cell }}</td></template></tr></tbody></table></div>
      <hr v-else-if="block.type === 'divider'" class="page-content-divider" />
      <figure v-else-if="block.type === 'image'" class="page-content-image">
        <img v-if="imageURLs[block.data.image_id]" :src="imageURLs[block.data.image_id]" :alt="block.data.alt_text || ''" referrerpolicy="no-referrer" @error="emit('image-error', block.data.image_id)" />
        <div v-else class="page-image-unavailable">Pratinjau gambar tidak tersedia.</div>
        <figcaption v-if="block.data.alt_text">{{ block.data.alt_text }}</figcaption>
      </figure>
    </template>
  </div>
</template>

<style scoped>
.guide-sections { padding: 12px 16px; border: 1px solid #cddbf6; border-radius: 12px; color: #234b9e; }
.guide-sections summary { cursor: pointer; font-weight: 650; }
.guide-sections div { display: grid; gap: 6px; margin-top: 12px; }
.guide-sections button { padding: 9px 12px; border: 0; border-radius: 8px; background: #f1f5ff; color: inherit; text-align: left; cursor: pointer; overflow-wrap: anywhere; }
.guide-sections button:hover, .guide-sections button:focus-visible { background: #dae6ff; }
.guide-sections ~ .page-content-heading { scroll-margin-top: 5rem; }
@media print { .guide-sections { display: none; } }
</style>
