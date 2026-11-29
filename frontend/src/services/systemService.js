// systemService menyediakan healthcheck backend dan dependency melalui backend KevInside.
import { requestJson } from "./apiClient.js";

// Token sesi diperlukan karena seluruh endpoint healthcheck berada di balik auth middleware.
export function getBackendHealth(token) {
  return requestJson("/api/health", { token });
}

// Pemeriksaan service terpisah memudahkan status dependency ditampilkan dan dikembangkan sendiri-sendiri.
export function getMinioHealth(token) {
  return requestJson("/api/health/minio", { token });
}

export function getWazuhHealth(token) {
  return requestJson("/api/health/wazuh", { token });
}
