// createRouter memetakan URL browser ke komponen halaman yang berbeda.
import { createRouter, createWebHistory } from "vue-router";
import HomePage from "../pages/HomePage.vue";
import ProfilePage from "../pages/ProfilePage.vue";
import ProjectsPage from "../pages/ProjectsPage.vue";
import PortfolioPage from "../pages/PortfolioPage.vue";
import FeaturesPage from "../pages/FeaturesPage.vue";
import LoginPage from "../pages/LoginPage.vue";
import SignupPage from "../pages/SignupPage.vue";
import DashboardPage from "../pages/DashboardPage.vue";
import { isAuthenticated } from "../stores/authSession.js";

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
  { path: "/login", name: "login", component: LoginPage, meta: { title: "Login — KevInside" } },
  { path: "/signup", name: "signup", component: SignupPage, meta: { title: "Buat akun — KevInside" } },
  { path: "/dashboard", name: "dashboard", component: DashboardPage, meta: { title: "Dashboard — KevInside", requiresAuth: true } },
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
router.beforeEach((to) => {
  if (to.meta.requiresAuth && !isAuthenticated.value) {
    return { name: "login", query: { redirect: to.fullPath } };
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
