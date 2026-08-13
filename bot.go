package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"golang.org/x/crypto/ssh"
)

type DiscordBot struct {
	discordSession  *discordgo.Session
	appConfig       *ApplicationConfiguration
	sshConnectionMap map[string]*ssh.Client
}

func newDiscordBot(botToken string, configuration *ApplicationConfiguration) *DiscordBot {
	newSession, creationError := discordgo.New("Bot " + botToken)
	if creationError != nil {
		log.Fatalf("failed to create discord session: %v", creationError)
	}

	return &DiscordBot{
		discordSession:     newSession,
		appConfig:          configuration,
		sshConnectionMap:   make(map[string]*ssh.Client),
	}
}

func (bot *DiscordBot) start() error {
	bot.discordSession.AddHandler(bot.handleReadyEvent)
	bot.discordSession.AddHandler(bot.handleInteractionEvent)

	bot.discordSession.Identify.Intents = discordgo.IntentsGuildMessageTyping
	openError := bot.discordSession.Open()
	if openError != nil {
		return openError
	}

	return nil
}

func (bot *DiscordBot) close() error {
	return bot.discordSession.Close()
}

func (bot *DiscordBot) handleReadyEvent(session *discordgo.Session, readyEvent *discordgo.Ready) {
	log.Printf("bot logged in as %s", readyEvent.User.String())
	bot.registerSlashCommands(readyEvent.User.ID)
}

func (bot *DiscordBot) handleInteractionEvent(session *discordgo.Session, interactionEvent *discordgo.InteractionCreate) {
	switch interactionEvent.Type {
	case discordgo.InteractionApplicationCommand:
		commandName := interactionEvent.ApplicationCommandData().Name
		switch commandName {
		case "help":
			bot.handleHelpCommand(interactionEvent.Interaction)
		case "status":
			bot.handleStatusCommand(interactionEvent.Interaction)
		case "start":
			bot.handleStartCommand(interactionEvent.Interaction)
		default:
			log.Printf("unknown command: %s", commandName)
		}
	}
}

func (bot *DiscordBot) registerSlashCommands(botApplicationId string) {
	serverNameChoices := make([]*discordgo.ApplicationCommandOptionChoice, 0, len(bot.appConfig.Servers))
	for _, serverConfig := range bot.appConfig.Servers {
		serverNameChoices = append(serverNameChoices, &discordgo.ApplicationCommandOptionChoice{
			Name:  serverConfig.DisplayName,
			Value: serverConfig.DisplayName,
		})
	}

	slashCommands := []*discordgo.ApplicationCommand{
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
					Choices:     serverNameChoices,
				},
			},
		},
	}

	_, registerError := bot.discordSession.ApplicationCommandBulkOverwrite(botApplicationId, "", slashCommands)
	if registerError != nil {
		log.Fatalf("failed to register commands: %v", registerError)
	}
	log.Printf("registered %d slash commands", len(slashCommands))
}

func (bot *DiscordBot) handleHelpCommand(interaction *discordgo.Interaction) {
	helpEmbed := &discordgo.MessageEmbed{
		Title:       "Aviary - Available Commands",
		Description: "Use these commands to manage your game servers.",
		Fields: []*discordgo.MessageEmbedField{
			{Name: "/help", Value: "Show this help message"},
			{Name: "/status", Value: "Show all game server containers and their status"},
			{Name: "/start <server>", Value: "Start a game server and get connection info"},
		},
		Color: 0x5865F2,
	}

	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{helpEmbed},
		},
	}

	if respondError := bot.discordSession.InteractionRespond(interaction, response); respondError != nil {
		log.Printf("failed to respond to help: %v", respondError)
	}
}

func (bot *DiscordBot) handleStatusCommand(interaction *discordgo.Interaction) {
	acknowledgmentResponse := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Checking server statuses...",
		},
	}

	if respondError := bot.discordSession.InteractionRespond(interaction, acknowledgmentResponse); respondError != nil {
		log.Printf("failed to respond to status: %v", respondError)
		return
	}

	var statusFields []*discordgo.MessageEmbedField
	for _, serverConfig := range bot.appConfig.Servers {
		containerStatusText, statusError := bot.getDockerContainerStatus(serverConfig)
		if statusError != nil {
			containerStatusText = fmt.Sprintf("error: %v", statusError)
		}
		statusFields = append(statusFields, &discordgo.MessageEmbedField{
			Name:   serverConfig.DisplayName,
			Value:  fmt.Sprintf("Container: %s\nConnect: %s:%d\nStatus: %s", serverConfig.ContainerName, serverConfig.PublicIpToDisplay(bot.appConfig.GlobalPublicIp), serverConfig.PublicPortToDisplay(), containerStatusText),
			Inline: false,
		})
	}

	statusEmbed := &discordgo.MessageEmbed{
		Title:  "Server Status",
		Fields: statusFields,
		Color:  0x5865F2,
	}

	if _, followupError := bot.discordSession.FollowupMessageCreate(interaction, false, &discordgo.WebhookParams{
		Embeds: []*discordgo.MessageEmbed{statusEmbed},
	}); followupError != nil {
		log.Printf("failed to send status followup: %v", followupError)
	}
}

