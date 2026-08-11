package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"aviary/bot"
	"aviary/command"
	"aviary/config"
	"aviary/server"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	manager := server.New()
	handler := &command.Handler{
		Cfg:     cfg,
		Manager: manager,
	}

	b := bot.New(cfg.DiscordToken, handler)
	handler.Session = b.Session

	if err := b.Start(); err != nil {
		log.Fatalf("failed to start bot: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	b.Close()
}
