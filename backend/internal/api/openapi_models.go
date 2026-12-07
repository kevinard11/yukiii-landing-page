package api

import "example.com/starter/backend/internal/models"

// ErrorResponse is the standard error response returned by the API.
type ErrorResponse struct {
	Error string `json:"error" example:"Body JSON tidak valid"`
}

// HealthResponse describes API availability.
type HealthResponse struct {
	Status  string `json:"status" example:"ok"`
	Message string `json:"message" example:"Backend Go berjalan"`
}

// MessageResponse is a simple informational response.
type MessageResponse struct {
	Message string `json:"message" example:"Operasi berhasil"`
}

// LoginRequest accepts exactly one identity field and a password.
type LoginRequest struct {
	Identifier string `json:"identifier,omitempty" example:"kevin"`
	Username   string `json:"username,omitempty" example:"kevin"`
	Email      string `json:"email,omitempty" example:"kevin@example.com"`
	Password   string `json:"password" example:"StrongPass1!"`
}

// LoginResponse contains the authenticated account; the JWT is set in an HttpOnly cookie.
type LoginResponse struct {
	User models.User `json:"user"`
}

// CreateUserRequest is used by signup and the admin-only user creation API.
type CreateUserRequest struct {
	Username string          `json:"username" example:"kevin"`
	Email    string          `json:"email" example:"kevin@example.com"`
	Password string          `json:"password" example:"StrongPass1!"`
	Role     string          `json:"role,omitempty" example:"user"`
	Profile  *models.Profile `json:"profile"`
}

// UpdateUserRequest contains optional account fields. Changing your own password requires current_password.
type UpdateUserRequest struct {
	Username        *string              `json:"username,omitempty" example:"kevin-new"`
	Email           *string              `json:"email,omitempty" example:"kevin-new@example.com"`
	Password        *string              `json:"password,omitempty" example:"StrongPass1!"`
	CurrentPassword string               `json:"current_password,omitempty" example:"CurrentPass1!"`
	Profile         *models.ProfilePatch `json:"profile,omitempty"`
}

// ChangePasswordRequest changes the authenticated user's password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" example:"CurrentPass1!"`
	NewPassword     string `json:"new_password" example:"NewStrongPass1!"`
}

// RequestPasswordResetRequest asks the API to send a reset link if the email exists.
type RequestPasswordResetRequest struct {
	Email string `json:"email" example:"kevin@example.com"`
}

// ConfirmPasswordResetRequest consumes a one-time reset token.
type ConfirmPasswordResetRequest struct {
	Token       string `json:"token" example:"random-one-time-token"`
	NewPassword string `json:"new_password" example:"NewStrongPass1!"`
}
