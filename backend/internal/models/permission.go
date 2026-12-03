package models

// Permission menjelaskan sebuah aksi fitur dan cakupan data yang diizinkan.
type Permission struct {
	Feature       string  `json:"feature"`
	Action        string  `json:"action"`
	Scope         string  `json:"scope"`
	TargetRoleIDs []int16 `json:"target_role_ids"`
}
