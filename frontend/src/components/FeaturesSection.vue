<script setup>
// Daftar feature disimpan sebagai data agar nama dan deskripsi mudah diperbarui.
const features = [
  { number: "01", icon: "✓", iconClass: "feature-icon-task", title: "To-Do yang terstruktur", description: "Atur prioritas dan pecah pekerjaan menjadi langkah-langkah kecil." },
  { number: "02", icon: "✳", iconClass: "feature-icon-page", title: "Pages untuk ide Anda", description: "Tulis catatan panjang dengan gambar, tabel, dan referensi." },
  { number: "03", icon: "▧", iconClass: "feature-icon-album", title: "Album untuk setiap momen", description: "Simpan foto dalam ruang yang teratur dan mudah ditemukan." },
];
</script>

<template>
  <section class="features-section content-width">
    <div class="section-heading-row">
      <div>
        <div class="section-label"><span>04</span> FEATURE</div>
        <h2>Hal sederhana. Kemungkinan luas.</h2>
      </div>
      <p class="features-heading-note">Ruang yang bisa mengikuti banyak cara Anda menjalani hari.</p>
    </div>
    <div class="feature-list">
      <article v-for="feature in features" :key="feature.number" class="feature-item">
        <span class="feature-number">{{ feature.number }}</span>
        <span :class="['feature-icon', feature.iconClass]">{{ feature.icon }}</span>
        <div><h3>{{ feature.title }}</h3><p>{{ feature.description }}</p></div>
        <span class="feature-arrow">↗</span>
      </article>
    </div>
  </section>
</template>
