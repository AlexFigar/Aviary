package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type ServerConfiguration struct {
	DisplayName     string `json:"name"`
	InternalHostIp  string `json:"host"`
	SshUsername     string `json:"ssh-user"`
	SshPassword     string `json:"ssh-password"`
	ContainerName   string `json:"container-name"`
	InternalPort    int    `json:"port"`
	OverridePublicIp string `json:"public-ip,omitempty"`
	OverridePublicPort int  `json:"public-port,omitempty"`
}

func (serverConfig *ServerConfiguration) PublicIpToDisplay(globalPublicIp string) string {
	if serverConfig.OverridePublicIp != "" {
		return serverConfig.OverridePublicIp
	}
	return globalPublicIp
}

func (serverConfig *ServerConfiguration) PublicPortToDisplay() int {
	if serverConfig.OverridePublicPort != 0 {
		return serverConfig.OverridePublicPort
	}
	return serverConfig.InternalPort
}

type ApplicationConfiguration struct {
	DiscordBotToken string                `json:"discord-token"`
	GlobalPublicIp  string                `json:"public-ip"`
	Servers         []ServerConfiguration `json:"servers"`
}

func loadConfiguration(filePath string) (*ApplicationConfiguration, error) {
	fileContents, readFileError := os.ReadFile(filePath)
	if readFileError != nil {
		return nil, fmt.Errorf("failed to read config file: %w", readFileError)
	}

	var loadedConfig ApplicationConfiguration
	parseError := json.Unmarshal(fileContents, &loadedConfig)
	if parseError != nil {
		return nil, fmt.Errorf("failed to parse config: %w", parseError)
	}

	if loadedConfig.DiscordBotToken == "" {
		return nil, fmt.Errorf("discord-token is required")
	}

	if len(loadedConfig.Servers) == 0 {
		return nil, fmt.Errorf("no servers configured")
	}

	for serverIndex, serverConfig := range loadedConfig.Servers {
		if serverConfig.DisplayName == "" || serverConfig.InternalHostIp == "" || serverConfig.SshUsername == "" || serverConfig.SshPassword == "" || serverConfig.ContainerName == "" || serverConfig.InternalPort == 0 {
			return nil, fmt.Errorf("server %d (%q) has missing required fields", serverIndex, serverConfig.DisplayName)
		}
	}

	if loadedConfig.GlobalPublicIp == "" {
		detectedIp, detectError := detectPublicIpAddress()
		if detectError != nil {
			log.Printf("warning: could not auto-detect public IP: %v", detectError)
			loadedConfig.GlobalPublicIp = "unknown"
		} else {
			loadedConfig.GlobalPublicIp = detectedIp
			log.Printf("auto-detected public IP: %s", loadedConfig.GlobalPublicIp)
		}
	}

	return &loadedConfig, nil
}

func detectPublicIpAddress() (string, error) {
	httpResponse, httpError := http.Get("https://ifconfig.co")
	if httpError != nil {
		return "", httpError
	}
	defer httpResponse.Body.Close()

	responseBody, readError := io.ReadAll(httpResponse.Body)
	if readError != nil {
		return "", readError
	}
	ipAddress := strings.TrimSpace(string(responseBody))

	if ipAddress == "" {
		return "", fmt.Errorf("empty response from IP detection service")
	}

	return ipAddress, nil
}
