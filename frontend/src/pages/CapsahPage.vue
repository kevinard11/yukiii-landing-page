<script setup>
import { onMounted, ref } from "vue";
defineProps({ account: Boolean });
const status = ref("loading");
async function check() {
  status.value = "loading";
  try {
    const response = await fetch("/api/capsah-banting/health", { cache: "no-store", signal: AbortSignal.timeout(5000) });
    status.value = response.ok && (await response.json()).status === "ok" ? "ready" : "error";
  } catch {
    status.value = "error";
  }
}
onMounted(check);
</script>

<template>
  <section class="capsah-page">
    <RouterLink :to="account ? '/dashboard' : '/playground'" :aria-label="account ? 'Kembali ke dashboard' : 'Kembali ke Playground'">←</RouterLink>
    <iframe v-if="status === 'ready'" title="Capsah" :src="account ? '/apps/capsah-banting/?account=1' : '/apps/capsah-banting/'" />
    <div v-else role="status">
      <h2>♠ Capsah</h2>
      <p>{{ status === 'loading' ? 'Memeriksa meja…' : 'Meja belum tersedia. Silakan coba lagi sebentar.' }}</p>
      <button v-if="status === 'error'" @click="check">Coba lagi</button>
    </div>
  </section>
</template>

<style scoped>
.capsah-page{margin:1rem auto;max-width:1300px;width:96%}
a,button{display:inline-block;background:#154a3d;color:white;padding:.6rem 1rem;border-radius:.7rem;cursor:pointer}
iframe,div{width:100%;margin-top:1rem;border:0;border-radius:1rem;background:#092e27;color:#ffdf9a}
iframe{height:88vh;min-height:680px}
div{text-align:center;padding:4rem 1rem}
</style>
