package main

import (
	"path/filepath"
	"testing"
	"time"

	"capri-test/internal/calendar"
	"capri-test/internal/llm"
	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

func TestDoneRaisesStreakOnce(t *testing.T) {
	db, err := memory.Open(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reminders = calendar.NewTracker()
	pending.clear()

	now := time.Now().Truncate(time.Second)
	cands := []candidate{{id: "local-9", title: "Rapat", start: now.Add(-time.Hour), end: now.Add(time.Hour)}}
	a := &App{db: db, mood: persona.State{Mood: persona.Kesal, Missed: 2, LastChange: now}}

	res := offlineRoute("rapat sudah selesai", cands)
	if res.Intent != llm.IntentDone {
		t.Fatalf("intent = %s", res.Intent)
	}
	for i := 0; i < 2; i++ {
		if _, err := a.handleDone(res, cands); err != nil {
			t.Fatal(err)
		}
	}
	if a.mood.Streak != 1 || a.mood.Missed != 0 {
		t.Errorf("streak=%d missed=%d", a.mood.Streak, a.mood.Missed)
	}
	if got := reminders.Missed(now.Add(2 * time.Hour)); len(got) != 0 {
		t.Errorf("tugas selesai masih ditanya: %+v", got)
	}
}

func TestOfflineNotDone(t *testing.T) {
	for _, s := range []string{"rapat belum selesai", "rapat sudah selesai?"} {
		if _, ok := offlineDone(s); ok {
			t.Errorf("%q dianggap selesai", s)
		}
	}
}
