package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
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
	manageWindow = 7 * 24 * time.Hour // jangkauan jadwal yang dilihat model
	confirmTTL   = 5 * time.Minute    // batas waktu menunggu yes/no
	upcomingTTL  = 30 * time.Second   // cache daftar jadwal agar tidak memanggil Google tiap pesan
)

// pendingAction adalah perubahan kalender yang menunggu persetujuan user.
type pendingAction struct {
	kind     string // "cancel" atau "reschedule"
	eventID  string // ID Google, atau "local-N" untuk jadwal lokal
	title    string
	oldStart time.Time
	newStart time.Time
	newEnd   time.Time
	desc     string // ringkasan untuk konteks model
	task     string // untuk kind "log"
	reason   string // untuk kind "log"
	mood     string // untuk kind "log"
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

// candidate adalah satu jadwal dari Google Calendar atau dari penyimpanan lokal.
type candidate struct {
	id     string
	title  string
	start  time.Time
	end    time.Time
	source string // "Google" atau "local"
}

// overlaps melaporkan apakah dua rentang waktu bertabrakan. Yang hanya bersentuhan tidak dihitung.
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
	if errors.Is(err, llm.ErrRateLimited) {
		return TalkView{
			Reply:      "I'm out of requests for today, choom. Try again tomorrow.",
			Expression: "annoyed",
			Intent:     llm.IntentChat,
		}
	}
	if errors.Is(err, errJudge) {
		fmt.Fprintln(os.Stderr, "capri:", err)
		return TalkView{
			Reply:      "I couldn't judge that reason just now, so nothing was logged. Try again in a moment.",
			Expression: "annoyed",
			Intent:     llm.IntentChat,
		}
	}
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

// eventsBetween mengambil jadwal dalam rentang dari Google dan dari penyimpanan lokal.
// Kalau Google gagal, jadwal lokal tetap dipakai.
func (a *App) eventsBetween(from, to time.Time) []candidate {
	var out []candidate

	svc, err := a.googleService()
	switch {
	case err == nil:
		ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
		evs, ferr := calendar.FetchEvents(ctx, svc, from, to)
		cancel()
		if ferr != nil {
			fmt.Fprintln(os.Stderr, "capri: cari event google:", ferr)
		}
		for _, e := range evs {
			out = append(out, candidate{id: e.ID, title: e.Title, start: e.Start, end: e.End, source: "Google"})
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
				id:     fmt.Sprintf("local-%d", it.ID),
				title:  it.Title,
				start:  it.Start,
				end:    it.End,
				source: "local",
			})
		}
	}
	return out
}

// conflictsFor mengembalikan jadwal lain yang bertabrakan dengan rentang start..end.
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

var upcomingCache struct {
	mu    sync.Mutex
	at    time.Time
	items []candidate
}

// upcoming mengembalikan jadwal 7 hari ke depan, diurutkan. Nomor urutan inilah yang
// dilihat model, jadi target perubahan selalu merujuk ke daftar yang sama dengan yang diberikan.
func (a *App) upcoming() []candidate {
	upcomingCache.mu.Lock()
	defer upcomingCache.mu.Unlock()
	if !upcomingCache.at.IsZero() && time.Since(upcomingCache.at) < upcomingTTL {
		return upcomingCache.items
	}
	now := time.Now()
	items := a.eventsBetween(now, now.Add(manageWindow))
	sort.Slice(items, func(i, j int) bool { return items[i].start.Before(items[j].start) })
	upcomingCache.at = now
	upcomingCache.items = items
	return items
}

// invalidateUpcoming dipanggil setelah jadwal berubah agar pesan berikutnya membaca data baru.
func invalidateUpcoming() {
	upcomingCache.mu.Lock()
	defer upcomingCache.mu.Unlock()
	upcomingCache.at = time.Time{}
}

