package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"capri-test/internal/calendar"
	"capri-test/internal/llm"
	"capri-test/internal/memory"
)

// googleLabel adalah tempat penyimpanan yang dianggap berhasil di Google.
const googleLabel = "Google Calendar"

// handleSchedule membuat jadwal dari chat. Google Calendar dicoba lebih dulu,
// dan kalau gagal jadwal disimpan lokal. Balasan dibuat dari hasil ini, bukan dari model.
func (a *App) handleSchedule(res llm.TalkResult) (TalkView, error) {
	start, err := time.Parse(time.RFC3339, res.Start)
	if err != nil || !start.After(time.Now()) {
		return TalkView{
			Reply:      "That time has passed or isn't clear. When exactly should I put it on your calendar?",
			Expression: "neutral",
			Intent:     llm.IntentChat,
		}, nil
	}

	dur := res.DurationMin
	if dur <= 0 || dur > 24*60 {
		dur = 60
	}
	title := res.Title
	if title == "" {
		title = "Untitled"
	}
	title = trimRunes(title, maxTitleLen)
	end := start.Add(time.Duration(dur) * time.Minute)

	where, err := a.saveSchedule(title, start, end)
	if err != nil {
		return TalkView{}, err
	}

	return TalkView{
		Reply:      scheduleReply(where, title, start),
		Expression: exprFor(res.Mood),
		Intent:     llm.IntentSchedule,
		Action:     fmt.Sprintf("Scheduled in %s: %s, %s", where, title, start.Format("Mon 02 Jan 15:04")),
	}, nil
}

// scheduleReply menulis konfirmasi sesuai tempat penyimpanan yang benar-benar berhasil.
func scheduleReply(where, title string, start time.Time) string {
	when := start.Format("Mon 02 Jan 15:04")
	if where == googleLabel {
		return fmt.Sprintf("Done. \"%s\" is on your Google Calendar for %s.", title, when)
	}
	return fmt.Sprintf("Google Calendar didn't respond, so I saved \"%s\" for %s locally. I'll still remind you.", title, when)
}

// saveSchedule menyimpan ke Google Calendar. Mengembalikan label tempat penyimpanan yang berhasil.
func (a *App) saveSchedule(title string, start, end time.Time) (string, error) {
	gerr := a.createGoogleEvent(title, start, end)
	if gerr == nil {
		return googleLabel, nil
	}

	label := "local storage (Google not connected)"
	if !errors.Is(gerr, errNotConnected) {
		fmt.Fprintln(os.Stderr, "capri: google create:", gerr)
		label = "local storage (Google failed, check terminal)"
	}

	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return "", errors.New("database belum siap")
	}
	if _, err := memory.AddSchedule(db, title, start, end); err != nil {
		return "", err
	}
	return label, nil
}

// createGoogleEvent menambah event ke kalender utama. Mengembalikan errNotConnected jika belum terhubung.
func (a *App) createGoogleEvent(title string, start, end time.Time) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".capri")
	tokenPath := filepath.Join(dir, "google_token.json")
	if _, err := os.Stat(tokenPath); err != nil {
		return errNotConnected
	}
	cfg, err := calendar.LoadClientConfig(filepath.Join(dir, "google_client.json"))
	if err != nil {
		return err
	}
	svc, err := calendar.Service(a.ctx, cfg, tokenPath)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
	defer cancel()
	_, err = calendar.Create(ctx, svc, title, start, end)
	return err
}
