# Aviary

A Discord bot that manages game server Docker containers on remote machines via SSH.
It doesn't have to be a game server i guess it can just start containers... but I made it to run game servers

## Features

- Slash commands for Discord integration
- Remote server management via SSH (password auth)
- Auto-detects public IP if not configured
- Per-server NAT port mapping support

## Commands

| Command | Description |
|---------|-------------|
| `/help` | Show all available commands |
| `/status` | Show all game server containers and their status |
| `/start <server>` | Start a game server and get connection info |

## Configuration

Edit `config.json` with your bot token and server details:

```json
{
  "discord-token": "your-bot-token-here",
  "public-ip": "36.255.112.140",
  "servers": [
    {
      "name": "minecraft",
      "host": "192.168.1.110",
      "ssh-user": "username",
      "ssh-password": "password",
      "container-name": "minecraft",
      "port": 25565
    },
    {
      "name": "valheim",
      "host": "192.168.1.111",
      "ssh-user": "username",
      "ssh-password": "password",
      "container-name": "valheim",
      "port": 2456,
      "public-port": 2457
    }
  ]
}
```

### Config fields

| Field | Required | Description |
|-------|----------|-------------|
| `discord-token` | yes | Your Discord bot token |
| `public-ip` | no | Public IP shown to users. Auto-detected if omitted |
| `servers` | yes | Array of server configurations |

### Server fields

| Field | Required | Description |
|-------|----------|-------------|
| `name` | yes | Display name (used in `/start` command) |
| `host` | yes | Internal IP of the machine running Docker |
| `ssh-user` | yes | SSH username |
| `ssh-password` | yes | SSH password |
| `container-name` | yes | Docker container name to manage |
| `port` | yes | Internal port the container listens on |
| `public-ip` | no | Override global public IP for this server |
| `public-port` | no | Override port for connection info (NAT mapping) |

## Running

```bash
go run .
```

Or build a binary:

```bash
go build -o aviary .
./aviary
```

## Prerequisites

- Go 1.21+
- Docker installed and accessible on each remote host
- SSH access to remote hosts on port 22
- Discord bot token (create one at the [Discord Developer Portal](https://discord.com/developers/applications))
