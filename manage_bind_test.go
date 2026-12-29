package main

import (
	"testing"
	"time"
)

func TestOverlaps(t *testing.T) {
	base := time.Date(2026, 12, 29, 13, 0, 0, 0, time.UTC)
	if !overlaps(base, base.Add(time.Hour), base.Add(30*time.Minute), base.Add(90*time.Minute)) {
		t.Error("rentang yang saling menindih harus bentrok")
	}
	if overlaps(base, base.Add(time.Hour), base.Add(time.Hour), base.Add(2*time.Hour)) {
		t.Error("jadwal yang hanya bersentuhan tidak boleh dianggap bentrok")
	}
}
