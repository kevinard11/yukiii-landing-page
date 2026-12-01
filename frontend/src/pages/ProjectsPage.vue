<script setup>
// PageIntro menyamakan pola judul halaman dengan halaman landing lainnya.
import PageIntro from "../components/PageIntro.vue";
// Data karya dan roadmap berada di modul khusus agar mudah Anda edit.
import { nextSteps, projects } from "../data/projectsContent.js";
</script>

<template>
  <div class="inner-page projects-page">
    <PageIntro
      number="02"
      eyebrow="PROJECT"
      title="Karya, eksperimen, dan hal yang terus saya kembangkan."
      description="Beberapa project yang pernah dan sedang saya kerjakan, dari backend aplikasi hingga prototype berbasis AI."
    />

    <section class="content-width project-overview" aria-label="Ringkasan project">
      <span><b>03</b> PROJECTS</span>
      <span><b>01</b> PROTOTYPE</span>
      <span><b>05+</b> TECHNOLOGIES</span>
      <p>Dipelajari dengan praktik. Dibangun untuk menyelesaikan masalah nyata.</p>
    </section>

    <section class="content-width project-list" aria-label="Daftar project">
      <article v-for="project in projects" :key="project.number" class="project-detail-card">
        <div class="project-detail-visual" :class="project.visual" aria-hidden="true">
          <span class="project-detail-index">{{ project.number }} / SELECTED WORK</span>
          <div class="project-visual-art"><span>{{ project.symbol }}</span><i></i><b></b></div>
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
          <a class="section-link" :href="project.githubUrl" target="_blank" rel="noopener noreferrer">Lihat project ↗</a>
        </div>
      </article>
    </section>

    <section class="content-width project-roadmap" aria-labelledby="roadmap-title">
      <div class="roadmap-copy"><p class="page-overline">NEXT CHAPTER</p><h2 id="roadmap-title">Berikutnya, belajar membangun di skala yang lebih besar.</h2><p>Teknologi yang ingin saya pelajari untuk langkah selanjutnya.</p></div>
      <div class="roadmap-steps"><span v-for="(step, index) in nextSteps" :key="step"><b>0{{ index + 1 }}</b>{{ step }}</span></div>
    </section>
  </div>
</template>
