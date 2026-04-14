package handler

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	bot *tgbotapi.BotAPI
}

func NewHandler(bot *tgbotapi.BotAPI) *Handler {
	return &Handler{bot: bot}
}

func (h *Handler) Handle(update tgbotapi.Update) {
	if update.Message == nil {
		return
	}

	msg := update.Message

	log.Printf("[%s] %s", msg.From.UserName, msg.Text)

	h.reply(msg.Chat.ID, msg.MessageID, msg.Text)
}

func (h *Handler) reply(chatID int64, replyTo int, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyToMessageID = replyTo

	_, err := h.bot.Send(msg)
	if err != nil {
		log.Println("send error:", err)
	}
}
