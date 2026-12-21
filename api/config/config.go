package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds every value the application needs, mapped 1:1 to .env keys.
type Config struct {
	AppName string
	AppEnv  string
	Port    string
	AppURL  string
	GinMode string

	PostgresHost     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresPort     string
	PostgresSSLMode  string
	Databaseurl      string

	JWTSecret string
	// JWTAccessExpiry  time.Duration
	// JWTRefreshExpiry time.Duration

	SessionCookieName string
	SessionTTL        time.Duration
	CookieSecure      bool
	CookieDomain      string
	CookieSameSite    string

	// RedisURL string

	ResendAPIKey  string
	MailFromEmail string
	MailFromName  string

	OutboxEnabled      bool
	OutboxPollInterval time.Duration
	OutboxBatchSize    int
	OutboxMaxAttempts  int
	OutboxStaleAfter   time.Duration

	// CORSOrigins []string
}

// Load reads .env, maps every key into the struct, and validates
// required fields.
func Load() (*Config, error) {
	_ = godotenv.Load()

	jwtSecret := getEnv("SECRET_KEY", "")
	appEnv := getEnv("APP_ENV", "development")

	sessionTTL, err := time.ParseDuration(getEnv("SESSION_TTL", "24h"))
	if err != nil {
		return nil, fmt.Errorf("invalid SESSION_TTL: %w", err)
	}
	if sessionTTL <= 0 {
		return nil, fmt.Errorf("SESSION_TTL must be greater than zero")
	}

	cookieSecure := appEnv == "production"
	if rawSecure := os.Getenv("COOKIE_SECURE"); rawSecure != "" {
		parsedSecure, err := strconv.ParseBool(rawSecure)
		if err != nil {
			return nil, fmt.Errorf("invalid COOKIE_SECURE: %w", err)
		}
		cookieSecure = parsedSecure
	}
	cookieSameSite := strings.ToLower(strings.TrimSpace(getEnv("COOKIE_SAMESITE", "lax")))
	if cookieSameSite != "lax" && cookieSameSite != "strict" && cookieSameSite != "none" {
		return nil, fmt.Errorf("COOKIE_SAMESITE must be one of lax, strict, or none")
	}
	if cookieSameSite == "none" && !cookieSecure {
		return nil, fmt.Errorf("COOKIE_SAMESITE=none requires COOKIE_SECURE=true")
	}

	dbUrl := getEnv("DATABASEURL", "")
	if dbUrl == "" {
		// Render provides DATABASE_URL for managed Postgres instances.
		dbUrl = getEnv("DATABASE_URL", "")
	}
	if dbUrl == "" {
		host := getEnv("PGHOST", "")
		if host != "" {
			dbUrl = fmt.Sprintf(
				"postgres://%s:%s@%s:%s/%s?sslmode=%s",
				getEnv("PGUSER", "postgres"),
				getEnv("PGPASSWORD", ""),
				host,
				getEnv("PGPORT", "5432"),
				getEnv("PGDATABASE", "orderflow"),
				getEnv("PGSSLMODE", "disable"),
			)
		}
	}
	if dbUrl == "" {
		return nil, fmt.Errorf("DATABASEURL or DATABASE_URL (or PGHOST/PGUSER/PGPASSWORD/PGDATABASE) is required")
	}

	outboxEnabled := true
	if rawEnabled := os.Getenv("OUTBOX_WORKER_ENABLED"); rawEnabled != "" {
		parsedEnabled, err := strconv.ParseBool(rawEnabled)
		if err != nil {
			return nil, fmt.Errorf("invalid OUTBOX_WORKER_ENABLED: %w", err)
		}
		outboxEnabled = parsedEnabled
	}
	outboxPollInterval, err := time.ParseDuration(getEnv("OUTBOX_POLL_INTERVAL", "2s"))
	if err != nil || outboxPollInterval <= 0 {
		return nil, fmt.Errorf("OUTBOX_POLL_INTERVAL must be a positive duration")
	}
	outboxBatchSize, err := strconv.Atoi(getEnv("OUTBOX_BATCH_SIZE", "20"))
	if err != nil || outboxBatchSize <= 0 {
		return nil, fmt.Errorf("OUTBOX_BATCH_SIZE must be a positive integer")
	}
	outboxMaxAttempts, err := strconv.Atoi(getEnv("OUTBOX_MAX_ATTEMPTS", "5"))
	if err != nil || outboxMaxAttempts <= 0 {
		return nil, fmt.Errorf("OUTBOX_MAX_ATTEMPTS must be a positive integer")
	}
	outboxStaleAfter, err := time.ParseDuration(getEnv("OUTBOX_STALE_AFTER", "5m"))
	if err != nil || outboxStaleAfter <= 0 {
		return nil, fmt.Errorf("OUTBOX_STALE_AFTER must be a positive duration")
	}

	// accessExpiry, err := time.ParseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m"))
	// if err != nil {
	// 	return nil, fmt.Errorf("invalid JWT_ACCESS_EXPIRY: %w", err)
	// }
	// refreshExpiry, err := time.ParseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h"))
	// if err != nil {
	// 	return nil, fmt.Errorf("invalid JWT_REFRESH_EXPIRY: %w", err)
	// }

	cfg := &Config{
		AppName: getEnv("APP_NAME", "OrderFlow"),
		AppEnv:  appEnv,
		Port:    getEnv("PORT", "8080"),
		AppURL:  getEnv("APP_URL", "http://localhost:3000"),
		GinMode: getEnv("GIN_MODE", "debug"),

		PostgresHost:     getEnv("PGHOST", "localhost"),
		PostgresUser:     getEnv("PGUSER", "postgres"),
		PostgresPassword: getEnv("PGPASSWORD", "postgres"),
		PostgresDB:       getEnv("PGDATABASE", "neondb"),
		PostgresPort:     getEnv("PGPORT", "5432"),
		PostgresSSLMode:  getEnv("PGSSLMODE", "disable"),
		Databaseurl:      dbUrl,

		JWTSecret: jwtSecret,
		// JWTAccessExpiry:  accessExpiry,
		// JWTRefreshExpiry: refreshExpiry,

		SessionCookieName: getEnv("SESSION_COOKIE_NAME", "orderflow_session"),
		SessionTTL:        sessionTTL,
		CookieSecure:      cookieSecure,
		CookieDomain:      getEnv("COOKIE_DOMAIN", ""),
		CookieSameSite:    cookieSameSite,

		// RedisURL: getEnv("REDIS_URL", "redis://localhost:6379"),

		ResendAPIKey:  getEnv("RESEND_API_KEY", ""),
		MailFromEmail: getEnv("RESEND_FROM_EMAIL", "onboarding@resend.dev"),
		MailFromName:  getEnv("RESEND_FROM_NAME", "OrderFlow"),

		OutboxEnabled:      outboxEnabled,
		OutboxPollInterval: outboxPollInterval,
		OutboxBatchSize:    outboxBatchSize,
		OutboxMaxAttempts:  outboxMaxAttempts,
		OutboxStaleAfter:   outboxStaleAfter,

		// CORSOrigins: strings.Split(getEnv("CORS_ORIGINS", "http://localhost:3000"), ","),
	}

	// --- Required-field validation ---
	// Database connectivity is validated when the connection is opened. A
	// Render-style DATABASE_URL is enough; individual PG* values are optional.

	return cfg, nil
}

// getEnv returns the .env value for key, or a default if it's missing.
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
