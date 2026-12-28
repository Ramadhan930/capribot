package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	gcal "google.golang.org/api/calendar/v3"

	"capri-test/internal/calendar"
	"capri-test/internal/llm"
	"capri-test/internal/memory"
)

const (
	manageWindow = 7 * 24 * time.Hour // jangkauan pencarian event
	confirmTTL   = 5 * time.Minute    // waktu menunggu jawaban yes/no
)

// Kata yang menandakan user ingin mengubah atau menghapus jadwal yang sudah ada.
var manageWords = []string{
	"hapus", "hapuskan", "delete", "remove", "batalkan", "cancel",
	"reschedule", "geser", "pindahkan", "pindah", "undur", "majukan",
	"mundurkan", "ubah jadwal", "ganti jam", "ubah jam", "ganti waktu", "move",
}

var yesWords = map[string]bool{
	"yes": true, "y": true, "ya": true, "iya": true, "yup": true, "ok": true,
	"oke": true, "okay": true, "sure": true, "confirm": true, "setuju": true,
	"boleh": true, "lanjut": true,
}

var noWords = map[string]bool{
	"no": true, "n": true, "tidak": true, "gak": true, "ga": true, "nggak": true,
	"enggak": true, "batal": true, "cancel": true, "jangan": true,
}

// pendingAction adalah perubahan yang menunggu persetujuan user.
type pendingAction struct {
	kind     string // "cancel" atau "reschedule"
	eventID  string // ID Google, atau "local-N" untuk jadwal lokal
	title    string
	oldStart time.Time
	newStart time.Time
	newEnd   time.Time
	expires  time.Time
}

type actionBook struct {
	mu sync.Mutex
	p  *pendingAction
}

var actions = &actionBook{}

func (b *actionBook) set(p pendingAction) {
	b.mu.Lock()
	defer b.mu.Unlock()
	p.expires = time.Now().Add(confirmTTL)
	b.p = &p
}

func (b *actionBook) peek() (pendingAction, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.p == nil {
		return pendingAction{}, false
	}
	if time.Now().After(b.p.expires) {
		b.p = nil
		return pendingAction{}, false
	}
	return *b.p, true
}

func (b *actionBook) clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.p = nil
}

// candidate adalah satu event dari Google Calendar atau jadwal lokal.
type candidate struct {
	id    string
	title string
	start time.Time
	end   time.Time
}

func looksLikeManage(text string) bool {
	return containsAny(strings.ToLower(text), manageWords)
}

func normWord(s string) string {
	return strings.Trim(strings.ToLower(strings.TrimSpace(s)), ".!?,")
}

func isYes(text string) bool { return yesWords[normWord(text)] }
func isNo(text string) bool  { return noWords[normWord(text)] }

// overlaps melaporkan apakah dua rentang waktu bertabrakan. Jadwal yang hanya bersentuhan tidak dihitung.
func overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

func fmtWhen(t time.Time) string {
	return t.Format("Mon 02 Jan 15:04")
}

func askView(text string) TalkView {
	return TalkView{Reply: text, Expression: "neutral", Intent: llm.IntentChat}
}

func (a *App) manageError(err error) TalkView {
	fmt.Fprintln(os.Stderr, "capri: ubah jadwal:", err)
	return TalkView{
		Reply:      "I couldn't reach your calendar just now, so I didn't change anything.",
		Expression: "annoyed",
		Intent:     llm.IntentChat,
	}
}

// googleService membuat client Google Calendar. Mengembalikan errNotConnected jika belum terhubung.
func (a *App) googleService() (*gcal.Service, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".capri")
	tokenPath := filepath.Join(dir, "google_token.json")
	if _, err := os.Stat(tokenPath); err != nil {
		return nil, errNotConnected
	}
	cfg, err := calendar.LoadClientConfig(filepath.Join(dir, "google_client.json"))
	if err != nil {
		return nil, err
	}
	return calendar.Service(a.ctx, cfg, tokenPath)
}

