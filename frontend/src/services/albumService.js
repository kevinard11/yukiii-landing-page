// albumService mengumpulkan pemanggilan API Album agar komponen fokus pada state dan tampilan.
import { requestFormData, requestJson } from "./apiClient.js";

// listAlbums mengambil album milik user aktif dari backend.
export function listAlbums(token) {
  return requestJson("/albums", { token });
}

// getAlbum mengambil detail satu album beserta metadata foto yang sudah terdaftar.
export function getAlbum(token, albumID) {
  return requestJson(`/albums/${albumID}`, { token });
}

// createAlbum mengirim judul dan deskripsi untuk membuat album baru.
export function createAlbum(token, body) {
  return requestJson("/albums", { method: "POST", token, body });
}

// updateAlbum mengirim hanya judul atau deskripsi yang diedit pengguna.
export function updateAlbum(token, albumID, body) {
  return requestJson(`/albums/${albumID}`, { method: "PATCH", token, body });
}

// deleteAlbum menghapus album dan seluruh objek foto melalui business service backend.
export function deleteAlbum(token, albumID) {
  return requestJson(`/albums/${albumID}`, { method: "DELETE", token });
}

// uploadAlbumPhoto memakai multipart form supaya file tidak diubah menjadi JSON.
export function uploadAlbumPhoto(token, albumID, file, notes) {
  const body = new FormData();
  body.append("file", file);
  body.append("notes", notes);
  return requestFormData(`/albums/${albumID}/photos`, { token, body });
}

// getAlbumPhoto meminta metadata dan URL presigned untuk satu foto.
export function getAlbumPhoto(token, albumID, photoID) {
  return requestJson(`/albums/${albumID}/photos/${photoID}`, { token });
}

// deleteAlbumPhoto menghapus foto di object storage dan metadata database.
export function deleteAlbumPhoto(token, albumID, photoID) {
  return requestJson(`/albums/${albumID}/photos/${photoID}`, { method: "DELETE", token });
}
