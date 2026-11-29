// albumService mengumpulkan pemanggilan API Album agar komponen fokus pada state dan tampilan.
import { requestFormData, requestJson } from "./apiClient.js";

// listAlbums mengambil album milik user aktif dari backend.
export function listAlbums() {
  return requestJson("/albums");
}

// getAlbum mengambil detail satu album beserta metadata foto yang sudah terdaftar.
export function getAlbum(albumID) {
  return requestJson(`/albums/${albumID}`);
}

// createAlbum mengirim judul dan deskripsi untuk membuat album baru.
export function createAlbum(body) {
  return requestJson("/albums", { method: "POST", body });
}

// updateAlbum mengirim hanya judul atau deskripsi yang diedit pengguna.
export function updateAlbum(albumID, body) {
  return requestJson(`/albums/${albumID}`, { method: "PATCH", body });
}

// deleteAlbum menghapus album dan seluruh objek foto melalui business service backend.
export function deleteAlbum(albumID) {
  return requestJson(`/albums/${albumID}`, { method: "DELETE" });
}

// uploadAlbumPhoto memakai multipart form supaya file tidak diubah menjadi JSON.
export function uploadAlbumPhoto(albumID, file, notes) {
  const body = new FormData();
  body.append("file", file);
  body.append("notes", notes);
  return requestFormData(`/albums/${albumID}/photos`, { body });
}

// getAlbumPhoto meminta metadata dan URL presigned untuk satu foto.
export function getAlbumPhoto(albumID, photoID) {
  return requestJson(`/albums/${albumID}/photos/${photoID}`);
}

// deleteAlbumPhoto menghapus foto di object storage dan metadata database.
export function deleteAlbumPhoto(albumID, photoID) {
  return requestJson(`/albums/${albumID}/photos/${photoID}`, { method: "DELETE" });
}
