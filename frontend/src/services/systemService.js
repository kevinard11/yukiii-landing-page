// systemService menyediakan healthcheck backend dan dependency melalui backend KevInside.
import { requestJson } from "./apiClient.js";

// Cookie sesi dikirim browser untuk endpoint healthcheck yang dilindungi middleware auth.
export function getBackendHealth() {
  return requestJson("/api/health");
}

// Pemeriksaan service terpisah memudahkan status dependency ditampilkan dan dikembangkan sendiri-sendiri.
export function getMinioHealth() {
  return requestJson("/api/health/minio");
}

export function getWazuhHealth() {
  return requestJson("/api/health/wazuh");
}
