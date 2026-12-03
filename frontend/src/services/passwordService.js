import { requestJson } from "./apiClient.js";

// Backend menentukan pemilik akun dari sesi dan memeriksa password saat ini.
export function changePassword(currentPassword, newPassword) {
  return requestJson("/password/change", {
    method: "PATCH",
    body: { current_password: currentPassword, new_password: newPassword },
  });
}
