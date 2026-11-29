<script setup>
// Setiap kolom menunjukkan contoh alur project; datanya kelak dapat diganti hasil API.
import PageIntro from "../components/PageIntro.vue";

const columns = [
  { title: "Akan dikerjakan", tone: "board-blue", cards: [{ title: "Susun rencana minggu ini", label: "PERSONAL" }, { title: "Kumpulkan referensi desain", label: "KEVINSIDE" }] },
  { title: "Sedang berjalan", tone: "board-lilac", cards: [{ title: "Tulis ide untuk halaman baru", label: "KEVINSIDE" }] },
  { title: "Selesai", tone: "board-green", cards: [{ title: "Buat ruang project", label: "PERSONAL" }] },
];
</script>

<template>
  <div class="inner-page">
    <PageIntro number="02" eyebrow="PROJECT" title="Ubah rencana besar menjadi langkah yang jelas." description="Lihat contoh workspace KevInside: task dapat dipecah menjadi subtask dan ditautkan dengan catatan atau referensi." />
    <section class="content-width project-board" aria-label="Contoh papan project">
      <div class="board-toolbar"><div><span class="board-dot"></span> Rencana pribadi <span class="board-private">PRIVATE</span></div><span>Contoh tampilan</span></div>
      <div class="board-columns">
        <section v-for="column in columns" :key="column.title" class="board-column" :class="column.tone">
          <h2>{{ column.title }} <span>{{ column.cards.length }}</span></h2>
          <article v-for="card in column.cards" :key="card.title" class="board-card"><span>{{ card.label }}</span><h3>{{ card.title }}</h3><div class="board-card-meta"><span>☐ 0/3</span><span>↗</span></div></article>
          <button class="board-add" type="button" disabled>＋ Tambah task</button>
        </section>
      </div>
    </section>
  </div>
</template>
