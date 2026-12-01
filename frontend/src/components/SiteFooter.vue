<script setup>
// BrandMark dipakai ulang dengan nama Yukiii untuk identitas pemilik/brand induk footer.
import BrandMark from "./BrandMark.vue";
</script>

<template>
  <footer class="site-footer">
    <div class="content-width footer-main">
      <div class="footer-brand-column">
        <BrandMark footer brand-name="Yukiii" />
        <p>Ruang mengembangkan ide</p>
      </div>
      <div class="footer-column">
        <span class="footer-heading">ABOUT</span>
        <RouterLink to="/profile">Tentang KevInside</RouterLink>
        <RouterLink to="/projects">Project</RouterLink>
        <RouterLink to="/portfolio">Portofolio</RouterLink>
      </div>
      <div class="footer-column">
        <span class="footer-heading">SUPPORT</span>
        <a href="mailto:kevinard710@gmail.com">Hubungi support</a>
        <RouterLink to="/features">Pusat fitur</RouterLink>
        <RouterLink to="/">Kembali ke atas ↑</RouterLink>
      </div>
      <div class="footer-note">
        <span class="footer-sparkle">✳</span>
        <p>Dirancang untuk membantu memberi ruang pada hal-hal yang penting.</p>
      </div>
    </div>
    <div class="content-width footer-bottom">
      <span>© 2026 Yukiii</span>
      <span>Made with intention <b>✳</b></span>
    </div>
  </footer>
</template>
