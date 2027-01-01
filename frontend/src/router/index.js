// createRouter memetakan URL browser ke komponen halaman yang berbeda.
import { createRouter, createWebHistory } from "vue-router";
import HomePage from "../pages/HomePage.vue";
import { mayOpenRoute, workspaceHome } from "./privateNavigation.js";
import { canOpen, loadPermissions } from "../stores/permissions.js";
import { authSessionReady, isAuthenticated, restoreAuthSession } from "../stores/authSession.js";

// Halaman di luar beranda dimuat saat rutenya dibuka.
const CapsahPage = () => import("../pages/CapsahPage.vue");
const MinesweeperPage = () => import("../pages/MinesweeperPage.vue");
const CalendarPage = () => import("../pages/CalendarPage.vue");
const ProfilePage = () => import("../pages/ProfilePage.vue");
const ProjectsPage = () => import("../pages/ProjectsPage.vue");
const PortfolioPage = () => import("../pages/PortfolioPage.vue");
const FeaturesPage = () => import("../pages/FeaturesPage.vue");
const TryFeaturesPage = () => import("../pages/TryFeaturesPage.vue");
const LoginPage = () => import("../pages/LoginPage.vue");
const SignupPage = () => import("../pages/SignupPage.vue");
const DashboardPage = () => import("../pages/DashboardPage.vue");
const HealthcheckPage = () => import("../pages/HealthcheckPage.vue");
const TodoPage = () => import("../pages/TodoPage.vue");
const PagesPage = () => import("../pages/PagesPage.vue");
const AlbumPage = () => import("../pages/AlbumPage.vue");
const AdminSettingsPage = () => import("../pages/AdminSettingsPage.vue");
const UserProfilePage = () => import("../pages/UserProfilePage.vue");
const TrashPage = () => import("../pages/TrashPage.vue");
const SnippetPage = () => import("../pages/SnippetPage.vue");
const AuditLogPage = () => import("../pages/AuditLogPage.vue");
const RolesPage = () => import("../pages/RolesPage.vue");
const AuthenticatedLayout = () => import("../layouts/AuthenticatedLayout.vue");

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
  // Pertahankan tautan yang sudah dibagikan sebelum nama menu berubah.
  { path: "/enjoy", redirect: { name: "playground" } },
  { path: "/enjoy/capsah", redirect: { name: "playground-capsah" } },
  { path: "/enjoy/minesweeper", redirect: { name: "playground-minesweeper" } },
  { path: "/playground/watermark-tte", name: "playground-watermark", component: () => import("../pages/watermark/WatermarkPage.vue"), meta: { title: "Watermark TTE — KevInside", playgroundLayout: true } },
  { path: "/playground/capsah", name: "playground-capsah", component: CapsahPage, meta: { title: "Capsah — KevInside", playgroundLayout: true } },
  { path: "/playground", name: "playground", component: MinesweeperPage, meta: { title: "Playground — KevInside", playgroundLayout: true } },
  { path: "/playground/minesweeper", name: "playground-minesweeper", component: MinesweeperPage, props: { detail: true }, meta: { title: "Minesweeper — KevInside", playgroundLayout: true } },
  { path: "/login", name: "login", component: LoginPage, meta: { title: "Login — KevInside" } },
  { path: "/signup", name: "signup", component: SignupPage, meta: { title: "Buat akun — KevInside" } },
  {
    path: "/dashboard",
    component: AuthenticatedLayout,
    meta: { requiresAuth: true },
    children: [
      { path: "", name: "dashboard", component: DashboardPage, meta: { title: "Home — KevInside" } },
      { path: "capsah", name: "dashboard-capsah", component: CapsahPage, props: { account: true }, meta: { title: "Capsah — KevInside" } },
      { path: "minesweeper", name: "dashboard-minesweeper", component: MinesweeperPage, props: { account: true }, meta: { title: "Minesweeper — KevInside" } },
      { path: "healthcheck", name: "dashboard-healthcheck", component: HealthcheckPage, meta: { title: "Healthcheck — KevInside" } },
      { path: "calendar", name: "dashboard-calendar", component: CalendarPage, meta: { title: "Kalender — KevInside", feature: "calendar" } },
      { path: "watermark-tte", name: "dashboard-watermark", component: () => import("../pages/watermark/WatermarkPage.vue"), meta: { title: "Watermark TTE — KevInside" } },
      { path: "itinerary", name: "dashboard-trips", component: () => import("../pages/itinerary/ItineraryPage.vue"), meta: { title: "Itinerary — KevInside" } },
      { path: "resolusi", name: "dashboard-resolutions", component: () => import("../pages/ResolutionsPage.vue"), meta: { title: "Resolusi — KevInside" } },
      { path: "ujian-soal", name: "dashboard-exams", component: () => import("../pages/exams/ExamPage.vue"), meta: { title: "Ujian Soal — KevInside" } },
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
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return savedPosition;
    // Pertahankan posisi panel ketika hanya pilihan simulasi yang berubah.
    if (to.name === "try-features" && from.name === to.name) return false;
    return { top: 0 };
  },
});

// Route guard mencegah user tanpa sesi membuka dashboard secara langsung.
router.beforeEach(async (to) => {
  // Jika app dibuka langsung di dashboard/login, backend memvalidasi cookie sebelum route diputuskan.
  if ((to.meta.requiresAuth || to.name === "login" || to.name === "home" || to.name === "playground-minesweeper") && !authSessionReady.value) {
    await restoreAuthSession();
  }

  if (to.meta.requiresAuth && !isAuthenticated.value) {
    return { name: "login", query: { redirect: to.fullPath } };
  }

  // Katalog tetap dapat dibuka dari tombol kembali. Detail meneruskan akun yang aktif ke dashboard.
  if (to.name === "playground-minesweeper" && isAuthenticated.value) {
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
