package app

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"usflow/services/bot/internal/api_client"
	"usflow/services/bot/internal/bot"
	"usflow/services/bot/internal/config"
	"usflow/services/bot/internal/state"
)

type App struct {
	b *bot.Bot
}

func New(cfg config.Config) (*App, error) {
	if cfg.BotToken == "" || cfg.BotToken == "change_me" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is not set")
	}
	tg, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		return nil, err
	}

	client := api_client.New(cfg.APIBaseURL)
	st := state.NewInMemory()
	b := bot.New(tg, client, st)
	return &App{b: b}, nil
}

func (a *App) Run() { a.b.Run() }

