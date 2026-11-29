// Baca sesi tab yang tersimpan agar header bisa menampilkan status login setelah refresh.
function readSavedSession() {
  try {
    return {
      token: sessionStorage.getItem("kevinside.token") || "",
      user: JSON.parse(sessionStorage.getItem("kevinside.user") || "null"),
    };
  } catch {
    return { token: "", user: null };
  }
}

// reactive membuat perubahan sesi langsung terlihat di header dan halaman Vue lain.
import { computed, reactive } from "vue";
export const authSession = reactive(readSavedSession());
export const isAuthenticated = computed(() => Boolean(authSession.token));

// saveAuthSession menyimpan token dan profil user selama tab browser masih terbuka.
export function saveAuthSession(token, user) {
  authSession.token = token;
  authSession.user = user;

  try {
    sessionStorage.setItem("kevinside.token", token);
    sessionStorage.setItem("kevinside.user", JSON.stringify(user));
  } catch {
    // Sesi tetap aktif di memori walau browser membatasi sessionStorage.
  }
}

// clearAuthSession membersihkan sesi ketika user memilih Logout.
export function clearAuthSession() {
  authSession.token = "";
  authSession.user = null;

  try {
    sessionStorage.removeItem("kevinside.token");
    sessionStorage.removeItem("kevinside.user");
  } catch {
    // Tidak ada tindakan tambahan bila storage browser tidak tersedia.
  }
}
