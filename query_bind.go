package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"capri-test/internal/calendar"
	"capri-test/internal/llm"
	"capri-test/internal/memory"
)

const maxRangeDays = 31

// fetchDay mengambil jadwal Google dan lokal dalam satu rentang.
// reachable false berarti Google dipakai tapi tidak merespons.
func (a *App) fetchDay(from, to time.Time) ([]candidate, bool) {
	var out []candidate
	reachable := true

	svc, err := a.googleService()
	switch {
	case err == nil:
		ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
		evs, ferr := calendar.FetchEvents(ctx, svc, from, to)
		cancel()
		if ferr != nil {
			reachable = false
			fmt.Fprintln(os.Stderr, "capri: jadwal google:", ferr)
		}
		for _, e := range evs {
			out = append(out, candidate{id: e.ID, title: e.Title, start: e.Start, end: e.End, source: "Google"})
		}
	case errors.Is(err, errNotConnected):
		// Belum terhubung: hanya jadwal lokal, dan ini bukan kesalahan.
	default:
		reachable = false
		fmt.Fprintln(os.Stderr, "capri: jadwal google:", err)
	}

	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db != nil {
		items, lerr := memory.UpcomingSchedule(db, from, to)
		if lerr != nil {
			fmt.Fprintln(os.Stderr, "capri: jadwal lokal:", lerr)
		}
		for _, it := range items {
			out = append(out, candidate{
				id: fmt.Sprintf("local-%d", it.ID), title: it.Title,
				start: it.Start, end: it.End, source: "local",
			})
		}
	}
	return out, reachable
}

// inRange menyaring jadwal yang benar-benar berada di rentang, lalu mengurutkannya.
func inRange(evs []candidate, from, to time.Time) []candidate {
	var out []candidate
	for _, c := range evs {
		if c.start.Before(to) && c.end.After(from) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].start.Before(out[j].start) })
	return out
}

// parseRange membaca rentang dari model. Kalau tidak valid, dipakai hari ini.
func parseRange(res llm.TalkResult, now time.Time) (time.Time, time.Time) {
	from, err := time.Parse(time.RFC3339, res.From)
	if err != nil {
		from = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	}
	to, err := time.Parse(time.RFC3339, res.To)
	if err != nil || !to.After(from) {
		to = from.Add(24 * time.Hour)
	}
	limit := from.Add(maxRangeDays * 24 * time.Hour)
	if to.After(limit) {
		to = limit
	}
	return from, to
}

// renderList menulis daftar jadwal dari data. Model tidak pernah ikut menulis bagian ini.
func renderList(evs []candidate) string {
	if len(evs) == 0 {
		return "Nothing scheduled."
	}
	var b strings.Builder
	for i, c := range evs {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "- %s-%s  %s", fmtWhen(c.start), c.end.Format("15:04"), c.title)
		if c.source == "local" {
			b.WriteString("  [local]")
		}
	}
	return b.String()
}

// sanitizeLead memastikan kalimat pembuka dari model tidak memuat angka atau daftar.
// Angka bisa membuat model menyebut jam atau tanggal yang keliru, jadi kalimat seperti itu diganti.
func sanitizeLead(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || len(s) > 160 || strings.ContainsAny(s, "0123456789") {
		return "Here's what I've got."
	}
	return s
}

// answerRange menjawab pertanyaan jadwal: model menulis satu kalimat pembuka dengan gaya Capri,
// Go menulis daftarnya dari data. Hanya satu panggilan model yang dipakai, dari Understand.
func (a *App) answerRange(res llm.TalkResult) TalkView {
	from, to := parseRange(res, time.Now())
	evs, reachable := a.fetchDay(from, to)
	evs = inRange(evs, from, to)

	reply := sanitizeLead(res.Reply) + "\n" + renderList(evs)
	if !reachable {
		reply += "\n(Google Calendar didn't respond, so this list only has local events.)"
	}
	expr := "neutral"
	if len(evs) > 0 {
		expr = "happy"
	}
	return TalkView{Reply: reply, Expression: expr, Intent: llm.IntentChat}
}
