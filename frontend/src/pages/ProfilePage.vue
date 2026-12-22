<script setup>
// PageIntro menjaga pola heading tetap konsisten dengan halaman lain di landing page.
import MinesweeperMotif from "../components/MinesweeperMotif.vue";
import PageIntro from "../components/PageIntro.vue";
// Data profil dipisahkan supaya isi contoh bisa diganti tanpa mengutak-atik tampilan.
import { profileContent } from "../data/profileContent.js";
</script>

<template>
  <div class="inner-page profile-page">
    <PageIntro
      number="01"
      eyebrow="PROFILE"
      title="Sedikit tentang saya."
      description="Perjalanan saya membangun KevInside dan mempelajari cara mengoperasikannya."
    />

    <section class="content-width profile-hero" aria-labelledby="profile-name">
      <div class="profile-portrait-wrap">
        <!-- Foto profil akan tampil otomatis saat imageSrc diisi pada data profil. -->
        <img
          v-if="profileContent.imageSrc"
          class="profile-portrait"
          :src="profileContent.imageSrc"
          :alt="`Foto ${profileContent.name}`"
        />
        <div
          v-else
          class="profile-portrait profile-portrait-placeholder"
          aria-label="Placeholder foto profil"
        >
          <span>{{ profileContent.name.slice(0, 1) }}</span>
        </div>
        <span class="portrait-sparkle" aria-hidden="true">✳</span>
      </div>

      <div class="profile-hero-copy">
        <p class="page-overline">HALO, SAYA</p>
        <h1 id="profile-name">{{ profileContent.name }}<span>.</span></h1>
        <p class="profile-role">
          {{ profileContent.role }} <span>·</span> {{ profileContent.location }}
        </p>
        <p class="profile-headline">{{ profileContent.headline }}</p>
        <a class="profile-contact" :href="`mailto:${profileContent.email}`"
          >Hubungi saya <span aria-hidden="true">↗</span></a
        >
      </div>

      <div class="profile-side-note">
        <span>✳</span>
        <p>Curious by nature.<br />Building with purpose.</p>
      </div>
    </section>

    <section class="content-width profile-about" aria-labelledby="about-title">
      <div class="profile-section-heading">
        <p class="page-overline">01 / CERITA SAYA</p>
        <h2 id="about-title">Perjalanan dimulai<br />dari rasa ingin tahu.</h2>
        <RouterLink class="profile-game-story" :to="{ name: 'playground-minesweeper' }">
          <MinesweeperMotif />
          <span>Mainkan Minesweeper <span aria-hidden="true">↗</span></span>
        </RouterLink>
      </div>
      <div class="profile-about-copy">
        <p v-for="paragraph in profileContent.biography" :key="paragraph">
          {{ paragraph }}
        </p>
        <RouterLink class="section-link" to="/projects">Lihat repositori KevInside ↗</RouterLink>
        <div class="interest-block">
          <span class="page-overline">YANG SEDANG SAYA MINATI</span>
          <div class="interest-tags">
            <span
              v-for="interest in profileContent.interests"
              :key="interest"
              >{{ interest }}</span
            >
          </div>
        </div>
      </div>
    </section>

    <section class="profile-highlights">
      <div class="content-width">
        <div class="profile-highlights-heading">
          <div>
            <p class="page-overline">02 / CARA SAYA BEKERJA</p>
            <h2>Proses yang saya bawa ke setiap pekerjaan.</h2>
          </div>
          <span class="highlight-caption">THOUGHTFUL WORK, STEP BY STEP</span>
        </div>
        <div class="profile-highlight-grid">
          <article
            v-for="item in profileContent.workingStyle"
            :key="item.number"
            class="profile-highlight-card"
          >
            <span>{{ item.number }}</span>
            <h3>{{ item.title }}</h3>
            <p>{{ item.description }}</p>
            <b aria-hidden="true">↗</b>
          </article>
        </div>
      </div>
    </section>

    <section class="content-width profile-contact-banner">
      <span class="contact-banner-mark" aria-hidden="true">K</span>
      <div>
        <p class="page-overline">PUNYA IDE ATAU INGIN MENYAPA?</p>
        <h2>Selalu senang bertukar cerita.</h2>
      </div>
      <div class="profile-contact-actions">
        <a class="primary-button" :href="`mailto:${profileContent.email}`"
          >Kirim email <span aria-hidden="true">↗</span></a
        >
        <a
          class="github-link"
          :href="profileContent.githubUrl"
          target="_blank"
          rel="noopener noreferrer"
          >GitHub <span aria-hidden="true">↗</span></a
        >
      </div>
    </section>
  </div>
</template>
