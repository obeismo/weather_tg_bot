package handler

import (
	"log"
	"weather_bot/internal/weather"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func RunBot(key, token string, debug bool) error {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return err
	}

	bot.Debug = debug

	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		message := update.Message

		if message.Text == "/start" {
			msg := tgbotapi.NewMessage(
				message.Chat.ID,
				"Здравствуйте! Этот бот показывает погоду по геолокации.\nНажмите кнопку ниже.",
			)

			msg.ReplyMarkup = locationKeyboard()

			if _, err := bot.Send(msg); err != nil {
				log.Println(err)
			}

			continue
		}

		if message.Location != nil {
			latitude := message.Location.Latitude
			longitude := message.Location.Longitude

			weatherResp, err := weather.GetWeatherByCoords(key, latitude, longitude)
			if err != nil {
				log.Println(err)

				msg := tgbotapi.NewMessage(
					message.Chat.ID,
					"Извините, что-то пошло не так, попробуйте повторить запрос позже",
				)
				msg.ReplyToMessageID = message.MessageID
				if _, err := bot.Send(msg); err != nil {
					log.Println(err)
				}

				continue
			}

			weatherMsg := weather.FormatWeather(weatherResp)

			msg := tgbotapi.NewMessage(message.Chat.ID, weatherMsg)
			msg.ReplyToMessageID = message.MessageID

			if _, err := bot.Send(msg); err != nil {
				log.Printf("sending message problem: %s\n", err)
			}

			continue
		}
	}

	return nil
}

func locationKeyboard() tgbotapi.ReplyKeyboardMarkup {
	button := tgbotapi.NewKeyboardButtonLocation("Отправить геолокацию")

	keyboard := tgbotapi.NewReplyKeyboard(tgbotapi.NewKeyboardButtonRow(button))

	keyboard.ResizeKeyboard = true
	keyboard.OneTimeKeyboard = true

	return keyboard
}
