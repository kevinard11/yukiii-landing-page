// ApiError menyimpan status HTTP agar halaman dapat menampilkan pesan yang sesuai.
export class ApiError extends Error {
  constructor(message, status = 0) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

// sendRequest menangani jaringan dan parsing response agar JSON dan upload berbagi perilaku error yang sama.
async function sendRequest(path, options) {
  let response;
  try {
    response = await fetch(path, options);
  } catch {
    throw new ApiError("Backend tidak dapat dihubungi. Pastikan backend berjalan.");
  }

  // Baca response sebagai JSON bila tersedia; response kosong tetap diperbolehkan.
  const responseText = await response.text();
  let responseBody = {};
  if (responseText) {
    try {
      responseBody = JSON.parse(responseText);
    } catch {
      throw new ApiError("Backend mengembalikan response yang tidak valid.", response.status);
    }
  }

  // API backend mengirim pesan error pada properti `error`.
  if (!response.ok) {
    throw new ApiError(responseBody.error || `Request gagal (HTTP ${response.status}).`, response.status);
  }

  return responseBody;
}

// requestJson mengirim request JSON ke origin frontend agar Vite dapat meneruskannya ke backend.
export function requestJson(path, { method = "GET", body, token } = {}) {
  const headers = { Accept: "application/json" };

  // Header Content-Type hanya diperlukan saat request membawa body JSON.
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }

  // Tambahkan token hanya untuk request yang memang membutuhkan sesi login.
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  return sendRequest(path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
}

// requestFormData mengirim file tanpa menetapkan Content-Type manual agar browser menambahkan boundary multipart.
export function requestFormData(path, { method = "POST", body, token } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  return sendRequest(path, { method, headers, body });
}

// checkBackendHealth memastikan backend bisa dijangkau sebelum login atau signup dikirim.
export async function checkBackendHealth() {
  let response;
  try {
    response = await fetch("/api/health", { headers: { Accept: "application/json" } });
  } catch {
    throw new ApiError("Backend tidak dapat dihubungi. Jalankan backend lalu coba lagi.");
  }

  // Endpoint health saat ini dilindungi auth; HTTP 401 tetap membuktikan backend merespons.
  if (response.ok || response.status === 401) {
    return true;
  }

  throw new ApiError(`Healthcheck backend gagal (HTTP ${response.status}).`, response.status);
}
