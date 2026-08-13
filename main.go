package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	appConfiguration, loadError := loadConfiguration("config.json")
	if loadError != nil {
		log.Fatalf("failed to load config: %v", loadError)
	}

	discordBot := newDiscordBot(appConfiguration.DiscordBotToken, appConfiguration)

	if startError := discordBot.start(); startError != nil {
		log.Fatalf("failed to start bot: %v", startError)
	}

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownSignal

	log.Println("shutting down...")
	discordBot.close()
}
