package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"capri-test/internal/telegram"
)

// telegramClient nil berarti Telegram belum dikonfigurasi di config.json.
var telegramClient *telegram.Client

// startTelegram menyiapkan client dan menjalankan penerima pesan. Kalau token atau chat id
// belum diisi, fitur ini dilewati tanpa error.
func (a *App) startTelegram() {
	token, chatID := loadTelegram(configDir())
	client, err := telegram.NewClient(token, chatID)
	if err != nil {
		return
	}
	telegramClient = client
	go a.telegramLoop(a.ctx, client)
	go a.awayLoop(a.ctx)
}

// telegramLoop menerima pesan dari chat pemilik bot dan meneruskannya ke router yang sama dengan UI.
// Pesan lama yang menumpuk saat aplikasi mati dilewati. Kalau koneksi putus, loop mencoba lagi.
func (a *App) telegramLoop(ctx context.Context, client *telegram.Client) {
	var offset int64
	if last, err := client.GetUpdates(ctx, -1); err == nil && len(last) > 0 {
		offset = last[len(last)-1].UpdateID + 1
	}
	fmt.Fprintln(os.Stderr, "capri: telegram: penerima pesan aktif")

	for {
		if ctx.Err() != nil {
			return
		}
		updates, err := client.GetUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			fmt.Fprintln(os.Stderr, "capri: telegram:", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			a.handleTelegram(ctx, client, u)
		}
	}
}

// handleTelegram memproses satu pesan dan mengirim balasannya ke Telegram.
func (a *App) handleTelegram(ctx context.Context, client *telegram.Client, u telegram.Update) {
	if !currentSettings().TelegramEnabled {
		return
	}
	m := u.Message
	if m == nil || m.Chat.ID != client.ChatID() {
		return
	}
	text := strings.TrimSpace(m.Text)
	if text == "" {
		return
	}

	view, err := a.Talk(text)
	reply := strings.TrimSpace(view.Reply)
	switch {
	case err != nil:
		fmt.Fprintln(os.Stderr, "capri: telegram talk:", err)
		reply = "Sorry, I couldn't process that right now."
	case view.Action != "":
		reply += "\n(" + view.Action + ")"
	}
	if reply == "" {
		reply = "Hmm, what do you mean?"
	}

	sendCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := client.Send(sendCtx, reply); err != nil {
		fmt.Fprintln(os.Stderr, "capri: telegram kirim balasan:", err)
	}
}
