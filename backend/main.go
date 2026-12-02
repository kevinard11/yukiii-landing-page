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
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/api"
	"example.com/starter/backend/internal/apidocs"
	"example.com/starter/backend/internal/audit"
	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/database"
	"example.com/starter/backend/internal/email"
	"example.com/starter/backend/internal/logging"
	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/repository"
	"example.com/starter/backend/internal/storage"
	minioStorage "example.com/starter/backend/internal/storage/minio"
)

// main merangkai konfigurasi, dependency, route, middleware, dan server HTTP backend.
func main() {
	authCookieConfig, err := api.AuthCookieConfigFromEnv(os.Getenv("APP_ENV"))
	if err != nil {
		log.Fatalf("Konfigurasi cookie autentikasi tidak valid: %v", err)
	}

	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()

	dbPool, err := database.NewPostgresPool(startupCtx)
	if err != nil {
		log.Fatalf("Gagal terhubung ke PostgreSQL: %v", err)
	}
	// Lepaskan seluruh koneksi database saat server berhenti.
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
	serviceHealth := business.NewServiceHealthService(map[string]business.HealthCheckFunc{
		"minio": func(ctx context.Context) error {
			if albumObjectStore == nil {
				return errors.New("MinIO client belum tersedia")
			}
			return albumObjectStore.CheckBucket(ctx)
		},
		"wazuh": wazuhHealthCheck(),
	})
	serviceHealthHandler := api.NewServiceHealthHandler(serviceHealth)
	userService := business.NewUserService(userRepository)
	userHandler := api.NewUserHandler(userService)
	loginSecurityRepository := repository.NewLoginSecurityRepository(dbPool)
	loginSecurityService := business.NewLoginSecurityService(loginSecurityRepository)
	loginSecurityHandler := api.NewLoginSecurityHandler(loginSecurityService)
	notificationRepository := repository.NewNotificationRepository(dbPool)
	notificationService := business.NewNotificationService(notificationRepository)
	notificationHandler := api.NewNotificationHandler(notificationService)
	albumRepository := repository.NewAlbumRepository(dbPool)
	albumService := business.NewAlbumService(albumRepository, albumObjectStore)
	albumHandler := api.NewAlbumHandler(albumService)
	photoHandler := api.NewPhotoHandler(albumService)
	todoRepository := repository.NewTodoRepository(dbPool)
	todoService := business.NewTodoService(todoRepository)
	todoHandler := api.NewTodoHandler(todoService)
	pageRepository := repository.NewPageRepository(dbPool)
	pageService := business.NewPageService(pageRepository, albumObjectStore)
	pageHandler := api.NewPageHandler(pageService)
	trashSearchRepository := repository.NewTrashSearchRepository(dbPool)
	trashSearchService := business.NewTrashSearchService(trashSearchRepository)
	trashSearchHandler := api.NewTrashSearchHandler(trashSearchService)
	// Snippet service menggabungkan akses private/shared, favorit personal, dan soft delete.
	snippetRepository := repository.NewSnippetRepository(dbPool)
	snippetService := business.NewSnippetService(snippetRepository)
	snippetHandler := api.NewSnippetHandler(snippetService)
	// Audit log menyimpan metadata request untuk ditampilkan kepada admin.
	auditLogRepository := repository.NewAuditLogRepository(dbPool)
	auditLogService := business.NewAuditLogService(auditLogRepository)
	auditLogHandler := api.NewAuditLogHandler(auditLogService)
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(strings.TrimSpace(jwtSecret)) < 32 {
		log.Fatal("JWT_SECRET harus diisi dengan minimal 32 karakter")
	}
	devTokensEnabled, err := developmentTokensEnabled()
	if err != nil {
		log.Fatalf("Konfigurasi DEV_TOKENS_ENABLED tidak valid: %v", err)
	}
	developmentPrincipals := make(map[string]models.AuthPrincipal)
	if devTokensEnabled {
		developmentUsers := []struct {
			token        string
			username     string
			expectedRole string
		}{
			{token: business.DevelopmentAdminToken, username: "admin", expectedRole: "admin"},
			{token: business.DevelopmentAinayaToken, username: "ainaya", expectedRole: "user"},
		}
		for _, developmentUser := range developmentUsers {
			user, err := userRepository.GetUserByUsername(startupCtx, developmentUser.username)
			if err != nil {
				log.Printf("Token development %s tidak tersedia: user tidak dapat dimuat: %v", developmentUser.username, err)
				continue
			}
			if !user.IsActive || user.Role.RoleName != developmentUser.expectedRole {
				log.Printf("Token development %s tidak tersedia: user tidak aktif atau rolenya bukan %s", developmentUser.username, developmentUser.expectedRole)
				continue
			}
			developmentPrincipals[developmentUser.token] = models.AuthPrincipal{UserID: user.UserID, Username: user.Username, Role: user.Role}
		}
	} else {
		log.Println("Token development dinonaktifkan melalui konfigurasi")
	}
	authService := business.NewAuthService(userRepository, loginSecurityRepository, jwtSecret)
	authTokenService := business.NewAuthTokenService(jwtSecret, devTokensEnabled, developmentPrincipals)
	authHandler := api.NewAuthHandler(authService, authCookieConfig)
	authSessionHandler := api.NewAuthSessionHandler(authCookieConfig)
	passwordResetURL := os.Getenv("PASSWORD_RESET_URL")
	if passwordResetURL == "" {
		passwordResetURL = "http://localhost:5173/reset-password"
	}
	passwordService := business.NewPasswordService(userRepository, email.NewSMTPMailerFromEnv(), passwordResetURL)
	passwordHandler := api.NewPasswordHandler(passwordService)

	apiMux := http.NewServeMux()

	apiMux.HandleFunc("GET /api/health", api.Health)
	apiMux.HandleFunc("GET /api/health/minio", serviceHealthHandler.MinIO)
	apiMux.HandleFunc("GET /api/health/wazuh", serviceHealthHandler.Wazuh)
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
	apiMux.HandleFunc("GET /trash/todos", trashSearchHandler.ListDeletedTodos)
	apiMux.HandleFunc("POST /trash/todos/{todo_id}/restore", trashSearchHandler.RestoreTodo)
	apiMux.HandleFunc("GET /trash/pages", trashSearchHandler.ListDeletedPages)
	apiMux.HandleFunc("POST /trash/pages/{page_id}/restore", trashSearchHandler.RestorePage)
	apiMux.HandleFunc("GET /search", trashSearchHandler.Search)
	// Semua route snippet tetap berada di middleware autentikasi global.
	apiMux.HandleFunc("GET /snippet-languages", snippetHandler.ListLanguages)
	apiMux.HandleFunc("POST /snippet-languages", snippetHandler.CreateLanguage)
	apiMux.HandleFunc("GET /snippets", snippetHandler.List)
	apiMux.HandleFunc("POST /snippets", snippetHandler.Create)
	apiMux.HandleFunc("GET /snippets/{snippet_id}", snippetHandler.Get)
	apiMux.HandleFunc("PATCH /snippets/{snippet_id}", snippetHandler.Update)
	apiMux.HandleFunc("DELETE /snippets/{snippet_id}", snippetHandler.Delete)
	apiMux.HandleFunc("PUT /snippets/{snippet_id}/favorite", snippetHandler.SetFavorite)
	apiMux.HandleFunc("DELETE /snippets/{snippet_id}/favorite", snippetHandler.RemoveFavorite)
	apiMux.HandleFunc("GET /trash/snippets", snippetHandler.ListTrash)
	apiMux.HandleFunc("POST /trash/snippets/{snippet_id}/restore", snippetHandler.Restore)
	apiMux.HandleFunc("POST /pages", pageHandler.CreatePage)
	apiMux.HandleFunc("GET /pages", pageHandler.ListPages)
	apiMux.HandleFunc("PUT /pages/{page_id}/favorite", pageHandler.SetFavorite)
	apiMux.HandleFunc("DELETE /pages/{page_id}/favorite", pageHandler.RemoveFavorite)
	apiMux.HandleFunc("GET /pages/{page_id}", pageHandler.GetPage)
	apiMux.HandleFunc("PATCH /pages/{page_id}", pageHandler.UpdatePage)
	apiMux.HandleFunc("DELETE /pages/{page_id}", pageHandler.DeletePage)
	apiMux.HandleFunc("POST /pages/{page_id}/images", pageHandler.UploadPageImage)
	apiMux.HandleFunc("GET /pages/{page_id}/images/{image_id}", pageHandler.GetPageImage)
	apiMux.HandleFunc("DELETE /pages/{page_id}/images/{image_id}", pageHandler.DeletePageImage)
	apiMux.HandleFunc("GET /user/{identifier}", userHandler.GetUser)
	apiMux.HandleFunc("POST /user", userHandler.CreateUserAsAdmin)
	apiMux.HandleFunc("PATCH /user/{identifier}", userHandler.UpdateUser)
	apiMux.HandleFunc("POST /signup", userHandler.Signup)
	apiMux.HandleFunc("POST /login", authHandler.Login)
	apiMux.HandleFunc("GET /session", authSessionHandler.Session)
	apiMux.HandleFunc("POST /logout", authSessionHandler.Logout)
	apiMux.HandleFunc("PATCH /password/change", passwordHandler.ChangePassword)
	apiMux.HandleFunc("POST /reset-password", passwordHandler.RequestReset)
	apiMux.HandleFunc("PATCH /reset-password", passwordHandler.ConfirmReset)
	apiMux.HandleFunc("GET /admin/login-security/config", loginSecurityHandler.GetPolicy)
	apiMux.HandleFunc("PATCH /admin/login-security/config", loginSecurityHandler.UpdatePolicy)
	apiMux.HandleFunc("GET /admin/login-security/locked-users", loginSecurityHandler.ListLockedAccounts)
	apiMux.HandleFunc("POST /admin/login-security/users/{user_id}/unlock", loginSecurityHandler.UnlockAccount)
	apiMux.HandleFunc("GET /notifications", notificationHandler.ListNotifications)
	apiMux.HandleFunc("PATCH /notifications/{notification_id}/read", notificationHandler.MarkNotificationRead)
	apiMux.HandleFunc("GET /audit-logs", auditLogHandler.List)

	rootMux := http.NewServeMux()
	apidocs.Register(rootMux)
	wazuhSink := wazuhLogSink()
	if closer, ok := wazuhSink.(interface{ Close() }); ok {
		// Tutup server HTTP setelah proses shutdown selesai.
		defer closer.Close()
	}
	requestLogger, err := logging.NewRequestLogger(logging.Config{
		ApplicationName:  "kevinside-api",
		TrustedProxies:   os.Getenv("TRUSTED_PROXIES"),
		GatewayTokenFile: os.Getenv("AUDIT_PROXY_TOKEN_FILE"),
		BufferSize:       50,
	}, os.Stdout, wazuhSink)
	if err != nil {
		log.Fatalf("Konfigurasi request logger tidak valid: %v", err)
	}
	// Audit mengelilingi autentikasi agar principal tersedia dan mencatat status akhir response.
	rootMux.Handle("/", audit.Middleware(auditLogService, requestLogger.ClientIP)(api.RequireAuth(authTokenService, authCookieConfig, apiMux)))

	log.Println("Backend berjalan di http://localhost:8080")
	server := &http.Server{
		Addr:              ":8080",
		Handler:           requestLogger.Middleware(withCORS(rootMux, authCookieConfig.AllowedOrigins)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// wazuhHealthCheck memilih probe HTTPS ketika Nginx digunakan.
func wazuhHealthCheck() business.HealthCheckFunc {
	if endpoint := strings.TrimSpace(os.Getenv("WAZUH_HEALTHCHECK_URL")); endpoint != "" {
		return business.HTTPSHealthCheck(endpoint)
	}
	address := strings.TrimSpace(os.Getenv("WAZUH_HEALTHCHECK_ADDRESS"))
	if address == "" {
		address = "wazuh-syslog:55000"
	}
	return business.TCPHealthCheck(address)
}

// wazuhLogSink Menggabungkan log lokal dengan sink Wazuh yang meneruskan log secara asynchronous.
func wazuhLogSink() logging.LogSink {
	enabledValue := strings.TrimSpace(os.Getenv("WAZUH_SYSLOG_ENABLED"))
	if enabledValue == "" {
		return nil
	}
	enabled, err := strconv.ParseBool(enabledValue)
	if err != nil || !enabled {
		if err != nil {
			log.Printf("Konfigurasi WAZUH_SYSLOG_ENABLED tidak valid; pengiriman ke Wazuh dinonaktifkan: %v", err)
		}
		return nil
	}
	queuePath := strings.TrimSpace(os.Getenv("WAZUH_SYSLOG_QUEUE_PATH"))
	if queuePath == "" {
		queuePath = "tmp/wazuh-syslog-queue.log"
	}
	syslogAddress := strings.TrimSpace(os.Getenv("WAZUH_SYSLOG_ADDRESS"))
	if syslogAddress == "" {
		syslogAddress = "wazuh-syslog:514"
	}
	sink, err := logging.NewWazuhSink(logging.WazuhSinkConfig{
		SyslogAddress: syslogAddress,
		Probe:         wazuhHealthCheck(),
		QueuePath:     queuePath,
	})
	if err != nil {
		log.Printf("Pengiriman log Wazuh tidak aktif; backend tetap berjalan: %v", err)
		return nil
	}
	log.Printf("Pengiriman log Wazuh aktif; antrean lokal: %s", queuePath)
	return sink
}

// developmentTokensEnabled Menentukan apakah token development aktif berdasarkan environment dan konfigurasi.
func developmentTokensEnabled() (bool, error) {
	configured := strings.TrimSpace(os.Getenv("DEV_TOKENS_ENABLED"))
	if configured == "" {
		return !strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production"), nil
	}
	enabled, err := strconv.ParseBool(configured)
	if err != nil {
		return false, err
	}
	return enabled, nil
}

// withCORS Menambahkan header CORS dan menjawab preflight request dari frontend.
func withCORS(next http.Handler, allowedOrigins []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimRight(strings.TrimSpace(r.Header.Get("Origin")), "/")
		if origin != "" && containsAllowedOrigin(allowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		} else if origin != "" && r.Method == http.MethodOptions {
			http.Error(w, "Origin request tidak diizinkan", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// containsAllowedOrigin accepts only configured public browser origins for credentialed CORS.
func containsAllowedOrigin(allowedOrigins []string, origin string) bool {
	for _, allowed := range allowedOrigins {
		if allowed == origin {
			return true
		}
	}
	return false
}
