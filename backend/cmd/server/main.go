package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"codelingo/backend/internal/admin"
	"codelingo/backend/internal/adminauth"
	"codelingo/backend/internal/auth"
	"codelingo/backend/internal/config"
	"codelingo/backend/internal/content"
	"codelingo/backend/internal/database"
	"codelingo/backend/internal/follow"
	"codelingo/backend/internal/leaderboard"
	"codelingo/backend/internal/mailer"
	"codelingo/backend/internal/media"
	"codelingo/backend/internal/middleware"
	"codelingo/backend/internal/missions"
	"codelingo/backend/internal/models"
	"codelingo/backend/internal/profile"
	"codelingo/backend/internal/quest"
	"codelingo/backend/internal/shop"

	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	if err := cfg.ApplyTimezone(); err != nil {
		log.Fatal(err)
	}

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET wajib diisi dengan secret acak minimal 32 byte")
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("gagal membuat koneksi database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("gagal mengakses koneksi database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatalf("database tidak bisa diakses: %v", err)
	}

	if err := verifyAuthSchema(db); err != nil {
		log.Fatalf("skema database belum siap: %v", err)
	}

	// Tabel fitur baru: server tetap jalan bila belum dimigrasi, tetapi fiturnya
	// akan gagal sampai `go run ./cmd/migrate` dijalankan.
	for _, table := range []string{"user_media", "follows", "email_tokens"} {
		if !db.Migrator().HasTable(table) {
			log.Printf("PERINGATAN: tabel %s belum ada; jalankan `go run ./cmd/migrate`", table)
		}
	}

	service := &auth.Service{
		DB:          db,
		JWTSecret:   []byte(cfg.JWTSecret),
		Mailer:      newMailer(cfg),
		FrontendURL: cfg.FrontendURL,
	}

	handler := &auth.Handler{Service: service}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/auth/register", handler.Register)
	mux.HandleFunc("/api/v1/auth/login", handler.Login)
	mux.HandleFunc("/api/v1/auth/verify-email", handler.VerifyEmail)
	mux.HandleFunc("/api/v1/auth/resend-verification", handler.ResendVerification)
	mux.HandleFunc("/api/v1/auth/forgot-password", handler.ForgotPassword)
	mux.HandleFunc("/api/v1/auth/reset-password", handler.ResetPassword)

	authenticate := middleware.Authenticate(db, []byte(cfg.JWTSecret))
	requireAdmin := middleware.RequireRole(models.RoleAdmin)

	// Profil
	profileHandler := &profile.Handler{
		Service: &profile.Service{DB: db},
	}

	mux.Handle("/api/v1/profile", authenticate(http.HandlerFunc(profileHandler.Profile)))
	mux.Handle("/api/v1/profile/password", authenticate(http.HandlerFunc(profileHandler.Password)))
	mux.Handle("/api/v1/profile/avatar", authenticate(http.HandlerFunc(profileHandler.Avatar)))
	mux.Handle("/api/v1/profile/banner", authenticate(http.HandlerFunc(profileHandler.Banner)))

	// Foto profil dan banner disajikan publik (tag <img> tidak bisa mengirim token).
	mux.Handle(media.PathPrefix, http.HandlerFunc((&media.Service{DB: db}).Serve))

	// Belajar (khusus pelajar)
	requireLearner := middleware.RequireRole(models.RoleUser)

	// Profil publik, follow/unfollow, daftar followers/following.
	followHandler := &follow.Handler{Service: &follow.Service{DB: db}}
	mux.Handle("/api/v1/users/", authenticate(requireLearner(http.HandlerFunc(followHandler.Routes))))

	contentHandler := &content.Handler{
		Service: &content.Service{DB: db},
	}

	mux.Handle("/api/v1/learning-path", authenticate(requireLearner(http.HandlerFunc(contentHandler.Path))))
	mux.Handle("/api/v1/lessons/", authenticate(requireLearner(http.HandlerFunc(contentHandler.LessonRoutes))))
	mux.Handle("/api/v1/me/stats", authenticate(requireLearner(http.HandlerFunc(contentHandler.Stats))))

	// Papan skor
	leaderboardHandler := &leaderboard.Handler{
		Service: &leaderboard.Service{DB: db},
	}

	mux.Handle("/api/v1/leaderboard", authenticate(http.HandlerFunc(leaderboardHandler.List)))
	mux.Handle("/api/v1/leaderboard/status", authenticate(requireLearner(http.HandlerFunc(leaderboardHandler.SetStatus))))

	// Toko dan misi
	shopHandler := &shop.Handler{
		Service: &shop.Service{DB: db},
	}

	mux.Handle("/api/v1/shop", authenticate(requireLearner(http.HandlerFunc(shopHandler.Shop))))
	mux.Handle("/api/v1/shop/purchase", authenticate(requireLearner(http.HandlerFunc(shopHandler.Purchase))))

	questHandler := &quest.Handler{
		Service: &quest.Service{DB: db},
	}

	mux.Handle("/api/v1/quests", authenticate(requireLearner(http.HandlerFunc(questHandler.List))))
	mux.Handle("/api/v1/quests/", authenticate(requireLearner(http.HandlerFunc(questHandler.Claim))))

	// Misi harian (read-only; progres dihitung dari progress dan quiz_attempts).
	missionHandler := &missions.Handler{Service: &missions.Service{DB: db}}
	mux.Handle("/api/v1/me/missions", authenticate(requireLearner(http.HandlerFunc(missionHandler.List))))

	// Login dan sesi admin
	adminAuthHandler := &adminauth.Handler{
		Service: &adminauth.Service{
			DB:        db,
			JWTSecret: []byte(cfg.JWTSecret),
		},
	}

	mux.HandleFunc("/api/v1/admin/auth/login", adminAuthHandler.Login)
	mux.Handle("/api/v1/admin/me", authenticate(requireAdmin(http.HandlerFunc(adminAuthHandler.Me))))

	// Kelola konten dan akun (khusus admin)
	adminContent := &admin.Handler{
		Service: &admin.Service{DB: db},
	}

	mux.Handle("/api/v1/admin/stats", authenticate(requireAdmin(http.HandlerFunc(adminContent.Stats))))
	mux.Handle("/api/v1/admin/languages", authenticate(requireAdmin(http.HandlerFunc(adminContent.Languages))))
	mux.Handle("/api/v1/admin/learning-paths", authenticate(requireAdmin(http.HandlerFunc(adminContent.Paths))))
	mux.Handle("/api/v1/admin/learning-paths/", authenticate(requireAdmin(http.HandlerFunc(adminContent.PathRoutes))))
	mux.Handle("/api/v1/admin/lessons/", authenticate(requireAdmin(http.HandlerFunc(adminContent.LessonRoutes))))
	mux.Handle("/api/v1/admin/questions/", authenticate(requireAdmin(http.HandlerFunc(adminContent.QuestionRoutes))))
	mux.Handle("/api/v1/admin/users", authenticate(requireAdmin(http.HandlerFunc(adminContent.Users))))
	mux.Handle("/api/v1/admin/users/", authenticate(requireAdmin(http.HandlerFunc(adminContent.UserRoutes))))

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           cors(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Codelingo API berjalan di http://localhost:%s", cfg.ServerPort)

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server gagal: %v", err)
	}
}

