<script setup>
// ref menjaga slide terpilih reaktif agar track dan indikator bergeser bersama.
import { onMounted, onUnmounted, ref } from "vue";
import { isAuthenticated } from "../stores/authSession.js";
import HeroOrnaments from "./HeroOrnaments.vue";
import HeroTimeline from "./HeroTimeline.vue";
import { heroHighlights, newHighlights } from "../data/heroHighlights.js";
import { createCarouselWheel } from "../utils/carouselWheel.js";

// Konten slide dipisahkan dari template supaya pesan landing mudah diperbarui.
const slides = [
  {
    eyebrow: "Halo, saya Kevin · Backend Developer",
    title: "Membangun layanan dan produk digital yang terus berkembang.",
    description: "Berpengalaman dengan Java dan middleware, serta mengembangkan aplikasi menggunakan Go, Python, dan Vue.",
    visualTitle: "Ruang kerja yang terasa milik Anda",
    visualNote: "Task, catatan, dan album tersusun berdampingan.",
    tone: "lavender",
  },
  ...newHighlights,
  {
    eyebrow: "Rencana yang lebih jelas",
    title: "Pecah pekerjaan besar menjadi langkah kecil.",
    description: "Susun prioritas, hubungkan referensi, dan lihat progres tanpa kehilangan gambaran besarnya.",
    visualTitle: "Satu langkah pada satu waktu",
    visualNote: "Task dan subtask membantu Anda tetap terarah.",
    tone: "blue",
  },
  {
    eyebrow: "Simpan yang berarti",
    title: "Buat catatan yang tumbuh bersama ide Anda.",
    description: "Satukan tulisan, gambar, dan tautan agar setiap proyek punya cerita yang lengkap.",
    visualTitle: "Ide Anda, tertata rapi",
    visualNote: "Pages dan album memberi konteks pada setiap proyek.",
    tone: "peach",
  },
  ...heroHighlights,
];

const activeSlide = ref(0);

const dragOffset = ref(0);
const previousSlide = ref(null);
let gesture = null;
let suppressClick = false;

const slideIntervalMs = 8000;
const paused = ref(false);
const hero = ref();
let timer, observer, visible = true;
let linkFocused = false;

function scheduleSlide() {
  clearTimeout(timer);
  if (!visible || paused.value || gesture || linkFocused || document.hidden) return;
  timer = setTimeout(() => step(1), slideIntervalMs);
}

function togglePlayback() {
  paused.value = !paused.value;
  scheduleSlide();
}

function setLinkFocus(focused) {
  linkFocused = focused;
  scheduleSlide();
}

onMounted(() => {
  paused.value = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  // Hentikan rotasi saat pengunjung membaca bagian lain di Home.
  if ("IntersectionObserver" in window) {
    observer = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
      scheduleSlide();
    });
    observer.observe(hero.value);
  }
  document.addEventListener("visibilitychange", scheduleSlide);
  scheduleSlide();
});

onUnmounted(() => {
  clearTimeout(timer);
  observer?.disconnect();
  document.removeEventListener("visibilitychange", scheduleSlide);
});

function tiltArtwork(event) {
  if (event.pointerType !== "mouse" || gesture) return;
  const frame = event.currentTarget;
  const bounds = frame.getBoundingClientRect();
  const offset = 2 * (event.clientX - bounds.left) / bounds.width - 1;
  frame.style.setProperty("--hero-offset", offset.toFixed(3));
}

// Semua panel berbagi satu grid. Panel di luar layar dapat berpindah sisi
// tanpa melintasi panel aktif saat berputar dari slide terakhir ke awal.
function position(index) {
  const distance = (index - activeSlide.value + slides.length) % slides.length;
  return distance > slides.length / 2 ? distance - slides.length : distance;
}

function selectSlide(index) {
  // Beri waktu baca penuh setelah navigasi manual.
  scheduleSlide();
  if (index === activeSlide.value) return;
  previousSlide.value = activeSlide.value;
  activeSlide.value = index;
}

function step(direction) {
  selectSlide((activeSlide.value + direction + slides.length) % slides.length);
}

const handleWheel = createCarouselWheel(step);

function startDrag(event) {
  if (!event.isPrimary || event.button !== 0 || gesture) return;
  clearTimeout(timer);
  suppressClick = false;
  gesture = { id: event.pointerId, x: event.clientX, y: event.clientY };
  // Pertahankan target asli agar klik biasa pada tautan tetap berfungsi.
  event.target.setPointerCapture(event.pointerId);
}

function moveDrag(event) {
  if (gesture?.id !== event.pointerId) return;
  const dx = event.clientX - gesture.x;
  if (!suppressClick) {
    if (Math.abs(dx) < 6 || Math.abs(dx) < Math.abs(event.clientY - gesture.y)) return;
    suppressClick = true;
    previousSlide.value = null;
  }
  const width = event.currentTarget.clientWidth;
  dragOffset.value = Math.max(-width, Math.min(width, dx));
}

