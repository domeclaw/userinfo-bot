package main

import (
	"fmt"
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is not set")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}

	bot.Debug = false
	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		if update.Message.Command() == "start" {
			user := update.Message.From

			username := ""
			if user.UserName != "" {
				username = "@" + user.UserName
			} else {
				username = "(no username)"
			}

			lastName := user.LastName
			if lastName == "" {
				lastName = "(none)"
			}

			lang := user.LanguageCode
			if lang == "" {
				lang = "(unknown)"
			}

			text := fmt.Sprintf(
				"%s\nId: %d\nFirst: %s\nLast: %s\nLang: %s",
				username,
				user.ID,
				user.FirstName,
				lastName,
				lang,
			)

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
			if _, err := bot.Send(msg); err != nil {
				log.Printf("Error sending message: %v", err)
			}
		}
	}
}
