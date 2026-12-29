package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"capri-test/internal/llm"
	"capri-test/internal/memory"
)

const (
	maxTitleLen = 200
	replyLang   = "auto" // balasan penilaian alasan mengikuti bahasa user
)

// pendingState menyimpan tugas yang sedang menunggu alasan dari user.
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

// exprByMood memetakan mood dari model ke nama ekspresi sprite.
var exprByMood = map[string]string{
	"happy": "happy", "neutral": "neutral", "sarcastic": "sarcasm", "annoyed": "annoyed",
	"angry": "angry", "caring": "caring", "surprised": "surprised", "disappointed": "disappointed",
}

func exprFor(mood string) string {
	if e, ok := exprByMood[mood]; ok {
		return e
	}
	return "neutral"
}

// TalkView adalah balasan yang dikirim ke UI.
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
	ChatLeft   int                 `json:"chatLeft"`
	JudgeLeft  int                 `json:"judgeLeft"`
}

// answerPending memakai jawaban user sebagai alasan untuk tugas yang sedang ditanyakan.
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
		Mood:       r.Mood,
	}, nil
}

// handleMissed mencatat tugas terlewat. Kalau nama tugas tidak jelas, Capri bertanya dulu.
// Kalau alasan belum ada, Capri menanyakannya dan menunggu jawaban berikutnya.
func (a *App) handleMissed(res llm.TalkResult, cands []candidate) (TalkView, error) {
	if !taskKnown(res.Task, cands, a.recentTaskLines()) {
		return TalkView{
			Reply:      "Which task did you miss?",
			Expression: "neutral",
			Intent:     llm.IntentChat,
		}, nil
	}
	if res.Task == "" {
		return TalkView{
			Reply:      "Which task did you miss?",
			Expression: "neutral",
			Intent:     llm.IntentChat,
		}, nil
	}

	if res.Reason == "" {
		pending.set("", res.Task)
		return TalkView{
			Reply:          fmt.Sprintf("Okay, %q was missed. Why did you miss it?", res.Task),
			Expression:     exprFor(res.Mood),
			Intent:         llm.IntentMissed,
			AwaitingReason: true,
			Mood:           res.Mood,
		}, nil
	}

	// Laporan baru hanya dicatat setelah user menyetujui: salah tafsir model tidak langsung masuk database.
	actions.set(pendingAction{
		kind: "log", task: res.Task, reason: res.Reason, mood: res.Mood,
		desc: fmt.Sprintf("log \"%s\" as missed (reason: %s)", res.Task, res.Reason),
	})
	return askView(fmt.Sprintf("Log \"%s\" as missed, with the reason \"%s\"? Reply yes or no.", res.Task, res.Reason)), nil
}

// taskKnown memastikan nama tugas yang disebut user memang ada di data: jadwal atau tugas terlewat.
// Nama yang tidak ada di data tidak boleh dicatat sebagai tugas terlewat.
func taskKnown(name string, cands []candidate, recent []string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	for _, c := range cands {
		t := strings.ToLower(c.title)
		if strings.Contains(t, n) || strings.Contains(n, t) {
			return true
		}
	}
	for _, r := range recent {
		if strings.Contains(strings.ToLower(r), n) {
			return true
		}
	}
	return false
}

// GetDashboard mengembalikan ringkasan untuk panel dashboard. Tidak memakai Groq.
func (a *App) GetDashboard() (DashboardView, error) {
	a.mu.Lock()
	db := a.db
	mood := string(a.mood.Mood)
	a.mu.Unlock()
	if db == nil {
		return DashboardView{}, errors.New("database belum siap")
	}

	left := map[string]int{}
	a.mu.Lock()
	judge := a.judge
	a.mu.Unlock()
	if judge != nil {
		left = judge.Remaining()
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
		ChatLeft:   left[llm.PoolChat],
		JudgeLeft:  left[llm.PoolJudge],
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
