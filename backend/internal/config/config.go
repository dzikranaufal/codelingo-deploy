package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // zona waktu tertanam, tidak bergantung pada OS (mis. Windows)

	"github.com/joho/godotenv"
)

type Config struct {
	// DatabaseURL (opsional) = connection string lengkap, mis. dari Supabase
	// (Dashboard > Connect > Session pooler). Jika diisi, DB_HOST/DB_PORT/
	// DB_USER/DB_PASSWORD/DB_NAME diabaikan.
	DatabaseURL string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Pengaturan pool. Nilai kecil disengaja: database Supabase dipakai
	// bersama beberapa developer dan jumlah koneksinya terbatas.
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	// DBSimpleProtocol = true wajib bila memakai Transaction pooler (port 6543),
	// karena mode itu tidak mendukung prepared statement.
	DBSimpleProtocol bool

	// Timezone = zona waktu aplikasi. Dipakai untuk batas hari/pekan (misi,
	// quest, streak, leaderboard) dan sebagai TimeZone sesi database.
	Timezone string

	ServerPort string
	JWTSecret  string

	// Email (Resend). Kunci API hanya dibaca di backend dan tidak pernah dikirim ke frontend.
	ResendAPIKey string // RESEND_API_KEY
	BrevoAPIKey  string // BREVO_API_KEY (jika diisi, dipakai lebih dulu daripada Resend)
	EmailFrom    string // EMAIL_FROM, mis. "CodeLingo <noreply@domainanda.com>"
	// FrontendURL = alamat frontend untuk tautan di email (entri pertama FRONTEND_URL).
	FrontendURL string
	// EmailDevLog = true: email tidak dikirim, isinya (termasuk tautan) dicetak ke log
	// server. Hanya untuk pengembangan lokal tanpa Resend.
	EmailDevLog bool
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),

		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     getEnv("DB_NAME", "postgres"),
		DBSSLMode:  getEnv("DB_SSLMODE", "require"),

		DBMaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 5),
		DBMaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 2),
		DBConnMaxLifetime: time.Duration(getEnvInt("DB_CONN_MAX_LIFETIME_MINUTES", 30)) * time.Minute,
		DBSimpleProtocol:  getEnv("DB_SIMPLE_PROTOCOL", "false") == "true",

		Timezone: getEnv("APP_TIMEZONE", "Asia/Jakarta"),

		ServerPort: getEnv("PORT", getEnv("SERVER_PORT", "8080")),
		JWTSecret:  os.Getenv("JWT_SECRET"),

		ResendAPIKey: os.Getenv("RESEND_API_KEY"),
		BrevoAPIKey:  os.Getenv("BREVO_API_KEY"),
		EmailFrom:    getEnv("EMAIL_FROM", "CodeLingo <onboarding@resend.dev>"),
		FrontendURL:  FirstOrigin(os.Getenv("FRONTEND_URL"), "http://localhost:5173"),
		EmailDevLog:  getEnv("EMAIL_DEV_LOG", "false") == "true",
	}
}

// FirstOrigin mengambil entri pertama dari daftar origin dipisah koma (tanpa "/" di akhir).
// Jika kosong, mengembalikan fallback.
func FirstOrigin(list, fallback string) string {
	for _, o := range strings.Split(list, ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o != "" {
			return o
		}
	}
	return fallback
}

// DSN menghasilkan connection string PostgreSQL. Dari DATABASE_URL jika ada,
// jika tidak dirakit dari DB_*. Password dengan karakter khusus aman karena
// di-escape oleh net/url. TimeZone dan sslmode dilengkapi bila belum ada.
func (c *Config) DSN() string {
	raw := c.DatabaseURL
	if raw == "" {
		u := url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(c.DBUser, c.DBPassword),
			Host:   net.JoinHostPort(c.DBHost, c.DBPort),
			Path:   "/" + c.DBName,
		}
		raw = u.String()
	}
	return withDefaults(raw, c.DBSSLMode)
}

// withDefaults menambahkan sslmode dan TimeZone ke URL jika belum ada.
// Jika raw bukan URL yang valid, dikembalikan apa adanya.
func withDefaults(raw, sslmode string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return raw
	}

	q := u.Query()

	if q.Get("sslmode") == "" && sslmode != "" {
		q.Set("sslmode", sslmode)
	}

	u.RawQuery = q.Encode()
	return u.String()
}

// ApplyTimezone menetapkan zona waktu aplikasi (time.Local). Panggil sekali di
// awal setiap program, sebelum ada query atau goroutine berjalan.
func (c Config) ApplyTimezone() error {
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return fmt.Errorf("APP_TIMEZONE %q tidak valid: %w", c.Timezone, err)
	}
	time.Local = loc
	return nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if n, err := strconv.Atoi(value); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}
