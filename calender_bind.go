package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"capri-test/internal/calendar"
)

const (
	pollEvery     = 2 * time.Minute
	pollLookahead = 24 * time.Hour
	pollTimeout   = 30 * time.Second
)

// reminders hanya diakses dari goroutine pollLoop, jadi tidak perlu mutex.
var reminders = calendar.NewTracker()

// pollLoop memeriksa kalender berkala dan mengirim pengingat serta pertanyaan terlewat ke UI.
func (a *App) pollLoop(ctx context.Context) {
	a.pollCalendar(ctx)
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.pollCalendar(ctx)
		}
	}
}

func (a *App) pollCalendar(ctx context.Context) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	dir := filepath.Join(home, ".capri")
	clientPath := filepath.Join(dir, "google_client.json")
	tokenPath := filepath.Join(dir, "google_token.json")

	if _, err := os.Stat(tokenPath); err != nil {
		return // belum terhubung ke Google Calendar
	}
	cfg, err := calendar.LoadClientConfig(clientPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: poll config:", err)
		return
	}
	svc, err := calendar.Service(ctx, cfg, tokenPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: poll service:", err)
		return
	}

	fetchCtx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	now := time.Now()
	events, err := calendar.FetchEvents(fetchCtx, svc, now, now.Add(pollLookahead))
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: poll fetch:", err)
		return
	}

	for _, e := range reminders.Due(events, now, calendar.DefaultLeadTime) {
		runtime.EventsEmit(a.ctx, "reminder", map[string]string{
			"title": e.Title,
			"start": e.Start.Format("15:04"),
		})
	}

	// Event yang sudah selesai dan pernah diingatkan: minta alasannya sekali.
	for _, e := range reminders.Missed(now) {
		runtime.EventsEmit(a.ctx, "missed", map[string]string{
			"title": e.Title,
			"start": e.Start.Format("15:04"),
		})
	}
}
