// ApiError menyimpan status HTTP agar halaman dapat menampilkan pesan yang sesuai.
export class ApiError extends Error {
  constructor(message, status = 0) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

// Token CSRF berada di memori dan hanya dikirim kembali ke API aplikasi.
let csrfToken = "";

export function clearCSRFToken() {
  csrfToken = "";
}

const publicWrites = new Set(["/login", "/login/totp", "/signup", "/reset-password"]);

// sendRequest menangani jaringan dan parsing response agar JSON dan upload berbagi perilaku error yang sama.
async function sendRequest(path, options) {
  let response;
  try {
    const headers = new Headers(options.headers);
    if (csrfToken && !publicWrites.has(path) && ["POST", "PUT", "PATCH", "DELETE"].includes(options.method)) {
      headers.set("X-CSRF-Token", csrfToken);
    }
    response = await fetch(path, { ...options, headers });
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

  if (path === "/session") csrfToken = responseBody.csrf_token || "";
  if (path === "/logout") clearCSRFToken();
  return responseBody;
}

// requestJson mengirim request JSON ke origin frontend agar Vite dapat meneruskannya ke backend.
export function requestJson(path, { method = "GET", body } = {}) {
  const headers = { Accept: "application/json" };

  // Header Content-Type hanya diperlukan saat request membawa body JSON.
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }

  return sendRequest(path, {
    method,
    headers,
    // Browser mengirim session cookie; frontend tidak membaca atau menyimpan token.
    credentials: "include",
    body: body === undefined ? undefined : JSON.stringify(body),
  });
}

// requestFormData mengirim file tanpa menetapkan Content-Type manual agar browser menambahkan boundary multipart.
export function requestFormData(path, { method = "POST", body } = {}) {
  const headers = { Accept: "application/json" };
  return sendRequest(path, { method, headers, body, credentials: "include" });
}

// checkBackendHealth memastikan backend bisa dijangkau sebelum login atau signup dikirim.
export async function checkBackendHealth() {
  let response;
  try {
    response = await fetch("/api/health", { headers: { Accept: "application/json" }, credentials: "include" });
  } catch {
    throw new ApiError("Backend tidak dapat dihubungi. Jalankan backend lalu coba lagi.");
  }

  // Endpoint health saat ini dilindungi auth; HTTP 401 atau 403 tetap membuktikan backend merespons.
  if (response.ok || [401, 403].includes(response.status)) {
    return true;
  }

  throw new ApiError(`Healthcheck backend gagal (HTTP ${response.status}).`, response.status);
}

// Gunakan jumlah item yang diterima karena server dapat membatasi ukuran halaman.
export async function fetchAll(path, filters = {}) {
  const params = new URLSearchParams({ limit: "100", offset: "0" });
  for (const [name, value] of Object.entries(filters)) {
    if (value) params.set(name, value);
  }
  const items = [];
  let total;
  do {
    params.set("offset", String(items.length));
    const result = await requestJson(`${path}?${params}`);
    if (!Array.isArray(result.items) || !result.items.length) break;
    items.push(...result.items);
    total = Number(result.total);
  } while (items.length < total);
  return items;
}
