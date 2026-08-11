package config

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type ServerConfig struct {
	Name          string `json:"name"`
	Host          string `json:"host"`
	SSHUser       string `json:"ssh-user"`
	SSHPassword   string `json:"ssh-password"`
	ContainerName string `json:"container-name"`
	Port          int    `json:"port"`
	PublicIP      string `json:"public-ip,omitempty"`
	PublicPort    int    `json:"public-port,omitempty"`
}

func (s *ServerConfig) EffectivePublicIP(globalIP string) string {
	if s.PublicIP != "" {
		return s.PublicIP
	}
	return globalIP
}

func (s *ServerConfig) EffectivePublicPort() int {
	if s.PublicPort != 0 {
		return s.PublicPort
	}
	return s.Port
}

type Config struct {
	DiscordToken string         `json:"discord-token"`
	PublicIP     string         `json:"public-ip"`
	Servers      []ServerConfig `json:"servers"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if cfg.DiscordToken == "" {
		return nil, fmt.Errorf("discord-token is required")
	}

	if len(cfg.Servers) == 0 {
		return nil, fmt.Errorf("no servers configured")
	}

	for i, s := range cfg.Servers {
		if s.Name == "" || s.Host == "" || s.SSHUser == "" || s.SSHPassword == "" || s.ContainerName == "" || s.Port == 0 {
			return nil, fmt.Errorf("server %d (%q) has missing required fields", i, s.Name)
		}
	}

	if cfg.PublicIP == "" {
		ip, err := detectPublicIP()
		if err != nil {
			log.Printf("warning: could not auto-detect public IP: %v", err)
			cfg.PublicIP = "unknown"
		} else {
			cfg.PublicIP = ip
			log.Printf("auto-detected public IP: %s", cfg.PublicIP)
		}
	}

	return &cfg, nil
}

func detectPublicIP() (string, error) {
	resp, err := http.Get("https://ifconfig.co")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(string(body))

	if ip == "" {
		return "", fmt.Errorf("empty response from IP detection service")
	}

	return ip, nil
}
