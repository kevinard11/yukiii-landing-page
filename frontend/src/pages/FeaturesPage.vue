<script setup>
// Daftar fitur ditulis sebagai data agar konten dapat dikembangkan tanpa mengubah struktur halaman.
import PageIntro from "../components/PageIntro.vue";

const capabilities = [
  { icon: "✓", title: "To-Do dan subtask", description: "Atur pekerjaan dalam daftar yang jelas, pecah menjadi langkah kecil, dan pantau progresnya." },
  { icon: "▤", title: "Pages untuk catatan", description: "Simpan penjelasan panjang dan hubungkan dengan task yang sedang Anda kerjakan." },
  { icon: "▧", title: "Albums untuk foto", description: "Buat album dan simpan foto dalam koleksi yang tertata." },
  { icon: "↗", title: "Referensi yang terhubung", description: "Simpan tautan internet bersama konteks task atau halaman terkait." },
];
</script>

<template>
  <div class="inner-page">
    <PageIntro number="04" eyebrow="FEATURE" title="Alat sederhana untuk mengelola banyak hal." description="KevInside menyatukan fitur produktivitas dalam satu pengalaman yang mudah dipahami dan dapat berkembang." />
    <section class="content-width capability-list" aria-label="Daftar fitur">
      <article v-for="(capability, index) in capabilities" :key="capability.title" class="capability-item"><span class="capability-number">0{{ index + 1 }}</span><span class="capability-icon">{{ capability.icon }}</span><div><h2>{{ capability.title }}</h2><p>{{ capability.description }}</p></div><span class="capability-arrow" aria-hidden="true">↗</span></article>
    </section>
    <section class="content-width feature-note"><span>✳</span><p>KevInside dibangun dengan Go, Vue, PostgreSQL, Docker, MinIO untuk penyimpanan, dan Wazuh untuk monitoring. <RouterLink to="/try-features">Coba simulasi fitur →</RouterLink></p></section>
  </div>
</template>
