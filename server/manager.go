package server

import (
	"fmt"
	"log"
	"strings"

	"golang.org/x/crypto/ssh"

	"aviary/config"
)

type Manager struct {
	clients map[string]*ssh.Client
}

func New() *Manager {
	return &Manager{
		clients: make(map[string]*ssh.Client),
	}
}

func (m *Manager) GetClient(srv config.ServerConfig) (*ssh.Client, error) {
	key := srv.Host + ":" + srv.SSHUser
	if client, ok := m.clients[key]; ok {
		if err := client.Conn.Close(); err != nil {
			log.Printf("warning: failed to close existing SSH connection: %v", err)
		}
		delete(m.clients, key)
	}

	auth := ssh.Password(srv.SSHPassword)
	cfg := &ssh.ClientConfig{
		User:            srv.SSHUser,
		Auth:            []ssh.AuthMethod{auth},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	client, err := ssh.Dial("tcp", srv.Host+":22", cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", srv.Host, err)
	}

	m.clients[key] = client
	return client, nil
}

func (m *Manager) StartContainer(srv config.ServerConfig) error {
	client, err := m.GetClient(srv)
	if err != nil {
		return err
	}

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	cmd := fmt.Sprintf("docker start %s", srv.ContainerName)
	output, err := session.CombinedOutput(cmd)
	if err != nil {
		return fmt.Errorf("failed to start container: %s", strings.TrimSpace(string(output)))
	}

	log.Printf("started container %s on %s", srv.ContainerName, srv.Host)
	return nil
}

func (m *Manager) GetContainerStatus(srv config.ServerConfig) (string, error) {
	client, err := m.GetClient(srv)
	if err != nil {
		return "", err
	}

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	cmd := fmt.Sprintf("docker inspect --format='{{.State.Status}}' %s 2>/dev/null || echo 'not found'", srv.ContainerName)
	output, err := session.CombinedOutput(cmd)
	if err != nil {
		return "", fmt.Errorf("failed to get container status: %w", err)
	}

	status := strings.TrimSpace(string(output))
	status = strings.Trim(status, "'\"")
	return status, nil
}
