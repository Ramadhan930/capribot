package persona

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

func TestMissedOnceIsKesal(t *testing.T) {
	s := Apply(New(t0), Missed, t0)
	if s.Mood != Kesal {
		t.Errorf("mood = %s, ingin kesal", s.Mood)
	}
}

func TestMissedTwiceIsMarah(t *testing.T) {
	s := Apply(New(t0), Missed, t0)
	s = Apply(s, Missed, t0.Add(time.Minute))
	if s.Mood != Marah {
		t.Errorf("mood = %s, ingin marah", s.Mood)
	}
}

func TestExcusedIsPeduliAndKeepsStreak(t *testing.T) {
	s := New(t0)
	s = Apply(s, OnTime, t0)
	s = Apply(s, OnTime, t0)
	streak := s.Streak

	s = Apply(s, Excused, t0)
	if s.Mood != Peduli {
		t.Errorf("mood = %s, ingin peduli", s.Mood)
	}
	if s.Streak != streak {
		t.Errorf("streak berubah dari %d ke %d, seharusnya tetap", streak, s.Streak)
	}
	if s.Missed != 0 {
		t.Errorf("excused tidak boleh menambah hitungan lewat, dapat %d", s.Missed)
	}
}

func TestOnTimeStepsUpOneLevel(t *testing.T) {
	s := State{Mood: Marah, LastChange: t0}
	s = Apply(s, OnTime, t0)
	if s.Mood != Kesal {
		t.Errorf("dari marah harus naik ke kesal, dapat %s", s.Mood)
	}
	s = Apply(s, OnTime, t0)
	if s.Mood != Netral {
		t.Errorf("dari kesal harus naik ke netral, dapat %s", s.Mood)
	}
}

func TestStreakReachesSenang(t *testing.T) {
	s := State{Mood: Kesal, LastChange: t0}
	for i := 0; i < StreakTarget; i++ {
		s = Apply(s, OnTime, t0)
	}
	if s.Mood != Senang {
		t.Errorf("setelah %d selesai tepat waktu harus senang, dapat %s", StreakTarget, s.Mood)
	}
}

func TestMissedResetsStreak(t *testing.T) {
	s := New(t0)
	for i := 0; i < 3; i++ {
		s = Apply(s, OnTime, t0)
	}
	s = Apply(s, Missed, t0)
	if s.Streak != 0 {
		t.Errorf("streak harus 0 setelah lewat, dapat %d", s.Streak)
	}
}

func TestTickDecaysOnlyAfterInterval(t *testing.T) {
	s := Apply(New(t0), Missed, t0)
	s = Apply(s, Missed, t0) // marah

	s = Apply(s, Tick, t0.Add(30*time.Minute))
	if s.Mood != Marah {
		t.Errorf("sebelum 1 jam mood harus tetap marah, dapat %s", s.Mood)
	}

	s = Apply(s, Tick, t0.Add(time.Hour))
	if s.Mood != Kesal {
		t.Errorf("setelah 1 jam marah harus turun ke kesal, dapat %s", s.Mood)
	}

	s = Apply(s, Tick, t0.Add(2*time.Hour))
	if s.Mood != Netral {
		t.Errorf("setelah 1 jam lagi kesal harus turun ke netral, dapat %s", s.Mood)
	}
}

func TestTickDoesNotChangeSenang(t *testing.T) {
	s := State{Mood: Senang, LastChange: t0}
	s = Apply(s, Tick, t0.Add(5*time.Hour))
	if s.Mood != Senang {
		t.Errorf("tick tidak boleh mengubah senang, dapat %s", s.Mood)
	}
}
