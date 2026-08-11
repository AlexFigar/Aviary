package bot

import (
	"log"

	"github.com/bwmarrin/discordgo"

	"aviary/command"
)

type Bot struct {
	Session *discordgo.Session
	Handler *command.Handler
}

func New(token string, handler *command.Handler) *Bot {
	s, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("failed to create discord session: %v", err)
	}

	return &Bot{
		Session: s,
		Handler: handler,
	}
}

func (b *Bot) Start() error {
	b.Session.AddHandler(b.readyHandler)
	b.Session.AddHandler(b.interactionHandler)

	b.Session.Identify.Intents = discordgo.IntentsGuildMessageTyping
	err := b.Session.Open()
	if err != nil {
		return err
	}

	return nil
}

func (b *Bot) Close() error {
	return b.Session.Close()
}

func (b *Bot) readyHandler(s *discordgo.Session, r *discordgo.Ready) {
	log.Printf("bot logged in as %s", r.User.String())
	b.Handler.Register(r.User.ID)
}

func (b *Bot) interactionHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		switch i.ApplicationCommandData().Name {
		case "help":
			b.Handler.HandleHelp(i.Interaction)
		case "status":
			b.Handler.HandleStatus(i.Interaction)
		case "start":
			b.Handler.HandleStart(i.Interaction)
		default:
			log.Printf("unknown command: %s", i.ApplicationCommandData().Name)
		}
	}
}
