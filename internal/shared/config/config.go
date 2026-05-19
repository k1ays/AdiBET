package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServiceName     string
	HTTPPort        string
	GRPCPort        string
	MetricsPort     string
	DatabaseURL     string
	RedisURL        string
	NatsURL         string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	UserServiceGRPC string
	MatchServiceGRPC string
	BetServiceGRPC   string
	NotificationServiceGRPC string
	SMTPHost        string
	SMTPPort        string
	SMTPUser        string
	SMTPPassword    string
	SMTPFrom        string
	OTLPEndpoint    string
	LogLevel        string
	Environment     string
}

func Load(service string) *Config {
	return &Config{
		ServiceName:             service,
		HTTPPort:                env("HTTP_PORT", "8080"),
		GRPCPort:                env("GRPC_PORT", "9091"),
		MetricsPort:             env("METRICS_PORT", "9090"),
		DatabaseURL:             env("DATABASE_URL", ""),
		RedisURL:                env("REDIS_URL", "redis://redis:6379/0"),
		NatsURL:                 env("NATS_URL", "nats://nats:4222"),
		JWTSecret:               env("JWT_SECRET", "adibet-dev-secret-change-me"),
		AccessTokenTTL:          envDuration("ACCESS_TOKEN_TTL", 30*time.Minute),
		RefreshTokenTTL:         envDuration("REFRESH_TOKEN_TTL", 24*7*time.Hour),
		UserServiceGRPC:         env("USER_SERVICE_GRPC", "user-service:9091"),
		MatchServiceGRPC:        env("MATCH_SERVICE_GRPC", "match-service:9091"),
		BetServiceGRPC:          env("BET_SERVICE_GRPC", "bet-service:9091"),
		NotificationServiceGRPC: env("NOTIFICATION_SERVICE_GRPC", "notification-service:9091"),
		SMTPHost:                env("SMTP_HOST", "mailhog"),
		SMTPPort:                env("SMTP_PORT", "1025"),
		SMTPUser:                env("SMTP_USER", ""),
		SMTPPassword:            env("SMTP_PASSWORD", ""),
		SMTPFrom:                env("SMTP_FROM", "noreply@adibet.local"),
		OTLPEndpoint:            env("OTLP_ENDPOINT", "jaeger:4318"),
		LogLevel:                env("LOG_LEVEL", "info"),
		Environment:             env("ENVIRONMENT", "development"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
