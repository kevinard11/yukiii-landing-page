import { shallowRef } from "vue";
import { requestJson } from "../services/apiClient.js";

const permissions = shallowRef([]);
let requestVersion = 0;

// Versi mencegah respons dari sesi sebelumnya dipakai setelah logout atau pergantian akun.
export async function loadPermissions() {
  const version = ++requestVersion;
  try {
    const items = await requestJson("/api/rbac/me");
    if (version === requestVersion) permissions.value = items;
  } catch {
    if (version === requestVersion) permissions.value = [];
  }
}

export function clearPermissions() {
  requestVersion++;
  permissions.value = [];
}

export function can(feature, action = "read") {
  return permissions.value.some((item) => item.feature === feature && item.action === action);
}

export const healthServices = ["backend", "frontend", "minio", "wazuh", "traefik", "nginx", "minesweeper"];

export function canOpen(feature) {
  return feature === "healthcheck" ? healthServices.some((service) => can(`healthcheck_${service}`)) : can(feature);
}
