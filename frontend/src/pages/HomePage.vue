<script setup>
// HomePage hanya menyusun section; markup dan state tiap bagian tinggal di komponennya.
import HeroCarousel from "../components/HeroCarousel.vue";
import IntroSection from "../components/IntroSection.vue";
import ProjectSection from "../components/ProjectSection.vue";
import PortfolioSection from "../components/PortfolioSection.vue";
import FeaturesSection from "../components/FeaturesSection.vue";
</script>

<template>
  <div class="home-page">
    <HeroCarousel />
    <IntroSection />
    <ProjectSection />
    <PortfolioSection />
    <FeaturesSection />
  </div>
</template>
