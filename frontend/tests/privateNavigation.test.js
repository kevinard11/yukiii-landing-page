import assert from "node:assert/strict";
import { afterEach, test, vi } from "vitest";
afterEach(() => vi.restoreAllMocks());
import { can, canOpen, clearPermissions, loadPermissions } from "../src/stores/permissions.js";
import { mayOpenRoute, menuLabels, navigationFor, workspaceHome } from "../src/router/privateNavigation.js";

test("izin sesi menentukan sidebar, tujuan awal, akses URL langsung, dan tombol aksi", async () => {
  const permission = (feature, action = "read") => ({ feature, action });
  let response = [permission("todos"), permission("healthcheck_nginx")];
  vi.spyOn(globalThis, "fetch").mockImplementation( async (path) => {
    assert.equal(path, "/api/rbac/me");
    return new Response(JSON.stringify(response), { status: 200 });
  });
  await loadPermissions();
  const visible = () => navigationFor(canOpen).flatMap(({ items }) => items.map(({ label }) => label));
  assert.deepEqual(visible(), ["Healthcheck", "To-Do"]);
  assert.equal(workspaceHome(canOpen), "dashboard-healthcheck");
  assert.equal(mayOpenRoute("dashboard-todo", canOpen), true);
  assert.equal(mayOpenRoute("dashboard-pages", canOpen), false);
  assert.equal(can("todos", "edit"), false);
  assert.equal(can("healthcheck_minio"), false);

  response = [permission("roles"), permission("roles", "edit")];
  await loadPermissions();
  assert.deepEqual(visible(), ["RBAC"]);
  assert.equal(workspaceHome(canOpen), "dashboard-roles");
  assert.equal(mayOpenRoute("dashboard-todo", canOpen), false);
  assert.equal(mayOpenRoute("dashboard-roles", canOpen), true);
  assert.equal(can("roles", "edit"), true);
  response = [permission("dashboard_calendar")];
  await loadPermissions();
  assert.deepEqual(visible(), ["Dashboard"]);
  assert.equal(workspaceHome(canOpen), "dashboard");
  assert.equal(mayOpenRoute("dashboard", canOpen), true);
  assert.equal(mayOpenRoute("dashboard-calendar", canOpen), false);
  assert.equal(can("dashboard"), false);
  clearPermissions();
  assert.deepEqual(visible(), []);
});

test("Game terpisah dari Fitur dan hanya menampilkan permainan yang diizinkan", () => {
  const groups = (...allowed) => navigationFor(feature => allowed.includes(feature))
    .map(group => [group.label, group.items.map(item => item.label)]);
  assert.deepEqual(groups("capsah", "minesweeper", "pages"), [
    ["Game", ["Capsah", "Minesweeper"]],
    ["Fitur", ["Pages"]],
  ]);
  assert.deepEqual(groups("minesweeper"), [["Game", ["Minesweeper"]]]);
  assert.deepEqual(groups("capsah"), [["Game", ["Capsah"]]]);
  assert.deepEqual(groups("pages"), [["Fitur", ["Pages"]]]);
  assert.equal(workspaceHome(feature => feature === "capsah"), "dashboard-capsah");
});

test("RBAC menampilkan Itinerary untuk kode izin trips", () => {
  assert.equal(menuLabels.trips, "Itinerary");
  assert.equal(mayOpenRoute("dashboard-trips", feature => feature === "trips"), true);
  assert.equal(mayOpenRoute("dashboard-trips", () => false), false);
});
