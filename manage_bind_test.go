package main

import (
	"testing"
	"time"
)

func TestLooksLikeManage(t *testing.T) {
	yes := []string{"hapus capri test besok", "reschedule meeting ke jam 3", "geser rapat ke sore"}
	no := []string{"besok jam 9 jadwalkan meeting", "i forgot my task", "capri hello"}
	for _, s := range yes {
		if !looksLikeManage(s) {
			t.Errorf("harus dianggap perubahan jadwal: %q", s)
		}
	}
	for _, s := range no {
		if looksLikeManage(s) {
			t.Errorf("tidak boleh dianggap perubahan jadwal: %q", s)
		}
	}
}

func TestYesNoWords(t *testing.T) {
	if !isYes("Ya.") || !isYes("  ok ") {
		t.Error("ya dan ok harus dikenali sebagai yes")
	}
	if isYes("ok thanks") {
		t.Error("kalimat panjang tidak boleh dianggap yes")
	}
	if !isNo("tidak") || !isNo("No!") {
		t.Error("tidak dan no harus dikenali sebagai no")
	}
}

func TestOverlaps(t *testing.T) {
	base := time.Date(2026, 12, 29, 13, 0, 0, 0, time.UTC)
	if !overlaps(base, base.Add(time.Hour), base.Add(30*time.Minute), base.Add(90*time.Minute)) {
		t.Error("rentang yang saling menindih harus bentrok")
	}
	if overlaps(base, base.Add(time.Hour), base.Add(time.Hour), base.Add(2*time.Hour)) {
		t.Error("jadwal yang hanya bersentuhan tidak boleh dianggap bentrok")
	}
}
