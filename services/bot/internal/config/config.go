package config

import "os"

type Config struct {
	BotToken   string
	APIBaseURL string
}

func FromEnv() Config {
	return Config{
		BotToken:   getenv("TELEGRAM_BOT_TOKEN", "change_me"),
		APIBaseURL: getenv("API_BASE_URL", "http://usflow-api:8080"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

