package main

import (
	"crypto-rate-bot/internal/bot"
	"crypto-rate-bot/internal/server"
	"flag"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	mode := flag.String("mode", "server", "Що запускати: bot, server або all")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Помилка завантаження .env файлу: %v", err)
	}

	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	coinAPIKey := os.Getenv("COINAPI_KEY")
	httpPort := os.Getenv("HTTP_PORT")

	if httpPort == "" {
		httpPort = "8080"
	}

	if coinAPIKey == "" {
		log.Fatal("COINAPI_KEY не знайдено у .env файлі")
	}

	switch *mode {
	case "server":
		log.Println("HTTP server is booting...")
		srv := server.Server{CoinAPIKey: coinAPIKey}
		if err := srv.Start(httpPort); err != nil {
			log.Fatalf("Server error: %v", err)
		}

	case "bot":
		log.Println("Telegram-bot is booting...")
		if telegramToken == "" {
			log.Fatal("TELEGRAM_BOT_TOKEN not found in .env file")
		}
		if err := bot.Run(telegramToken, coinAPIKey); err != nil {
			log.Fatalf("Bot launch error: %v", err)
		}
	case "all":
		log.Println("Server and bot is booting...")
		if telegramToken == "" {
			log.Fatal("TELEGRAM_BOT_TOKEN not found in .env file")
		}

		go func() {
			srv := server.Server{CoinAPIKey: coinAPIKey}
			if err := srv.Start(httpPort); err != nil {
				log.Fatalf("Server error: %v", err)
			}
		}()

		if err := bot.Run(telegramToken, coinAPIKey); err != nil {
			log.Fatalf("Bot launch error: %v", err)
		}
	default:
		log.Fatalf("Unknown mode: %s. Write -mode=bot, -mode=server or -mode=all", *mode)
	}

	if err := bot.Run(telegramToken, coinAPIKey); err != nil {
		log.Fatalf("Помилка запуску бота: %v", err)
	}
}
