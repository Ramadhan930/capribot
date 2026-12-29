package main

import (
	"testing"
	"time"
)

func TestLooksLikeQuery(t *testing.T) {
	yes := []string{
		"ok what our task for tomorrow and wednesday",
		"ok what my task for tomorrow",
		"apa tugas besok",
		"is my schedule free today",
	}
	no := []string{
		"i forgot my task this morning",
		"besok jam 9 jadwalkan rapat",
		"hapus capri test besok",
		"capri hello",
	}
	for _, s := range yes {
		if !looksLikeQuery(s) {
			t.Errorf("harus dianggap pertanyaan jadwal: %q", s)
		}
	}
	for _, s := range no {
		if looksLikeQuery(s) {
			t.Errorf("tidak boleh dianggap pertanyaan jadwal: %q", s)
		}
	}
}

func TestDayRanges(t *testing.T) {
	loc := time.FixedZone("WIB", 7*3600)
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, loc)
	cases := []struct {
		text string
		days []int
	}{
		{"besok jam 9", []int{29}},
		{"rabu sore", []int{30}},
		{"ok what our task for tomorrow and wednesday", []int{29, 30}},
		{"lusa", []int{30}},
		{"day after tomorrow", []int{30}},
		{"ada apa hari ini", []int{28}},
		{"ada apa", []int{28}},
	}
	for _, c := range cases {
		got := dayRanges(c.text, now)
		if len(got) != len(c.days) {
			t.Errorf("%q: dapat %d rentang, ingin %d", c.text, len(got), len(c.days))
			continue
		}
		for i, d := range c.days {
			if got[i].from.Day() != d {
				t.Errorf("%q: rentang %d mulai tanggal %d, ingin %d", c.text, i, got[i].from.Day(), d)
			}
		}
	}

	week := dayRanges("minggu ini", now)
	if len(week) != 1 || week[0].to.Sub(week[0].from) != 7*24*time.Hour {
		t.Errorf("minggu ini harus 7 hari, dapat %+v", week)
	}
}

func TestGenericTarget(t *testing.T) {
	for _, s := range []string{"task", "My Tasks", "tugas saya"} {
		if !isGenericTarget(s) {
			t.Errorf("%q harus dianggap generik", s)
		}
	}
	if isGenericTarget("projek") {
		t.Error("projek bukan kata generik")
	}
}

