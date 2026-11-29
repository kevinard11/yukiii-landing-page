<script setup>
// Data profil landing page dipisahkan dari markup agar copy mudah disunting.
import PageIntro from "../components/PageIntro.vue";

const principles = [
  { number: "01", title: "Satu ruang pribadi", description: "Satukan rencana, catatan, dan koleksi yang biasanya tersebar di banyak tempat." },
  { number: "02", title: "Konteks tetap terhubung", description: "Hubungkan task dengan halaman dan referensi yang membantu Anda menyelesaikannya." },
  { number: "03", title: "Bertumbuh bersama Anda", description: "Mulai dari hal sederhana, lalu kembangkan ruang kerja sesuai kebutuhan." },
];
</script>

<template>
  <div class="inner-page">
    <PageIntro number="01" eyebrow="PROFILE" title="Ruang digital yang mengikuti cara Anda berpikir." description="KevInside membantu Anda menjaga ide, pekerjaan, dan momen penting tetap tertata dalam satu ruang." />
    <section class="content-width profile-story">
      <div class="story-mark" aria-hidden="true">K<span>✳</span></div>
      <div><p class="page-overline">TENTANG KEVINSIDE</p><h2>Lebih banyak ruang untuk hal yang berarti.</h2><p class="page-copy">Kami membangun tempat sederhana untuk menangkap ide, menyusun langkah kecil, dan menyimpan cerita. Anda menentukan apa yang penting; KevInside membantu semuanya tetap mudah ditemukan.</p></div>
    </section>
    <section class="content-width principle-grid" aria-label="Prinsip KevInside">
      <article v-for="principle in principles" :key="principle.number" class="principle-card"><span>{{ principle.number }}</span><h3>{{ principle.title }}</h3><p>{{ principle.description }}</p></article>
    </section>
  </div>
</template>
