<script setup>
defineProps({ icon: String, label: String });
const paths = {
  plus: "M5 12h14M12 5v14",
  detail: "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M12 16v-5m0-4v.2",
  copy: "M9 9h12v12H9zM15 6V3H3v12h3",
  edit: "M4 16 16 4a2.83 2.83 0 0 1 4 4L8 20l-5 1zM14 6l4 4M13 21h8",
  preview: "M2 12Q12-4 22 12Q12 28 2 12ZM15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0",
  remove: "M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7M14 10v7",
};
</script>
<template>
  <button type="button" :class="icon" :aria-label="label">
    <svg
      viewBox="0 0 24 24"
      width="19"
      height="19"
      fill="none"
      stroke="currentColor"
      stroke-width="1.9"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path :d="paths[icon]" />
    </svg>
  </button>
</template>
<style scoped>
button {
  display: grid;
  place-items: center;
  padding: 8px;
  color: #345a80;
  background: #f2f6fb;
  border: 1px solid transparent;
  border-radius: 10px;
  cursor: pointer;
}
button.edit {
  color: #1559ab;
  background: #edf5ff;
}
button.plus {
  color: white;
  background: #066d61;
}
button.remove {
  color: #b5353c;
  background: transparent;
}
button:hover:not(:disabled),
button[aria-expanded="true"] {
  background: #d9eafa;
  color: #123d74;
}
button.plus:hover:not(:disabled),
button.plus[aria-expanded="true"] {
  background: #044d47;
  color: white;
}
button.remove:hover:not(:disabled) {
  color: #982c35;
  background: #ffe8ea;
}
</style>
