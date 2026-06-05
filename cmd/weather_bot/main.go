package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"weather_bot/internal/handler"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("problem with loading config: %s", err.Error())
	}

	botToken := os.Getenv("TOKEN")
	weatherKey := os.Getenv("WEATHER_KEY")
	botDebug, err := strconv.ParseBool(os.Getenv("BOT_DEBUG"))
	if err != nil {
		return err
	}

	if err := handler.RunBot(weatherKey, botToken, botDebug); err != nil {
		return err
	}

	return nil
}
