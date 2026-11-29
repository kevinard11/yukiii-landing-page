// notificationService menyimpan detail endpoint notifikasi agar komponen hanya mengelola interaksi UI.
import { requestJson } from "./apiClient.js";

// listNotifications mengambil daftar notifikasi dengan filter dan pagination backend.
export function listNotifications({ unreadOnly = false, limit = 20, offset = 0 } = {}) {
  const query = new URLSearchParams({
    unread_only: String(unreadOnly),
    limit: String(limit),
    offset: String(offset),
  });
  return requestJson(`/notifications?${query.toString()}`);
}

// markNotificationRead mengubah status baca satu notifikasi milik user yang sedang login.
export function markNotificationRead(notificationID) {
  return requestJson(`/notifications/${notificationID}/read`, { method: "PATCH" });
}
