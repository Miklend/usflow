package main

import (
	"log"

	"usflow/services/bot/internal/app"
	"usflow/services/bot/internal/config"
)

func main() {
	cfg := config.FromEnv()
	a, err := app.New(cfg)
	if err != nil {
		log.Fatalf("init bot: %v", err)
	}
	log.Printf("usflow-bot started")
	a.Run()
}

