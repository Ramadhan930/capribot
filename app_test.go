package main

import (
	"path/filepath"
	"testing"
	"time"

	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

func TestApplyTickDecaysMarahAndPersists(t *testing.T) {
	db, err := memory.Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	t0 := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	a := &App{db: db, mood: persona.State{Mood: persona.Marah, Missed: 2, LastChange: t0}}

	// Belum 1 jam: tidak boleh berubah.
	a.applyTick(t0.Add(30 * time.Minute))
	if a.mood.Mood != persona.Marah {
		t.Fatalf("sebelum 1 jam mood harus marah, dapat %s", a.mood.Mood)
	}

	// Setelah 1 jam: turun ke kesal dan tersimpan.
	a.applyTick(t0.Add(time.Hour))
	if a.mood.Mood != persona.Kesal {
		t.Fatalf("setelah 1 jam mood harus kesal, dapat %s", a.mood.Mood)
	}

	row, ok, err := memory.LoadState(db)
	if err != nil || !ok {
		t.Fatalf("state harus tersimpan: ok=%v err=%v", ok, err)
	}
	if row.Mood != string(persona.Kesal) {
		t.Errorf("database menyimpan %s, ingin kesal", row.Mood)
	}
}
