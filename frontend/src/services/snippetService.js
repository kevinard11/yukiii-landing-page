// snippetService mengumpulkan request API Snippets yang dipakai halaman Vue.
import { fetchAll, requestJson } from "./apiClient.js";

// listSnippetLanguages mengambil katalog bahasa aktif yang dipakai seluruh user.
export function listSnippetLanguages() {
  return requestJson("/snippet-languages");
}

// createSnippetLanguage menambah pilihan bahasa global dari antarmuka Snippets.
export function createSnippetLanguage(name) {
  return requestJson("/snippet-languages", { method: "POST", body: { name } });
}

// listSnippets mengumpulkan semua halaman hasil sambil meneruskan filter ke backend Go.
export function listSnippets(filters = {}) {
  return fetchAll("/snippets", {
    q: filters.q,
    language: filters.language,
    visibility: filters.visibility,
    favorite_only: !!filters.favoriteOnly,
  });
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
export function listDeletedSnippets() {
  return fetchAll("/trash/snippets");
}

// restoreDeletedSnippet mengaktifkan kembali snippet milik user yang berada di Trash.
export function restoreDeletedSnippet(snippetID) {
  return requestJson("/trash/snippets/" + snippetID + "/restore", { method: "POST" });
}
