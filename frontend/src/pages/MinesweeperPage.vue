<script setup>
const props = defineProps({ account: Boolean, detail: Boolean });
</script>

<template>
  <section class="minesweeper-page">
    <RouterLink v-if="props.account || props.detail" class="game-back" :to="{ name: 'enjoy' }">
      ← Kembali ke Enjoy
    </RouterLink>
    <h1>{{ props.account || props.detail ? "Minesweeper" : "Enjoy" }}</h1>

    <iframe v-if="props.account" title="Minesweeper" src="/apps/minesweeper/?account=1" />

    <div v-else-if="props.detail" class="game-signin">
      <RouterLink class="game-login" :to="{ name: 'login', query: { redirect: '/dashboard/minesweeper' } }">
        Login untuk bermain
      </RouterLink>
    </div>

    <div v-else class="enjoy-grid">
      <RouterLink class="game-option" :to="{ name: 'enjoy-minesweeper' }">
        <svg class="mine-mark" viewBox="0 0 80 80" fill="none" aria-hidden="true">
          <path d="M40 4v15m0 42v15M4 40h15m42 0h15M15 15l11 11m28 28 11 11M15 65l11-11m28-28 11-11"
            stroke="currentColor" stroke-width="7" stroke-linecap="round" />
          <circle cx="40" cy="40" r="23" fill="currentColor" />
          <circle cx="33" cy="33" r="5" fill="white" />
        </svg>
        <strong>Minesweeper</strong>
      </RouterLink>
    </div>
  </section>
</template>

<style scoped>
.minesweeper-page { width: min(calc(100% - 2rem), 1200px); margin: 1.5rem auto; }
.game-option {
  position: relative; isolation: isolate; overflow: hidden; display: grid; align-content: center;
  gap: .4rem; width: 100%; min-height: clamp(12rem, 27vw, 16rem); padding: 1.25rem 1.5rem;
  border: 1px solid #9fb9c9; border-radius: .85rem; background: linear-gradient(125deg, #f5fbff, #dceff4);
  color: #173047; text-align: left; text-decoration: none; cursor: pointer;
}
.game-option strong { font-size: 1.25rem; }
.enjoy-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 30rem)); gap: 1.25rem; }
.game-back { display: inline-block; margin-bottom: .8rem; color: inherit; }
.game-signin { margin-block: 1.25rem; }
.game-login { display: inline-block; padding: .7rem 1rem; background: #dceff4; color: #173047; border-radius: .5rem; text-decoration: none; }
.game-option:hover { border-color: #507b94; }
.game-option:focus-visible { outline: 2px solid #326487; outline-offset: 3px; }
.mine-mark { position: absolute; z-index: -1; width: clamp(8rem, 45%, 12rem); right: .8rem; bottom: -.8rem; color: #377b9b; opacity: .17; transform: rotate(-12deg); }
iframe { display: block; width: 100%; min-height: 48rem; height: 85vh; border: 1px solid #cddce4; border-radius: .65rem; background: #edf5fa; }
</style>
