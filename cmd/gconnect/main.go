package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"capri-test/internal/calendar"
)

// gconnect menghubungkan akun Google Calendar tanpa menjalankan jendela Capri.
// Pemakaian: go run ./cmd/gconnect
func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fatal(err)
	}
	dir := filepath.Join(home, ".capri")
	cfg, err := calendar.LoadClientConfig(filepath.Join(dir, "google_client.json"))
	if err != nil {
		fatal(err)
	}
	tokenPath := filepath.Join(dir, "google_token.json")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if err := calendar.Login(ctx, cfg, tokenPath); err != nil {
		fatal(err)
	}
	svc, err := calendar.Service(ctx, cfg, tokenPath)
	if err != nil {
		fatal(err)
	}
	now := time.Now()
	events, err := calendar.FetchEvents(ctx, svc, now, now.Add(24*time.Hour))
	if err != nil {
		fatal(err)
	}
	fmt.Printf("Terhubung. %d event dalam 24 jam ke depan. Token: %s\n", len(events), tokenPath)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "gagal:", err)
	os.Exit(1)
}
