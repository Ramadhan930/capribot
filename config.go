package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// userConfig adalah isi %USERPROFILE%\.capri\config.json (atau ~/.capri/config.json di WSL).
type userConfig struct {
	GroqAPIKey     string `json:"groq_api_key"`
	TelegramToken  string `json:"telegram_token"`
	TelegramChatID int64  `json:"telegram_chat_id"`
}

// configDir adalah folder data Capri.
func configDir() string {
	if d := strings.TrimSpace(os.Getenv("CAPRI_HOME")); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".capri"
	}
	return filepath.Join(home, ".capri")
}

func readConfig(dir string) userConfig {
	var c userConfig
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return c
	}
	_ = json.Unmarshal(data, &c)
	return c
}

// loadAPIKey membaca kunci Groq dari environment, lalu dari config.json.
func loadAPIKey(dir string) string {
	if k := strings.TrimSpace(os.Getenv("GROQ_API_KEY")); k != "" {
		return k
	}
	return strings.TrimSpace(readConfig(dir).GroqAPIKey)
}

// loadTelegram membaca token dan chat id Telegram dari config.json.
func loadTelegram(dir string) (string, int64) {
	c := readConfig(dir)
	return strings.TrimSpace(c.TelegramToken), c.TelegramChatID
}
