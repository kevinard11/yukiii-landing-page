<script setup>
// Data CV dan identitas kontak dipisahkan supaya informasi profesional mudah diperbarui.
import PageIntro from "../components/PageIntro.vue";
import { profileContent } from "../data/profileContent.js";
import { resumeContent } from "../data/resumeContent.js";

// Membuka dialog cetak browser agar CV dapat disimpan sebagai PDF.
function printResume() {
  window.print();
}
</script>

<template>
  <div class="inner-page resume-page">
    <PageIntro
      number="03"
      eyebrow="PORTFOLIO · CURRICULUM VITAE"
      :title="profileContent.fullName"
      description="Saya adalah pribadi yang memiliki rasa ingin tahu yang tinggi, mampu bekerja sama dalam tim dengan baik, serta mudah beradaptasi. Saya memiliki ketertarikan di bidang teknologi dan rekayasa. Saat ini, saya sedang mencari peluang karier  di bidang pengembangan perangkat lunak, rekayasa kendali, jaringan dan keamanan, serta embedded system. Saya selalu terbuka untuk mempelajari hal-hal baru dan terus meningkatkan keterampilan saya."
    />

    <section
      class="content-width resume-contact-bar"
      aria-label="Kontak dan aksi CV"
    >
      <div class="resume-contact-details">
        <span>{{ profileContent.role }}</span
        ><a :href="`mailto:${profileContent.email}`">{{
          profileContent.email
        }}</a
        ><a
          :href="profileContent.githubUrl"
          target="_blank"
          rel="noopener noreferrer"
          >GitHub ↗</a
        >
      </div>
      <button class="resume-print-button" type="button" @click="printResume">
        Cetak / Simpan PDF <span aria-hidden="true">↗</span>
      </button>
    </section>

    <section class="content-width resume-summary">
      <p class="resume-section-label">PROFILE</p>
      <p>{{ resumeContent.summary }}</p>
    </section>

    <section class="content-width resume-section">
      <div class="resume-section-heading">
        <p class="resume-section-label">EXPERIENCE OF WORK</p>
        <span>01 — 07</span>
      </div>
      <div class="experience-list">
        <article
          v-for="(item, index) in resumeContent.experience"
          :key="`${item.company}-${item.role}`"
          class="experience-item"
        >
          <div class="experience-index">
            {{ String(index + 1).padStart(2, "0") }}
          </div>
          <div class="experience-main">
            <div class="experience-heading">
              <div>
                <h2>{{ item.role }}</h2>
                <p>{{ item.company }}</p>
              </div>
              <span v-if="item.duration">{{ item.duration }}</span>
            </div>
            <ul>
              <li v-for="point in item.points" :key="point">{{ point }}</li>
            </ul>
          </div>
        </article>
      </div>
    </section>

    <section class="content-width resume-lower-grid">
      <div class="resume-lower-column">
        <div class="resume-section-heading">
          <p class="resume-section-label">EDUCATION</p>
          <span>02</span>
        </div>
        <article
          v-for="education in resumeContent.education"
          :key="education.degree"
          class="education-item"
        >
          <span class="education-period">{{ education.period }}</span>
          <h2>{{ education.degree }}</h2>
          <p>{{ education.institution }}</p>
          <span class="education-gpa"
            >GPA <b>{{ education.gpa }}</b></span
          >
        </article>
      </div>

      <div class="resume-lower-column">
        <div class="resume-section-heading">
          <p class="resume-section-label">AWARD & VOLUNTEER</p>
          <span>03</span>
        </div>
        <article class="resume-recognition-card award-card">
          <span class="recognition-icon">✦</span>
          <p class="recognition-type">AWARD · {{ resumeContent.award.year }}</p>
          <h2>{{ resumeContent.award.title }}</h2>
          <p>{{ resumeContent.award.organization }}</p>
        </article>
        <article class="resume-recognition-card volunteer-card">
          <span class="recognition-icon">✳</span>
          <p class="recognition-type">
            VOLUNTEER · {{ resumeContent.volunteer.year }}
          </p>
          <h2>{{ resumeContent.volunteer.role }}</h2>
          <p>{{ resumeContent.volunteer.organization }}</p>
        </article>
      </div>
    </section>

    <section class="content-width resume-skills">
      <div class="resume-section-heading">
        <p class="resume-section-label">SKILLS & TECHNOLOGIES</p>
        <span>04</span>
      </div>
      <div class="resume-skill-tags">
        <span v-for="skill in resumeContent.skills" :key="skill">{{
          skill
        }}</span>
      </div>
    </section>
  </div>
</template>
