<template>
  <!-- Kartu project adalah ringkasan fitur pada beranda; detail terpisah ada di route Project. -->
  <section class="project-section content-width">
    <div class="section-heading-row">
      <div>
        <div class="section-label"><span>02</span> PROJECT</div>
        <h2>Jaga setiap ide tetap bergerak.</h2>
      </div>
      <RouterLink class="section-link" to="/projects">Lihat project <span>→</span></RouterLink>
    </div>
    <div class="project-grid">
      <article class="project-card project-card-large">
        <div class="project-visual visual-tasks">
          <div class="task-sheet">
            <div class="sheet-head"><span>THIS WEEK</span><span>•••</span></div>
            <div class="sheet-task done"><b>✓</b><span>Rancang ide utama</span><small>Done</small></div>
            <div class="sheet-task"><b></b><span>Susun langkah berikutnya</span><small>Today</small></div>
            <div class="sheet-task"><b></b><span>Tinjau catatan referensi</span><small>Later</small></div>
          </div>
          <div class="visual-sticker sticker-blue">Keep going <span>↗</span></div>
        </div>
        <div class="project-card-copy">
          <span class="card-kicker">01 / FOKUS</span>
          <h3>Rencana yang terasa ringan.</h3>
          <p>Susun task dan subtask agar langkah selanjutnya selalu terlihat.</p>
        </div>
      </article>
      <article class="project-card">
        <div class="project-visual visual-pages">
          <div class="page-paper">
            <span class="paper-label">CATATAN PROYEK</span>
            <div class="paper-title-line"></div><div class="paper-line"></div>
            <div class="paper-line short"></div>
            <div class="paper-highlight">“Ide baik tumbuh saat ditulis.”</div>
            <div class="paper-line"></div>
          </div>
          <span class="visual-sticker sticker-lilac">Pages ✳</span>
        </div>
        <div class="project-card-copy">
          <span class="card-kicker">02 / CATATAN</span>
          <h3>Ide dengan konteksnya.</h3>
          <p>Hubungkan catatan dan referensi langsung ke project Anda.</p>
        </div>
      </article>
      <article class="project-card">
        <div class="project-visual visual-albums">
          <div class="photo-tile photo-one"><span>✦</span></div>
          <div class="photo-tile photo-two"><span>☼</span></div>
          <div class="photo-tile photo-three"><span>↗</span></div>
          <div class="album-label"><b>Weekend notes</b><small>12 memories</small></div>
        </div>
        <div class="project-card-copy">
          <span class="card-kicker">03 / MOMEN</span>
          <h3>Simpan yang ingin dikenang.</h3>
          <p>Kumpulkan foto dan cerita dalam album yang Anda buat sendiri.</p>
        </div>
      </article>
    </div>
  </section>
</template>
