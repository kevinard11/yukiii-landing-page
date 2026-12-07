<script setup>
defineProps({ label: { type: String, required: true } });
const hour = defineModel("hour", { type: String, required: true });
const minute = defineModel("minute", { type: String, required: true });
const hours = Array.from({ length: 24 }, (_, value) => String(value).padStart(2, "0"));
const minutes = Array.from({ length: 60 }, (_, value) => String(value).padStart(2, "0"));
</script>

<template>
  <div class="calendar-clock" role="group" :aria-label="label">
    <select :aria-label="`Jam ${label}`" v-model="hour">
      <option v-for="value in hours" :key="value" :value="value">{{ value }}</option>
    </select>
    <span aria-hidden="true">:</span>
    <select :aria-label="`Menit ${label}`" v-model="minute">
      <option v-for="value in minutes" :key="value" :value="value">{{ value }}</option>
    </select>
  </div>
</template>
