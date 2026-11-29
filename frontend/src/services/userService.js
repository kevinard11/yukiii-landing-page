// userService menyediakan operasi baca profil user melalui endpoint API yang sudah ada.
import { requestJson } from "./apiClient.js";

// getUser menerima user_id atau username, lalu backend mengembalikan kolom profil yang diizinkan.
export function getUser(identifier) {
  return requestJson(`/user/${encodeURIComponent(identifier)}`);
}
