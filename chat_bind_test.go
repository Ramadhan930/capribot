package main

import (
	"strings"
	"testing"
)

func TestStripScheduleLinesRemovesFabricatedList(t *testing.T) {
	in := "Looks like you slipped on the calendar.\n- Tue 29 Dec 09:00-10:00  morning testing  [local]\n- Wed 30 Dec 04:00-05:00  Tes gcreate"
	got := stripScheduleLines(in)
	if strings.Contains(got, "09:00") || strings.Contains(got, "Tes gcreate") {
		t.Errorf("baris jadwal palsu harus dibuang, dapat %q", got)
	}
	if !strings.Contains(got, "slipped on the calendar") {
		t.Errorf("kalimat biasa harus tetap ada, dapat %q", got)
	}
}

func TestStripScheduleLinesKeepsNormalBullets(t *testing.T) {
	in := "Three reasons:\n- stay focused\n- drink water"
	if got := stripScheduleLines(in); got != in {
		t.Errorf("daftar biasa tanpa jam tidak boleh dibuang, dapat %q", got)
	}
}
