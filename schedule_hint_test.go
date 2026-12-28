package main

import "testing"

func TestLooksLikeSchedule(t *testing.T) {
	yes := []string{
		"yo capri can you add my task for tomorrow morning at 9 for testing",
		"besok jam 9 pagi ingatkan aku meeting",
		"jadwalkan rapat lusa pukul 14",
	}
	no := []string{
		"i forgot my task this morning",
		"capri what's up",
		"tomorrow is going to be fun",
	}
	for _, s := range yes {
		if !looksLikeSchedule(s) {
			t.Errorf("harus dianggap jadwal: %q", s)
		}
	}
	for _, s := range no {
		if looksLikeSchedule(s) {
			t.Errorf("tidak boleh dianggap jadwal: %q", s)
		}
	}
}
