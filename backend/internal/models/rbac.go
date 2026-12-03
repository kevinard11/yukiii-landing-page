package models

// RolePermissionInput mendeskripsikan izin dan cakupan yang dipilih administrator.
type RolePermissionInput struct {
	Feature       string  `json:"feature"`
	Action        string  `json:"action"`
	Scope         string  `json:"scope"`
	TargetRoleIDs []int16 `json:"target_role_ids"`
}

// RoleAccess menampilkan role bersama semua izin yang dimilikinya.
type RoleAccess struct {
	RoleID          int16        `json:"role_id"`
	RoleName        string       `json:"role_name"`
	RoleDescription string       `json:"role_description"`
	Permissions     []Permission `json:"permissions"`
}

// SaveRoleRequest memuat metadata dan daftar izin yang menggantikan kebijakan role.
type SaveRoleRequest struct {
	Name        string                `json:"role_name"`
	Description string                `json:"role_description"`
	Permissions []RolePermissionInput `json:"permissions"`
}

type AssignRoleRequest struct {
	RoleID int16 `json:"role_id"`
}

// RoleAssignee memuat data minimum untuk memilih pengguna di panel RBAC.
type RoleAssignee struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	RoleName string `json:"role_name"`
}
