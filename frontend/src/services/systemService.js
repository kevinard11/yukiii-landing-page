// systemService menyediakan healthcheck yang dipakai halaman setelah user login.
import { requestJson } from "./apiClient.js";

// Token sesi diperlukan karena endpoint health backend saat ini berada di balik auth middleware.
export function getBackendHealth(token) {
  return requestJson("/api/health", { token });
}
