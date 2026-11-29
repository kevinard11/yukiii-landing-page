<script setup>
// Sidebar menyimpan state terbuka atau ringkas untuk tampilan menu setelah login.
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import GlobalSearch from "../components/GlobalSearch.vue";
import NotificationBell from "../components/NotificationBell.vue";
import { authSession, clearAuthSession } from "../stores/authSession.js";
import { logoutSession } from "../services/authService.js";

const router = useRouter();
const sidebarExpanded = ref(window.innerWidth > 760);
const expandedMenuGroups = ref({ Home: true, Fitur: true, Admin: true });

// Menu dashboard memiliki route sendiri agar fiturnya terpisah dari navigasi landing page.
const isAdmin = computed(() => authSession.user?.role?.role_name === "admin");

// Menu dikelompokkan menjadi area Home, Fitur, dan Admin agar navigasi mudah dipindai.
const menuGroups = computed(() => {
  const groups = [
    {
      label: "Home",
      items: [
        { label: "Dashboard", route: "/dashboard", icon: "⌂" },
        ...(isAdmin.value ? [{ label: "Healthcheck", route: "/dashboard/healthcheck", icon: "◉" }] : []),
      ],
    },
    {
      label: "Fitur",
      items: [
        { label: "To-Do", route: "/dashboard/todo", icon: "✓" },
        { label: "Pages", route: "/dashboard/pages", icon: "▤" },
        { label: "Snippet", route: "/dashboard/snippets", icon: "⌘" },
        { label: "Album", route: "/dashboard/album", icon: "▧" },
      ],
    },
  ];
  if (isAdmin.value) {
    groups.push({
      label: "Admin",
      items: [
        { label: "Audit Log", route: "/dashboard/audit-logs", icon: "≡" },
        { label: "System", route: "/dashboard/settings", icon: "⚙" },
        { label: "Trash", route: "/dashboard/trash", icon: "♲" },
      ],
    });
  }
  return groups;
});

// Toggle mengubah sidebar antara mode logo saja dan logo beserta label menu.
function toggleSidebar() {
  sidebarExpanded.value = !sidebarExpanded.value;
}

// Toggle membuka atau meringkas satu kelompok menu tanpa mengubah kelompok lainnya.
function toggleMenuGroup(groupLabel) {
  expandedMenuGroups.value[groupLabel] = !expandedMenuGroups.value[groupLabel];
}

// Gulirkan konten halaman ke bagian paling atas dari tautan footer.
function scrollToTop() {
  window.scrollTo({ top: 0, behavior: "smooth" });
}

// Logout menghapus cookie di backend dan profil sementara sebelum kembali ke halaman publik.
async function logout() {
  try {
    await logoutSession();
  } catch {
    // State frontend tetap dibersihkan saat backend sedang tidak terjangkau.
  } finally {
    clearAuthSession();
  }
  await router.replace("/");
}
</script>

<template>
  <div class="authenticated-layout" :class="sidebarExpanded ? 'sidebar-expanded' : 'sidebar-collapsed'">
    <aside class="authenticated-sidebar" aria-label="Navigasi aplikasi setelah login">
      <div class="sidebar-brand-row">
        <RouterLink class="authenticated-brand" to="/dashboard" title="KevInside Home">
          <img src="/assets/kevinside-logo.svg" alt="" />
          <span v-if="sidebarExpanded">KevInside</span>
        </RouterLink>
        <button
          class="sidebar-toggle"
          type="button"
          :aria-label="sidebarExpanded ? 'Ciutkan menu' : 'Tampilkan nama menu'"
          :aria-expanded="sidebarExpanded"
          :title="sidebarExpanded ? 'Ciutkan menu' : 'Tampilkan nama menu'"
          @click="toggleSidebar"
        >
          <span aria-hidden="true">{{ sidebarExpanded ? "‹" : "☰" }}</span>
        </button>
      </div>

      <nav class="authenticated-nav" aria-label="Menu utama">
        <section v-for="group in menuGroups" :key="group.label" class="authenticated-nav-group" :aria-label="group.label">
          <button
            v-if="sidebarExpanded"
            class="authenticated-nav-group-toggle"
            type="button"
            :aria-expanded="expandedMenuGroups[group.label]"
            @click="toggleMenuGroup(group.label)"
          >
            <span>{{ group.label }}</span><span aria-hidden="true">{{ expandedMenuGroups[group.label] ? "⌄" : "›" }}</span>
          </button>
          <div v-if="expandedMenuGroups[group.label] || !sidebarExpanded" class="authenticated-nav-group-items">
            <RouterLink
              v-for="item in group.items"
              :key="item.route"
              :to="item.route"
              class="authenticated-nav-link"
              exact-active-class="is-active"
              :title="item.label"
            >
              <span class="authenticated-nav-icon" aria-hidden="true">{{ item.icon }}</span>
              <span v-if="sidebarExpanded" class="authenticated-nav-label">{{ item.label }}</span>
            </RouterLink>
          </div>
        </section>
      </nav>

      <div class="authenticated-sidebar-bottom">
        <RouterLink class="authenticated-user" to="/dashboard/profile" title="Lihat profil saya" aria-label="Lihat profil saya">
          <span class="authenticated-user-avatar" aria-hidden="true">{{ authSession.user?.username?.slice(0, 1).toUpperCase() || "U" }}</span>
          <span v-if="sidebarExpanded" class="authenticated-user-name">{{ authSession.user?.username || "User" }}</span>
        </RouterLink>
        <button class="authenticated-nav-link authenticated-logout" type="button" title="Logout" @click="logout">
          <span class="authenticated-nav-icon" aria-hidden="true">↪</span>
          <span v-if="sidebarExpanded" class="authenticated-nav-label">Logout</span>
        </button>
      </div>
    </aside>

    <div class="authenticated-main">
      <header class="authenticated-topbar">
        <GlobalSearch />
        <span class="authenticated-topbar-user">Masuk sebagai <strong>{{ authSession.user?.username || "User" }}</strong></span>
        <NotificationBell />
      </header>
      <RouterView />
      <footer class="authenticated-footer">
        <div class="authenticated-footer-main">
          <div class="authenticated-footer-brand-column">
            <RouterLink class="authenticated-footer-brand" to="/dashboard" aria-label="Yukiii, kembali ke Home">
              <img src="/assets/yukiii-logo.svg" alt="Yukiii" />
              <span>Yukiii</span>
            </RouterLink>
            <p class="authenticated-footer-tagline">Ruang mengembangkan ide</p>
          </div>
          <div class="authenticated-footer-support">
            <span>SUPPORT</span>
            <!-- Alamat support mengikuti footer landing page dan dapat diganti saat alamat resmi tersedia. -->
            <a href="mailto:support@kevinside.local">Hubungi support</a>
            <a href="#top" @click.prevent="scrollToTop">Kembali ke atas ↑</a>
          </div>
        </div>
        <div class="authenticated-footer-bottom">
          <span>© 2026 Yukiii</span>
          <span>Made with intention <b aria-hidden="true">✳</b></span>
        </div>
      </footer>
    </div>
  </div>
</template>
