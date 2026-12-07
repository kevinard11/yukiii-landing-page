import { requestJson } from "./apiClient.js";

export const listRoles = () => requestJson("/api/rbac/roles");
export const listRoleAssignees = () => requestJson("/api/rbac/users");
export const listPermissions = () => requestJson("/api/rbac/permissions");
export const saveRole = ({ role_id, ...body }) => requestJson(
  role_id ? `/api/rbac/roles/${role_id}` : "/api/rbac/roles",
  { method: role_id ? "PATCH" : "POST", body },
);
export const deleteRole = (id) => requestJson(`/api/rbac/roles/${id}`, { method: "DELETE" });
export const assignRole = (id, roleID) => requestJson(`/api/rbac/users/${id}/role`, {
  method: "PATCH", body: { role_id: roleID },
});

export const listTOTPUsers = () => requestJson("/api/rbac/totp");
export const setUserTOTP = (id, required) => requestJson(`/api/rbac/users/${id}/totp`, {
  method: "PATCH", body: { required },
});
