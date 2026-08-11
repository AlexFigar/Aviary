package command

import (
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"

	"aviary/config"
	"aviary/server"
)

type Handler struct {
	Session *discordgo.Session
	Cfg     *config.Config
	Manager *server.Manager
}

func (h *Handler) Register(appID string) {
	choices := make([]*discordgo.ApplicationCommandOptionChoice, 0, len(h.Cfg.Servers))
	for _, s := range h.Cfg.Servers {
		choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
			Name:  s.Name,
			Value: s.Name,
		})
	}

	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "help",
			Description: "Show all available commands",
		},
		{
			Name:        "status",
			Description: "Show all game server containers and their status",
		},
		{
			Name:        "start",
			Description: "Start a game server",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "server",
					Description: "Name of the server to start",
					Required:    true,
					Choices:     choices,
				},
			},
		},
	}

	_, err := h.Session.ApplicationCommandBulkOverwrite(appID, "", commands)
	if err != nil {
		log.Fatalf("failed to register commands: %v", err)
	}
	log.Printf("registered %d slash commands", len(commands))
}

func (h *Handler) HandleHelp(i *discordgo.Interaction) {
	embed := &discordgo.MessageEmbed{
		Title:       "Aviary - Available Commands",
		Description: "Use these commands to manage your game servers.",
		Fields: []*discordgo.MessageEmbedField{
			{Name: "/help", Value: "Show this help message"},
			{Name: "/status", Value: "Show all game server containers and their status"},
			{Name: "/start <server>", Value: "Start a game server and get connection info"},
		},
		Color: 0x5865F2,
	}

	resp := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{embed},
		},
	}

	if err := h.Session.InteractionRespond(i, resp); err != nil {
		log.Printf("failed to respond to help: %v", err)
	}
}

func (h *Handler) HandleStatus(i *discordgo.Interaction) {
	resp := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Checking server statuses...",
		},
	}

	if err := h.Session.InteractionRespond(i, resp); err != nil {
		log.Printf("failed to respond to status: %v", err)
		return
	}

	var fields []*discordgo.MessageEmbedField
	for _, srv := range h.Cfg.Servers {
		status, err := h.Manager.GetContainerStatus(srv)
		if err != nil {
			status = fmt.Sprintf("error: %v", err)
		}
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:   srv.Name,
			Value:  fmt.Sprintf("Container: %s\nConnect: %s:%d\nStatus: %s", srv.ContainerName, srv.EffectivePublicIP(h.Cfg.PublicIP), srv.EffectivePublicPort(), status),
			Inline: false,
		})
	}

	embed := &discordgo.MessageEmbed{
		Title:  "Server Status",
		Fields: fields,
		Color:  0x5865F2,
	}

	if _, err := h.Session.FollowupMessageCreate(i, false, &discordgo.WebhookParams{
		Embeds: []*discordgo.MessageEmbed{embed},
	}); err != nil {
		log.Printf("failed to send status followup: %v", err)
	}
}

func (h *Handler) HandleStart(i *discordgo.Interaction) {
	serverName := ""
	for _, opt := range i.ApplicationCommandData().Options {
		if opt.Name == "server" {
			serverName = opt.StringValue()
			break
		}
	}

	var target *config.ServerConfig
	for _, srv := range h.Cfg.Servers {
		if strings.EqualFold(srv.Name, serverName) {
			target = &srv
			break
		}
	}

	if target == nil {
		resp := &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("server '%s' not found", serverName),
			},
		}
		h.Session.InteractionRespond(i, resp)
		return
	}

	resp := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("Starting %s...", target.Name),
		},
	}

	if err := h.Session.InteractionRespond(i, resp); err != nil {
		log.Printf("failed to respond to start: %v", err)
		return
	}

	err := h.Manager.StartContainer(*target)
	if err != nil {
		h.Session.FollowupMessageCreate(i, false, &discordgo.WebhookParams{
			Content: fmt.Sprintf("Failed to start %s: %v", target.Name, err),
		})
		return
	}

	ip := target.EffectivePublicIP(h.Cfg.PublicIP)
	port := target.EffectivePublicPort()

	embed := &discordgo.MessageEmbed{
		Title:       fmt.Sprintf("%s is running!", target.Name),
		Description: fmt.Sprintf("Connect to: **%s:%d**", ip, port),
		Color:       0x57F287,
	}

	h.Session.FollowupMessageCreate(i, false, &discordgo.WebhookParams{
		Embeds: []*discordgo.MessageEmbed{embed},
	})
}
