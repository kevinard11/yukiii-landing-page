<script setup>
import Field from "./Field.vue";
defineProps({ parts: Array, bind: Object });
</script>
<template>
  <p>
    <template v-for="(part, i) in parts" :key="i"
      ><Field v-if="i % 2" v-bind="bind" :name="'custom_' + part" :label="part" /><template v-else>{{
        part
      }}</template></template
    >
  </p>
</template>
