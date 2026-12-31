package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

const rudeCooldown = 10 * time.Minute

var (
	rudeMu     sync.Mutex
	lastRudeAt time.Time
)

// applyRude menurunkan mood setelah user bersikap kasar. Jeda rudeCooldown mencegah penurunan
// berulang. Mood disimpan dan wajah diperbarui lewat event "mood".
func (a *App) applyRude(now time.Time) {
	rudeMu.Lock()
	if !lastRudeAt.IsZero() && now.Sub(lastRudeAt) < rudeCooldown {
		rudeMu.Unlock()
		return
	}
	lastRudeAt = now
	rudeMu.Unlock()

	a.mu.Lock()
	before := a.mood.Mood
	a.mood = persona.ApplyRude(a.mood, now)
	after := a.mood
	db := a.db
	a.mu.Unlock()

	if before == after.Mood {
		return
	}
	if db != nil {
		if err := memory.SaveState(db, memory.PersonaRow{
			Mood:       string(after.Mood),
			Streak:     after.Streak,
			Missed:     after.Missed,
			LastChange: after.LastChange,
		}); err != nil {
			fmt.Fprintln(os.Stderr, "capri: simpan rude:", err)
		}
	}
	runtime.EventsEmit(a.ctx, "mood", map[string]string{"mood": string(after.Mood)})
}
