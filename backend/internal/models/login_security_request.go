package models

// UpdateLoginSecurityPolicyRequest merepresentasikan data update login security kebijakan request.
type UpdateLoginSecurityPolicyRequest struct {
	MaxFailedAttempts    *int `json:"max_failed_attempts" example:"3"`
	FailureWindowMinutes *int `json:"failure_window_minutes" example:"1"`
	LockDurationMinutes  *int `json:"lock_duration_minutes" example:"5"`
}
