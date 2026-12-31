package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"capri-test/internal/calendar"
	"capri-test/internal/checkin"
	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

const (
	startupDelay  = 5 * time.Second
	pollEvery     = 2 * time.Minute
	pollLookahead = 48 * time.Hour
	pollTimeout   = 30 * time.Second
	answerTimeout = 10 * time.Minute
)

var reminders = calendar.NewTracker()

// authLost bernilai true setelah UI diberi tahu bahwa akses Google dicabut.
var authLost atomic.Bool

var errNotConnected = errors.New("google calendar belum terhubung")

// pollLoop memeriksa pengingat, batas waktu jawaban, dan pengingat ulang secara berkala.
func (a *App) pollLoop(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(startupDelay):
	}

	a.checkReminders(ctx)
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.checkReminders(ctx)
		}
	}
}

func (a *App) checkReminders(ctx context.Context) {
	now := time.Now()
	a.expireQuestions(now)
	a.pollCalendar(ctx)
	a.nagDue(now)
}

// expireQuestions mencatat pengabaian sebagai missed untuk pertanyaan yang lewat batas waktu.
func (a *App) expireQuestions(now time.Time) {
	a.mu.Lock()
	expired := reminders.Expire(now, answerTimeout)
	if a.db != nil && len(expired) > 0 {
		for _, e := range expired {
			a.mood = persona.Apply(a.mood, persona.Missed, now)
			if err := memory.LogMissedTask(a.db, memory.MissedTask{
				Title:      e.Title,
				Reason:     "(no answer)",
				Valid:      false,
				ReasonType: "invalid",
				Response:   "No answer within the time limit.",
				At:         e.Start,
			}); err != nil {
				fmt.Fprintln(os.Stderr, "capri: catat expired:", err)
			}
		}
		if err := memory.SaveState(a.db, memory.PersonaRow{
			Mood:       string(a.mood.Mood),
			Streak:     a.mood.Streak,
			Missed:     a.mood.Missed,
			LastChange: a.mood.LastChange,
		}); err != nil {
			fmt.Fprintln(os.Stderr, "capri: simpan expired:", err)
		}
	}
	a.mu.Unlock()

	if len(expired) > 0 {
		a.emitMood()
		defer a.askPending(now) // setelah yang kedaluwarsa dibuang, tanyakan antrean berikutnya
	}

	for _, e := range expired {
		pending.clearKey(calendar.Key(e))
		nags.remove(calendar.Key(e))
		runtime.EventsEmit(a.ctx, "expired", map[string]string{
			"key":   calendar.Key(e),
			"title": e.Title,
		})
	}
}

func (a *App) pollCalendar(ctx context.Context) {
	now := time.Now()
	events, localOK := a.localEvents(now)

	gEvents, err := a.googleEvents(ctx, now)
	googleOK := err == nil
	switch {
	case err == nil:
		authLost.Store(false)
		events = append(events, gEvents...)
	case errors.Is(err, errNotConnected):
		// Google belum terhubung: cukup pakai jadwal lokal.
	case calendar.IsRevoked(err):
		if authLost.CompareAndSwap(false, true) {
			runtime.EventsEmit(a.ctx, "auth_lost", map[string]string{
				"message": "Google Calendar access was revoked. Click the menu and choose Connect Calendar.",
			})
		}
	default:
		fmt.Fprintln(os.Stderr, "capri: poll google:", err)
	}

	// Buang pengingat untuk jadwal yang sudah dihapus atau digeser, hanya dari sumber yang berhasil dibaca.
	for _, key := range reminders.Reconcile(events, now, func(id string) bool {
		if strings.HasPrefix(id, "local-") {
			return localOK
		}
		return googleOK
	}) {
		nags.remove(key)
		pending.clearKey(key)
	}

	a.restoreDone(events, now)

	for _, e := range reminders.Due(events, now, calendar.DefaultLeadTime) {
		start := e.Start.Format("15:04")
		nags.put(calendar.Key(e), e.Title, start, nagReminder, now)
		runtime.EventsEmit(a.ctx, "reminder", map[string]string{
			"title": e.Title,
			"start": start,
		})
	}

	_, asking := pending.get()
	missed := reminders.Missed(now)
	for _, e := range missed {
		pending.set(calendar.Key(e), e.Title)
	}
	if asking == "" && len(missed) > 0 {
		a.askPending(now)
	}

	a.maybeCheckin(events, now)
}

