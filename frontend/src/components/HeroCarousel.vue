<script setup>
// ref menjaga slide terpilih reaktif agar track dan indikator bergeser bersama.
import { ref } from "vue";

// Konten slide dipisahkan dari template supaya pesan landing mudah diperbarui.
const slides = [
  {
    eyebrow: "Halo, saya Kevin · Backend Developer",
    title: "Membangun layanan dan produk digital yang terus berkembang.",
    description: "Berpengalaman dengan Java dan middleware, serta mengembangkan aplikasi menggunakan Go, Python, dan Vue.",
    action: "Jelajahi fitur",
    visualTitle: "Ruang kerja yang terasa milik Anda",
    visualNote: "Task, catatan, dan album tersusun berdampingan.",
    tone: "lavender",
  },
  {
    eyebrow: "Rencana yang lebih jelas",
    title: "Pecah pekerjaan besar menjadi langkah kecil.",
    description: "Susun prioritas, hubungkan referensi, dan lihat progres tanpa kehilangan gambaran besarnya.",
    action: "Lihat cara kerja",
    visualTitle: "Satu langkah pada satu waktu",
    visualNote: "Task dan subtask membantu Anda tetap terarah.",
    tone: "blue",
  },
  {
    eyebrow: "Simpan yang berarti",
    title: "Buat catatan yang tumbuh bersama ide Anda.",
    description: "Satukan tulisan, gambar, dan tautan agar setiap proyek punya cerita yang lengkap.",
    action: "Temukan KevInside",
    visualTitle: "Ide Anda, tertata rapi",
    visualNote: "Pages dan album memberi konteks pada setiap proyek.",
    tone: "peach",
  },
];

const activeSlide = ref(0);

// Geser satu panel ke depan dan kembali ke awal setelah panel terakhir.
function nextSlide() {
  activeSlide.value = (activeSlide.value + 1) % slides.length;
}

// Geser satu panel ke belakang dan kembali ke panel terakhir dari awal carousel.
function previousSlide() {
  activeSlide.value = (activeSlide.value - 1 + slides.length) % slides.length;
}
</script>

<template>
  <section class="hero-section" aria-label="Perkenalan KevInside">
    <div class="hero-frame">
      <!-- Track bergeser selebar panel saat activeSlide berubah. -->
      <div
        class="carousel-track"
        :style="{ transform: `translateX(-${activeSlide * 100}%)` }"
        aria-live="polite"
      >
        <article
          v-for="(slide, index) in slides"
          :key="slide.title"
          class="hero-slide"
          :class="`tone-${slide.tone}`"
          :aria-hidden="index !== activeSlide"
        >
          <div class="hero-copy">
            <p class="eyebrow"><span class="eyebrow-mark"></span>{{ slide.eyebrow }}</p>
            <h1>{{ slide.title }}</h1>
            <p class="hero-description">{{ slide.description }}</p>
            <div class="hero-actions">
              <RouterLink class="primary-button" to="/projects">Lihat Proyek →</RouterLink>
              <RouterLink class="text-link" to="/portfolio">Unduh CV ↗</RouterLink>
              <a class="text-link" href="mailto:drlobsterard@gmail.com">Hubungi Saya ↗</a>
              <a class="text-link" href="https://github.com/kevinard11" target="_blank" rel="noopener noreferrer">GitHub ↗</a>
            </div>
          </div>

          <!-- Mockup CSS dapat diganti screenshot produk dari frontend/public/assets. -->
          <div class="hero-art" aria-label="Ilustrasi ruang kerja KevInside">
            <div class="art-glow"></div>
            <div class="workspace-window">
              <div class="window-topbar">
                <span class="window-brand-dot"></span>
                <span class="window-brand-text">workspace</span>
                <span class="window-avatar">K</span>
              </div>
              <div class="workspace-content">
                <div class="workspace-sidebar">
                  <span class="sidebar-active"></span><span></span><span></span><span></span>
                </div>
                <div class="workspace-main">
                  <div class="workspace-heading">
                    <div>
                      <span class="tiny-label">KEVINSIDE SPACE</span>
                      <h2>{{ slide.visualTitle }}</h2>
                    </div>
                    <span class="heading-dots">•••</span>
                  </div>
                  <div class="workspace-cards">
                    <div class="mini-card task-card">
                      <span class="mini-icon icon-task">✓</span>
                      <span class="mini-card-label">PROJECT TASKS</span>
                      <strong>Rencana mingguan</strong>
                      <div class="progress-track"><span></span></div>
                      <small>4 dari 6 langkah selesai</small>
                    </div>
                    <div class="mini-card note-card">
                      <span class="mini-icon icon-note">✳</span>
                      <span class="mini-card-label">PAGES</span>
                      <strong>Catatan & referensi</strong>
                      <div class="note-lines"><i></i><i></i><i></i></div>
                    </div>
                    <div class="mini-card album-card">
                      <div class="album-art"><span>✦</span></div>
                      <div>
                        <span class="mini-card-label">ALBUM</span>
                        <strong>Momen berharga</strong>
                        <small>12 foto tersimpan</small>
                      </div>
                    </div>
                  </div>
                  <p class="workspace-caption"><span></span>{{ slide.visualNote }}</p>
                </div>
              </div>
            </div>
            <div class="floating-note"><span>✦</span> Built around your day</div>
          </div>
        </article>
      </div>

      <!-- Kontrol mengubah index aktif tanpa reload halaman. -->
      <button class="carousel-arrow arrow-previous" type="button" aria-label="Slide sebelumnya" @click="previousSlide">
        <span aria-hidden="true">←</span>
      </button>
      <button class="carousel-arrow arrow-next" type="button" aria-label="Slide berikutnya" @click="nextSlide">
        <span aria-hidden="true">→</span>
      </button>
    </div>

    <div class="hero-bottom-row">
      <div class="carousel-dots" role="group" aria-label="Pilih slide hero">
        <button
          v-for="(slide, index) in slides"
          :key="slide.eyebrow"
          type="button"
          :class="{ active: activeSlide === index }"
          :aria-label="`Tampilkan slide ${index + 1}`"
          :aria-current="activeSlide === index ? 'true' : undefined"
          @click="activeSlide = index"
        ></button>
      </div>
      <p>
        <span class="hero-index">0{{ activeSlide + 1 }}</span> / 0{{ slides.length }}
        <span class="index-rule"></span> Temukan ruang untuk hal yang penting
      </p>
    </div>
  </section>
</template>
