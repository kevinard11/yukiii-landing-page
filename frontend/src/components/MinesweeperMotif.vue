<script setup>
const tiles = [
  "", "", "1", "⚑",
  "", "1", "2", "",
  "1", "2", "⚑", "",
  "⚑", "", "", "1",
];
</script>

<template>
  <div class="mine-motif" aria-hidden="true">
    <div
      v-for="(tile, index) in tiles"
      :key="index"
      class="mine-tile"
      :class="{ 'mine-tile-flag': tile === '⚑', 'mine-tile-revealed': tile === '1' || tile === '2' }"
    >{{ tile }}</div>
  </div>
</template>

<style scoped>
.mine-motif {
  display: grid;
  width: var(--mine-size, 10rem);
  grid-template-columns: repeat(4, 1fr);
  gap: .28rem;
  aspect-ratio: 1;
  padding: .48rem;
  border: 1px solid #ffffff70;
  border-radius: .9rem;
  background: #30439d;
  box-shadow: .75rem .9rem 1.8rem #171e563d, .26rem .42rem 0 #202d78;
  transform: rotate(-10deg);
}
.mine-tile {
  display: grid;
  place-items: center;
  min-width: 0;
  min-height: 0;
  border: 1px solid #ffffff70;
  border-radius: .35rem;
  background: linear-gradient(145deg, #c0d2ff, #809af3);
  color: #141f62;
  font-size: var(--mine-glyph-size, 1.16rem);
  font-weight: 800;
  line-height: 1;
}
.mine-tile-revealed { background: #eef3ff; }
.mine-tile-flag { background: #ffdb8c; color: #792d23; }
</style>
