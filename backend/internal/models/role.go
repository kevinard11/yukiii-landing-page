package models

type Role struct {
	RoleID          int16  `json:"-"`
	RoleName        string `json:"-"`
	RoleDescription string `json:"role_description"`
}