// eventsBetween mengambil semua event dalam rentang waktu, dari Google dan dari jadwal lokal.
// Kalau Google gagal, jadwal lokal tetap dipakai.
func (a *App) eventsBetween(from, to time.Time) []candidate {
	var out []candidate

	svc, err := a.googleService()
	switch {
	case err == nil:
		ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
		defer cancel()
		evs, ferr := calendar.FetchEvents(ctx, svc, from, to)
		if ferr != nil {
			fmt.Fprintln(os.Stderr, "capri: cari event google:", ferr)
		}
		for _, e := range evs {
			out = append(out, candidate{id: e.ID, title: e.Title, start: e.Start, end: e.End})
		}
	case errors.Is(err, errNotConnected):
	default:
		fmt.Fprintln(os.Stderr, "capri: google lookup:", err)
	}

	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db != nil {
		items, lerr := memory.UpcomingSchedule(db, from, to)
		if lerr != nil {
			fmt.Fprintln(os.Stderr, "capri: jadwal lokal cari:", lerr)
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
	return out
}

// findEvents mencari event yang judulnya mengandung target dalam jangkauan pencarian.
func (a *App) findEvents(target string) []candidate {
	want := strings.ToLower(strings.TrimSpace(target))
	if isGenericTarget(want) {
		return nil
	}
	if want == "" {
		return nil
	}
	now := time.Now()
	var out []candidate
	for _, c := range a.eventsBetween(now, now.Add(manageWindow)) {
		if strings.Contains(strings.ToLower(c.title), want) {
			out = append(out, c)
		}
	}
	return out
}

// conflictsFor mengembalikan event lain yang bertabrakan dengan rentang start..end.
func (a *App) conflictsFor(start, end time.Time, excludeID string) []string {
	var out []string
	for _, c := range a.eventsBetween(start, end) {
		if c.id == excludeID {
			continue
		}
		if overlaps(c.start, c.end, start, end) {
			out = append(out, fmt.Sprintf("\"%s\" (%s)", c.title, c.start.Format("15:04")))
		}
	}
	return out
}

func listCandidates(cs []candidate) string {
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, fmt.Sprintf("\"%s\" (%s)", c.title, fmtWhen(c.start)))
	}
	return strings.Join(parts, ", ")
}

// manageFromText membaca permintaan hapus atau geser. ok false berarti bukan perubahan jadwal.
func (a *App) manageFromText(text string) (TalkView, bool) {
	a.mu.Lock()
	judge := a.judge
	a.mu.Unlock()
	if judge == nil {
		return TalkView{}, false
	}

	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	d, err := judge.ExtractManage(ctx, text, time.Now().Format(time.RFC3339))
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: ekstrak ubah jadwal:", err)
		return TalkView{}, false
	}
	switch d.Action {
	case "cancel":
		return a.prepareCancel(d.Target), true
	case "reschedule":
		return a.prepareReschedule(d), true
	}
	return TalkView{}, false
}

func (a *App) prepareCancel(target string) TalkView {
	if strings.TrimSpace(target) == "" {
		return askView("Which event should I delete?")
	}
	matches := a.findEvents(target)
	if len(matches) == 0 {
		return askView(fmt.Sprintf("I couldn't find \"%s\" in the next 7 days. Which event do you mean?", target))
	}
	if len(matches) > 1 {
		return askView(fmt.Sprintf("More than one match: %s. Which one should I delete? Tell me the time.", listCandidates(matches)))
	}

	c := matches[0]
	actions.set(pendingAction{kind: "cancel", eventID: c.id, title: c.title, oldStart: c.start})
	return askView(fmt.Sprintf("Delete \"%s\" on %s? Reply yes to confirm, or no to keep it.", c.title, fmtWhen(c.start)))
}

