<script setup>
// Memeriksa kesehatan backend saat komponen utama pertama kali ditampilkan.
import { onMounted, ref } from "vue";

const apiStatus = ref("Menghubungkan ke backend...");

// onMounted berjalan setelah elemen komponen terpasang pada halaman.
onMounted(async () => {
  try {
    // URL relatif melewati proxy Vite, jadi konfigurasi proxy menentukan backend tujuan.
    const response = await fetch("/api/health", {
      headers: {
        Authorization: "Bearer ainayaaurelya",
      },
    });
    // fetch tidak melempar error untuk status HTTP 4xx/5xx, jadi periksa response.ok.
    if (!response.ok) throw new Error("Backend merespons dengan error");
    const data = await response.json();
    apiStatus.value = `${data.status}: ${data.message}`;
  } catch {
    // Tampilkan status fallback saat backend tidak bisa dijangkau atau request gagal.
    apiStatus.value = "Backend belum dapat dihubungi.";
  }
});
</script>

<!-- Menampilkan status koneksi backend dan alamat layanan development. -->
<template>
  <main class="page">
    <section class="card">
      <p class="eyebrow">Starter project</p>
      <h1>Vue.js + Go</h1>
      <p class="description">
        Frontend dan backend berjalan di container Docker masing-masing.
      </p>
      <div class="status">
        <span class="dot" />
        <span>{{ apiStatus }}</span>
      </div>
      <p class="hint">
        Frontend: <code>localhost:5173</code> · Backend:
        <code>localhost:8080</code>
      </p>
    </section>
  </main>
</template>
