<script setup>
import { onMounted, ref } from "vue";

const apiStatus = ref("Menghubungkan ke backend...");

onMounted(async () => {
  try {
    const response = await fetch("/api/health", {
      headers: {
        Authorization: "Bearer ainayaaurelya",
      },
    });
    if (!response.ok) throw new Error("Backend merespons dengan error");
    const data = await response.json();
    apiStatus.value = `${data.status}: ${data.message}`;
  } catch {
    apiStatus.value = "Backend belum dapat dihubungi.";
  }
});
</script>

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
