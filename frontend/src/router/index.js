// createRouter memetakan URL browser ke komponen halaman yang berbeda.
import { createRouter, createWebHistory } from "vue-router";
import MinesweeperPage from "../pages/MinesweeperPage.vue";
import CalendarPage from "../pages/CalendarPage.vue";
import HomePage from "../pages/HomePage.vue";
import ProfilePage from "../pages/ProfilePage.vue";
import ProjectsPage from "../pages/ProjectsPage.vue";
import PortfolioPage from "../pages/PortfolioPage.vue";
import FeaturesPage from "../pages/FeaturesPage.vue";
import TryFeaturesPage from "../pages/TryFeaturesPage.vue";
import LoginPage from "../pages/LoginPage.vue";
import SignupPage from "../pages/SignupPage.vue";
import DashboardPage from "../pages/DashboardPage.vue";
import HealthcheckPage from "../pages/HealthcheckPage.vue";
import TodoPage from "../pages/TodoPage.vue";
import PagesPage from "../pages/PagesPage.vue";
import AlbumPage from "../pages/AlbumPage.vue";
import AdminSettingsPage from "../pages/AdminSettingsPage.vue";
import UserProfilePage from "../pages/UserProfilePage.vue";
import TrashPage from "../pages/TrashPage.vue";
import SnippetPage from "../pages/SnippetPage.vue";
import AuditLogPage from "../pages/AuditLogPage.vue";
import RolesPage from "../pages/RolesPage.vue";
import { mayOpenRoute, workspaceHome } from "./privateNavigation.js";
import { canOpen, loadPermissions } from "../stores/permissions.js";
import AuthenticatedLayout from "../layouts/AuthenticatedLayout.vue";
import { authSessionReady, isAuthenticated, restoreAuthSession } from "../stores/authSession.js";

// Daftar route memisahkan setiap halaman supaya navigasi tidak bergantung pada anchor satu halaman.
const routes = [
  {
    path: "/",
    name: "home",
    component: HomePage,
    meta: { title: "KevInside — Ruang Kevin" },
  },
  {
    path: "/profile",
    name: "profile",
    component: ProfilePage,
    meta: { title: "Profile — KevInside" },
  },
  {
    path: "/projects",
    name: "projects",
    component: ProjectsPage,
    meta: { title: "Project — KevInside" },
  },
  {
    path: "/portfolio",
    name: "portfolio",
    component: PortfolioPage,
    meta: { title: "Portofolio — KevInside" },
  },
  {
    path: "/features",
    name: "features",
    component: FeaturesPage,
    meta: { title: "Feature — KevInside" },
  },
  { path: "/try-features", name: "try-features", component: TryFeaturesPage, meta: { title: "Coba Fitur — KevInside" } },
  { path: "/enjoy", name: "enjoy", component: MinesweeperPage, meta: { title: "Enjoy — KevInside", enjoyLayout: true } },
  { path: "/enjoy/minesweeper", name: "enjoy-minesweeper", component: MinesweeperPage, props: { detail: true }, meta: { title: "Minesweeper — KevInside", enjoyLayout: true } },
  { path: "/login", name: "login", component: LoginPage, meta: { title: "Login — KevInside" } },
  { path: "/signup", name: "signup", component: SignupPage, meta: { title: "Buat akun — KevInside" } },
  {
    path: "/dashboard",
    component: AuthenticatedLayout,
    meta: { requiresAuth: true },
    children: [
      { path: "", name: "dashboard", component: DashboardPage, meta: { title: "Home — KevInside" } },
      { path: "minesweeper", name: "dashboard-minesweeper", component: MinesweeperPage, props: { account: true }, meta: { title: "Minesweeper — KevInside" } },
      { path: "healthcheck", name: "dashboard-healthcheck", component: HealthcheckPage, meta: { title: "Healthcheck — KevInside" } },
      { path: "calendar", name: "dashboard-calendar", component: CalendarPage, meta: { title: "Kalender — KevInside", feature: "calendar" } },
      { path: "todo", name: "dashboard-todo", component: TodoPage, meta: { title: "To-Do — KevInside" } },
      { path: "pages", name: "dashboard-pages", component: PagesPage, meta: { title: "Pages — KevInside" } },
      { path: "trash", name: "dashboard-trash", component: TrashPage, meta: { title: "Trash — KevInside" } },
      { path: "snippets", name: "dashboard-snippets", component: SnippetPage, meta: { title: "Snippets — KevInside" } },
      { path: "album", name: "dashboard-album", component: AlbumPage, meta: { title: "Album — KevInside" } },
      { path: "profile", name: "dashboard-profile", component: UserProfilePage, meta: { title: "Profil saya — KevInside" } },
      { path: "audit-logs", name: "dashboard-audit-logs", component: AuditLogPage, meta: { title: "Audit Log — KevInside" } },
      { path: "roles", name: "dashboard-roles", component: RolesPage, meta: { title: "RBAC — KevInside", feature: "roles" } },
      { path: "settings", name: "dashboard-settings", component: AdminSettingsPage, meta: { title: "Settings — KevInside" } },
    ],
  },
  { path: "/:pathMatch(.*)*", redirect: { name: "home" } },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
  // Setiap perpindahan halaman kembali ke bagian atas, kecuali posisi tersimpan saat tombol Back.
  scrollBehavior(_to, _from, savedPosition) {
    return savedPosition || { top: 0 };
  },
});

// Route guard mencegah user tanpa sesi membuka dashboard secara langsung.
router.beforeEach(async (to) => {
  // Jika app dibuka langsung di dashboard/login, backend memvalidasi cookie sebelum route diputuskan.
  if ((to.meta.requiresAuth || to.name === "login" || to.name === "home" || to.name === "enjoy-minesweeper") && !authSessionReady.value) {
    await restoreAuthSession();
  }

  if (to.meta.requiresAuth && !isAuthenticated.value) {
    return { name: "login", query: { redirect: to.fullPath } };
  }

  // Katalog tetap dapat dibuka dari tombol kembali. Detail meneruskan akun yang aktif ke dashboard.
  if (to.name === "enjoy-minesweeper" && isAuthenticated.value) {
    await loadPermissions();
    return { name: canOpen("minesweeper") ? "dashboard-minesweeper" : workspaceHome(canOpen) };
  }

  // Ambil izin terbaru saat berpindah halaman. API sendiri tetap memeriksa setiap request.
  if (to.meta.requiresAuth) await loadPermissions();
  // Gunakan pemeriksaan yang juga menyusun sidebar, termasuk saat URL dibuka langsung.
  if (to.meta.requiresAuth && !mayOpenRoute(to.name, canOpen)) {
    const home = workspaceHome(canOpen);
    if (home !== to.name) return { name: home };
  }

  // Pengguna yang masih memiliki sesi diarahkan ke workspace saat membuka alamat root aplikasi.
  if (to.name === "home" && isAuthenticated.value) {
    return { name: "dashboard" };
  }

  if (to.name === "login" && isAuthenticated.value) {
    return { name: "dashboard" };
  }

  return true;
});

// Perbarui judul tab browser mengikuti halaman yang sedang dibuka.
router.afterEach((to) => {
  document.title = to.meta.title || "KevInside";
});

export default router;
