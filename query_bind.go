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

// Kata yang menandakan user bertanya tentang jadwal atau tugasnya.
var queryWords = []string{
	"tugas", "task", "jadwal", "schedule", "agenda", "acara", "free", "kosong",
	"my tasks", "my schedule", "ada apa", "apa saja",
}

// Kata yang menandakan user melaporkan sesuatu yang sudah lewat, bukan bertanya.
var pastWords = []string{
	"forgot", "lupa", "missed", "skip", "terlewat", "ketinggalan", "telat",
	"melewatkan", "didn't", "gak sempat", "nggak sempat", "tidak sempat",
}

// Kata yang terlalu umum untuk dijadikan nama event.
var genericTargets = map[string]bool{
	"task": true, "tasks": true, "tugas": true, "jadwal": true, "schedule": true,
	"meeting": true, "rapat": true, "event": true, "acara": true, "kegiatan": true,
	"something": true, "sesuatu": true, "it": true, "itu": true,
	"my task": true, "my tasks": true, "tugas saya": true, "my schedule": true,
}

func isGenericTarget(s string) bool {
	return genericTargets[strings.TrimSpace(strings.ToLower(s))]
}

// looksLikeQuery menandai pertanyaan tentang jadwal. Jadwal baru, perubahan jadwal,
// dan laporan tugas yang terlewat tidak dianggap pertanyaan.
func looksLikeQuery(text string) bool {
	t := strings.ToLower(text)
	if strings.HasPrefix(t, "is ") || strings.HasPrefix(t, "apa ") || strings.HasPrefix(t, "ada ") || strings.HasPrefix(t, "what ") || strings.HasPrefix(t, "do i ") || strings.HasSuffix(strings.TrimSpace(t), "?") {
		if containsAny(t, queryWords) && !containsAny(t, pastWords) {
			return true
		}
	}
	if containsAny(t, pastWords) || looksLikeSchedule(text) || looksLikeManage(text) {
		return false
	}
	return containsAny(t, queryWords)
}

// dayRange adalah satu hari yang ditanyakan user.
type dayRange struct {
	label string
	from  time.Time
	to    time.Time
}

var weekdayNames = []struct {
	name string
	day  time.Weekday
}{
	{"senin", time.Monday}, {"monday", time.Monday},
	{"selasa", time.Tuesday}, {"tuesday", time.Tuesday},
	{"rabu", time.Wednesday}, {"wednesday", time.Wednesday},
	{"kamis", time.Thursday}, {"thursday", time.Thursday},
	{"jumat", time.Friday}, {"jum'at", time.Friday}, {"friday", time.Friday},
	{"sabtu", time.Saturday}, {"saturday", time.Saturday},
	{"minggu", time.Sunday}, {"sunday", time.Sunday},
}

// dayRanges membaca hari yang disebut user. Tanpa penanda hari, dianggap hari ini.
func dayRanges(text string, now time.Time) []dayRange {
	t := strings.ToLower(text)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if strings.Contains(t, "minggu ini") || strings.Contains(t, "this week") || strings.Contains(t, "next 7 days") {
		return []dayRange{{label: "next 7 days", from: today, to: today.AddDate(0, 0, 7)}}
	}

	offsets := map[int]bool{}
	switch {
	case strings.Contains(t, "lusa"), strings.Contains(t, "day after tomorrow"):
		offsets[2] = true
	case strings.Contains(t, "besok"), strings.Contains(t, "tomorrow"):
		offsets[1] = true
	}
	if strings.Contains(t, "hari ini") || strings.Contains(t, "today") {
		offsets[0] = true
	}
	for _, w := range weekdayNames {
		if strings.Contains(t, w.name) {
			offsets[(int(w.day)-int(now.Weekday())+7)%7] = true
		}
	}
	if len(offsets) == 0 {
		offsets[0] = true
	}

	keys := make([]int, 0, len(offsets))
	for k := range offsets {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	out := make([]dayRange, 0, len(keys))
	for _, k := range keys {
		d := today.AddDate(0, 0, k)
		out = append(out, dayRange{label: dayLabel(k, d), from: d, to: d.AddDate(0, 0, 1)})
	}
	return out
}

func dayLabel(offset int, d time.Time) string {
	switch offset {
	case 0:
		return "Today"
	case 1:
		return "Tomorrow"
	}
	return d.Format("Mon 02 Jan")
}

// fetchDay mengambil event Google dan jadwal lokal untuk satu rentang.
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
			out = append(out, candidate{id: e.ID, title: e.Title, start: e.Start, end: e.End})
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
				id:    fmt.Sprintf("local-%d", it.ID),
				title: it.Title,
				start: it.Start,
				end:   it.End,
			})
		}
	}
	return out, reachable
}

