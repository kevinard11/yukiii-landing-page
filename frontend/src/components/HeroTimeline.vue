<script setup>
defineProps({ slide: { type: Object, required: true } });
</script>

<template>
  <div class="feature-timeline">
    <header>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="slide.icon" /></svg>
      <h2>{{ slide.visualTitle }}</h2>
    </header>
    <ol>
      <li v-for="([label, detail], i) in slide.steps" :key="label">
        <span aria-hidden="true">0{{ i + 1 }}</span>
        <div><strong>{{ label }}</strong><p>{{ detail }}</p></div>
      </li>
    </ol>
  </div>
</template>

<style scoped>
.feature-timeline {
  --accent: #5c43bd;
  position: relative;
  width: min(96%, 490px);
  padding: clamp(18px, 2.4vw, 32px);
  background: var(--public-surface, #ffffffed);
  border: 1px solid var(--line);
  border-radius: 22px;
  color: var(--ink);
  box-shadow: 0 20px 55px #1c326521;
}
.tone-blue .feature-timeline { --accent: #126b81; }
.tone-peach .feature-timeline { --accent: #ae4826; }
[data-public-theme="dark"] .feature-timeline { --accent: var(--blue); }
header, li { display: flex; align-items: center; gap: 14px; }
svg {
  width: 42px;
  height: 42px;
  flex: none;
  padding: 9px;
  border-radius: 13px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.8;
  stroke-linejoin: round;
  stroke-linecap: round;
  color: var(--paper);
  background: var(--accent);
}
h2 { margin: 0; font-size: clamp(17px, 1.6vw, 22px); letter-spacing: -.03em; }
ol { list-style: none; padding: 0; margin: 22px 0 0 4px; }
li { position: relative; font-size: 14px; }
li + li { margin-top: 22px; }
li:not(:last-child)::after {
  content: "";
  position: absolute;
  left: 16px;
  top: calc(50% + 17px);
  height: calc(100% - 12px);
  border-left: 2px dashed var(--line);
}
span {
  display: grid;
  place-items: center;
  flex: none;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 11%, transparent);
  font-size: 12px;
  font-weight: 700;
}
p { margin: 4px 0 0; color: var(--muted); font-size: 13px; line-height: 1.45; }
@media (max-width: 720px) {
  .feature-timeline { width: 100%; margin-bottom: 24px; }
  header, li { gap: 9px; }
  p { font-size: 12px; }
}
</style>
