package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"capri-test/internal/llm"
)

// Kata yang menandakan user ingin menjadwalkan sesuatu.
var scheduleWords = []string{
	"jadwal", "jadwalkan", "ingatkan", "ingetin", "tambah", "tambahkan",
	"schedule", "remind", "add", "bikin", "buat", "meeting", "rapat",
}

// Kata yang menandakan ada waktu di dalam kalimat.
var timeWords = []string{
	"besok", "lusa", "hari ini", "tomorrow", "today", "jam ", "pukul",
	"pagi", "siang", "sore", "malam", "morning", "afternoon", "evening", "tonight",
}

func containsAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// looksLikeSchedule menandai kalimat yang sebaiknya dianggap jadwal baru.
func looksLikeSchedule(text string) bool {
	t := strings.ToLower(text)
	return containsAny(t, scheduleWords) && containsAny(t, timeWords)
}

// scheduleFromText mengekstrak jadwal dengan prompt sempit lalu menyimpannya.
// Mengembalikan false jika waktu tidak terbaca, supaya balasan chat biasa tetap dipakai.
func (a *App) scheduleFromText(text string) (TalkView, bool) {
	a.mu.Lock()
	judge := a.judge
	a.mu.Unlock()
	if judge == nil {
		return TalkView{}, false
	}

	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	draft, err := judge.ExtractSchedule(ctx, text, time.Now().Format(time.RFC3339))
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: ekstrak jadwal:", err)
		return TalkView{}, false
	}
	if draft.Start == "" {
		fmt.Fprintln(os.Stderr, "capri: ekstrak jadwal: waktu tidak terbaca")
		return TalkView{}, false
	}

	view, err := a.handleSchedule(llm.TalkResult{
		Intent:      llm.IntentSchedule,
		Reply:       "Okay, I've put it on your schedule.",
		Mood:        "happy",
		Title:       draft.Title,
		Start:       draft.Start,
		DurationMin: draft.DurationMin,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: simpan jadwal:", err)
		return TalkView{}, false
	}
	return view, true
}
