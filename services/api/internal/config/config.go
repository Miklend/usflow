package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL     string
	DevAuthEnabled  bool
	TelegramBotToken string
	HTTP            HTTPConfig
	JWT             JWTConfig
	AllowedOrigins  string
}

type HTTPConfig struct {
	Addr string
}

type JWTConfig struct {
	Secret string
	TTL    time.Duration
}

func FromEnv() Config {
	return Config{
		DatabaseURL:    getenv("DATABASE_URL", "postgres://usflow:usflow@postgres:5432/usflow?sslmode=disable"),
		DevAuthEnabled: getenvBool("DEV_AUTH_ENABLED", true),
		TelegramBotToken: getenv("TELEGRAM_BOT_TOKEN", ""),
		HTTP: HTTPConfig{
			Addr: ":" + getenv("API_PORT", "8080"),
		},
		JWT: JWTConfig{
			Secret: getenv("JWT_SECRET", "change_me_long_random_secret"),
			TTL:    getenvDurationSeconds("JWT_TTL_SECONDS", 60*60*24*30),
		},
		AllowedOrigins: getenv("CORS_ALLOWED_ORIGINS", "*"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

func getenvDurationSeconds(key string, defSeconds int) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return time.Duration(defSeconds) * time.Second
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return time.Duration(defSeconds) * time.Second
	}
	return time.Duration(i) * time.Second
}