// answerQuery menyusun daftar jadwal dari data. Model hanya menulis kalimat pembuka.
func (a *App) answerQuery(text string) TalkView {
	now := time.Now()
	ranges := dayRanges(text, now)

	var b strings.Builder
	labels := make([]string, 0, len(ranges))
	total := 0
	reachable := true

	for i, r := range ranges {
		evs, ok := a.fetchDay(r.from, r.to)
		if !ok {
			reachable = false
		}
		evs = inRange(evs, r.from, r.to)

		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(r.label + ":\n")
		if len(evs) == 0 {
			b.WriteString("- nothing scheduled\n")
		}
		for _, c := range evs {
			fmt.Fprintf(&b, "- %s-%s  %s\n", c.start.Format("15:04"), c.end.Format("15:04"), c.title)
		}
		total += len(evs)
		labels = append(labels, r.label)
	}

	body := strings.TrimRight(b.String(), "\n")
	reply := a.queryIntro(text, total, labels) + "\n" + body
	if !reachable {
		reply += "\n(Google Calendar didn't respond, so this list only has local events.)"
	}

	expr := "neutral"
	if total > 0 {
		expr = "happy"
	}
	return TalkView{Reply: reply, Expression: expr, Intent: llm.IntentChat}
}

// inRange menyaring event yang benar-benar berada di dalam rentang, lalu mengurutkannya.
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

const capriIntroSystem = `You are Capri: sarcastic, witty, caring, and you sometimes call the user "choom".
You introduce a schedule list. Plain text, one sentence, no line breaks.`

// queryIntro menulis satu kalimat pembuka dengan gaya Capri. Model tidak diberi event,
// jadi tidak bisa mengarang jadwal. Kalau model gagal atau menulis angka, pakai kalimat tetap.
func (a *App) queryIntro(text string, total int, labels []string) string {
	fallback := "Here's what I've got."
	if total == 0 {
		fallback = "Looks empty on my end."
	}

	a.mu.Lock()
	judge := a.judge
	a.mu.Unlock()
	if judge == nil {
		return fallback
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	user := fmt.Sprintf(
		"User question (data): %s\nDays asked about: %s. Events found: %d.\n"+
			"Write ONE short, funny, sarcastic-but-caring sentence that introduces the list that follows. "+
			"Do not list events, titles, times, or dates. Do not use any digits. Do not invent anything. "+
			"Reply in the same language as the question.",
		text, strings.Join(labels, ", "), total)

	reply, err := judge.Chat(ctx, capriIntroSystem, user)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: intro jadwal:", err)
		return fallback
	}
	line := strings.TrimSpace(strings.SplitN(reply, "\n", 2)[0])
	if line == "" || len(line) > 200 || strings.ContainsAny(line, "0123456789") {
		return fallback
	}
	return line
}

// mentionsTask menandai kalimat yang menyebut tugas atau event. Tanpa ini, kalimat seperti
// "I missed that text" bisa tercatat sebagai tugas terlewat.
func mentionsTask(text string) bool {
	t := strings.ToLower(text)
	return containsAny(t, []string{
		"task", "tugas", "meeting", "rapat", "class", "kelas", "project", "projek",
		"event", "jadwal", "schedule", "appointment", "janji",
	})
}
