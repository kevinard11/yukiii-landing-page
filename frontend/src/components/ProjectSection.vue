<script setup>
// Sumber data proyek dibagikan dengan halaman Project agar informasinya konsisten.
import { projects } from "../data/projectsContent.js";
</script>
<template>
  <section class="project-section content-width">
    <div class="section-heading-row"><div><div class="section-label"><span>02</span> SELECTED PROJECTS</div><h2>Proyek yang saya bangun.</h2></div><RouterLink class="section-link" to="/projects">Lihat detail proyek →</RouterLink></div>
    <div class="project-grid"><article v-for="project in projects" :key="project.number" class="project-card"><div class="project-card-copy"><span class="card-kicker">{{ project.category }}</span><h3>{{ project.title }}</h3><p>{{ project.description }}</p><p><strong>Peran:</strong> {{ project.contribution }}</p><p>{{ project.technologies.join(" · ") }}</p><a class="section-link" :href="project.githubUrl" target="_blank" rel="noopener noreferrer">Lihat project ↗</a></div></article></div>
  </section>
</template>