function finishDrag(event) {
  if (gesture?.id !== event.pointerId) return;
  gesture = null;
  const threshold = Math.min(72, event.currentTarget.clientWidth * 0.15);
  if (event.type === "pointerup" && Math.abs(dragOffset.value) >= threshold) {
    step(dragOffset.value < 0 ? 1 : -1);
  } else {
    scheduleSlide();
  }
  dragOffset.value = 0;
}

function guardClick(event) {
  // Klik keyboard (detail 0) tetap boleh membuka tautan setelah drag.
  if (suppressClick && event.detail > 0) {
    event.preventDefault();
    event.stopPropagation();
  }
  suppressClick = false;
}
</script>

<template>
  <section ref="hero" class="hero-section" aria-label="Perkenalan KevInside">
    <div
      class="hero-frame"
      @pointermove="tiltArtwork"
      @wheel="!gesture && handleWheel($event)"
    >
      <div
        class="carousel-track"
        :class="{ 'is-dragging': dragOffset !== 0 }"
        @pointerdown="startDrag"
        @pointermove="moveDrag"
        @pointerup="finishDrag"
        @pointercancel="finishDrag"
        @lostpointercapture="finishDrag"
        @dragstart.prevent
        @click.capture="guardClick"
        @focusin="setLinkFocus(true)"
        @focusout="setLinkFocus(false)"
        :aria-live="paused ? 'polite' : 'off'"
      >
        <article
          v-for="(slide, index) in slides"
          :key="slide.title"
          class="hero-slide"
          :class="[`tone-${slide.tone}`, { 'is-repositioned': previousSlide !== null && index !== previousSlide && index !== activeSlide }]"
          :style="{ transform: `translateX(calc(${position(index) * 100}% + ${dragOffset}px))` }"
          :inert="index !== activeSlide"
          :aria-hidden="index !== activeSlide"
        >
          <HeroOrnaments />
          <div class="hero-copy">
            <p class="eyebrow"><span class="eyebrow-mark"></span>{{ slide.eyebrow }}</p>
            <h1>{{ slide.title }}</h1>
            <p class="hero-description">{{ slide.description }}</p>
            <div v-if="slide.route" class="hero-actions">
              <RouterLink class="primary-button" :to="slide.route">{{ slide.action }} →</RouterLink>
              <RouterLink v-if="!isAuthenticated" class="text-link" :to="slide.route.startsWith('/playground/') ? '/login' : '/signup'">
                {{ slide.route.startsWith('/playground/') ? 'Masuk' : 'Buat akun' }} ↗
              </RouterLink>
            </div>
            <div v-else class="hero-actions">
              <RouterLink class="primary-button" to="/projects">Lihat Proyek →</RouterLink>
              <RouterLink class="text-link" to="/portfolio">Unduh CV ↗</RouterLink>
              <a class="text-link" href="mailto:drlobsterard@gmail.com">Hubungi Saya ↗</a>
              <a class="text-link" href="https://github.com/kevinard11" target="_blank" rel="noopener noreferrer">GitHub ↗</a>
            </div>
          </div>

          <div v-if="slide.steps" class="hero-art">
            <div class="art-glow"></div>
            <HeroTimeline :slide="slide" />
          </div>
          <div v-else class="hero-art" aria-label="Ilustrasi ruang kerja KevInside">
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
      <button class="carousel-arrow arrow-previous" type="button" aria-label="Slide sebelumnya" @click="step(-1)">
        <span aria-hidden="true">←</span>
      </button>
      <button class="carousel-arrow arrow-next" type="button" aria-label="Slide berikutnya" @click="step(1)">
        <span aria-hidden="true">→</span>
      </button>
    </div>

    <div class="hero-bottom-row">
      <button
        type="button"
        class="carousel-playback"
        :aria-label="paused ? 'Putar slide otomatis' : 'Jeda slide otomatis'"
        @click="togglePlayback"
      >
        <svg viewBox="0 0 16 16" width="14" height="14" fill="currentColor" aria-hidden="true">
          <path :d="paused ? 'M4 2L14 8L4 14Z' : 'M3 2h3v12H3zM10 2h3v12h-3z'" />
        </svg>
      </button>
      <div class="carousel-dots" role="group" aria-label="Pilih slide hero">
        <button
          v-for="(slide, index) in slides"
          :key="slide.eyebrow"
          type="button"
          :class="{ active: activeSlide === index }"
          :aria-label="`Tampilkan slide ${index + 1} · ${slide.eyebrow}`"
          :aria-current="activeSlide === index ? 'true' : undefined"
          @click="selectSlide(index)"
        ></button>
      </div>
      <p>
        <span class="hero-index">{{ String(activeSlide + 1).padStart(2, "0") }}</span> / {{ slides.length }}
        <span class="index-rule"></span> Temukan ruang untuk hal yang penting
      </p>
    </div>
  </section>
</template>
