// adminSettingsService membungkus endpoint admin untuk kebijakan lockout dan akun terkunci.
import { requestJson } from "./apiClient.js";

// getLoginSecurityPolicy membaca batas percobaan login dan durasi lock dari backend.
export function getLoginSecurityPolicy() {
  return requestJson("/admin/login-security/config");
}

// updateLoginSecurityPolicy menyimpan nilai kebijakan baru untuk percobaan login berikutnya.
export function updateLoginSecurityPolicy(policy) {
  return requestJson("/admin/login-security/config", { method: "PATCH", body: policy });
}

// listLockedAccounts membaca daftar akun yang membutuhkan pembukaan lock manual.
export function listLockedAccounts() {
  return requestJson("/admin/login-security/locked-users");
}

// unlockAccount meminta backend menghapus lock dan penghitung gagal pada akun target.
export function unlockAccount(userID) {
  return requestJson(`/admin/login-security/users/${userID}/unlock`, { method: "POST" });
}
