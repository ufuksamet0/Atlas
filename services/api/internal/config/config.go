package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr        string
	DatabaseURL string
	AllowAnon   bool
	AdminToken  string
	WorkRoot    string
	SecretsKey  string
	WebhookKey  string
	ReadyTimeout int
	RateLimitRPM int
	TLSAddr    string
}

func FromEnv() Config {
	return Config{
		Addr:        envOr("ADDR", ":8090"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		AllowAnon:   envOr("ALLOW_ANON", "false") == "true",
		AdminToken:  os.Getenv("ADMIN_TOKEN"),
		WorkRoot:    envOr("WORK_ROOT", "/tmp/atlas-work"),
		SecretsKey:  envOr("SECRETS_KEY", "atlas-dev-only-change-me-32bytes!!"),
		WebhookKey:  os.Getenv("WEBHOOK_SECRET"),
		ReadyTimeout: envInt("READY_TIMEOUT_SECS", 60),
		RateLimitRPM: envInt("RATE_LIMIT_RPM", 300),
		TLSAddr:     os.Getenv("TLS_ADDR"),
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func envInt(k string, d int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return d
}
