// pageService membungkus API Pages, termasuk dokumen blok dan unggahan gambar.
import { requestFormData, requestJson } from "./apiClient.js";

const PAGE_PAGE_SIZE = 100;

// listPages mengambil seluruh halaman API supaya sidebar tetap lengkap saat melewati satu page.
export async function listPages(token) {
  const items = [];
  let offset = 0;
  let total = Number.POSITIVE_INFINITY;

  while (items.length < total) {
    const result = await requestJson(`/pages?limit=${PAGE_PAGE_SIZE}&offset=${offset}`, { token });
    const pageItems = Array.isArray(result.items) ? result.items : [];
    items.push(...pageItems);
    total = Number(result.total) || 0;
    if (pageItems.length === 0) break;
    offset += pageItems.length;
  }

  return items;
}

// getPage mengambil satu dokumen beserta metadata gambar dan task yang terhubung.
export function getPage(token, pageID) {
  return requestJson(`/pages/${pageID}`, { token });
}

// createPage menyimpan dokumen blok dan relasi task yang dipilih.
export function createPage(token, body) {
  return requestJson("/pages", { method: "POST", token, body });
}

// updatePage hanya mengirim field yang ingin diganti pada dokumen.
export function updatePage(token, pageID, body) {
  return requestJson(`/pages/${pageID}`, { method: "PATCH", token, body });
}

// deletePage menghapus dokumen milik user; backend mengurus metadata dan object gambarnya.
export function deletePage(token, pageID) {
  return requestJson(`/pages/${pageID}`, { method: "DELETE", token });
}

// uploadPageImage mengirim file multipart dan membiarkan browser membuat boundary request.
export function uploadPageImage(token, pageID, file, altText) {
  const body = new FormData();
  body.append("file", file);
  body.append("alt_text", altText);
  return requestFormData(`/pages/${pageID}/images`, { token, body });
}

// getPageImage meminta URL sementara untuk menampilkan object dari MinIO.
export function getPageImage(token, pageID, imageID) {
  return requestJson(`/pages/${pageID}/images/${imageID}`, { token });
}

// deletePageImage menghapus object di storage sekaligus metadata dan blok gambar pada dokumen.
export function deletePageImage(token, pageID, imageID) {
  return requestJson(`/pages/${pageID}/images/${imageID}`, { method: "DELETE", token });
}
