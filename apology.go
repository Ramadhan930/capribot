package main

import (
	"fmt"
	"os"
	"time"

	"capri-test/internal/llm"
	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

// handleApology menenangkan mood saat user minta maaf dan menyimpannya.
// Perubahan wajah dibuat bertahap di UI lewat walkToMood.
func (a *App) handleApology(res llm.TalkResult) (TalkView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.mood = persona.Apply(a.mood, persona.Apology, time.Now())
	if a.db != nil {
		if err := memory.SaveState(a.db, memory.PersonaRow{
			Mood:       string(a.mood.Mood),
			Streak:     a.mood.Streak,
			Missed:     a.mood.Missed,
			LastChange: a.mood.LastChange,
		}); err != nil {
			fmt.Fprintln(os.Stderr, "capri: simpan maaf:", err)
		}
	}

	return TalkView{
		Reply:  tidyReply(stripScheduleLines(res.Reply)),
		Intent: llm.IntentApology,
		Mood:   string(a.mood.Mood),
	}, nil
}
