package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"capri-test/internal/calendar"
)

func main() {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".capri")
	cfg, err := calendar.LoadClientConfig(filepath.Join(dir, "google_client.json"))
	if err != nil {
		fail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	svc, err := calendar.Service(ctx, cfg, filepath.Join(dir, "google_token.json"))
	if err != nil {
		fail(err)
	}
	start := time.Now().Add(24 * time.Hour).Truncate(time.Hour).Add(9 * time.Hour)
	id, err := calendar.Create(ctx, svc, "Tes gcreate", start, start.Add(time.Hour))
	if err != nil {
		fail(err)
	}
	fmt.Println("Berhasil, event ID:", id)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gagal:", err)
	os.Exit(1)
}
