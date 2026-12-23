<script setup>
import { ref } from "vue";

defineProps({ rows: { type: Array, required: true } });
const feedback = ref(null);

async function copy(command, index) {
  try {
    await navigator.clipboard.writeText(command);
    feedback.value = { index, text: "Tersalin" };
  } catch {
    feedback.value = { index, text: "Pilih teks perintah dan salin secara manual." };
  }
}
</script>

<template>
  <section class="commands" :class="{ remote: rows[0][0] === 'Terminal · VPS' }" :aria-label="rows[0][0]">
    <div class="terminal"><span aria-hidden="true">›_</span>{{ rows[0][0] }}</div>
    <div v-for="([label, command], index) in rows.slice(1)" :key="index" class="command">
      <div class="action">
        <strong>{{ label }}</strong>
        <button type="button" :aria-label="'Salin perintah ' + label" @click="copy(command, index)">Salin</button>
      </div>
      <code>{{ command }}</code>
      <small v-if="feedback?.index === index" role="status">{{ feedback.text }}</small>
    </div>
  </section>
</template>

<style scoped>
.commands { --accent: #234b9e; --tint: #edf3ff; margin: 16px 0; border: 1px solid #d2deeb; border-radius: 14px; background: white; overflow: hidden; }
.remote { --accent: #086452; --tint: #e2f7ef; }
.terminal, .action { display: flex; align-items: center; gap: 10px; color: var(--accent); }
.terminal { padding: 10px 16px; background: var(--tint); font-size: 14px; font-weight: 700; }
.terminal span { font: bold 18px monospace; }
.command { padding: 12px 16px; }
.command + .command { border-top: 1px solid #e4eaf1; }
.action { justify-content: space-between; font-size: 14px; }
button { padding: 6px 12px; border: 1px solid currentColor; border-radius: 8px; color: inherit; background: white; cursor: pointer; }
button:hover, button:focus-visible { background: var(--accent); color: white; }
code { display: block; margin-top: 7px; padding: 10px 12px; border-radius: 8px; background: #14243e; color: #f6fbff; font: 14px/1.55 monospace; white-space: pre-wrap; overflow-wrap: anywhere; user-select: all; }
small { display: block; margin-top: 4px; color: var(--accent); }
@media print { button, small { display: none; } code { color: #14243e; background: white; } .command { break-inside: avoid; } }
</style>
