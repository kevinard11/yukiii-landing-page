<script setup>
import { computed } from "vue";
import { isCommandTable } from "../utils/pageCommands.js";
import PageBlock from "./PageBlock.js";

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
    <PageBlock v-for="(block, index) in selectedPage.content?.blocks || []" :key="`${block.type}-${index}`"
      :block="block" :index="index" :page-id="selectedPage.page_id"
      :image-url="imageURLs[block.data?.image_id]" @image-error="emit('image-error', $event)" />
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
