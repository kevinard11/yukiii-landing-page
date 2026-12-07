package models

import "time"

// TOTPState hanya dipakai secara internal saat repository memegang lock akun.
type TOTPState struct {
	Required         bool
	AdminRequired    bool
	Revision         int64
	Ciphertext       []byte
	Confirmed        bool
	LastStep         int64
	RecoveryHashes   []string
	ChallengeHash    *string
	ChallengeExpires *time.Time
	Attempts         int
	AttemptStarted   *time.Time
}

type TOTPChallenge struct {
	Token     string `json:"challenge_token"`
	Setup     bool   `json:"setup_required"`
	QRCodePNG string `json:"qr_code_png,omitempty"`
	SetupKey  string `json:"setup_key,omitempty"`
}

type TOTPUser struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	RoleName string `json:"role_name"`
	TOTPStatus
}

type TOTPPolicyRequest struct {
	Required *bool `json:"required"`
}

type TOTPVerification struct {
	Token string `json:"challenge_token"`
	Code  string `json:"code"`
}

type TOTPLoginResponse struct {
	User          User     `json:"user"`
	RecoveryCodes []string `json:"recovery_codes,omitempty"`
}

type TOTPStatus struct {
	Required      bool `json:"required"`
	Enrolled      bool `json:"enrolled"`
	AdminRequired bool `json:"admin_required"`
}

type TOTPSelfRequest struct {
	Required        *bool  `json:"required"`
	CurrentPassword string `json:"current_password"`
	Code            string `json:"code,omitempty"`
}

type TOTPSelfResponse struct {
	Changed bool `json:"changed"`
}
