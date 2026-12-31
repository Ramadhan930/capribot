package persona

import (
	"testing"
	"time"
)

func TestApplyRudeStepsDown(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	cases := []struct{ from, want Mood }{
		{Netral, Kesal},
		{Senang, Kesal},
		{Peduli, Kesal},
		{Sarkas, Kesal},
		{Kesal, Marah},
		{Marah, Marah},
	}
	for _, c := range cases {
		got := ApplyRude(State{Mood: c.from, LastChange: now.Add(-time.Hour)}, now)
		if got.Mood != c.want {
			t.Errorf("dari %s ingin %s, dapat %s", c.from, c.want, got.Mood)
		}
	}
}

func TestApplyRudeUpdatesLastChangeOnlyOnChange(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	old := now.Add(-time.Hour)
	got := ApplyRude(State{Mood: Marah, LastChange: old}, now)
	if !got.LastChange.Equal(old) {
		t.Errorf("marah tidak berubah, LastChange harus tetap")
	}
	got = ApplyRude(State{Mood: Netral, LastChange: old}, now)
	if !got.LastChange.Equal(now) {
		t.Errorf("netral berubah ke kesal, LastChange harus diperbarui")
	}
}
