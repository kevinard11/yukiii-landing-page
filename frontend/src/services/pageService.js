// pageService membungkus API Pages, termasuk dokumen blok dan unggahan gambar.
import { requestFormData, requestJson } from "./apiClient.js";

const PAGE_PAGE_SIZE = 100;

// listPages mengambil seluruh halaman API supaya sidebar tetap lengkap saat melewati satu page.
export async function listPages(filters = {}) {
  const items = [];
  let offset = 0;
  let total = Number.POSITIVE_INFINITY;

  while (items.length < total) {
    const params = new URLSearchParams({ limit: String(PAGE_PAGE_SIZE), offset: String(offset) });
    if (filters.favoriteOnly) params.set("favorite_only", "true");
    const result = await requestJson(`/pages?${params.toString()}`);
    const pageItems = Array.isArray(result.items) ? result.items : [];
    items.push(...pageItems);
    total = Number(result.total) || 0;
    if (pageItems.length === 0) break;
    offset += pageItems.length;
  }

  return items;
}

// setPageFavorite menambah atau melepas favorit pribadi user pada satu halaman.
export function setPageFavorite(pageID, favorite) {
  return requestJson(`/pages/${pageID}/favorite`, { method: favorite ? "PUT" : "DELETE" });
}

// getRecentPages meminta halaman pertama yang otomatis diurutkan berdasarkan updated_at terbaru.
export function getRecentPages(limit = 5) {
  return requestJson(`/pages?limit=${limit}&offset=0`);
}

// getPage mengambil satu dokumen beserta metadata gambar dan task yang terhubung.
export function getPage(pageID) {
  return requestJson(`/pages/${pageID}`);
}

// createPage menyimpan dokumen blok dan relasi task yang dipilih.
export function createPage(body) {
  return requestJson("/pages", { method: "POST", body });
}

// updatePage hanya mengirim field yang ingin diganti pada dokumen.
export function updatePage(pageID, body) {
  return requestJson(`/pages/${pageID}`, { method: "PATCH", body });
}

// deletePage menghapus dokumen milik user; backend mengurus metadata dan object gambarnya.
export function deletePage(pageID) {
  return requestJson(`/pages/${pageID}`, { method: "DELETE" });
}

// uploadPageImage mengirim file multipart dan membiarkan browser membuat boundary request.
export function uploadPageImage(pageID, file, altText) {
  const body = new FormData();
  body.append("file", file);
  body.append("alt_text", altText);
  return requestFormData(`/pages/${pageID}/images`, { body });
}

// getPageImage meminta URL sementara untuk menampilkan object dari MinIO.
export function getPageImage(pageID, imageID) {
  return requestJson(`/pages/${pageID}/images/${imageID}`);
}

// deletePageImage menghapus object di storage sekaligus metadata dan blok gambar pada dokumen.
export function deletePageImage(pageID, imageID) {
  return requestJson(`/pages/${pageID}/images/${imageID}`, { method: "DELETE" });
}
