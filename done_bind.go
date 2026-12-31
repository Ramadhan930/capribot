package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"capri-test/internal/calendar"
	"capri-test/internal/llm"
	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

// doneMatches mencari tugas yang dimaksud: yang sudah diingatkan, atau yang sudah mulai
// (termasuk yang mulai dalam 15 menit). Tugas yang masih jauh tidak bisa ditandai selesai.
// Nama kosong berarti pertanyaan yang sedang ditunggu, atau semua kandidat.
func doneMatches(name string, tracked []calendar.Event, cands []candidate, now time.Time) []calendar.Event {
	seen := map[string]bool{}
	var all []calendar.Event
	add := func(e calendar.Event) {
		if k := calendar.Key(e); !seen[k] && !e.Start.After(now.Add(calendar.DefaultLeadTime)) {
			seen[k] = true
			all = append(all, e)
		}
	}
	for _, e := range tracked {
		add(e)
	}
	for _, c := range cands {
		add(calendar.Event{ID: c.id, Title: c.title, Start: c.start, End: c.end})
	}

	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" || n == "untitled" {
		if key, _ := pending.get(); key != "" {
			for _, e := range all {
				if calendar.Key(e) == key {
					return []calendar.Event{e}
				}
			}
		}
		return all
	}
	var out []calendar.Event
	for _, e := range all {
		t := strings.ToLower(e.Title)
		if strings.Contains(t, n) || strings.Contains(n, t) {
			out = append(out, e)
		}
	}
	return out
}

// handleDone mencatat tugas selesai tepat waktu: streak naik dan hitungan terlewat di-reset.
func (a *App) handleDone(res llm.TalkResult, cands []candidate) (TalkView, error) {
	now := time.Now()
	found := doneMatches(res.Task, reminders.Tracked(), cands, now)

	// Yang sudah dicatat selesai tidak dihitung dua kali.
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return TalkView{}, errors.New("database belum siap")
	}
	var open []calendar.Event
	already := false
	for _, e := range found {
		done, err := memory.IsDone(db, e.Title, e.Start)
		if err != nil {
			return TalkView{}, err
		}
		if done {
			already = true
			continue
		}
		open = append(open, e)
	}

	switch {
	case len(open) == 0 && already:
		return askView("That one is already marked as done."), nil
	case len(open) == 0:
		return askView("I don't see a task like that running or waiting on you right now."), nil
	case len(open) > 1:
		names := make([]string, 0, len(open))
		for _, e := range open {
			names = append(names, fmt.Sprintf("%q", e.Title))
		}
		return askView("Which one did you finish: " + strings.Join(names, ", ") + "?"), nil
	}

	e := open[0]
	key := calendar.Key(e)
	view, err := a.recordDone(e, now)
	if err != nil {
		return TalkView{}, err
	}
	if view.Intent == llm.IntentDone {
		reminders.MarkDone(e, now)
		nags.remove(key)
		pending.clearKey(key)
		a.emitMood()
	}
	if _, next := pending.get(); next != "" {
		view.Reply += fmt.Sprintf(" You also missed %q. Why?", next)
		view.AwaitingReason = true
	}
	return view, nil
}

func (a *App) recordDone(e calendar.Event, now time.Time) (TalkView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Diperiksa di bawah kunci: expireQuestions bisa berjalan bersamaan.
	if reminders.Status(calendar.Key(e)) == calendar.StatusExpired {
		return askView(fmt.Sprintf("%q is already recorded as missed, the answer window has closed.", e.Title)), nil
	}
	if err := memory.LogDoneTask(a.db, e.Title, e.Start, now); err != nil {
		return TalkView{}, err
	}
	a.mood = persona.Apply(a.mood, persona.OnTime, now)
	if err := memory.SaveState(a.db, memory.PersonaRow{
		Mood:       string(a.mood.Mood),
		Streak:     a.mood.Streak,
		Missed:     a.mood.Missed,
		LastChange: a.mood.LastChange,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "capri: simpan selesai:", err)
	}
	return TalkView{
		Reply:      fmt.Sprintf("Nice, %q is done.", e.Title),
		Expression: "happy",
		Intent:     llm.IntentDone,
		Action:     fmt.Sprintf("Streak: %d", a.mood.Streak),
		Mood:       string(a.mood.Mood),
	}, nil
}
