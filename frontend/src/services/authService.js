// Fungsi service memetakan alur autentikasi frontend ke endpoint backend.
import { ApiError, checkBackendHealth, requestJson } from "./apiClient.js";

// Login mengirim tepat satu field identitas sesuai pilihan username atau email.
export async function login({ identityType, identifier, password }) {
  await checkBackendHealth();

  const response = await requestJson("/login", {
    method: "POST",
    body: { [identityType]: identifier, password },
  });

  if (response.challenge_token) return response;
  return readLoginSession();
}

export async function verifyLoginTOTP(challengeToken, code) {
  return requestJson("/login/totp", {
    method: "POST",
    body: { challenge_token: challengeToken, code },
  });
}

export async function readLoginSession() {
  // Periksa cookie sebelum router membuka dashboard agar sesi gagal tidak memicu login berulang.
  try {
    return await requestJson("/session");
  } catch (error) {
    if (error.status === 401) {
      throw new ApiError("Login diterima, tetapi sesi tidak dapat dibuka. Periksa alamat aplikasi dan izin cookie browser.", 401);
    }
    throw error;
  }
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
