package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	App   AppConfig
	DB    DBConfig
	Redis RedisConfig
	JWT   JWTConfig
	Rate  RateLimitConfig
	Work  WorkerConfig
}

type AppConfig struct {
	Env             string
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type RateLimitConfig struct {
	RPS   int
	Burst int
}

type WorkerConfig struct {
	DeadlineInterval     time.Duration
	TokenCleanupInterval time.Duration
}

func MustLoad() Config {
	cfg := Config{
		App: AppConfig{
			Env:             getEnv("APP_ENV", "development"),
			Port:            getEnv("APP_PORT", "8080"),
			ReadTimeout:     mustDuration("APP_READ_TIMEOUT", "15s"),
			WriteTimeout:    mustDuration("APP_WRITE_TIMEOUT", "15s"),
			ShutdownTimeout: mustDuration("APP_SHUTDOWN_TIMEOUT", "10s"),
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     mustInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "task_management"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       mustInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			AccessSecret:  getEnv("JWT_ACCESS_SECRET", "super-secret-access-key"),
			RefreshSecret: getEnv("JWT_REFRESH_SECRET", "super-secret-refresh-key"),
			AccessTTL:     mustDuration("JWT_ACCESS_TTL", "15m"),
			RefreshTTL:    mustDuration("JWT_REFRESH_TTL", "168h"),
		},
		Rate: RateLimitConfig{
			RPS:   mustInt("RATE_LIMIT_RPS", 5),
			Burst: mustInt("RATE_LIMIT_BURST", 10),
		},
		Work: WorkerConfig{
			DeadlineInterval:     mustDuration("WORKER_DEADLINE_INTERVAL", "1m"),
			TokenCleanupInterval: mustDuration("WORKER_TOKEN_CLEANUP_INTERVAL", "15m"),
		},
	}

	if cfg.JWT.AccessSecret == "" || cfg.JWT.RefreshSecret == "" {
		log.Fatal("jwt secrets must be configured")
	}

	return cfg
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode,
	)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func mustDuration(key, fallback string) time.Duration {
	value := getEnv(key, fallback)
	d, err := time.ParseDuration(value)
	if err != nil {
		log.Fatalf("invalid duration for %s: %v", key, err)
	}
	return d
}

func mustInt(key string, fallback int) int {
	value := getEnv(key, strconv.Itoa(fallback))
	n, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("invalid integer for %s: %v", key, err)
	}
	return n
}
