package main

import (
	"strings"
	"testing"
	"time"

	"capri-test/internal/llm"
)

func TestAwayDueSpacingAndCap(t *testing.T) {
	away.off()
	base := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	away.on(base.Add(time.Hour))
	const key = "c:test"

	if !away.due(key, base) {
		t.Fatal("pengingat pertama harus boleh dikirim")
	}
	away.mark(base)
	if away.due(key, base.Add(time.Minute)) {
		t.Error("sebelum 5 menit tidak boleh mengirim lagi")
	}
	if !away.due(key, base.Add(5*time.Minute)) {
		t.Error("tepat 5 menit harus boleh mengirim lagi")
	}
	for i := 1; i < awayMaxSends; i++ {
		away.mark(base.Add(time.Duration(i) * 5 * time.Minute))
	}
	if away.due(key, base.Add(24*time.Hour)) {
		t.Error("setelah 12 kali harus berhenti")
	}
	if !away.due("c:lain", base) {
		t.Error("pertanyaan baru harus mereset hitungan")
	}
	away.off()
}

func TestAwayOnDefaultsToEightHours(t *testing.T) {
	away.off()
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	awayOn("", now)
	active, until := away.status()
	if !active || until.Sub(now) != awayDefaultHours*time.Hour {
		t.Errorf("tanpa jam harus %d jam, dapat active=%v until=%v", awayDefaultHours, active, until)
	}
	away.off()
}

func TestOfflineAwayDetection(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	on, ok := offlineAway("aku keluar sampai jam 17", now)
	if !ok || on.Intent != llm.IntentAwayOn || !strings.HasPrefix(on.Start, "2026-12-28T17:00:00") {
		t.Errorf("keluar sampai jam 17 = %+v ok=%v", on, ok)
	}
	off, ok := offlineAway("aku sudah pulang", now)
	if !ok || off.Intent != llm.IntentAwayOff {
		t.Errorf("sudah pulang = %+v ok=%v", off, ok)
	}
	if _, ok := offlineAway("halo capri", now); ok {
		t.Error("kalimat biasa tidak boleh dianggap mode keluar")
	}
}
