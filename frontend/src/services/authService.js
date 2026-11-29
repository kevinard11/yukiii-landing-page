// Fungsi service memetakan alur autentikasi frontend ke endpoint backend.
import { checkBackendHealth, requestJson } from "./apiClient.js";

// Login mengirim tepat satu field identitas sesuai pilihan username atau email.
export async function login({ identityType, identifier, password }) {
  await checkBackendHealth();

  return requestJson("/login", {
    method: "POST",
    body: { [identityType]: identifier, password },
  });
}

// logoutSession meminta backend menghapus cookie sesi dari browser.
export function logoutSession() {
  return requestJson("/logout", { method: "POST" });
}

// Signup membuat akun role user dan membuat profile kosong karena API mewajibkan object profile.
export async function signup({ username, email, password }) {
  await checkBackendHealth();

  return requestJson("/signup", {
    method: "POST",
    body: {
      username,
      email,
      password,
      profile: { hobbies: "", phone: "", job: "" },
    },
  });
}
