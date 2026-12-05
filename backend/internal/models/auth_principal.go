package models

// AuthPrincipal merepresentasikan data auth identitas user.
type AuthPrincipal struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Role      Role   `json:"role"`
	SessionID string `json:"-"`
}
