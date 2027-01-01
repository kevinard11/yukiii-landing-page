<script setup>
import MinesweeperMotif from "../components/MinesweeperMotif.vue";
import PageIntro from "../components/PageIntro.vue";

import { workspaceDemos } from "../data/featureDemos.js";

const groups = [
  {
    id: "discover", title: "Coba tanpa login",
    items: [
      ...workspaceDemos.map(d => ({ ...d, icon: d.symbol, route: "try-features", link: "Coba simulasi" })),
      { icon: "✧", tone: "peach", title: "Watermark TTE", description: "Gambar atau pilih tanda tangan, tambahkan watermark, lalu unduh hasilnya. Gambar diproses di browser.", route: "playground-watermark", link: "Buat watermark" },
    ],
  },
  {
    id: "workspace",
    title: "Ruang kerja",
    items: [
      { icon: "▦", tone: "blue", title: "Dashboard dan notifikasi", description: "Pantau tugas yang mendekati tenggat, Pages yang baru diedit, dan notifikasi dari satu tempat." },
      { icon: "✓", tone: "mint", title: "To-Do dan kalender", description: "Pecah tugas menjadi subtask dan atur agenda di kalender. Kaitkan tugas dengan Pages saat diperlukan." },
      { icon: "▤", tone: "lilac", title: "Pages dan Snippet", description: "Tulis panduan dengan editor berbasis blok. Simpan, salin, dan tandai favorit untuk command atau potongan kode di Snippet." },
      { icon: "▧", tone: "peach", title: "Album, pencarian, dan Trash", description: "Kelola foto melalui MinIO, cari isi workspace sesuai izin, dan pulihkan item yang mendukung soft delete." },
    ],
  },
  {
    id: "operations",
    title: "Akses dan operasional",
    items: [
      { icon: "◈", tone: "mint", title: "Akun dan izin", description: "Sesi memakai cookie HttpOnly dan perlindungan CSRF. Role mengatur akses fitur, dan TOTP tersedia untuk autentikasi dua faktor." },
      { icon: "⌁", tone: "peach", title: "Audit dan status layanan", description: "Administrator melihat audit dan healthcheck sesuai izin. Integrasi Wazuh mendukung pemantauan log pada profil lab yang menjalankannya." },
      { icon: "↗", tone: "blue", title: "Deployment dan CI", description: "KevInside dapat dijalankan lewat DEV, Docker Compose, atau K3s dua node. GitHub Actions menjalankan pengujian dan pemindaian. Codespaces memakai image GHCR untuk lab integrasi.", route: "projects", link: "Lihat repositori" },
    ],
  },
];
</script>

<template>
  <div class="inner-page features-page">
    <PageIntro
      number="04"
      eyebrow="FEATURE"
      title="Fitur yang saya bangun di KevInside."
      description="Jelajahi ruang kerja lewat simulasi, main di Playground, dan lihat cara KevInside dijalankan."
    />

    <section class="content-width feature-game capsah-feature" aria-labelledby="capsah-title">
      <div class="feature-game-copy">
        <p class="page-overline">Playground · 2–10 pemain</p>
        <h2 id="capsah-title">Capsah</h2>
        <p>Tantang bot atau bergantian di satu perangkat. Masuk untuk membuat ruang bersama teman. Pilih hingga tiga dek, atur timer, lalu adu kombinasi kartu. Gunakan Joker, aktifkan BOM atau WARIS, dan putar ulang pertandingan setelah selesai.</p>
        <RouterLink class="feature-game-link" to="/playground/capsah">Main Capsah ↗</RouterLink>
      </div>
      <div class="feature-game-art" aria-hidden="true"><div class="fan"><b>Q♥</b><b>K♣</b><b>A♠</b></div></div>
    </section>

    <section class="content-width feature-game" aria-labelledby="feature-game-title">
      <div class="feature-game-copy">
        <p class="page-overline">Playground</p>
        <h2 id="feature-game-title">Minesweeper</h2>
        <p>Bermain tanpa login dengan timer, flag, dan tiga tingkat kesulitan. Masuk untuk melanjutkan progres dan mencatat hasil ke ranking.</p>
        <RouterLink class="feature-game-link" :to="{ name: 'playground-minesweeper' }">Buka Minesweeper <span aria-hidden="true">↗</span></RouterLink>
      </div>
      <div class="feature-game-art" aria-hidden="true">
        <MinesweeperMotif />
      </div>
    </section>

    <section v-for="group in groups" :key="group.id" :aria-labelledby="group.id" class="content-width feature-group">
      <h2 :id="group.id">{{ group.title }}</h2>
      <ul class="feature-grid">
        <li v-for="item in group.items" :key="item.title" class="feature-card" :data-tone="item.tone">
          <span class="feature-card-icon" aria-hidden="true">{{ item.icon }}</span>
          <h3>{{ item.title }}</h3>
          <p>{{ item.description }}</p>
          <RouterLink v-if="item.route" :to="{ name: item.route, query: item.id ? { demo: item.id } : {} }" class="section-link">{{ item.link }} ↗</RouterLink>
        </li>
      </ul>
    </section>

    <div class="content-width">
      <RouterLink to="/try-features" class="section-link">Coba simulasi fitur →</RouterLink>
    </div>
  </div>
