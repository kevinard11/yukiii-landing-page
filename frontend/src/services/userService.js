// userService menyediakan operasi baca profil user melalui endpoint API yang sudah ada.
import { requestJson } from "./apiClient.js";

// getUser menerima user_id atau username, lalu backend mengembalikan kolom profil yang diizinkan.
export function getUser(identifier) {
  return requestJson(`/user/${encodeURIComponent(identifier)}`);
}

export function updatePersonalProfile(id, profile) {
  return requestJson(`/user/${encodeURIComponent(id)}`, { method: "PATCH", body: { profile } });
}

export const getOwnTOTP = () => requestJson("/api/profile/totp");
export const setOwnTOTP = (required, currentPassword, code) => requestJson("/api/profile/totp", {
  method: "PATCH", body: { required, current_password: currentPassword, code },
});