// restoreDone mencegah tugas yang sudah selesai diingatkan lagi setelah aplikasi dibuka ulang.
func (a *App) restoreDone(events []calendar.Event, now time.Time) {
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return
	}
	for _, e := range events {
		done, err := memory.IsDone(db, e.Title, e.Start)
		if err != nil {
			fmt.Fprintln(os.Stderr, "capri: cek selesai:", err)
			return
		}
		if done {
			reminders.MarkDone(e, now)
		}
	}
}

// askPending menampilkan pertanyaan untuk tugas terdepan di antrean, satu per satu.
func (a *App) askPending(now time.Time) {
	key, task := pending.get()
	if key == "" {
		return
	}
	start := ""
	if _, at, found := strings.Cut(key, "|"); found {
		if t, err := time.Parse(time.RFC3339, at); err == nil {
			start = t.Local().Format("15:04")
		}
	}
	nags.put(key, task, start, nagReason, now)
	if a.emit != nil {
		a.emit("missed", map[string]string{"key": key, "title": task, "start": start})
	}
}

// localEvents mengambil jadwal yang dibuat lewat chat. Tidak butuh Google Calendar.
// ok false berarti database tidak terbaca.
func (a *App) localEvents(now time.Time) ([]calendar.Event, bool) {
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return nil, false
	}
	items, err := memory.UpcomingSchedule(db, now, now.Add(pollLookahead))
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: jadwal lokal:", err)
		return nil, false
	}
	out := make([]calendar.Event, 0, len(items))
	for _, it := range items {
		out = append(out, calendar.Event{
			ID:    fmt.Sprintf("local-%d", it.ID),
			Title: it.Title,
			Start: it.Start,
			End:   it.End,
		})
	}
	return out, true
}

// googleEvents mengambil event Google Calendar. Mengembalikan errNotConnected jika belum terhubung.
func (a *App) googleEvents(ctx context.Context, now time.Time) ([]calendar.Event, error) {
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
	svc, err := calendar.Service(ctx, cfg, tokenPath)
	if err != nil {
		return nil, err
	}
	fetchCtx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	return calendar.FetchEvents(fetchCtx, svc, now, now.Add(pollLookahead))
}

// maybeCheckin mengirim check-in pagi atau malam, paling banyak sekali per slot per hari.
func (a *App) maybeCheckin(events []calendar.Event, now time.Time) {
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return
	}

	rows, err := memory.LoadCheckins(db)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: muat checkin:", err)
		return
	}
	done := make(map[checkin.Slot]string, len(rows))
	for slot, day := range rows {
		done[checkin.Slot(slot)] = day
	}

	slot, ok := checkin.Due(now, done)
	if !ok {
		return
	}
	msg := checkin.Message(slot, events, now)
	if err := memory.MarkCheckin(db, string(slot), now.Format(checkin.DayLayout)); err != nil {
		fmt.Fprintln(os.Stderr, "capri: catat checkin:", err)
	}
	runtime.EventsEmit(a.ctx, "checkin", map[string]string{"message": msg})
}

// ConnectCalendar menghubungkan Google Calendar. Opsional: jadwal lewat chat tetap jalan tanpanya.
func (a *App) ConnectCalendar() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".capri")
	cfg, err := calendar.LoadClientConfig(filepath.Join(dir, "google_client.json"))
	if err != nil {
		return "", err
	}
	tokenPath := filepath.Join(dir, "google_token.json")

	if err := calendar.Login(a.ctx, cfg, tokenPath); err != nil {
		return "", err
	}
	authLost.Store(false)

	svc, err := calendar.Service(a.ctx, cfg, tokenPath)
	if err != nil {
		return "", err
	}
	now := time.Now()
	events, err := calendar.FetchEvents(a.ctx, svc, now, now.Add(24*time.Hour))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Connected. %d Google events in the next 24 hours.", len(events)), nil
}
