package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application-level configuration.
type Config struct {
	// Server
	ServerHost string `envconfig:"SERVER_HOST" default:"0.0.0.0"`
	ServerPort int    `envconfig:"SERVER_PORT" default:"8080"`

	// Database
	DBHost     string `envconfig:"DB_HOST"     default:"localhost"`
	DBPort     int    `envconfig:"DB_PORT"     default:"5432"`
	DBUser     string `envconfig:"DB_USER"     default:"postgres"`
	DBPassword string `envconfig:"DB_PASSWORD" default:"postgres"`
	DBName     string `envconfig:"DB_NAME"     default:"ecommerce"`
	DBSSLMode  string `envconfig:"DB_SSL_MODE" default:"disable"`

	// JWT
	JWTSecret        string `envconfig:"JWT_SECRET"           default:"super-secret-change-in-production"`
	JWTExpiryMinutes int    `envconfig:"JWT_EXPIRY_MINUTES"   default:"60"`
	JWTRefreshDays   int    `envconfig:"JWT_REFRESH_DAYS"     default:"7"`

	// Redis cache
	RedisAddr     string `envconfig:"REDIS_ADDR"     default:"localhost:6379"`
	RedisPassword string `envconfig:"REDIS_PASSWORD" default:""`
	RedisDB       int    `envconfig:"REDIS_DB"       default:"0"`

	// App
	AppEnv   string `envconfig:"APP_ENV"   default:"development"`
	LogLevel string `envconfig:"LOG_LEVEL" default:"info"`
	AppName  string `envconfig:"APP_NAME"  default:"ecommerce-backend"`

	// CORS
	AllowedOrigins []string `envconfig:"ALLOWED_ORIGINS" default:"http://localhost:3000"`

	// Rate limiting
	RateLimitRPM int `envconfig:"RATE_LIMIT_RPM" default:"100"`

	// Stripe
	StripeKey string `envconfig:"STRIPE_KEY" default:""`

	// PayPal
	PayPalClientID string `envconfig:"PAYPAL_CLIENT_ID" default:""`
	PayPalSecret   string `envconfig:"PAYPAL_SECRET"    default:""`
	PayPalMode     string `envconfig:"PAYPAL_MODE"      default:"sandbox"` // sandbox or live
}

// Load reads configuration from the environment (with optional .env file).
func Load() (*Config, error) {
	// Load .env only in non-production environments.
	if env := os.Getenv("APP_ENV"); env != "production" {
		_ = godotenv.Load() // silently ignore missing .env
	}

	cfg := &Config{}
	if err := loadFromEnv(cfg); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

// DSN returns the PostgreSQL connection string.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

// ServerAddr returns host:port for the HTTP listener.
func (c *Config) ServerAddr() string {
	return fmt.Sprintf("%s:%d", c.ServerHost, c.ServerPort)
}

// IsDevelopment reports whether we are running in a development environment.
func (c *Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

// IsProduction reports whether we are running in production.
func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}

// loadFromEnv reads environment variables into cfg using simple reflection.
// This avoids an external envconfig dependency while keeping the same API.
func loadFromEnv(cfg *Config) error {
	setStr := func(key, def string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return def
	}
	setInt := func(key string, def int) int {
		if v := os.Getenv(key); v != "" {
			var n int
			if _, err := fmt.Sscan(v, &n); err == nil {
				return n
			}
		}
		return def
	}

	cfg.ServerHost = setStr("SERVER_HOST", "0.0.0.0")
	cfg.ServerPort = setInt("SERVER_PORT", 8080)

	cfg.DBHost = setStr("DB_HOST", "localhost")
	cfg.DBPort = setInt("DB_PORT", 5432)
	cfg.DBUser = setStr("DB_USER", "postgres")
	cfg.DBPassword = setStr("DB_PASSWORD", "postgres")
	cfg.DBName = setStr("DB_NAME", "ecommerce")
	cfg.DBSSLMode = setStr("DB_SSL_MODE", "disable")

	cfg.JWTSecret = setStr("JWT_SECRET", "super-secret-change-in-production")
	cfg.JWTExpiryMinutes = setInt("JWT_EXPIRY_MINUTES", 60)
	cfg.JWTRefreshDays = setInt("JWT_REFRESH_DAYS", 7)

	cfg.RedisAddr = setStr("REDIS_ADDR", "localhost:6379")
	cfg.RedisPassword = setStr("REDIS_PASSWORD", "")
	cfg.RedisDB = setInt("REDIS_DB", 0)

	cfg.AppEnv = setStr("APP_ENV", "development")
	cfg.LogLevel = setStr("LOG_LEVEL", "info")
	cfg.AppName = setStr("APP_NAME", "ecommerce-backend")

	cfg.RateLimitRPM = setInt("RATE_LIMIT_RPM", 100)

	cfg.StripeKey = setStr("STRIPE_KEY", "")
	cfg.PayPalClientID = setStr("PAYPAL_CLIENT_ID", "")
	cfg.PayPalSecret = setStr("PAYPAL_SECRET", "")
	cfg.PayPalMode = setStr("PAYPAL_MODE", "sandbox")

	return nil
}
