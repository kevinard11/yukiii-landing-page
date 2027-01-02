<script setup>
import { computed, ref } from "vue";
import { labels } from "./model.js";
const props = defineProps({
  doc: Object,
  value: String,
  name: String,
  label: String,
  editable: Boolean,
});
const emit = defineEmits(["focus", "edit"]);
const editing = ref(false);
const style = computed(() => props.doc.styles[props.name] || {});
// Isi selalu teks biasa. Jangan menyisipkan HTML yang berasal dari dokumen.
function sync(el, binding) {
  if (el.textContent !== binding.value) el.textContent = binding.value || "";
}
const vTextField = { mounted: sync, updated: sync };
</script>
<template>
  <span
    role="textbox"
    :aria-label="'Pratinjau ' + (label || labels[name])"
    :data-label="label || labels[name]"
    v-text-field="
      editing && name === 'day' ? (doc.fields.dayText ?? value) : (value ?? doc.fields[name])
    "
    :contenteditable="editable ? 'plaintext-only' : 'false'"
    @focus="
      editing = true;
      emit('focus', name);
    "
    @blur="editing = false"
    @input="emit('edit', name, $event.target.innerText)"
    :style="{
      fontWeight: style.b ? 'bold' : undefined,
      fontStyle: style.i ? 'italic' : undefined,
      textDecoration: style.u ? 'underline' : undefined,
      textAlign: style.align === 'both' ? 'justify' : style.align,
      display: style.align ? 'block' : undefined,
    }"
  ></span>
</template>
