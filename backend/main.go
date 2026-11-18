package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/starter/backend/internal/api"
	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/database"
	"example.com/starter/backend/internal/email"
	"example.com/starter/backend/internal/repository"
)

func main() {
	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := database.NewPostgresPool(startupCtx)
	if err != nil {
		log.Fatalf("Gagal terhubung ke PostgreSQL: %v", err)
	}
	defer dbPool.Close()

	userRepository := repository.NewUserRepository(dbPool)
	userService := business.NewUserService(userRepository)
	userHandler := api.NewUserHandler(userService)
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(strings.TrimSpace(jwtSecret)) < 32 {
		log.Fatal("JWT_SECRET harus diisi dengan minimal 32 karakter")
	}
	authService := business.NewAuthService(userRepository, jwtSecret)
	authTokenService := business.NewAuthTokenService(jwtSecret)
	authHandler := api.NewAuthHandler(authService)
	passwordResetURL := os.Getenv("PASSWORD_RESET_URL")
	if passwordResetURL == "" {
		passwordResetURL = "http://localhost:5173/reset-password"
	}
	passwordService := business.NewPasswordService(userRepository, email.NewSMTPMailerFromEnv(), passwordResetURL)
	passwordHandler := api.NewPasswordHandler(passwordService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"message": "Backend Go berjalan",
		})
	})
	mux.HandleFunc("GET /user", userHandler.GetAllUser)
	mux.HandleFunc("GET /user/{identifier}", userHandler.GetUser)
	mux.HandleFunc("POST /user", userHandler.CreateUserAsAdmin)
	mux.HandleFunc("PATCH /user/{identifier}", userHandler.UpdateUser)
	mux.HandleFunc("POST /signup", userHandler.Signup)
	mux.HandleFunc("POST /login", authHandler.Login)
	mux.HandleFunc("PATCH /password/change", passwordHandler.ChangePassword)
	mux.HandleFunc("POST /reset-password", passwordHandler.RequestReset)
	mux.HandleFunc("PATCH /reset-password", passwordHandler.ConfirmReset)

	log.Println("Backend berjalan di http://localhost:8080")
	server := &http.Server{
		Addr:              ":8080",
		Handler:           withCORS(api.RequireAuth(authTokenService, mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == "http://localhost:5173" {
			w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
