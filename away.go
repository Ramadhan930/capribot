package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"capri-test/internal/llm"
)

const (
	awayDefaultHours = 8
	awayEvery        = 5 * time.Minute
	awayMaxSends     = 12
)

// awayBook menyimpan status mode keluar dan pengingat yang sudah dikirim ke Telegram.
type awayBook struct {
	mu     sync.Mutex
	active bool
	until  time.Time
	key    string
	sent   int
	last   time.Time
}

var away = &awayBook{}

func (b *awayBook) on(until time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.active, b.until = true, until
	b.key, b.sent, b.last = "", 0, time.Time{}
}

func (b *awayBook) off() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.active = false
	b.key, b.sent, b.last = "", 0, time.Time{}
}

func (b *awayBook) status() (bool, time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.active, b.until
}

// due memutuskan apakah pengingat untuk key ini boleh dikirim sekarang.
// Hitungan dan jeda di-reset setiap kali pertanyaan yang menunggu berubah.
func (b *awayBook) due(key string, now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if key != b.key {
		b.key, b.sent, b.last = key, 0, time.Time{}
	}
	if b.sent >= awayMaxSends {
		return false
	}
	return b.last.IsZero() || now.Sub(b.last) >= awayEvery
}

func (b *awayBook) mark(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sent++
	b.last = now
}

// awayOn mengaktifkan mode keluar. until kosong berarti default 8 jam, dan batas maksimal 24 jam.
func awayOn(until string, now time.Time) TalkView {
	end := now.Add(time.Duration(currentSettings().AwayHours) * time.Hour)
	if t, err := time.Parse(time.RFC3339, until); err == nil {
		end = t
		if end.Before(now) {
			end = end.Add(24 * time.Hour)
		}
		if limit := now.Add(24 * time.Hour); end.After(limit) {
			end = limit
		}
	}
	away.on(end)
	return TalkView{
		Reply:      fmt.Sprintf("Got it. I'll keep checking in on Telegram until you're back, until %s.", end.Format("15:04")),
		Expression: "caring",
		Intent:     llm.IntentChat,
		Action:     "Away mode on until " + end.Format("Mon 02 Jan 15:04"),
	}
}

func awayOff() TalkView {
	away.off()
	return TalkView{
		Reply:      "Welcome back. I've stopped the Telegram check-ins.",
		Expression: "happy",
		Intent:     llm.IntentChat,
		Action:     "Away mode off",
	}
}

// awayPending mengembalikan pesan dan kunci untuk pertanyaan yang sedang menunggu jawaban.
// Hanya konfirmasi dan pertanyaan alasan yang dikirim, sesuai keputusan.
func awayPending() (string, string) {
	if p, ok := actions.peek(); ok {
		return fmt.Sprintf("Capri asks: %s. Reply yes or no.", p.desc), "c:" + p.desc
	}
	if _, task := pending.get(); task != "" {
		return fmt.Sprintf("You missed %q. Why? Reply with your reason.", task), "r:" + task
	}
	return "", ""
}

// awayLoop memeriksa setiap menit: mematikan mode saat waktunya habis dan mengirim pengingat berulang.
func (a *App) awayLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			a.awayTick(ctx, now)
		}
	}
}

func (a *App) awayTick(ctx context.Context, now time.Time) {
	active, until := away.status()
	if !active {
		return
	}
	if now.After(until) {
		away.off()
		_ = a.sendTelegram(ctx, "Away mode ended automatically.")
		return
	}
	msg, key := awayPending()
	if msg == "" {
		return
	}
	if !away.due(key, now) {
		return
	}
	if err := a.sendTelegram(ctx, msg); err != nil {
		fmt.Fprintln(os.Stderr, "capri: away: kirim gagal:", err)
		return
	}
	away.mark(now)
	fmt.Fprintln(os.Stderr, "capri: away: pengingat terkirim ke Telegram")
}

// sendTelegram mengirim teks ke Telegram. Tidak memakai Groq.
func (a *App) sendTelegram(ctx context.Context, text string) error {
	if !currentSettings().TelegramEnabled {
		return errors.New("telegram dimatikan di Settings")
	}
	if telegramClient == nil {
		return errors.New("telegram belum dikonfigurasi")
	}
	sctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return telegramClient.Send(sctx, text)
}

var (
	awayOnWords  = []string{"keluar", "pergi", "going out", "heading out"}
	awayOffWords = []string{"pulang", "sudah sampai", "back home", "i'm back", "im back"}
)

// offlineAway mengenali mode keluar tanpa model, untuk saat kuota Groq habis.
func offlineAway(low string, now time.Time) (llm.TalkResult, bool) {
	if containsWord(low, awayOffWords) {
		return llm.TalkResult{Intent: llm.IntentAwayOff, Mood: "neutral"}, true
	}
	if containsWord(low, awayOnWords) {
		until := ""
		if h, m, _, ok := findClock(low); ok {
			until = time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location()).Format(time.RFC3339)
		}
		return llm.TalkResult{Intent: llm.IntentAwayOn, Start: until, Mood: "neutral"}, true
	}
	return llm.TalkResult{}, false
}
