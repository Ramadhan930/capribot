package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"capri-test/internal/llm"
	"capri-test/internal/memory"
)

const (
	historyTurns      = 12  // giliran percakapan yang dikirim ke model sebagai konteks
	showTurns         = 60  // baris yang ditampilkan saat chat dibuka
	maxLoggedRunes    = 500 // batas panjang satu baris yang dicatat
	maxTalkLength     = 500 // batas panjang satu pesan user, dalam karakter
	understandTimeout = 30 * time.Second
)

// Talk adalah satu-satunya pintu input. Tidak ada daftar kata: satu panggilan model
// memahami maksud pesan, lalu Go menjalankan tindakan yang dipilih dan menulis semua fakta.
func (a *App) Talk(text string) (TalkView, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return TalkView{}, errors.New("pesan kosong")
	}
	if len([]rune(text)) > maxTalkLength {
		return TalkView{}, fmt.Errorf("pesan maksimal %d karakter", maxTalkLength)
	}
	a.talkMu.Lock()
	defer a.talkMu.Unlock()
	nags.ackAll()

	a.mu.Lock()
	judge := a.judge
	mood := string(a.mood.Mood)
	a.mu.Unlock()

	cands := a.upcoming()
	var res llm.TalkResult
	if judge == nil {
		res = offlineRoute(text, cands)
	} else {
		var err error
		res, err = a.understand(judge, text, mood, cands)
		if err != nil {
			fmt.Fprintln(os.Stderr, "capri: mode offline:", err)
			res = offlineRoute(text, cands)
		}
	}

	view := a.dispatch(res, cands)
	if res.Tone == "rude" {
		a.applyRude(time.Now())
	}
	a.finishTalk(text, view)
	return view, nil
}

// scheduleLineRe mengenali baris berbentuk daftar jadwal, misalnya "- 09:00-10:00 ...".
// Ini pemeriksaan bentuk, bukan daftar kata. Jadwal sah hanya boleh datang dari data.
var (
	scheduleLineRe = regexp.MustCompile(`(?m)^\s*[-•*]\s.*\b\d{1,2}[:.]\d{2}\b.*$`)
	blankRunsRe    = regexp.MustCompile(`\n{3,}`)
)

// stripScheduleLines membuang baris jadwal yang ditulis model, supaya jadwal palsu
// tidak sampai ke layar atau ke riwayat yang dikirim balik ke model.
func stripScheduleLines(s string) string {
	s = scheduleLineRe.ReplaceAllString(s, "")
	return strings.TrimSpace(blankRunsRe.ReplaceAllString(s, "\n\n"))
}

// recentTaskLines mengambil tugas terlewat terbaru dari database sebagai konteks untuk model.
func (a *App) recentTaskLines() []string {
	a.mu.Lock()
	db := a.db
	a.mu.Unlock()
	if db == nil {
		return nil
	}
	stats, err := memory.LoadDashboard(db, time.Now())
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(stats.Recent))
	for _, t := range stats.Recent {
		out = append(out, fmt.Sprintf("%s - %s", t.Title, t.Status))
	}
	return out
}

// understand menyusun konteks lengkap lalu memanggil model satu kali.
func (a *App) understand(judge *llm.Client, text, mood string, cands []candidate) (llm.TalkResult, error) {
	ctx, cancel := context.WithTimeout(a.ctx, understandTimeout)
	defer cancel()

	refs := make([]llm.EventRef, 0, len(cands))
	for i, c := range cands {
		refs = append(refs, llm.EventRef{
			Index: i + 1,
			Line:  fmt.Sprintf("%s-%s %s (%s)", fmtWhen(c.start), c.end.Format("15:04"), c.title, c.source),
		})
	}
	return judge.Understand(ctx, llm.UnderstandInput{
		Text:    text,
		Mood:    mood,
		Now:     time.Now().Format(time.RFC3339),
		Pending: pendingDescription(),
		History: a.loadHistory(historyTurns),
		Events:  refs,
		Recent:  a.recentTaskLines(),
	})
}

// pendingDescription memberi tahu model apa yang sedang Capri tunggu, supaya jawaban
// seperti "ya" atau "nanti saja" bisa dipahami tanpa daftar kata.
func pendingDescription() string {
	if p, ok := actions.peek(); ok {
		return fmt.Sprintf("a confirmation is waiting: %s. Reply to it with confirm or deny.", p.desc)
	}
	if _, task := pending.get(); task != "" {
		return fmt.Sprintf("Capri asked why the user missed %q. The user's next message may be the reason (use missed with reason). If they say they actually finished it, use done.", task)
	}
	return ""
}

// dispatch menjalankan tindakan yang dipilih model. Perubahan kalender tetap menunggu persetujuan.
func (a *App) dispatch(res llm.TalkResult, cands []candidate) TalkView {
	switch res.Intent {
	case llm.IntentConfirm:
		if p, ok := actions.peek(); ok {
			actions.clear()
			return a.execute(p)
		}
		return chatView(res)

	case llm.IntentDeny:
		if _, ok := actions.peek(); ok {
			actions.clear()
			return askView("Okay, I left it as it is.")
		}
		return chatView(res)

	case llm.IntentCancel, llm.IntentMove:
		actions.clear()
		return a.prepareChange(res, cands)

	case llm.IntentQuery:
		return a.answerRange(res)

	case llm.IntentCreate:
		actions.clear()
		invalidateUpcoming()
		view, err := a.prepareCreate(res)
		if err != nil {
			return a.manageError(err)
		}
		return view

	case llm.IntentReason:
		if _, task := pending.get(); task != "" && strings.TrimSpace(res.Reason) != "" {
			view, err := a.answerPending(res.Reason)
			if err != nil {
				return a.manageError(err)
			}
			return view
		}
		return chatView(res)

	case llm.IntentMissed:
		if _, task := pending.get(); task != "" && strings.TrimSpace(res.Reason) != "" {
			view, err := a.answerPending(res.Reason)
			if err != nil {
				return a.manageError(err)
			}
			return view
		}
		view, err := a.handleMissed(res, cands)
		if err != nil {
			return a.manageError(err)
		}
		return view

	case llm.IntentDone:
		view, err := a.handleDone(res, cands)
		if err != nil {
			return a.manageError(err)
		}
		return view

	case llm.IntentAwayOn:
		return awayOn(res.Start, time.Now())

	case llm.IntentAwayOff:
		return awayOff()

	case llm.IntentApology:
		view, err := a.handleApology(res)
		if err != nil {
			return a.manageError(err)
		}
		return view
	}
	return chatView(res)
}

// chatView membuat balasan obrolan biasa dengan ekspresi dari model.
func chatView(res llm.TalkResult) TalkView {
	reply := tidyReply(stripScheduleLines(res.Reply))
	if reply == "" {
		reply = "Hmm, what do you mean?"
	}
	return TalkView{Reply: reply, Expression: exprFor(res.Mood), Intent: llm.IntentChat, Mood: res.Mood}
}

// finishTalk mencatat hasil satu giliran ke terminal dan ke riwayat chat.
func (a *App) finishTalk(text string, view TalkView) {
	fmt.Fprintf(os.Stderr, "capri: talk intent=%s reply=%q\n", view.Intent, view.Reply)
	a.logLine("user", text)
	a.logLine("capri", view.Reply)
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
