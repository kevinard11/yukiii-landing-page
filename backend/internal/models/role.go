package models

type Role struct {
	RoleID          int16  `json:"-"`
	RoleName        string `json:"role_name"`
	RoleDescription string `json:"role_description"`
}
