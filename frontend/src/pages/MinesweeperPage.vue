<script setup>
const props = defineProps({ account: Boolean, detail: Boolean });
</script>

<template>
  <section class="minesweeper-page">
    <RouterLink v-if="props.account || props.detail" class="game-back" aria-label="Kembali ke Playground" :to="{ name: 'playground' }">
      <span aria-hidden="true">←</span>
    </RouterLink>
    <h1>{{ props.account || props.detail ? "Minesweeper" : "Playground" }}</h1>

    <iframe v-if="props.account || props.detail" title="Minesweeper"
      :src="props.account ? '/apps/minesweeper/?account=1' : '/apps/minesweeper/'" />

    <div v-else class="playground-grid">
      <RouterLink class="game-option" :to="{ name: 'playground-minesweeper' }">
        <svg class="mine-mark" viewBox="0 0 80 80" fill="none" aria-hidden="true">
          <path d="M40 4v15m0 42v15M4 40h15m42 0h15M15 15l11 11m28 28 11 11M15 65l11-11m28-28 11-11"
            stroke="currentColor" stroke-width="7" stroke-linecap="round" />
          <circle cx="40" cy="40" r="23" fill="currentColor" />
          <circle cx="33" cy="33" r="5" fill="white" />
        </svg>
        <strong>Minesweeper</strong>
        <span>1 pemain · Teka-teki logika</span>
        <small>Baca petunjuk angka, tandai ranjau, dan buka semua petak aman.</small>
      </RouterLink>
      <RouterLink class="game-option capsah" :to="{ name: 'playground-capsah' }">
        <span class="mine-mark" aria-hidden="true">♠</span>
        <strong>Capsah</strong>
        <span>2–10 pemain · 1–3 dek</span>
        <small>Bot, satu perangkat, atau ruang grup</small>
      </RouterLink>
      <RouterLink class="game-option ink" :to="{ name: 'playground-watermark' }">
        <span class="mine-mark" aria-hidden="true">✒</span>
        <strong>Watermark TTE</strong>
        <span>Alat pribadi · Diproses di browser</span>
        <small>Gambar atau pilih tanda tangan, tambahkan watermark, lalu unduh.</small>
      </RouterLink>
    </div>
  </section>
</template>

<style scoped>
.minesweeper-page { width: min(calc(100% - 2rem), 1200px); margin: 1.5rem auto; }
.game-option {
  position: relative; isolation: isolate; overflow: hidden; display: grid; align-content: center;
  gap: .4rem; width: 100%; min-height: 8.5rem; padding: 1rem 1.3rem;
  border: 1px solid #9fb9c9; border-radius: .85rem; background: linear-gradient(125deg, #f5fbff, #dceff4);
  color: #173047; text-align: left; text-decoration: none; cursor: pointer;
}
.game-option strong { font-size: 1.2rem; }
.playground-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 16rem), 19rem)); gap: 1.25rem; }
.game-back { display: inline-grid; place-items: center; width: 2.5rem; height: 2.5rem; margin-bottom: .8rem; border: 1px solid currentColor; border-radius: .5rem; color: inherit; text-decoration: none; }
.game-back:hover { text-decoration: underline; }
.game-option:hover { border-color: #507b94; }
.game-option:focus-visible { outline: 2px solid #326487; outline-offset: 3px; }
.mine-mark { position: absolute; z-index: -1; width: 7rem; right: .8rem; bottom: -.8rem; color: #377b9b; opacity: .17; transform: rotate(-12deg); }
iframe { display: block; width: 100%; min-height: 48rem; height: 85vh; border: 1px solid #cddce4; border-radius: .65rem; background: #edf5fa; }
.game-option.capsah {background:linear-gradient(125deg,#f7f9e8,#c5eadd);color:#124439}
.capsah .mine-mark{font-size:8rem;line-height:1;color:#085140;transform:rotate(15deg)}
.game-option.ink { background:linear-gradient(125deg,#faf8ff,#e1dcff); color:#372760; }
.ink .mine-mark { font-size:7rem; line-height:1; color:#57309e; }
</style>
