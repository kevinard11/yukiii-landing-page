<script setup>
import { defineAsyncComponent, onMounted, onBeforeUnmount, ref } from "vue";
const LegacyExam = defineAsyncComponent(() => import("./LegacyExam.vue"));
const frame = ref(null);
const state = ref("loading");
const version = ref(0);
let timer;

function ready(event) {
  if (event.origin === location.origin && event.source === frame.value?.contentWindow && event.data === "exam-ready") {
    clearTimeout(timer);
    state.value = "ready";
  }
}

async function connect() {
  clearTimeout(timer);
  state.value = "loading";
  try {
    const res = await fetch("/api/exams/ui/index.html", { cache: "no-store" });
    // Hanya instalasi lama tanpa rute gateway yang masih memakai modul bawaan.
    if (res.status === 404) {
      state.value = "legacy";
      return;
    }
    if (!res.ok || !res.headers.get("content-type")?.includes("text/html")) throw Error();
    version.value++;
    timer = setTimeout(() => { state.value = "error"; }, 15000);
  } catch {
    state.value = "error";
  }
}

onMounted(() => {
  window.addEventListener("message", ready);
  connect();
});
onBeforeUnmount(() => {
  clearTimeout(timer);
  window.removeEventListener("message", ready);
});
</script>
<template>
  <LegacyExam v-if="state === 'legacy'" />
  <section v-else-if="state === 'error'" role="alert">
    <h2>Ujian Soal belum tersedia</h2>
    <p>Jawaban yang sudah tersimpan tetap ada. Waktu ujian tetap berjalan.</p>
    <button @click="connect">Coba lagi</button>
  </section>
  <template v-else>
    <p v-if="state === 'loading'" role="status">Menyiapkan Ujian Soal…</p>
    <iframe v-if="version" v-show="state === 'ready'" ref="frame" :key="version"
      title="Ujian Soal" src="/api/exams/ui/index.html"></iframe>
  </template>
</template>
<style scoped>
iframe { display:block; width:100%; height:calc(100dvh - 132px); min-height:440px; border:0; border-radius:18px; }
section { max-width:32rem; margin:8vh auto; padding:2rem; border:1px solid #8394bb55; border-radius:20px; }
button { background:#4656ce; color:white; border:0; border-radius:12px; padding:.8rem 1.3rem; cursor:pointer; }
</style>
