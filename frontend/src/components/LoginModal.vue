<script setup>
// modelValue menyinkronkan status modal dengan shell utama melalui v-model.
defineProps({
  modelValue: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits(["update:modelValue"]);

// Tutup modal dengan event agar status di App.vue ikut diperbarui.
function closeModal() {
  emit("update:modelValue", false);
}
</script>

<template>
  <div
    v-if="modelValue"
    class="modal-backdrop"
    @click.self="closeModal"
    @keydown.esc="closeModal"
  >
    <section class="login-modal" role="dialog" aria-modal="true" aria-labelledby="login-title">
      <button class="modal-close" type="button" aria-label="Tutup login" @click="closeModal">×</button>
      <span class="modal-mark">K</span>
      <p class="eyebrow">SELAMAT DATANG KEMBALI</p>
      <h2 id="login-title">Masuk ke ruang Anda.</h2>
      <p class="modal-description">
        Ini masih rancangan visual. Sambungan ke API login akan dibuat pada tahap berikutnya.
      </p>
      <label for="login-identifier">Email atau username</label>
      <input id="login-identifier" type="text" autocomplete="username" placeholder="nama@email.com" />
      <label for="login-password">Password</label>
      <input id="login-password" type="password" autocomplete="current-password" placeholder="Masukkan password" />
      <!-- Tombol dinonaktifkan karena autentikasi frontend belum diimplementasikan. -->
      <button class="primary-button modal-submit" type="button" disabled>
        Masuk <span aria-hidden="true">→</span>
      </button>
      <p class="modal-footnote">
        Belum punya akun? <RouterLink to="/features" @click="closeModal">Kenali KevInside</RouterLink>
      </p>
    </section>
  </div>
</template>