func (bot *DiscordBot) handleStartCommand(interaction *discordgo.Interaction) {
	requestedServerName := ""
	for _, commandOption := range interaction.ApplicationCommandData().Options {
		if commandOption.Name == "server" {
			requestedServerName = commandOption.StringValue()
			break
		}
	}

	var serverToStart *ServerConfiguration
	for _, serverConfig := range bot.appConfig.Servers {
		if strings.EqualFold(serverConfig.DisplayName, requestedServerName) {
			serverToStart = &serverConfig
			break
		}
	}

	if serverToStart == nil {
		notFoundResponse := &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("server '%s' not found", requestedServerName),
			},
		}
		bot.discordSession.InteractionRespond(interaction, notFoundResponse)
		return
	}

	acknowledgmentResponse := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("Starting %s...", serverToStart.DisplayName),
		},
	}

	if respondError := bot.discordSession.InteractionRespond(interaction, acknowledgmentResponse); respondError != nil {
		log.Printf("failed to respond to start: %v", respondError)
		return
	}

	startError := bot.startDockerContainer(*serverToStart)
	if startError != nil {
		bot.discordSession.FollowupMessageCreate(interaction, false, &discordgo.WebhookParams{
			Content: fmt.Sprintf("Failed to start %s: %v", serverToStart.DisplayName, startError),
		})
		return
	}

	connectionIp := serverToStart.PublicIpToDisplay(bot.appConfig.GlobalPublicIp)
	connectionPort := serverToStart.PublicPortToDisplay()

	successEmbed := &discordgo.MessageEmbed{
		Title:       fmt.Sprintf("%s is running!", serverToStart.DisplayName),
		Description: fmt.Sprintf("Connect to: **%s:%d**", connectionIp, connectionPort),
		Color:       0x57F287,
	}

	bot.discordSession.FollowupMessageCreate(interaction, false, &discordgo.WebhookParams{
		Embeds: []*discordgo.MessageEmbed{successEmbed},
	})
}

func (bot *DiscordBot) getSSHClient(serverConfig ServerConfiguration) (*ssh.Client, error) {
	connectionIdentifier := serverConfig.InternalHostIp + ":" + serverConfig.SshUsername
	if existingSshClient, connectionExists := bot.sshConnectionMap[connectionIdentifier]; connectionExists {
		if closeError := existingSshClient.Conn.Close(); closeError != nil {
			log.Printf("warning: failed to close existing SSH connection: %v", closeError)
		}
		delete(bot.sshConnectionMap, connectionIdentifier)
	}

	passwordAuthentication := ssh.Password(serverConfig.SshPassword)
	sshClientConfig := &ssh.ClientConfig{
		User:            serverConfig.SshUsername,
		Auth:            []ssh.AuthMethod{passwordAuthentication},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	newSshClient, dialError := ssh.Dial("tcp", serverConfig.InternalHostIp+":22", sshClientConfig)
	if dialError != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", serverConfig.InternalHostIp, dialError)
	}

	bot.sshConnectionMap[connectionIdentifier] = newSshClient
	return newSshClient, nil
}

func (bot *DiscordBot) startDockerContainer(serverConfig ServerConfiguration) error {
	sshClient, sshError := bot.getSSHClient(serverConfig)
	if sshError != nil {
		return sshError
	}

	sshSession, sessionError := sshClient.NewSession()
	if sessionError != nil {
		return fmt.Errorf("failed to create SSH session: %w", sessionError)
	}
	defer sshSession.Close()

	remoteCommand := fmt.Sprintf("docker start %s", serverConfig.ContainerName)
	commandOutput, commandError := sshSession.CombinedOutput(remoteCommand)
	if commandError != nil {
		return fmt.Errorf("failed to start container: %s", strings.TrimSpace(string(commandOutput)))
	}

	log.Printf("started container %s on %s", serverConfig.ContainerName, serverConfig.InternalHostIp)
	return nil
}

func (bot *DiscordBot) getDockerContainerStatus(serverConfig ServerConfiguration) (string, error) {
	sshClient, sshError := bot.getSSHClient(serverConfig)
	if sshError != nil {
		return "", sshError
	}

	sshSession, sessionError := sshClient.NewSession()
	if sessionError != nil {
		return "", fmt.Errorf("failed to create SSH session: %w", sessionError)
	}
	defer sshSession.Close()

	remoteCommand := fmt.Sprintf("docker inspect --format='{{.State.Status}}' %s 2>/dev/null || echo 'not found'", serverConfig.ContainerName)
	commandOutput, commandError := sshSession.CombinedOutput(remoteCommand)
	if commandError != nil {
		return "", fmt.Errorf("failed to get container status: %w", commandError)
	}

	statusText := strings.TrimSpace(string(commandOutput))
	statusText = strings.Trim(statusText, "'\"")
	return statusText, nil
}
