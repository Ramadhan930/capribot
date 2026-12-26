package memory

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStateSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "capri.db")
	now := time.Unix(1798183000, 0)

	db1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := LoadState(db1); ok {
		t.Fatal("state seharusnya belum ada sebelum disimpan")
	}
	want := PersonaRow{Mood: "peduli", Streak: 3, Missed: 0, LastChange: now}
	if err := SaveState(db1, want); err != nil {
		t.Fatal(err)
	}
	db1.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()

	got, ok, err := LoadState(db2)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("state harus ada setelah dibuka ulang")
	}
	if got.Mood != want.Mood || got.Streak != want.Streak ||
		got.Missed != want.Missed || !got.LastChange.Equal(want.LastChange) {
		t.Errorf("state berbeda: dapat %+v, ingin %+v", got, want)
	}
}

func TestStreakBestIsKept(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	if err := SaveState(db, PersonaRow{Mood: "senang", Streak: 3, LastChange: now}); err != nil {
		t.Fatal(err)
	}
	if err := SaveState(db, PersonaRow{Mood: "kesal", Streak: 0, Missed: 1, LastChange: now}); err != nil {
		t.Fatal(err)
	}

	var current, best int
	if err := db.QueryRow(`SELECT current, best FROM streak WHERE id = 1`).Scan(&current, &best); err != nil {
		t.Fatal(err)
	}
	if current != 0 || best != 3 {
		t.Errorf("current=%d best=%d, ingin current=0 best=3", current, best)
	}
}
