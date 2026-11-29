// snippetService mengumpulkan request API Snippets yang dipakai halaman Vue.
import { requestJson } from "./apiClient.js";

const PAGE_SIZE = 100;

// listSnippetLanguages mengambil katalog bahasa aktif yang dipakai seluruh user.
export function listSnippetLanguages() {
  return requestJson("/snippet-languages");
}

// createSnippetLanguage menambah pilihan bahasa global dari antarmuka Snippets.
export function createSnippetLanguage(name) {
  return requestJson("/snippet-languages", { method: "POST", body: { name } });
}

// listSnippets mengumpulkan semua halaman hasil sambil meneruskan filter ke backend Go.
export async function listSnippets(filters = {}) {
  const items = [];
  let offset = 0;
  let total = Number.POSITIVE_INFINITY;

  while (items.length < total) {
    const params = new URLSearchParams({ limit: String(PAGE_SIZE), offset: String(offset) });
    if (filters.q) params.set("q", filters.q);
    if (filters.language) params.set("language", filters.language);
    if (filters.visibility) params.set("visibility", filters.visibility);
    if (filters.favoriteOnly) params.set("favorite_only", "true");
    const result = await requestJson("/snippets?" + params.toString());
    const nextItems = Array.isArray(result.items) ? result.items : [];
    items.push(...nextItems);
    total = Number(result.total) || 0;
    if (nextItems.length === 0) break;
    offset += nextItems.length;
  }
  return items;
}

// createSnippet menyimpan snippet pribadi atau bersama milik user yang sedang login.
export function createSnippet(body) {
  return requestJson("/snippets", { method: "POST", body });
}

// updateSnippet mengirim field yang diubah dari editor.
export function updateSnippet(snippetID, body) {
  return requestJson("/snippets/" + snippetID, { method: "PATCH", body });
}

// deleteSnippet memindahkan snippet milik user ke Trash melalui soft delete backend.
export function deleteSnippet(snippetID) {
  return requestJson("/snippets/" + snippetID, { method: "DELETE" });
}

// setSnippetFavorite mengubah favorit pribadi user tanpa memengaruhi user lain.
export function setSnippetFavorite(snippetID, favorite) {
  const method = favorite ? "PUT" : "DELETE";
  return requestJson("/snippets/" + snippetID + "/favorite", { method });
}

// listDeletedSnippets mengambil snippet terhapus milik user untuk halaman Trash.
export async function listDeletedSnippets() {
  const items = [];
  let offset = 0;
  let total = Number.POSITIVE_INFINITY;
  while (items.length < total) {
    const result = await requestJson("/trash/snippets?limit=" + PAGE_SIZE + "&offset=" + offset);
    const nextItems = Array.isArray(result.items) ? result.items : [];
    items.push(...nextItems);
    total = Number(result.total) || 0;
    if (nextItems.length === 0) break;
    offset += nextItems.length;
  }
  return items;
}

// restoreDeletedSnippet mengaktifkan kembali snippet milik user yang berada di Trash.
export function restoreDeletedSnippet(snippetID) {
  return requestJson("/trash/snippets/" + snippetID + "/restore", { method: "POST" });
}