</template>

<style scoped>
.feature-game {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, .8fr);
  overflow: hidden;
  border-radius: 1.4rem;
  background: linear-gradient(120deg, #182960, #2d3f98 72%, #4a51b5);
  color: #fff;
}
.capsah-feature { background: linear-gradient(115deg, #073b36, #187265); margin-bottom: 1.4rem; }
.fan { display: flex; padding-right: 2.8rem; }
.fan b { width: clamp(5rem, 9vw, 8rem); aspect-ratio: .72; padding: .75rem; border-radius: .7rem; background: #fff9ed; color: #17363a; font: bold 1.5rem Georgia, serif; margin-right: -2.8rem; box-shadow: 0 .4rem 1rem #042d3040; transform-origin: bottom; transform: rotate(-18deg); }
.fan b:first-child { color: #b43443; }
.fan b:nth-child(2) { transform: translateY(-8%); }
.fan b:last-child { transform: rotate(18deg); }
.feature-game-copy { z-index: 1; align-self: center; padding: clamp(1.4rem, 5vw, 3.25rem); }
.feature-game-copy .page-overline { margin: 0 0 .7rem; color: #c0ccff; }
.feature-game-copy h2 { margin: 0; font-size: clamp(2rem, 4.8vw, 4rem); line-height: 1; letter-spacing: -.055em; }
.feature-game-copy > p:not(.page-overline) { max-width: 34rem; margin: 1rem 0 1.4rem; color: #e2e8ff; line-height: 1.6; }
.feature-game-link {
  display: inline-flex;
  align-items: center;
  gap: .65rem;
  padding: .68rem .9rem;
  border-radius: .55rem;
  background: #ffdf96;
  color: #322347;
  font-weight: 700;
}
.feature-game-link:hover { background: #fff0c5; }
.feature-game-art {
  --mine-size: clamp(8rem, 16vw, 13rem);
  --mine-glyph-size: clamp(.95rem, 2vw, 1.5rem);
  position: relative;
  isolation: isolate;
  display: grid;
  place-items: center;
  min-height: 15rem;
  padding: 1.5rem;
}
.feature-game-art::before {
  position: absolute;
  z-index: -1;
  width: min(90%, 23rem);
  aspect-ratio: 1;
  border: 1px solid #e0e6ff60;
  border-radius: 50%;
  background: repeating-radial-gradient(circle, #ffffff30 0 1px, transparent 1px 1.9rem);
  content: "";
}
.feature-group { margin-block: clamp(1.8rem, 4vw, 3rem); }
.feature-group > h2 { margin: 0 0 .9rem; font-size: clamp(1.3rem, 2.8vw, 2rem); }
.feature-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 15rem), 1fr));
  gap: .9rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.feature-card {
  padding: clamp(1rem, 2.5vw, 1.45rem);
  border: 1px solid color-mix(in srgb, var(--accent) 29%, var(--line));
  border-radius: .9rem;
  background: color-mix(in srgb, var(--accent) 9%, var(--paper));
  color: var(--ink);
}
.feature-card[data-tone="blue"] { --accent: #617bf1; --badge: #dce5ff; --badge-ink: #263778; }
.feature-card[data-tone="mint"] { --accent: #47ae9c; --badge: #c7efe6; --badge-ink: #12483e; }
.feature-card[data-tone="lilac"] { --accent: #aa74dc; --badge: #eadbff; --badge-ink: #53296e; }
.feature-card[data-tone="peach"] { --accent: #eb9268; --badge: #ffe0cf; --badge-ink: #783d25; }
.feature-card-icon {
  display: grid;
  width: 2.6rem;
  aspect-ratio: 1;
  place-items: center;
  margin-bottom: .9rem;
  border-radius: .6rem .6rem .6rem .15rem;
  background: var(--badge);
  color: var(--badge-ink);
  font-size: 1.3rem;
  font-weight: 700;
}
.feature-card h3 { margin: 0; font-size: 1.04rem; }
.feature-card p { margin: .55rem 0 0; color: var(--muted); font-size: .875rem; line-height: 1.65; }
.feature-card .section-link { display: inline-block; margin-top: .8rem; }

@media (max-width: 600px) {
  .feature-game { grid-template-columns: 1fr; }
  .feature-game-art { min-height: 10rem; padding-block: 0 1.4rem; }
  .feature-game-art::before { width: min(77%, 13rem); }
}
</style>
