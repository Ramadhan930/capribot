package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"capri-test/internal/llm"
	"capri-test/internal/memory"
)

const (
	maxTalkLength = 500
	maxTitleLen   = 200
	replyLang     = "en"
)

// pendingState menyimpan tugas yang sedang menunggu alasan user.
// Dipakai bersama oleh pengingat (pollLoop) dan chat (Talk), jadi punya mutex sendiri.
type pendingState struct {
	mu   sync.Mutex
	key  string // kunci event kalender atau jadwal; kosong jika tugas berasal dari chat
	task string
}

var pending pendingState

func (p *pendingState) set(key, task string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.key, p.task = key, task
}

func (p *pendingState) get() (string, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.key, p.task
}

func (p *pendingState) clear() {
	p.set("", "")
}

// clearKey dipanggil saat pengingat kedaluwarsa, supaya chat tidak lagi menunggu alasannya.
func (p *pendingState) clearKey(key string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.key == key {
		p.key, p.task = "", ""
	}
}

var exprByMood = map[string]string{
	"happy": "happy", "neutral": "neutral", "sarcastic": "sarcasm", "annoyed": "annoyed",
	"angry": "angry", "caring": "caring", "surprised": "surprised", "disappointed": "disappointed",
}

var exprByState = map[string]string{
	"senang": "happy", "netral": "neutral", "sarkas": "sarcasm",
	"kesal": "annoyed", "marah": "angry", "peduli": "caring",
}

// exprFor mengubah mood dari model menjadi nama ekspresi.
func exprFor(mood string) string {
	if e, ok := exprByMood[mood]; ok {
		return e
	}
	return "neutral"
}

// stateExpr mengubah mood dari state machine menjadi nama ekspresi.
func stateExpr(mood string) string {
	if e, ok := exprByState[mood]; ok {
		return e
	}
	return "neutral"
}

// TalkView adalah balasan yang ditampilkan di chat.
type TalkView struct {
	Reply          string `json:"reply"`
	Expression     string `json:"expression"`
	Intent         string `json:"intent"`
	Action         string `json:"action"`
	AwaitingReason bool   `json:"awaitingReason"`
	Mood           string `json:"mood"`
}

// DashboardView adalah data yang ditampilkan di panel dashboard.
type DashboardView struct {
	Mood       string              `json:"mood"`
	Streak     int                 `json:"streak"`
	Best       int                 `json:"best"`
	MissedWeek int                 `json:"missedWeek"`
	Recent     []memory.RecentTask `json:"recent"`
}

// Talk adalah satu-satunya pintu input user. Pesan dipahami sebagai alasan (jika Capri
// sedang bertanya), tugas terlewat, jadwal baru, atau obrolan biasa.
func (a *App) talk(text string, history []llm.Turn) (TalkView, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return TalkView{}, errors.New("pesan kosong")
	}
	if len(text) > maxTalkLength {
		return TalkView{}, fmt.Errorf("pesan maksimal %d karakter", maxTalkLength)
	}

	if _, task := pending.get(); task != "" {
		switch strings.ToLower(text) {
		case "cancel", "batal":
			pending.clear()
			return TalkView{Reply: "Okay, dropped it.", Expression: "neutral", Intent: llm.IntentChat}, nil
		}
		return a.answerPending(text)
	}

	a.mu.Lock()
	judge := a.judge
	mood := string(a.mood.Mood)
	a.mu.Unlock()
	if judge == nil {
		return TalkView{}, errors.New("layanan belum siap: cek GROQ_API_KEY dan log startup")
	}

	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	res, err := judge.Talk(ctx, llm.TalkInput{
		Text:    text,
		Mood:    mood,
		Now:     time.Now().Format(time.RFC3339),
		History: history,
	})
	if err != nil {
		return TalkView{}, fmt.Errorf("balasan gagal: %w", err)
	}

	switch res.Intent {
	case llm.IntentMissed:
		if !containsAny(strings.ToLower(text), pastWords) || !mentionsTask(text) {
			return TalkView{Reply: tidyReply(res.Reply), Expression: exprFor(res.Mood), Intent: llm.IntentChat}, nil
		}
		return a.handleMissed(res)
	case llm.IntentSchedule:
		return a.handleSchedule(res)
	case llm.IntentApology:
		return a.handleApology(res)
	}

	return TalkView{
		Reply:      tidyReply(res.Reply),
		Expression: exprFor(res.Mood),
		Intent:     llm.IntentChat,
	}, nil
}

// answerPending memakai pesan user sebagai alasan untuk tugas yang sedang ditanyakan.
func (a *App) answerPending(reason string) (TalkView, error) {
	key, task := pending.get()
	r, err := a.SubmitReason(key, task, reason, replyLang)
	if err != nil {
		if strings.Contains(err.Error(), "sudah dijawab") {
			pending.clear()
		}
		return TalkView{}, err
	}
	pending.clear()

	expr := "annoyed"
	switch {
	case r.Valid:
		expr = "caring"
	case r.Mood == "marah":
		expr = "angry"
	}
	return TalkView{
		Reply:      tidyReply(r.Response),
		Expression: expr,
		Intent:     llm.IntentMissed,
		Action:     outcomeAction(r.Valid),
	}, nil
}

// handleMissed mencatat tugas terlewat. Jika alasan belum ada, Capri bertanya dulu.
func (a *App) handleMissed(res llm.TalkResult) (TalkView, error) {
	task := res.Task
	if task == "" {
		task = "task"
	}
	if res.Reason == "" {
		pending.set("", task)
		reply := tidyReply(res.Reply)
		if !strings.Contains(reply, "?") {
			reply += " Why did you miss it?"
		}
		return TalkView{
			Reply:          tidyReply(res.Reply),
			Expression:     exprFor(res.Mood),
			Intent:         llm.IntentMissed,
			AwaitingReason: true,
		}, nil
	}

	r, err := a.SubmitReason("", task, res.Reason, replyLang)
	if err != nil {
		return TalkView{}, err
	}
	return TalkView{
		Reply:      tidyReply(r.Response),
		Expression: exprFor(res.Mood),
		Intent:     llm.IntentMissed,
		Action:     outcomeAction(r.Valid),
	}, nil
}

// handleSchedule menyimpan jadwal lokal. Waktu yang tidak jelas atau sudah lewat ditanyakan ulang.

// GetDashboard mengembalikan ringkasan untuk panel dashboard. Tidak memakai Groq.
func (a *App) GetDashboard() (DashboardView, error) {
	a.mu.Lock()
	db := a.db
	mood := string(a.mood.Mood)
	a.mu.Unlock()
	if db == nil {
		return DashboardView{}, errors.New("database belum siap")
	}

	stats, err := memory.LoadDashboard(db, time.Now())
	if err != nil {
		return DashboardView{}, err
	}
	return DashboardView{
		Mood:       mood,
		Streak:     stats.Streak,
		Best:       stats.Best,
		MissedWeek: stats.MissedWeek,
		Recent:     stats.Recent,
	}, nil
}

func outcomeAction(valid bool) string {
	if valid {
		return "Logged as excused"
	}
	return "Logged as missed"
}

// tidyReply membuat balasan menjadi satu paragraf pendek.
func tidyReply(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	const maxRunes = 240
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	cut := string(r[:maxRunes])
	if i := strings.LastIndexAny(cut, ".!?"); i > 0 {
		return cut[:i+1]
	}
	return strings.TrimSpace(cut) + "..."
}

func trimRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
