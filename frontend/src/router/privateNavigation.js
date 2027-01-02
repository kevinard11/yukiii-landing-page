// Sidebar dan route guard memakai daftar fitur yang sama agar akses menu konsisten.
const menu = [
  { label: "Home", items: [
    { name: "dashboard", feature: "dashboard", label: "Dashboard", route: "/dashboard", icon: "⌂" },
    { name: "dashboard-healthcheck", feature: "healthcheck", label: "Healthcheck", route: "/dashboard/healthcheck", icon: "◉" },
  ] },
  { label: "Game", items: [
    { name: "dashboard-capsah", feature: "capsah", label: "Capsah", route: "/dashboard/capsah", icon: "♠" },
    { name: "dashboard-minesweeper", feature: "minesweeper", label: "Minesweeper", route: "/dashboard/minesweeper", icon: "✷" },
  ] },
  { label: "Fitur", items: [
    { name: "dashboard-watermark", feature: "watermark", label: "Watermark TTE", route: "/dashboard/watermark-tte", icon: "✒" },
    { name: "dashboard-documents", feature: "documents", label: "Draft Dokumen", route: "/dashboard/documents", icon: "✎" },
    { name: "dashboard-trips", feature: "trips", label: "Itinerary", route: "/dashboard/itinerary", icon: "✈" },
    { name: "dashboard-resolutions", feature: "resolutions", label: "Resolusi", route: "/dashboard/resolusi", icon: "✧" },
    { name: "dashboard-exams", feature: "exams", label: "Ujian Soal", route: "/dashboard/ujian-soal", icon: "✎" },
    { name: "dashboard-calendar", feature: "calendar", label: "Kalender", route: "/dashboard/calendar", icon: "▦" },
    { name: "dashboard-todo", feature: "todos", label: "To-Do", route: "/dashboard/todo", icon: "✓" },
    { name: "dashboard-pages", feature: "pages", label: "Pages", route: "/dashboard/pages", icon: "▤" },
    { name: "dashboard-snippets", feature: "snippets", label: "Snippet", route: "/dashboard/snippets", icon: "⌘" },
    { name: "dashboard-album", feature: "albums", label: "Album", route: "/dashboard/album", icon: "▧" },
  ] },
  { label: "Admin", items: [
    { name: "dashboard-audit-logs", feature: "audit_logs", label: "Audit Log", route: "/dashboard/audit-logs", icon: "≡" },
    { name: "dashboard-settings", feature: "system", label: "System", route: "/dashboard/settings", icon: "⚙" },
    { name: "dashboard-trash", feature: "trash", label: "Trash", route: "/dashboard/trash", icon: "♲" },
    { name: "dashboard-roles", feature: "roles", label: "RBAC", route: "/dashboard/roles", icon: "⚿" },
  ] },
];

const entries = menu.flatMap(({ items }) => items);
const byRoute = new Map(entries.map(({ name, feature }) => [name, feature]));

// RBAC memakai nama yang sama dengan sidebar tanpa mengganti kode izin yang tersimpan.
export const menuLabels = Object.fromEntries(entries.map(({ feature, label }) => [feature, label]));

// Dashboard dapat dibuka oleh role yang hanya mendapat izin widget kalender.
function mayOpenFeature(feature, canOpen) {
  return canOpen(feature) || (feature === "dashboard" && canOpen("dashboard_calendar"));
}

export function navigationFor(canOpen) {
  return menu.map((group) => ({
    ...group, items: group.items.filter(({ feature }) => mayOpenFeature(feature, canOpen)),
  })).filter(({ items }) => items.length);
}

// Gunakan halaman pertama yang diizinkan sebagai tujuan awal, termasuk untuk role khusus.
export function workspaceHome(canOpen) {
  return navigationFor(canOpen)[0]?.items[0]?.name ?? "dashboard";
}

export function mayOpenRoute(name, canOpen) {
  const feature = byRoute.get(name);
  if (!feature) return true; // Profil dan halaman publik tidak memiliki izin fitur.
  return mayOpenFeature(feature, canOpen);
}
