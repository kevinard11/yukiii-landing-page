<script setup>
import FeatureIcon from "./FeatureIcon.vue";
import { featureDemos } from "../data/featureDemos.js";
</script>

<template>
  <section class="features-section content-width">
    <div class="section-heading-row">
      <div>
        <div class="section-label"><span>04</span> FEATURE</div>
        <h2>Hal sederhana. Kemungkinan luas.</h2>
      </div>
      <RouterLink class="section-link" to="/try-features">Coba simulasi fitur →</RouterLink>
    </div>
    <div class="feature-list">
      <RouterLink v-for="feature in featureDemos" :key="feature.id" class="feature-item"
        :to="{ name: 'try-features', query: { demo: feature.id } }">
        <FeatureIcon :feature="feature" />
        <h3>{{ feature.title }}</h3>
        <span class="feature-arrow" aria-hidden="true">↗</span>
        <p>{{ feature.description }}</p>
      </RouterLink>
    </div>
  </section>
</template>
