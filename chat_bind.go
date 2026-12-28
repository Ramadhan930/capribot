package main

import (
	"fmt"
	"os"
	"strings"

	"capri-test/internal/llm"
	"capri-test/internal/memory"
)

const (
	historyTurns   = 12  // giliran percakapan yang dikirim ke model sebagai konteks
	showTurns      = 60  // baris yang ditampilkan saat chat dibuka
	maxLoggedRunes = 500 // batas panjang satu baris yang dicatat
)

// Talk adalah pintu input utama. Riwayat dimuat dari SQLite, lalu kedua sisi percakapan dicatat.
func (a *App) Talk(text string) (TalkView, error) {
	text = strings.TrimSpace(text)
	nags.ackAll()
	history := a.loadHistory(historyTurns)

	view, err := a.talk(text, history)
	if err != nil {
		return TalkView{}, err
	}
	a.logLine("user", text)
	a.logLine("capri", view.Reply)
	return view, nil
}

// LogLine dipakai UI untuk mencatat balasan Capri dari pengingat dan pengecekan berkala.
func (a *App) LogLine(role, text string) {
	if role != "capri" {
		return
	}
	a.logLine(role, trimRunes(strings.TrimSpace(text), maxLoggedRunes))
}

// GetChatHistory mengembalikan riwayat untuk ditampilkan saat chat dibuka.
func (a *App) GetChatHistory() ([]memory.ChatLine, error) {
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return []memory.ChatLine{}, nil
	}
	return memory.RecentChat(db, showTurns)
}

func (a *App) loadHistory(n int) []llm.Turn {
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return nil
	}
	lines, err := memory.RecentChat(db, n)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: riwayat:", err)
		return nil
	}
	out := make([]llm.Turn, 0, len(lines))
	for _, l := range lines {
		out = append(out, llm.Turn{Role: l.Role, Text: l.Text})
	}
	return out
}

func (a *App) logLine(role, text string) {
	if text == "" {
		return
	}
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return
	}
	if err := memory.AppendChat(db, role, text); err != nil {
		fmt.Fprintln(os.Stderr, "capri: catat chat:", err)
	}
}
