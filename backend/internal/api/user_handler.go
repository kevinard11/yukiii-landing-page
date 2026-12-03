package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"example.com/starter/backend/internal/audit"
	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// userService menetapkan operasi business yang digunakan handler HTTP.
type userService interface {
	GetAllUser(ctx context.Context) ([]models.User, error)
	GetUserByIdentifier(ctx context.Context, identifier string) (models.User, error)
	CreateUser(ctx context.Context, input business.CreateUserInput, role string) (models.User, error)
	UpdateUser(ctx context.Context, userID int64, input business.UpdateUserInput) (models.User, error)
}

// UserHandler menerima request HTTP dan meneruskannya ke business service terkait.
type UserHandler struct {
	users userService
}

// NewUserHandler membuat user handler dan menyiapkan dependency yang dibutuhkan.
func NewUserHandler(users userService) *UserHandler {
	return &UserHandler{users: users}
}

// GetAllUser returns every user with its profile.
// @Summary List users
// @Description Returns all user accounts and their profile information for the built-in administrator.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.User
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// GetAllUser Mengambil daftar user beserta data profil dan role.
// @Router /user [get]
func (h *UserHandler) GetAllUser(w http.ResponseWriter, r *http.Request) {
	// Daftar lengkap memuat profil dan email; pengelola role memakai endpoint ringkas /api/rbac/users.
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	if principal.Role.RoleName != "admin" {
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Daftar profil hanya tersedia untuk admin"})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()

	users, err := h.users.GetAllUser(ctx)
	if err != nil {
		log.Printf("Gagal mengambil user: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil data user"})
		return
	}
	writeJSON(w, http.StatusOK, users)
}

// GetUser returns one user by numeric ID or username.
// @Summary Get user details
// @Description Users can read their own profile by ID or username. The built-in administrator can read other profiles.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param identifier path string true "User ID or username" example(1)
// @Success 200 {object} models.User
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /user/{identifier} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()

	user, err := h.users.GetUserByIdentifier(ctx, r.PathValue("identifier"))
	if err != nil {
		writeUserServiceError(w, "Gagal mengambil user", err)
		return
	}
	// Profil personal tetap bisa dibuka. ID profil orang lain tidak memberi akses lintas pengguna.
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	if principal.UserID != user.UserID && principal.Role.RoleName != "admin" {
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Pengguna tidak ditemukan"})
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// Signup creates a user account with the default user role.
// @Summary Sign up
// @Description Public endpoint to create a user account and profile. Password must have at least 8 characters, lowercase, uppercase, a number, and a symbol.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body CreateUserRequest true "New account and profile"
// @Success 201 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /signup [post]
func (h *UserHandler) Signup(w http.ResponseWriter, r *http.Request) {
	h.createUser(w, r, "user")
}

// CreateUserAsAdmin creates a user account after admin authorization.
// @Summary Create user (admin)
// @Description Creates a user and profile. Only an authenticated admin may use this route; role defaults to user.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateUserRequest true "New account and profile"
// @Success 201 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /user [post]
func (h *UserHandler) CreateUserAsAdmin(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.Role.RoleName != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya admin yang dapat membuat user melalui endpoint ini"})
		return
	}

	h.createUser(w, r, "")
}

// createUser Membuat user dan profil melalui business service lalu menulis response.
func (h *UserHandler) createUser(w http.ResponseWriter, r *http.Request, forcedRole string) {
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()

	var request struct {
		Username string          `json:"username"`
		Email    string          `json:"email"`
		Password string          `json:"password"`
		Role     string          `json:"role"`
		Profile  *models.Profile `json:"profile"`
	}
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body JSON tidak valid"})
		return
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body harus berisi satu objek JSON"})
		return
	}
	if request.Profile == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "profile wajib diisi"})
		return
	}
	// Signup mencatat username yang dicoba; field password dan profile tidak diteruskan ke audit.
	if forcedRole == "user" {
		audit.SetLoginIdentifier(r.Context(), request.Username)
	}

	role := forcedRole
	if role == "" {
		role = request.Role
		if role == "" {
			role = "user"
		}
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()

	user, err := h.users.CreateUser(ctx, business.CreateUserInput{
		Username: request.Username,
		Email:    request.Email,
		Password: request.Password,
		Profile:  *request.Profile,
	}, role)
	if err != nil {
		writeUserServiceError(w, "Gagal membuat user", err)
		return
	}
	if forcedRole == "user" {
		audit.SetAuthenticatedActor(r.Context(), user.UserID, user.Username)
	}
	writeJSON(w, http.StatusCreated, user)
}

// UpdateUser changes username, email, or password for the account owner or an admin.
// @Summary Update user
// @Description Fields are optional. Updating your own password requires current_password. Admins can update another user's password without the current password.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param identifier path string true "User ID or username" example(1)
// @Param request body UpdateUserRequest true "Fields to update"
// @Success 200 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /user/{identifier} [patch]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()

	user, err := h.users.GetUserByIdentifier(ctx, r.PathValue("identifier"))
	if err != nil {
		writeUserServiceError(w, "Gagal mencari user", err)
		return
	}
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || (principal.Role.RoleName != "admin" && principal.UserID != user.UserID) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Tidak memiliki akses untuk mengubah user ini"})
		return
	}

	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()
	var request struct {
		Username        *string `json:"username"`
		Email           *string `json:"email"`
		Password        *string `json:"password"`
		CurrentPassword string  `json:"current_password"`
	}
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body JSON tidak valid"})
		return
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body harus berisi satu objek JSON"})
		return
	}

	updated, err := h.users.UpdateUser(ctx, user.UserID, business.UpdateUserInput{
		Username:        request.Username,
		Email:           request.Email,
		Password:        request.Password,
		CurrentPassword: request.CurrentPassword,
		AdminOverride:   principal.Role.RoleName == "admin" && principal.UserID != user.UserID,
	})
	if err != nil {
		writeUserServiceError(w, "Gagal mengubah user", err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// writeUserServiceError menulis user service error pada lapisan HTTP API.
func writeUserServiceError(w http.ResponseWriter, message string, err error) {
	switch {
	case errors.Is(err, models.ErrUserNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "User tidak ditemukan"})
	case errors.Is(err, models.ErrUserAlreadyExists):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Username atau email sudah digunakan"})
	case errors.Is(err, business.ErrInvalidUserInput):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Data user tidak valid; email harus valid dan password wajib diisi bersama current_password saat mengganti password"})
	case errors.Is(err, business.ErrWeakPassword):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password minimal 8 karakter dan harus memiliki huruf kecil, huruf besar, angka, serta simbol"})
	case errors.Is(err, business.ErrPasswordTooLong):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password maksimal 72 byte"})
	case errors.Is(err, business.ErrInvalidCredentials):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Password sekarang salah"})
	default:
		log.Printf("%s: %v", message, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": message})
	}
}

// writeJSON menulis json pada lapisan HTTP API.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("Gagal menulis JSON response: %v", err)
	}
}