// newMailer memilih pengirim email: Brevo bila BREVO_API_KEY diisi, lalu Resend bila
// RESEND_API_KEY diisi; log lokal bila EMAIL_DEV_LOG=true; selain itu nonaktif
// (pendaftaran tetap jalan, email gagal terkirim).
func newMailer(cfg config.Config) mailer.Sender {
	switch {
	case cfg.BrevoAPIKey != "":
		if strings.Contains(cfg.EmailFrom, "resend.dev") {
			log.Println("PERINGATAN: EMAIL_FROM masih alamat Resend; untuk Brevo isi dengan alamat Sender yang sudah diverifikasi di dashboard Brevo")
		}
		return &mailer.Brevo{APIKey: cfg.BrevoAPIKey, From: cfg.EmailFrom}
	case cfg.ResendAPIKey != "":
		return &mailer.Resend{APIKey: cfg.ResendAPIKey, From: cfg.EmailFrom}
	case cfg.EmailDevLog:
		log.Println("PERINGATAN: EMAIL_DEV_LOG=true, email hanya dicetak ke log (jangan dipakai di produksi)")
		return mailer.LogSender{}
	default:
		log.Println("PERINGATAN: BREVO_API_KEY/RESEND_API_KEY belum diisi; email verifikasi dan reset password TIDAK terkirim, pengguna baru tidak bisa login")
		return mailer.Disabled{}
	}
}

func verifyAuthSchema(db *gorm.DB) error {
	if !db.Migrator().HasTable("users") {
		return errors.New("tabel users belum ada; jalankan migrasi")
	}

	for _, column := range []string{"username", "age", "email", "password", "email_verified_at"} {
		if !db.Migrator().HasColumn("users", column) {
			return errors.New("kolom " + column + " belum ada; jalankan migrasi")
		}
	}

	return nil
}

func cors(next http.Handler) http.Handler {
	allowedOrigins := map[string]bool{
		"http://localhost:5173": true,
		"http://127.0.0.1:5173": true,
	}

	// FRONTEND_URL: satu atau beberapa origin dipisah koma, tanpa "/" di akhir.
	// Contoh: https://codelingo.vercel.app,https://codelingo-git-main-xxx.vercel.app
	for _, origin := range strings.Split(os.Getenv("FRONTEND_URL"), ",") {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin != "" {
			allowedOrigins[origin] = true
		}
	}

	list := make([]string, 0, len(allowedOrigins))
	for origin := range allowedOrigins {
		list = append(list, origin)
	}
	log.Printf("CORS origin diizinkan: %v", list)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := allowedOrigins[origin]

		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			if !allowed {
				log.Printf("CORS ditolak: origin=%q", origin)
				http.Error(w, "origin tidak diizinkan", http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func init() {
	// Memastikan konfigurasi secret tidak tertukar dengan placeholder.
	if strings.TrimSpace(os.Getenv("JWT_SECRET")) == "" {
		// Config.Load() juga membaca .env; validasi final dilakukan di main.
	}
}
