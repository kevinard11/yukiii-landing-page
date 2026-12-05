// reactive menyimpan profil sesi di memori; credential autentikasi tetap berada di cookie HttpOnly.
import { computed, reactive, ref } from "vue";
import { clearPermissions } from "./permissions.js";
import { clearCSRFToken, requestJson } from "../services/apiClient.js";

// Hapus credential lama yang pernah tersimpan di Web Storage setelah versi cookie mulai digunakan.
try {
  sessionStorage.removeItem("kevinside.token");
  sessionStorage.removeItem("kevinside.user");
  localStorage.removeItem("kevinside.token");
  localStorage.removeItem("kevinside.user");
} catch {
  // Browser privat dapat membatasi storage; sesi baru tetap memakai cookie HttpOnly.
}

export const authSession = reactive({ user: null });
export const isAuthenticated = computed(() => Boolean(authSession.user));
export const authSessionReady = ref(false);
let restoreRequest = null;

// restoreAuthSession meminta backend memvalidasi cookie dan mengembalikan user setelah refresh browser.
export function restoreAuthSession() {
  if (authSessionReady.value) return Promise.resolve(authSession.user);
  if (restoreRequest) return restoreRequest;

  restoreRequest = requestJson("/session")
    .then((result) => {
      authSession.user = result.user || null;
      return authSession.user;
    })
    .catch(() => {
      // Backend menentukan apakah sesi masih valid; browser tidak membaca isi cookie.
      authSession.user = null;
      return null;
    })
    .finally(() => {
      authSessionReady.value = true;
      restoreRequest = null;
    });

  return restoreRequest;
}

// saveAuthSession menaruh profil login di memori tanpa menyimpan JWT di Web Storage.
export function saveAuthSession(user) {
  clearPermissions();
  authSession.user = user;
  authSessionReady.value = true;
}

// clearAuthSession menghapus state tampilan setelah logout atau response 401.
export function clearAuthSession() {
  clearCSRFToken();
  clearPermissions();
  authSession.user = null;
  authSessionReady.value = true;
}
