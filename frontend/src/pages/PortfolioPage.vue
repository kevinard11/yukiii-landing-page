<script setup>
// Kartu portofolio adalah placeholder konten yang dapat diganti dengan karya dan aset Anda.
import PageIntro from "../components/PageIntro.vue";

const works = [
  { number: "01", title: "Sebuah ide yang tumbuh", category: "CATATAN · 2026", visual: "work-idea" },
  { number: "02", title: "Minggu yang lebih teratur", category: "PROJECT · 2026", visual: "work-plan" },
  { number: "03", title: "Potongan momen", category: "ALBUM · 2026", visual: "work-moment" },
];
</script>

<template>
  <div class="inner-page">
    <PageIntro number="03" eyebrow="PORTOFOLIO" title="Kumpulan proses, hasil, dan hal yang ingin dikenang." description="Gunakan halaman ini untuk memperkenalkan karya atau cerita Anda. Visual saat ini masih berupa placeholder desain." />
    <section class="content-width works-grid" aria-label="Contoh portofolio">
      <article v-for="work in works" :key="work.number" class="work-card">
        <div class="work-visual" :class="work.visual"><span class="work-number">{{ work.number }}</span><span class="work-symbol">✳</span></div>
        <p class="page-overline">{{ work.category }}</p><h2>{{ work.title }}</h2>
      </article>
    </section>
  </div>
</template>
