package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	S3       S3Config
	Auth     AuthConfig
	Stripe   StripeConfig
	Email    EmailConfig
	Worker   WorkerConfig
	Features FeatureConfig
}

type AppConfig struct {
	Env        string
	BaseURL    string
	APIBaseURL string
	LogLevel   string
}

type DatabaseConfig struct {
	URL string
}

type RedisConfig struct {
	URL string
}

type S3Config struct {
	Endpoint  string
	Bucket    string
	AccessKey string
	Secret    string
	Region    string
	UseSSL    bool
}

type AuthConfig struct {
	JWTSecret            string
	SessionSecret        string
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
}

type StripeConfig struct {
	SecretKey     string
	WebhookSecret string
	Prices        map[string]string
}

type EmailConfig struct {
	Provider string
	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	FromAddr string
}

type WorkerConfig struct {
	Concurrency           int
	CrawlerUserAgent      string
	CrawlerMaxConcurrent  int
	CrawlerRequestDelayMS int
}

type FeatureConfig struct {
	EnableEmailVerification bool
	EnableFreeTrial         bool
	FreeTrialDays           int
}

func Load() (*Config, error) {
	// Load .env file if exists (ignore error in production)
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Env:        getEnv("APP_ENV", "development"),
			BaseURL:    getEnv("APP_BASE_URL", "http://localhost:3000"),
			APIBaseURL: getEnv("API_BASE_URL", "http://localhost:8080"),
			LogLevel:   getEnv("LOG_LEVEL", "info"),
		},
		Database: DatabaseConfig{
			URL: getEnv("DATABASE_URL", ""),
		},
		Redis: RedisConfig{
			URL: getEnv("REDIS_URL", "redis://localhost:6379/0"),
		},
		S3: S3Config{
			Endpoint:  getEnv("S3_ENDPOINT", "http://localhost:9000"),
			Bucket:    getEnv("S3_BUCKET", "rankpulse-reports"),
			AccessKey: getEnv("S3_ACCESS_KEY", "minioadmin"),
			Secret:    getEnv("S3_SECRET", "minioadmin"),
			Region:    getEnv("S3_REGION", "us-east-1"),
			UseSSL:    getEnvBool("S3_USE_SSL", false),
		},
		Auth: AuthConfig{
			JWTSecret:            getEnv("JWT_SECRET", "change-me-in-production"),
			SessionSecret:        getEnv("SESSION_SECRET", "change-me-in-production"),
			AccessTokenDuration:  parseDuration(getEnv("ACCESS_TOKEN_DURATION", "15m")),
			RefreshTokenDuration: parseDuration(getEnv("REFRESH_TOKEN_DURATION", "168h")),
		},
		Stripe: StripeConfig{
			SecretKey:     getEnv("STRIPE_SECRET_KEY", ""),
			WebhookSecret: getEnv("STRIPE_WEBHOOK_SECRET", ""),
			Prices: map[string]string{
				"one_time":        getEnv("STRIPE_PRICE_ONE_TIME", ""),
				"starter_monthly": getEnv("STRIPE_PRICE_STARTER_MONTHLY", ""),
				"starter_yearly":  getEnv("STRIPE_PRICE_STARTER_YEARLY", ""),
				"growth_monthly":  getEnv("STRIPE_PRICE_GROWTH_MONTHLY", ""),
				"growth_yearly":   getEnv("STRIPE_PRICE_GROWTH_YEARLY", ""),
				"pro_monthly":     getEnv("STRIPE_PRICE_PRO_MONTHLY", ""),
				"pro_yearly":      getEnv("STRIPE_PRICE_PRO_YEARLY", ""),
			},
		},
		Email: EmailConfig{
			Provider: getEnv("EMAIL_PROVIDER", "console"),
			SMTPHost: getEnv("SMTP_HOST", ""),
			SMTPPort: getEnvInt("SMTP_PORT", 587),
			SMTPUser: getEnv("SMTP_USER", ""),
			SMTPPass: getEnv("SMTP_PASSWORD", ""),
			FromAddr: getEnv("EMAIL_FROM", "noreply@rankpulse.io"),
		},
		Worker: WorkerConfig{
			Concurrency:           getEnvInt("WORKER_CONCURRENCY", 10),
			CrawlerUserAgent:      getEnv("CRAWLER_USER_AGENT", "RankPulse/1.0 (+https://rankpulse.io/bot)"),
			CrawlerMaxConcurrent:  getEnvInt("CRAWLER_MAX_CONCURRENT_REQUESTS", 5),
			CrawlerRequestDelayMS: getEnvInt("CRAWLER_REQUEST_DELAY_MS", 100),
		},
		Features: FeatureConfig{
			EnableEmailVerification: getEnvBool("ENABLE_EMAIL_VERIFICATION", false),
			EnableFreeTrial:         getEnvBool("ENABLE_FREE_TRIAL", false),
			FreeTrialDays:           getEnvInt("FREE_TRIAL_DAYS", 7),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.Auth.JWTSecret == "change-me-in-production" && c.App.Env == "production" {
		return fmt.Errorf("JWT_SECRET must be set in production")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 15 * time.Minute
	}
	return d
}
