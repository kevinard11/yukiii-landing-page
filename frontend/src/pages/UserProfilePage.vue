<script setup>
// onMounted memuat profil penuh dari API karena sesi browser hanya menyimpan identitas ringkas.
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import ActiveSessionsCard from "../components/ActiveSessionsCard.vue";
import ChangePasswordCard from "../components/ChangePasswordCard.vue";
import { getUser } from "../services/userService.js";
import { authSession, clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const profile = ref(null);
const loading = ref(true);
const errorMessage = ref("");

// formatDate menyajikan waktu database dalam format lokal yang mudah dibaca.
function formatDate(value) {
  if (!value) return "—";
  return new Intl.DateTimeFormat("id-ID", { dateStyle: "long", timeStyle: "short" }).format(new Date(value));
}

// loadProfile selalu meminta profil user yang sedang login, bukan menerima ID dari URL.
async function loadProfile() {
  const userID = authSession.user?.user_id;
  if (!userID) {
    errorMessage.value = "ID akun tidak tersedia. Muat ulang sesi lalu coba lagi.";
    loading.value = false;
    return;
  }

  loading.value = true;
  errorMessage.value = "";
  try {
    profile.value = await getUser(userID);
  } catch (error) {
    errorMessage.value = error.message || "Profil belum dapat dimuat.";
    if (error.status === 401) {
      clearAuthSession();
      await router.replace({ name: "login" });
    }
  } finally {
    loading.value = false;
  }
}

// Halaman mengambil informasi terbaru saat user membuka menu profil.
onMounted(loadProfile);
</script>

<template>
  <main class="user-profile-page">
    <div class="user-profile-content">
      <header class="user-profile-heading">
        <div>
          <p class="dashboard-eyebrow">KEVINSIDE WORKSPACE</p>
          <h1>Profil {{ profile?.username || authSession.user?.username || "saya" }}</h1>
          <p>Informasi akun dan profil yang terhubung dengan akun Anda.</p>
        </div>
        <RouterLink class="user-profile-back" to="/dashboard">Kembali ke Home <span aria-hidden="true">→</span></RouterLink>
      </header>

      <p v-if="loading" class="user-profile-state" role="status">Memuat profil…</p>
      <section v-else-if="errorMessage" class="user-profile-state user-profile-error" role="alert">
        <p>{{ errorMessage }}</p>
        <button type="button" @click="loadProfile">Coba lagi</button>
      </section>

      <template v-else-if="profile">
        <section class="user-profile-card user-profile-identity">
          <div class="user-profile-avatar" aria-hidden="true">{{ profile.username?.slice(0, 1).toUpperCase() || "U" }}</div>
          <div class="user-profile-identity-copy">
            <p class="user-profile-overline">{{profile.role?.role_name ||  profile.role?.role_description || "Akun KevInside" }}</p>
            <h2>{{ profile.username }}</h2>
            <p>{{ profile.email }}</p>
          </div>
          <span class="user-profile-status" :class="profile.is_active ? 'is-active' : 'is-inactive'">
            {{ profile.is_active ? "Aktif" : "Nonaktif" }}
          </span>
        </section>

        <section class="user-profile-card">
          <header class="user-profile-section-heading">
            <div><p class="user-profile-overline">DETAIL AKUN</p><h2>Informasi akun</h2></div>
          </header>
          <dl class="user-profile-fields">
            <div><dt>User ID</dt><dd>{{ profile.user_id }}</dd></div>
            <div><dt>Username</dt><dd>{{ profile.username || "—" }}</dd></div>
            <div><dt>Email</dt><dd>{{ profile.email || "—" }}</dd></div>
            <div><dt>Role</dt><dd>{{ profile.role?.role_name || "—" }}</dd></div>
            <div><dt>Deskripsi role</dt><dd>{{ profile.role?.role_description || "—" }}</dd></div>
            <div><dt>Akun dibuat</dt><dd>{{ formatDate(profile.created_at) }}</dd></div>
            <div><dt>Terakhir diperbarui</dt><dd>{{ formatDate(profile.updated_at) }}</dd></div>
          </dl>
        </section>

        <section class="user-profile-card">
          <header class="user-profile-section-heading">
            <div><p class="user-profile-overline">PROFIL</p><h2>Informasi pribadi</h2></div>
          </header>
          <dl class="user-profile-fields">
            <div><dt>Hobi</dt><dd>{{ profile.profile?.hobbies || "Belum diisi" }}</dd></div>
            <div><dt>Nomor telepon</dt><dd>{{ profile.profile?.phone || "Belum diisi" }}</dd></div>
            <div><dt>Pekerjaan</dt><dd>{{ profile.profile?.job || "Belum diisi" }}</dd></div>
          </dl>
        </section>
      </template>
      <p v-else class="user-profile-state" role="status">Data profil belum tersedia.</p>
      <ChangePasswordCard />
      <ActiveSessionsCard />
    </div>
  </main>
</template>
