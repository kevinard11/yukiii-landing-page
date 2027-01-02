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
	"example.com/starter/backend/internal/documents"
	"example.com/starter/backend/internal/email"
	"example.com/starter/backend/internal/exams"
	"example.com/starter/backend/internal/logging"
	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/repository"
	"example.com/starter/backend/internal/resolutions"
	"example.com/starter/backend/internal/storage"
	minioStorage "example.com/starter/backend/internal/storage/minio"
	"example.com/starter/backend/internal/trips"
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
	// Izin selalu dibaca dari database agar perubahan role tidak menunggu token kedaluwarsa.
	permissionRepository := repository.NewPermissionRepository(dbPool)
	permissionService := business.NewPermissionService(permissionRepository)
	permissionHandler := api.NewPermissionHandler(permissionService)
	rbacHandler := api.NewRBACHandler(repository.NewRBACRepository(dbPool))
	serviceHealth := business.NewServiceHealthService(map[string]business.HealthCheckFunc{
		"minio": func(ctx context.Context) error {
			if albumObjectStore == nil {
				return errors.New("MinIO client belum tersedia")
			}
			return albumObjectStore.CheckBucket(ctx)
		},
		"wazuh": wazuhHealthCheck(),
		"traefik": business.TraefikHealthCheck(
			os.Getenv("TRAEFIK_HEALTHCHECK_URL"),
			os.Getenv("TRAEFIK_HEALTHCHECK_DIAL_ADDRESS"),
			os.Getenv("TRAEFIK_HEALTHCHECK_CA_FILE"),
		),
		"nginx": business.NginxHealthCheck(
			os.Getenv("NGINX_HEALTHCHECK_URL"),
			os.Getenv("NGINX_HEALTHCHECK_DIAL_ADDRESS"),
			strings.TrimSpace(os.Getenv("NGINX_HEALTHCHECK_CA_FILE")),
		),
		"minesweeper": business.HTTPHealthCheck(strings.TrimRight(os.Getenv("MINESWEEPER_URL"), "/")+"/api/health", false),
		"frontend":    business.HTTPHealthCheck(envOr("FRONTEND_HEALTHCHECK_URL", "http://localhost:5173/"), false),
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
	authCookieConfig.CSRFSecret = []byte(jwtSecret)
	sessionRepository := repository.NewAuthSessionRepository(dbPool)
	totpService, err := business.NewTOTPService(repository.NewTOTPRepository(dbPool),
		strings.TrimSpace(os.Getenv("TOTP_ENCRYPTION_KEY")), strings.TrimSpace(os.Getenv("TOTP_ISSUER")))
	if err != nil {
		log.Fatalf("Konfigurasi TOTP tidak valid: %v", err)
	}
	totpAdminHandler := api.NewTOTPAdminHandler(totpService)
	authService := business.NewAuthService(userRepository, loginSecurityRepository, jwtSecret, sessionRepository, totpService)
	authTokenService := business.NewAuthTokenService(jwtSecret, devTokensEnabled, developmentPrincipals)
	authHandler := api.NewAuthHandler(authService, authCookieConfig, requestLogger.ClientIP)
	authSessionHandler := api.NewAuthSessionHandler(authCookieConfig, sessionRepository, userRepository)
	passwordResetURL := os.Getenv("PASSWORD_RESET_URL")
	if passwordResetURL == "" {
		passwordResetURL = "http://localhost:5173/reset-password"
	}
	passwordService := business.NewPasswordService(userRepository, email.NewSMTPMailerFromEnv(), passwordResetURL)
	passwordHandler := api.NewPasswordHandler(passwordService)

	apiMux := http.NewServeMux()
	// Izin dipetakan dari pola yang terdaftar agar path mentah tidak mengubah aturan.
	register := func(pattern string, handler http.HandlerFunc) {
		apiMux.HandleFunc(pattern, api.RequireFeaturePermission(permissionService, permissionRepository, pattern, handler))
	}
	calendar := api.NewCalendarHandler(business.NewCalendarService(repository.NewCalendarRepository(dbPool), albumObjectStore))
	register("GET /api/calendar", calendar.Agenda)
	register("GET /api/dashboard/calendar", calendar.DashboardAgenda)
	register("GET /trash/calendar", calendar.ListTrash)
	register("POST /trash/calendar/{event_id}/restore", calendar.Restore)
	register("POST /api/calendar/events", calendar.Create)
	register("PUT /api/calendar/events/{event_id}", calendar.Update)
	register("DELETE /api/calendar/events/{event_id}", calendar.Delete)
	register("GET /api/calendar/events/{event_id}/attachments", calendar.Attachments)
	register("POST /api/calendar/events/{event_id}/attachments", calendar.Upload)
	register("GET /api/calendar/events/{event_id}/attachments/{attachment_id}", calendar.Access)
	register("DELETE /api/calendar/events/{event_id}/attachments/{attachment_id}", calendar.DeleteAttachment)
	register("GET /api/rbac/roles", rbacHandler.Roles)
	register("POST /api/rbac/roles", rbacHandler.Create)
	register("PATCH /api/rbac/roles/{role_id}", rbacHandler.Update)
	register("DELETE /api/rbac/roles/{role_id}", rbacHandler.Delete)
	register("GET /api/rbac/users", rbacHandler.Assignees)
	register("PATCH /api/rbac/users/{user_id}/role", rbacHandler.Assign)
	register("GET /api/rbac/permissions", rbacHandler.Permissions)
	register("GET /api/rbac/me", permissionHandler.Mine)
	register("GET /permissions/me", permissionHandler.Mine)

	register("GET /api/health", api.Health)
	register("GET /api/health/minio", serviceHealthHandler.MinIO)
	register("GET /api/health/wazuh", serviceHealthHandler.Wazuh)
	register("GET /api/health/minesweeper", serviceHealthHandler.Minesweeper)
	register("GET /api/health/frontend", serviceHealthHandler.Frontend)
	register("GET /api/health/nginx", serviceHealthHandler.Nginx)
	register("GET /api/health/traefik", serviceHealthHandler.Traefik)
	register("GET /api/dashboard/summary", api.NewDashboardHandler(repository.NewDashboardRepository(dbPool)).Summary)
	register("GET /user", userHandler.GetAllUser)
	register("POST /albums", albumHandler.CreateAlbum)
	register("GET /albums", albumHandler.GetAlbums)
	register("GET /albums/{album_id}", albumHandler.GetAlbum)
	register("PATCH /albums/{album_id}", albumHandler.UpdateAlbum)
	register("DELETE /albums/{album_id}", albumHandler.DeleteAlbum)
	register("POST /albums/{album_id}/photos", photoHandler.UploadPhoto)
	register("GET /albums/{album_id}/photos/{photo_id}", photoHandler.GetPhoto)
	register("DELETE /albums/{album_id}/photos/{photo_id}", photoHandler.DeletePhoto)
	docsHandler := api.DocumentHandler{Store: documents.Store{DB: dbPool}}
	register("GET /api/documents/templates", docsHandler.Templates)
	register("POST /api/documents/templates", docsHandler.Upload)
	register("GET /api/documents/templates/{document_id}/file", docsHandler.File)
	register("DELETE /api/documents/templates/{document_id}", docsHandler.Archive)
	register("GET /api/documents/drafts", docsHandler.Drafts)
	register("POST /api/documents/drafts", docsHandler.Create)
	register("GET /api/documents/drafts/{document_id}", docsHandler.Read)
	register("PUT /api/documents/drafts/{document_id}", docsHandler.Update)
	register("DELETE /api/documents/drafts/{document_id}", docsHandler.Delete)
	travel := api.TripHandler{Store: trips.Store{DB: dbPool}}
	register("GET /api/trips", travel.List)
	register("GET /api/trips/agenda", travel.Agenda)
	register("POST /api/trips", travel.Create)
	register("GET /api/trips/{trip_id}", travel.Read)
	register("PUT /api/trips/{trip_id}", travel.Update)
	register("DELETE /api/trips/{trip_id}", travel.Delete)

	plans := api.ResolutionHandler{Store: resolutions.Store{DB: dbPool}}
	register("GET /api/resolutions/links/{kind}", plans.Links)
	register("GET /api/resolutions/{year}", plans.Read)
	register("PUT /api/resolutions/{year}", plans.Save)
	examHandler := api.ExamHandler{Service: exams.Service{DB: dbPool}}
	if endpoint := os.Getenv("EXAMS_URL"); endpoint != "" {
		gateway := examHandler.Gateway(endpoint)
		register("POST /api/exams/{action}", gateway)
		register("GET /api/exams/images/{digest}", gateway)
		register("GET /api/exams/ui/{asset...}", gateway)
		register("GET /api/exams/participants", examHandler.Participants)
	} else {
		// Kompatibilitas instalasi lama sebelum cutover.
		register("POST /api/exams/{action}", examHandler.Handle)
		register("GET /api/exams/images/{digest}", examHandler.Image)
	}
	register("POST /todos", todoHandler.CreateTodo)
	register("GET /todos", todoHandler.ListTodos)
	register("GET /todos/{todo_id}", todoHandler.GetTodo)
	register("PATCH /todos/{todo_id}", todoHandler.UpdateTodo)
	register("DELETE /todos/{todo_id}", todoHandler.DeleteTodo)
	register("GET /trash/todos", trashSearchHandler.ListDeletedTodos)
	register("POST /trash/todos/{todo_id}/restore", trashSearchHandler.RestoreTodo)
	register("GET /trash/pages", trashSearchHandler.ListDeletedPages)
	register("POST /trash/pages/{page_id}/restore", trashSearchHandler.RestorePage)
	register("GET /search", trashSearchHandler.Search)
	// Semua route snippet tetap berada di middleware autentikasi global.
	register("GET /snippet-languages", snippetHandler.ListLanguages)
	register("POST /snippet-languages", snippetHandler.CreateLanguage)
	register("GET /snippets", snippetHandler.List)
	register("POST /snippets", snippetHandler.Create)
	register("GET /snippets/{snippet_id}", snippetHandler.Get)
	register("PATCH /snippets/{snippet_id}", snippetHandler.Update)
	register("DELETE /snippets/{snippet_id}", snippetHandler.Delete)
	register("PUT /snippets/{snippet_id}/favorite", snippetHandler.SetFavorite)
	register("DELETE /snippets/{snippet_id}/favorite", snippetHandler.RemoveFavorite)
	register("GET /trash/snippets", snippetHandler.ListTrash)
	register("POST /trash/snippets/{snippet_id}/restore", snippetHandler.Restore)
	register("POST /pages", pageHandler.CreatePage)
	register("GET /pages", pageHandler.ListPages)
	register("PUT /pages/{page_id}/favorite", pageHandler.SetFavorite)
	register("DELETE /pages/{page_id}/favorite", pageHandler.RemoveFavorite)
	register("GET /pages/{page_id}", pageHandler.GetPage)
	register("PATCH /pages/{page_id}", pageHandler.UpdatePage)
	register("DELETE /pages/{page_id}", pageHandler.DeletePage)
	register("POST /pages/{page_id}/images", pageHandler.UploadPageImage)
	register("GET /pages/{page_id}/images/{image_id}", pageHandler.GetPageImage)
	register("DELETE /pages/{page_id}/images/{image_id}", pageHandler.DeletePageImage)
	register("GET /user/{identifier}", userHandler.GetUser)
	register("POST /user", userHandler.CreateUserAsAdmin)
	register("PATCH /user/{identifier}", userHandler.UpdateUser)
	register("POST /signup", userHandler.Signup)
	register("POST /login", authHandler.Login)
	register("POST /login/totp", authHandler.VerifyTOTP)
	register("GET /api/profile/totp", authHandler.OwnTOTPStatus)
	register("PATCH /api/profile/totp", authHandler.ChangeOwnTOTP)
	register("GET /api/rbac/totp", totpAdminHandler.Users)
	register("PATCH /api/rbac/users/{user_id}/totp", totpAdminHandler.SetPolicy)
	register("GET /session", authSessionHandler.Session)
	register("POST /logout", authSessionHandler.Logout)
	register("GET /sessions", authSessionHandler.List)
	register("DELETE /sessions", authSessionHandler.RevokeAll)
	register("DELETE /sessions/{session_id}", authSessionHandler.RevokeOne)
	register("DELETE /api/admin/users/{user_id}/sessions", authSessionHandler.RevokeForUser)
	register("PATCH /password/change", passwordHandler.ChangePassword)
	register("POST /reset-password", passwordHandler.RequestReset)
	register("PATCH /reset-password", passwordHandler.ConfirmReset)
	register("GET /admin/login-security/config", loginSecurityHandler.GetPolicy)
	register("PATCH /admin/login-security/config", loginSecurityHandler.UpdatePolicy)
	register("GET /admin/login-security/locked-users", loginSecurityHandler.ListLockedAccounts)
	register("POST /admin/login-security/users/{user_id}/unlock", loginSecurityHandler.UnlockAccount)
	register("GET /notifications", notificationHandler.ListNotifications)
	register("PATCH /notifications/{notification_id}/read", notificationHandler.MarkNotificationRead)
	register("GET /audit-logs", auditLogHandler.List)

	rootMux := http.NewServeMux()
	api.RegisterMinesweeper(rootMux, apiMux, os.Getenv("MINESWEEPER_URL"), os.Getenv("MINESWEEPER_PROXY_KEY"), permissionService)
	apidocs.Register(rootMux)
	// Audit mengelilingi autentikasi agar principal tersedia dan mencatat status akhir response.
	rootMux.Handle("/", audit.Middleware(auditLogService, requestLogger.ClientIP)(api.RequireAuth(authTokenService, authCookieConfig, apiMux, userRepository, sessionRepository)))

	address := ":" + envOr("BACKEND_PORT", "8080")
	log.Printf("Backend berjalan pada alamat %s", address)
	server := &http.Server{
		Addr:              address,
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
		return business.HTTPSHealthCheck(endpoint, strings.TrimSpace(os.Getenv("EDGE_TLS_CA_FILE")))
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
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "development") {
		return false, nil
	}
	configured := strings.TrimSpace(os.Getenv("DEV_TOKENS_ENABLED"))
	if configured == "" {
		return true, nil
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
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CSRF-Token")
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

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
