// auditLogService membungkus endpoint admin-only untuk membaca aktivitas penting.
import { requestJson } from "./apiClient.js";

// listAuditLogs meneruskan filter dan pagination tanpa mengirim informasi sensitif.
export function listAuditLogs(filters = {}) {
  const params = new URLSearchParams({ limit: String(filters.limit || 50), offset: String(filters.offset || 0) });
  if (filters.actor) params.set("actor", filters.actor);
  if (filters.ip) params.set("ip", filters.ip);
  if (filters.action) params.set("action", filters.action);
  if (filters.status) params.set("status", String(filters.status));
  if (filters.from) params.set("from", filters.from);
  if (filters.to) params.set("to", filters.to);
  return requestJson("/audit-logs?" + params.toString());
}
