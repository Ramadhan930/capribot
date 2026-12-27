package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"capri-test/internal/calendar"
	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

const (
	pollEvery     = 2 * time.Minute
	pollLookahead = 24 * time.Hour
	pollTimeout   = 30 * time.Second
	answerTimeout = 10 * time.Minute
)

// reminders dipakai dari pollLoop dan SubmitReason. Tracker sudah punya mutex sendiri.
var reminders = calendar.NewTracker()

// pollLoop memeriksa pengingat dan batas waktu jawaban secara berkala.
func (a *App) pollLoop(ctx context.Context) {
	a.checkReminders(ctx)
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.checkReminders(ctx)
		}
	}
}

func (a *App) checkReminders(ctx context.Context) {
	a.expireQuestions(time.Now())
	a.pollCalendar(ctx)
}

// expireQuestions mencatat pengabaian sebagai missed untuk pertanyaan yang lewat batas waktu.
func (a *App) expireQuestions(now time.Time) {
	a.mu.Lock()
	expired := reminders.Expire(now, answerTimeout)
	if a.db != nil && len(expired) > 0 {
		for _, e := range expired {
			a.mood = persona.Apply(a.mood, persona.Missed, now)
			if err := memory.LogMissedTask(a.db, memory.MissedTask{
				Title:      e.Title,
				Reason:     "(no answer)",
				Valid:      false,
				ReasonType: "invalid",
				Response:   "No answer within the time limit.",
				At:         e.Start,
			}); err != nil {
				fmt.Fprintln(os.Stderr, "capri: catat expired:", err)
			}
		}
		if err := memory.SaveState(a.db, memory.PersonaRow{
			Mood:       string(a.mood.Mood),
			Streak:     a.mood.Streak,
			Missed:     a.mood.Missed,
			LastChange: a.mood.LastChange,
		}); err != nil {
			fmt.Fprintln(os.Stderr, "capri: simpan expired:", err)
		}
	}
	a.mu.Unlock()

	for _, e := range expired {
		runtime.EventsEmit(a.ctx, "expired", map[string]string{
			"key":   calendar.Key(e),
			"title": e.Title,
		})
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

	for _, e := range reminders.Missed(now) {
		runtime.EventsEmit(a.ctx, "missed", map[string]string{
			"key":   calendar.Key(e),
			"title": e.Title,
			"start": e.Start.Format("15:04"),
		})
	}
}

// ConnectCalendar menghubungkan Google Calendar. URL persetujuan dicetak di terminal,
// lalu token disimpan setelah login selesai.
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