func (a *App) prepareReschedule(d llm.ManageDraft) TalkView {
	now := time.Now()
	if strings.TrimSpace(d.Target) == "" {
		return askView("Which event should I move?")
	}
	start, err := time.Parse(time.RFC3339, d.Start)
	if err != nil || !start.After(now) {
		return askView("What's the new time? Give me a date and hour, like \"tomorrow 15:00\".")
	}

	matches := a.findEvents(d.Target)
	if len(matches) == 0 {
		return askView(fmt.Sprintf("I couldn't find \"%s\" in the next 7 days. Which event do you mean?", d.Target))
	}
	if len(matches) > 1 {
		return askView(fmt.Sprintf("More than one match: %s. Which one should I move?", listCandidates(matches)))
	}

	c := matches[0]
	dur := c.end.Sub(c.start)
	if d.DurationMin > 0 {
		dur = time.Duration(d.DurationMin) * time.Minute
	}
	newEnd := start.Add(dur)
	clashes := a.conflictsFor(start, newEnd, c.id)

	actions.set(pendingAction{
		kind: "reschedule", eventID: c.id, title: c.title,
		oldStart: c.start, newStart: start, newEnd: newEnd,
	})

	if len(clashes) > 0 {
		return askView(fmt.Sprintf(
			"Heads up: moving \"%s\" to %s clashes with %s. Still move it? Reply yes or no.",
			c.title, fmtWhen(start), strings.Join(clashes, ", ")))
	}
	return askView(fmt.Sprintf(
		"Move \"%s\" from %s to %s? Reply yes to confirm, or no to keep it.",
		c.title, fmtWhen(c.start), fmtWhen(start)))
}

// handleConfirmation menangani jawaban yes/no untuk perubahan yang menunggu.
// ok false berarti pesan ini bukan jawaban dan diteruskan ke alur chat biasa.
func (a *App) handleConfirmation(text string) (TalkView, bool) {
	p, ok := actions.peek()
	if !ok {
		return TalkView{}, false
	}
	switch {
	case isYes(text):
		actions.clear()
		return a.execute(p), true
	case isNo(text):
		actions.clear()
		return askView("Okay, I left it as it is."), true
	}
	actions.clear()
	return TalkView{}, false
}

// execute benar-benar mengubah kalender atau database, setelah user setuju.
func (a *App) execute(p pendingAction) TalkView {
	ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
	defer cancel()

	var err error
	if strings.HasPrefix(p.eventID, "local-") {
		id, perr := strconv.ParseInt(strings.TrimPrefix(p.eventID, "local-"), 10, 64)
		if perr != nil {
			return a.manageError(perr)
		}
		a.mu.Lock()
		db := a.db
		a.mu.Unlock()
		if db == nil {
			return a.manageError(errors.New("database belum siap"))
		}
		if p.kind == "cancel" {
			err = memory.DeleteSchedule(db, id)
		} else {
			err = memory.UpdateSchedule(db, id, p.newStart, p.newEnd)
		}
	} else {
		svc, serr := a.googleService()
		if serr != nil {
			return a.manageError(serr)
		}
		if p.kind == "cancel" {
			err = calendar.Delete(ctx, svc, p.eventID)
		} else {
			err = calendar.Move(ctx, svc, p.eventID, p.newStart, p.newEnd)
		}
	}
	if err != nil {
		return a.manageError(err)
	}

	key := calendar.Key(calendar.Event{ID: p.eventID, Start: p.oldStart})
	nags.remove(key)
	pending.clearKey(key)

	if p.kind == "cancel" {
		return TalkView{
			Reply:      fmt.Sprintf("Done. \"%s\" is deleted.", p.title),
			Expression: "neutral",
			Intent:     llm.IntentChat,
			Action:     fmt.Sprintf("Deleted: %s, %s", p.title, fmtWhen(p.oldStart)),
		}
	}
	return TalkView{
		Reply:      fmt.Sprintf("Done. \"%s\" is now %s.", p.title, fmtWhen(p.newStart)),
		Expression: "happy",
		Intent:     llm.IntentSchedule,
		Action:     fmt.Sprintf("Rescheduled: %s, %s", p.title, fmtWhen(p.newStart)),
	}
}
