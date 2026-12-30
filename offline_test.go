package main

import (
	"strings"
	"testing"
	"time"

	"capri-test/internal/llm"
)

var offNow = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

func TestOfflineCreateTomorrowMorning(t *testing.T) {
	text := "besok jam 9 pagi tambahkan meeting tim"
	got := offlineCreate(text, strings.ToLower(text), offNow)
	if got.Intent != llm.IntentCreate {
		t.Fatalf("intent = %s", got.Intent)
	}
	if got.Title != "meeting tim" {
		t.Errorf("judul = %q, ingin \"meeting tim\"", got.Title)
	}
	want := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC).Format(time.RFC3339)
	if got.Start != want {
		t.Errorf("start = %s, ingin %s", got.Start, want)
	}
}

func TestOfflineCreateWithoutTimeAsksForTime(t *testing.T) {
	text := "ingatkan aku meeting besok"
	got := offlineCreate(text, strings.ToLower(text), offNow)
	if got.Intent != llm.IntentChat || got.Reply == "" {
		t.Errorf("tanpa jam harus bertanya jam, dapat %+v", got)
	}
}

func TestOfflinePeriodPMAndDuration(t *testing.T) {
	text := "tambahkan rapat jam 3 sore 90 menit"
	got := offlineCreate(text, strings.ToLower(text), offNow)
	if !strings.HasPrefix(got.Start, "2026-12-28T15:00:00") {
		t.Errorf("3 sore harus 15:00, dapat %s", got.Start)
	}
	if got.DurationMin != 90 {
		t.Errorf("durasi = %d, ingin 90", got.DurationMin)
	}
	if strings.Contains(got.Title, "menit") {
		t.Errorf("judul tidak boleh memuat durasi: %q", got.Title)
	}
}

func TestOfflineQueryTomorrow(t *testing.T) {
	got := offlineQuery("apa jadwal aku besok", offNow)
	if got.Intent != llm.IntentQuery {
		t.Fatalf("intent = %s", got.Intent)
	}
	if !strings.HasPrefix(got.From, "2026-12-29T00:00:00") {
		t.Errorf("from = %s, ingin besok", got.From)
	}
}

func TestOfflineMoveByName(t *testing.T) {
	cands := []candidate{
		{title: "morning testing", start: time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC),
			end: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC), source: "local"},
		{title: "rapat tim", start: time.Date(2026, 12, 30, 13, 0, 0, 0, time.UTC),
			end: time.Date(2026, 12, 30, 14, 0, 0, 0, time.UTC), source: "Google"},
	}
	got := offlineChange(llm.IntentMove, "geser morning testing ke jam 15", cands, offNow)
	if got.Target != 1 {
		t.Errorf("target = %d, ingin 1", got.Target)
	}
	want := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC).Format(time.RFC3339)
	if got.Start != want {
		t.Errorf("start = %s, ingin %s (hari event, jam baru)", got.Start, want)
	}
}

func TestOfflineCancelByName(t *testing.T) {
	cands := []candidate{{title: "morning testing", start: offNow, end: offNow.Add(time.Hour), source: "local"}}
	got := offlineChange(llm.IntentCancel, "hapus morning testing", cands, offNow)
	if got.Target != 1 {
		t.Errorf("target = %d, ingin 1", got.Target)
	}
}

func TestOfflineUnknownTargetIsZero(t *testing.T) {
	got := offlineChange(llm.IntentCancel, "hapus sesuatu", nil, offNow)
	if got.Target != 0 {
		t.Errorf("tanpa kandidat target harus 0, dapat %d", got.Target)
	}
}

func TestOfflineRouteFallbackHint(t *testing.T) {
	got := offlineRoute("halo capri", nil)
	if got.Intent != llm.IntentChat || got.Reply == "" {
		t.Errorf("kalimat tak dikenal harus dibalas petunjuk, dapat %+v", got)
	}
}
