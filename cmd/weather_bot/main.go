package main

import (
	"fmt"
	"log"
	"os"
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

	if err := handler.RunBot(weatherKey, botToken); err != nil {
		return err
	}

	return nil
}
