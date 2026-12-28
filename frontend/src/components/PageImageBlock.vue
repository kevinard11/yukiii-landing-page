<script setup>
defineProps({ data: { type: Object, required: true }, url: String });
const emit = defineEmits(["image-error"]);
</script>

<template>
  <figure class="page-content-image">
    <img v-if="url" :src="url" :alt="data.alt_text || ''" referrerpolicy="no-referrer" @error="emit('image-error', data.image_id)" />
    <div v-else class="page-image-unavailable">Pratinjau gambar tidak tersedia.</div>
    <figcaption v-if="data.alt_text">{{ data.alt_text }}</figcaption>
  </figure>
</template>
