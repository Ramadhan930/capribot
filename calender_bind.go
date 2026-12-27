package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"capri-test/internal/calendar"
)

// ConnectCalendar menghubungkan Google Calendar (sekali), lalu menghitung event 24 jam ke depan
// untuk memastikan data benar-benar terbaca. URL persetujuan dicetak di terminal.
func (a *App) ConnectCalendar() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".capri")
	cfg, err := calendar.LoadClientConfig(filepath.Join(dir, "google_client.json"))
	if err != nil {
		return "", err
	}
	tokenPath := filepath.Join(dir, "google_token.json")

	if err := calendar.Login(a.ctx, cfg, tokenPath); err != nil {
		return "", err
	}
	svc, err := calendar.Service(a.ctx, cfg, tokenPath)
	if err != nil {
		return "", err
	}
	now := time.Now()
	events, err := calendar.FetchEvents(a.ctx, svc, now, now.Add(24*time.Hour))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Terhubung. %d event dalam 24 jam ke depan.", len(events)), nil
}
