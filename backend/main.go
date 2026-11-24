// @title KevInside API
// @version 1.0
// @description REST API for the KevInside application. Passwords must contain at least 8 characters with lowercase, uppercase, a number, and a symbol.
// @BasePath /
// @host localhost:8080
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter the JWT token; the Swagger UI automatically adds the Bearer prefix. You may also enter the full Bearer token.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/starter/backend/internal/api"
	"example.com/starter/backend/internal/apidocs"
	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/database"
	"example.com/starter/backend/internal/email"
	"example.com/starter/backend/internal/logging"
	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/repository"
	"example.com/starter/backend/internal/storage"
	minioStorage "example.com/starter/backend/internal/storage/minio"
)

func main() {
	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := database.NewPostgresPool(startupCtx)
	if err != nil {
		log.Fatalf("Gagal terhubung ke PostgreSQL: %v", err)
	}
	defer dbPool.Close()

	var albumObjectStore storage.ObjectStore
	minioConfig, minioEnabled, err := minioStorage.ConfigFromEnv()
	if err != nil {
		log.Printf("Konfigurasi MinIO tidak valid; backend tetap berjalan, API album/foto tidak tersedia: %v", err)
	} else if minioEnabled {
		minioClient, err := minioStorage.New(minioConfig)
		if err != nil {
			log.Printf("Gagal membuat client MinIO; backend tetap berjalan, API album/foto tidak tersedia: %v", err)
		} else {
			albumObjectStore = minioClient
			minioCtx, minioCancel := context.WithTimeout(startupCtx, 5*time.Second)
			if err := minioClient.CheckBucket(minioCtx); err != nil {
				log.Printf("MinIO belum tersedia; backend tetap berjalan, operasi album/foto akan gagal sementara: %v", err)
			} else {
				log.Printf("Koneksi MinIO siap; bucket %q tersedia", minioClient.Bucket())
			}
			minioCancel()
		}
	} else {
		log.Println("MINIO_ENDPOINT belum diatur; pemeriksaan MinIO dilewati")
	}

	userRepository := repository.NewUserRepository(dbPool)
	userService := business.NewUserService(userRepository)
	userHandler := api.NewUserHandler(userService)
	albumRepository := repository.NewAlbumRepository(dbPool)
	albumService := business.NewAlbumService(albumRepository, albumObjectStore)
	albumHandler := api.NewAlbumHandler(albumService)
	photoHandler := api.NewPhotoHandler(albumService)
	todoRepository := repository.NewTodoRepository(dbPool)
	todoService := business.NewTodoService(todoRepository)
	todoHandler := api.NewTodoHandler(todoService)
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(strings.TrimSpace(jwtSecret)) < 32 {
		log.Fatal("JWT_SECRET harus diisi dengan minimal 32 karakter")
	}
	var developmentPrincipal models.AuthPrincipal
	adminUser, err := userRepository.GetUserByUsername(startupCtx, "admin")
	if err != nil {
		log.Printf("Token development tidak tersedia: user admin tidak dapat dimuat: %v", err)
	} else if !adminUser.IsActive || adminUser.Role.RoleName != "admin" {
		log.Println("Token development tidak tersedia: user admin tidak aktif atau tidak memiliki role admin")
	} else {
		developmentPrincipal = models.AuthPrincipal{
			UserID:   adminUser.UserID,
			Username: adminUser.Username,
			Role:     adminUser.Role,
		}
	}
	authService := business.NewAuthService(userRepository, jwtSecret)
	authTokenService := business.NewAuthTokenService(jwtSecret, developmentPrincipal)
	authHandler := api.NewAuthHandler(authService)
	passwordResetURL := os.Getenv("PASSWORD_RESET_URL")
	if passwordResetURL == "" {
		passwordResetURL = "http://localhost:5173/reset-password"
	}
	passwordService := business.NewPasswordService(userRepository, email.NewSMTPMailerFromEnv(), passwordResetURL)
	passwordHandler := api.NewPasswordHandler(passwordService)

	apiMux := http.NewServeMux()

	apiMux.HandleFunc("GET /api/health", api.Health)
	apiMux.HandleFunc("GET /user", userHandler.GetAllUser)
	apiMux.HandleFunc("POST /albums", albumHandler.CreateAlbum)
	apiMux.HandleFunc("GET /albums", albumHandler.GetAlbums)
	apiMux.HandleFunc("GET /albums/{album_id}", albumHandler.GetAlbum)
	apiMux.HandleFunc("PATCH /albums/{album_id}", albumHandler.UpdateAlbum)
	apiMux.HandleFunc("DELETE /albums/{album_id}", albumHandler.DeleteAlbum)
	apiMux.HandleFunc("POST /albums/{album_id}/photos", photoHandler.UploadPhoto)
	apiMux.HandleFunc("GET /albums/{album_id}/photos/{photo_id}", photoHandler.GetPhoto)
	apiMux.HandleFunc("DELETE /albums/{album_id}/photos/{photo_id}", photoHandler.DeletePhoto)
	apiMux.HandleFunc("POST /todos", todoHandler.CreateTodo)
	apiMux.HandleFunc("GET /todos", todoHandler.ListTodos)
	apiMux.HandleFunc("GET /todos/{todo_id}", todoHandler.GetTodo)
	apiMux.HandleFunc("PATCH /todos/{todo_id}", todoHandler.UpdateTodo)
	apiMux.HandleFunc("DELETE /todos/{todo_id}", todoHandler.DeleteTodo)
	apiMux.HandleFunc("GET /user/{identifier}", userHandler.GetUser)
	apiMux.HandleFunc("POST /user", userHandler.CreateUserAsAdmin)
	apiMux.HandleFunc("PATCH /user/{identifier}", userHandler.UpdateUser)
	apiMux.HandleFunc("POST /signup", userHandler.Signup)
	apiMux.HandleFunc("POST /login", authHandler.Login)
	apiMux.HandleFunc("PATCH /password/change", passwordHandler.ChangePassword)
	apiMux.HandleFunc("POST /reset-password", passwordHandler.RequestReset)
	apiMux.HandleFunc("PATCH /reset-password", passwordHandler.ConfirmReset)

	rootMux := http.NewServeMux()
	rootMux.Handle("/", api.RequireAuth(authTokenService, apiMux))
	apidocs.Register(rootMux)
	requestLogger, err := logging.NewRequestLogger(logging.Config{
		ApplicationName: "kevinside-api",
		TrustedProxies:  os.Getenv("TRUSTED_PROXIES"),
		BufferSize:      50,
	}, os.Stdout)
	if err != nil {
		log.Fatalf("Konfigurasi request logger tidak valid: %v", err)
	}

	log.Println("Backend berjalan di http://localhost:8080")
	server := &http.Server{
		Addr:              ":8080",
		Handler:           requestLogger.Middleware(withCORS(rootMux)),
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
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
