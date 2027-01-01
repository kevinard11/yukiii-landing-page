<script setup>
// PageIntro menyamakan pola judul halaman dengan halaman landing lainnya.
import PageIntro from "../components/PageIntro.vue";
// Data karya dan repositori berada di modul khusus agar mudah Anda edit.
import { kevinsideRepositories, projects } from "../data/projectsContent.js";
</script>

<template>
  <div class="inner-page projects-page">
    <PageIntro
      number="02"
      eyebrow="PROJECT"
      title="Karya, eksperimen, dan hal yang terus saya kembangkan."
      description="KevInside, repositori pendukungnya, dan eksperimen lain yang pernah saya kerjakan."
    />

    <section class="content-width project-list" aria-label="Daftar project">
      <article v-for="project in projects" :key="project.number" class="project-detail-card" :class="project.visual">
        <div class="project-detail-visual" aria-hidden="true">
          <div class="project-visual-art">
            <span v-if="project.visual === 'project-kevinside'">
              <img src="/assets/kevinside-logo.svg" alt="" />
            </span>
            <span v-else>{{ project.symbol }}</span>
            <i></i>
            <b></b>
          </div>
          <span class="project-visual-caption">{{ project.name }}</span>
        </div>

        <div class="project-detail-copy">
          <div class="project-detail-meta"><span>{{ project.category }}</span><span class="project-status">{{ project.status }}</span></div>
          <h2>{{ project.title }}</h2>
          <p>{{ project.description }}</p>
          <div class="project-contribution"><span>HASIL</span><b>{{ project.result }}</b></div>
          <div class="project-contribution"><span>PERAN</span><b>{{ project.contribution }}</b></div>
          <div class="project-tech-list" aria-label="Teknologi project">
            <span v-for="technology in project.technologies" :key="technology">{{ technology }}</span>
          </div>
          <RouterLink v-if="project.visual === 'project-kevinside'" class="section-link" to="/try-features?demo=itinerary" style="margin-right: 1rem">Coba Itinerary →</RouterLink>
          <RouterLink v-if="project.play" class="section-link" :to="project.play" style="margin-right: 1rem">Main Capsah →</RouterLink>
          <a class="section-link" :href="project.githubUrl" target="_blank" rel="noopener noreferrer">Lihat project ↗</a>
        </div>
      </article>
    </section>

    <section id="kevinside-repositories" class="content-width project-repositories" aria-labelledby="repositories-title">
      <h2 id="repositories-title">Repositori KevInside</h2>
      <p>Dari aplikasi dan game hingga layanan pendukung dan lingkungan deployment.</p>
      <ul class="repository-grid">
        <li v-for="repo in kevinsideRepositories" :key="repo.name">
          <p class="page-overline">{{ repo.role }}</p>
          <a class="section-link" :href="repo.url" target="_blank" rel="noopener noreferrer">{{ repo.name }} ↗</a>
          <p>{{ repo.summary }}</p>
        </li>
      </ul>
    </section>
  </div>
</template>
