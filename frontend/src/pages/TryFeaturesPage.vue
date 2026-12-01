<script setup>
import { onUnmounted, ref } from "vue";
import PageIntro from "../components/PageIntro.vue";

// Semua contoh berada di memori browser dan hilang saat halaman dimuat ulang.
const task = ref("");
const tasks = ref([]);
const note = ref("");
const image = ref("");
function addTask() {
  const title = task.value.trim();
  if (title) tasks.value.push({ title, done: false });
  task.value = "";
}
// Lepaskan URL gambar lokal saat pengunjung meninggalkan halaman.
onUnmounted(() => { if (image.value) URL.revokeObjectURL(image.value); });
function chooseImage(event) {
  // Object URL lokal hanya untuk pratinjau; file tidak diunggah ke server.
  if (image.value) URL.revokeObjectURL(image.value);
  const file = event.target.files?.[0];
  image.value = file ? URL.createObjectURL(file) : "";
}
</script>
<template>
  <div class="inner-page try-page">
    <PageIntro number="05" eyebrow="COBA KEVINSIDE" title="Coba ruang kerja sederhana." description="Simulasi sementara di browser. Data hilang saat halaman dimuat ulang dan tidak dikirim ke server." />
    <section class="content-width try-grid">
      <article><h2>To-Do</h2><p>Tambahkan task lalu tandai selesai.</p><form @submit.prevent="addTask"><input v-model="task" maxlength="160" placeholder="Tulis task" aria-label="Task baru"><button type="submit">Tambah</button></form><ul><li v-for="(item, index) in tasks" :key="index"><label><input v-model="item.done" type="checkbox"> {{ item.title }}</label></li></ul></article>
      <article><h2>Pages</h2><p>Mulai menulis catatan singkat.</p><textarea v-model="note" rows="5" placeholder="Tulis catatan di sini" aria-label="Catatan" /></article>
      <article><h2>Album</h2><p>Pilih gambar untuk melihat pratinjau lokal.</p><input type="file" accept="image/jpeg,image/png,image/gif,image/webp" @change="chooseImage"><img v-if="image" :src="image" alt="Pratinjau gambar yang dipilih"></article>
      <article><h2>Integrasi layanan</h2><p>Dalam aplikasi, MinIO menyimpan foto dan Wazuh menerima log aktivitas untuk monitoring. Simulasi ini tidak terhubung ke keduanya.</p><RouterLink to="/login">Login untuk mencoba aplikasi →</RouterLink><p><RouterLink to="/signup">Buat akun →</RouterLink></p></article>
    </section>
  </div>
</template>
<style scoped>
.try-grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(250px,1fr)); gap:20px; padding-bottom:80px; }
.try-grid article { padding:28px; border:1px solid #e2e7f1; border-radius:12px; background:#fff; }
.try-grid h2 { color:#25395f; font-size:22px; } .try-grid p { color:#5d6d88; line-height:1.6; }
.try-grid input:not([type=checkbox]), .try-grid textarea { width:100%; padding:10px; border:1px solid #cbd5e4; border-radius:5px; }
.try-grid button { margin-top:10px; padding:10px 18px; border:0; border-radius:5px; color:white; background:#354f98; cursor:pointer; }
.try-grid img { display:block; max-width:100%; max-height:200px; margin-top:15px; object-fit:contain; }
.try-grid a { color:#354f98; }
</style>