// prepareChange menyiapkan perubahan jadwal dan meminta persetujuan. Tidak mengubah apa pun.
// Target adalah nomor dari daftar; kalau tidak valid, Capri bertanya ulang.
func (a *App) prepareChange(res llm.TalkResult, cands []candidate) TalkView {
	if res.Target < 1 || res.Target > len(cands) {
		if len(cands) == 0 {
			return askView("I don't see anything on your calendar in the next 7 days.")
		}
		return askView("Which one do you mean?\n" + renderList(cands))
	}
	c := cands[res.Target-1]

	if res.Intent == llm.IntentCancel {
		actions.set(pendingAction{
			kind: "cancel", eventID: c.id, title: c.title, oldStart: c.start,
			desc: fmt.Sprintf("delete \"%s\" on %s", c.title, fmtWhen(c.start)),
		})
		return askView(fmt.Sprintf("Delete \"%s\" on %s? Reply yes or no.", c.title, fmtWhen(c.start)))
	}

	start, err := time.Parse(time.RFC3339, res.Start)
	if err != nil || !start.After(time.Now()) {
		return askView("What's the new time? Give me a day and an hour.")
	}
	dur := c.end.Sub(c.start)
	if res.DurationMin > 0 {
		dur = time.Duration(res.DurationMin) * time.Minute
	}
	newEnd := start.Add(dur)
	clashes := a.conflictsFor(start, newEnd, c.id)

	actions.set(pendingAction{
		kind: "reschedule", eventID: c.id, title: c.title, oldStart: c.start,
		newStart: start, newEnd: newEnd,
		desc: fmt.Sprintf("move \"%s\" to %s", c.title, fmtWhen(start)),
	})
	if len(clashes) > 0 {
		return askView(fmt.Sprintf(
			"Heads up: moving \"%s\" to %s clashes with %s. Still move it? Reply yes or no.",
			c.title, fmtWhen(start), strings.Join(clashes, ", ")))
	}
	return askView(fmt.Sprintf("Move \"%s\" from %s to %s? Reply yes or no.",
		c.title, fmtWhen(c.start), fmtWhen(start)))
}

// execute benar-benar mengubah kalender atau database, hanya setelah user menyetujui.
func (a *App) execute(p pendingAction) TalkView {
	if p.kind == "log" {
		return a.finishLog(p)
	}
	if p.kind == "create" {
		return a.finishCreate(p)
	}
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

	invalidateUpcoming()
	key := calendar.Key(calendar.Event{ID: p.eventID, Start: p.oldStart})
	reminders.Forget(key) // jangan tanya alasan untuk jadwal yang sudah dihapus atau digeser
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

// finishLog mencatat tugas terlewat setelah user menyetujui. Satu-satunya jalur penulisan missed dari chat.
func (a *App) finishLog(p pendingAction) TalkView {
	r, err := a.SubmitReason("", p.task, p.reason, replyLang)
	if err != nil {
		return a.manageError(err)
	}
	return TalkView{
		Reply:      tidyReply(r.Response),
		Expression: exprFor(p.mood),
		Intent:     llm.IntentMissed,
		Action:     outcomeAction(r.Valid),
		Mood:       r.Mood,
	}
}

// prepareCreate memeriksa bentrok sebelum menambah jadwal baru. Tanpa bentrok, jadwal langsung dibuat.
// Dengan bentrok, Capri menyebut jadwal yang bertabrakan dan menunggu persetujuan.
func (a *App) prepareCreate(res llm.TalkResult) (TalkView, error) {
	start, err := time.Parse(time.RFC3339, res.Start)
	if err != nil || !start.After(time.Now()) {
		return a.handleSchedule(res)
	}
	dur := res.DurationMin
	if dur <= 0 || dur > 24*60 {
		dur = 60
	}
	end := start.Add(time.Duration(dur) * time.Minute)

	clashes := a.conflictsFor(start, end, "")
	if len(clashes) == 0 {
		return a.handleSchedule(res)
	}

	title := trimRunes(res.Title, maxTitleLen)
	if title == "" {
		title = "Untitled"
	}
	actions.set(pendingAction{
		kind: "create", title: title, newStart: start, newEnd: end, mood: res.Mood,
		desc: fmt.Sprintf("add \"%s\" on %s", title, fmtWhen(start)),
	})
	return askView(fmt.Sprintf("Heads up: \"%s\" on %s clashes with %s. Still add it? Reply yes or no.",
		title, fmtWhen(start), strings.Join(clashes, ", "))), nil
}

// finishCreate menambah jadwal setelah user menyetujui walaupun ada bentrok.
func (a *App) finishCreate(p pendingAction) TalkView {
	invalidateUpcoming()
	view, err := a.handleSchedule(llm.TalkResult{
		Intent:      llm.IntentCreate,
		Mood:        p.mood,
		Title:       p.title,
		Start:       p.newStart.Format(time.RFC3339),
		DurationMin: int(p.newEnd.Sub(p.newStart) / time.Minute),
	})
	if err != nil {
		return a.manageError(err)
	}
	return view
}
