package app

import (
	"log"
	"mererem/internal/db"
	"mererem/internal/handler"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Run(cfg Config) {
	db.Init(cfg.DBPath)

	bot, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	// get tg bot channel
	updates := bot.GetUpdatesChan(u)

	handler := handler.NewHandler(bot)

	for update := range updates {
		handler.Handle(update)
	}
}
