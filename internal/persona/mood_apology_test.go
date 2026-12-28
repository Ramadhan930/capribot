package persona

import (
	"testing"
	"time"
)

func TestApologyCalmsToNetral(t *testing.T) {
	base := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

	s := State{Mood: Marah, Missed: 2, LastChange: base}
	s = Apply(s, Apology, base)
	if s.Mood != Netral {
		t.Errorf("dari marah minta maaf harus ke netral, dapat %s", s.Mood)
	}

	s = State{Mood: Kesal, LastChange: base}
	s = Apply(s, Apology, base)
	if s.Mood != Netral {
		t.Errorf("dari kesal minta maaf harus ke netral, dapat %s", s.Mood)
	}
}

func TestApologyKeepsStreakAndMissed(t *testing.T) {
	base := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	s := State{Mood: Kesal, Streak: 3, Missed: 1, LastChange: base}
	s = Apply(s, Apology, base)
	if s.Streak != 3 || s.Missed != 1 {
		t.Errorf("streak=%d missed=%d, ingin 3 dan 1", s.Streak, s.Missed)
	}
}

func TestTickFadesPeduli(t *testing.T) {
	base := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	s := Apply(New(base), Excused, base)
	if s.Mood != Peduli {
		t.Fatalf("setelah excused harus peduli, dapat %s", s.Mood)
	}
	s = Apply(s, Tick, base.Add(time.Hour))
	if s.Mood != Netral {
		t.Errorf("peduli harus memudar ke netral setelah 1 jam, dapat %s", s.Mood)
	}
}
