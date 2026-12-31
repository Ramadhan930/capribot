package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"capri-test/internal/calendar"
	"capri-test/internal/llm"
	"capri-test/internal/memory"
	"capri-test/internal/persona"
	"capri-test/internal/stt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	defaultModel = "openai/gpt-oss-20b"
	tickEvery    = time.Minute
)

// App adalah objek yang diekspos ke frontend lewat Wails.
// Aturan kunci: mu tidak boleh ditahan selama panggilan jaringan.
type App struct {
	ctx   context.Context
	stop  context.CancelFunc
	mu    sync.Mutex
	db    *sql.DB
	judge *llm.Client
	mic   *stt.Client
	mood  persona.State

	recMu  sync.Mutex
	talkMu sync.Mutex // UI dan Telegram diproses bergiliran

	emit func(event string, data map[string]string) // nil di test
}

// ReasonResult adalah hasil yang dikirim kembali ke UI.
type ReasonResult struct {
	Response   string `json:"response"`
	Valid      bool   `json:"valid"`
	ReasonType string `json:"reasonType"`
	Mood       string `json:"mood"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.emit = func(event string, data map[string]string) { runtime.EventsEmit(ctx, event, data) }

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: home dir:", err)
		return
	}
	dir := filepath.Join(home, ".capri")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "capri: buat folder data:", err)
		return
	}
	db, err := memory.Open(filepath.Join(dir, "capri.db"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: buka database:", err)
		return
	}

	apiKey := loadAPIKey(dir)

	model := os.Getenv("CAPRI_MODEL")
	if model == "" {
		model = defaultModel
	}
	// Tanpa kunci Groq, pengingat dan perintah dasar (mode offline) tetap jalan.
	client, err := llm.NewClient(apiKey, model)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: llm:", err)
		client = nil
	} else {
		client.SetQuotaFile(filepath.Join(dir, "groq_quota.json"))
	}

	mic, err := stt.NewClient(apiKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: stt:", err)
		mic = nil
	}

	state := persona.New(time.Now())
	row, ok, err := memory.LoadState(db)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: muat state:", err)
	} else if ok {
		state = persona.State{
			Mood:       persona.Mood(row.Mood),
			Streak:     row.Streak,
			Missed:     row.Missed,
			LastChange: row.LastChange,
		}
	}

	a.mu.Lock()
	a.db = db
	a.judge = client
	a.mic = mic
	a.mood = state
	a.mu.Unlock()

	tickCtx, cancel := context.WithCancel(ctx)
	a.stop = cancel
	go a.tickLoop(tickCtx)
	go a.pollLoop(ctx)
	loadAppSettings()
	a.startTelegram()
}

func (a *App) shutdown(ctx context.Context) {
	if a.stop != nil {
		a.stop()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db != nil {
		a.db.Close()
	}
}

// tickLoop membangunkan persona berkala agar mood marah/kesal bisa pulih sendiri.
func (a *App) tickLoop(ctx context.Context) {
	t := time.NewTicker(tickEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			a.applyTick(now)
		}
	}
}

// emitMood memberi tahu UI mood terbaru. Jangan dipanggil saat a.mu ditahan.
func (a *App) emitMood() {
	if a.emit != nil {
		a.emit("mood", map[string]string{"mood": a.GetMood()})
	}
}

func (a *App) applyTick(now time.Time) {
	defer a.emitMood() // dijalankan setelah Unlock
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return
	}
	before := a.mood.Mood
	a.mood = persona.Apply(a.mood, persona.Tick, now)
	if a.mood.Mood == before {
		return
	}
	if err := memory.SaveState(a.db, memory.PersonaRow{
		Mood:       string(a.mood.Mood),
		Streak:     a.mood.Streak,
		Missed:     a.mood.Missed,
		LastChange: a.mood.LastChange,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "capri: simpan tick:", err)
	}
}

// GetMood mengembalikan mood Capri saat ini.
func (a *App) GetMood() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return string(a.mood.Mood)
}

// RecordAndTranscribe merekam dari mikrofon selama seconds detik lalu mengembalikan teksnya.
func (a *App) RecordAndTranscribe(seconds int) (string, error) {
	maxSeconds := int(stt.MaxDuration / time.Second)
	if seconds <= 0 || seconds > maxSeconds {
		return "", fmt.Errorf("durasi harus 1 sampai %d detik", maxSeconds)
	}

	if !a.recMu.TryLock() {
		return "", errors.New("masih merekam, tunggu sebentar")
	}
	defer a.recMu.Unlock()

	a.mu.Lock()
	mic := a.mic
	a.mu.Unlock()
	if mic == nil {
		return "", errors.New("mikrofon belum siap: cek GROQ_API_KEY dan log startup")
	}

	ctx, cancel := context.WithTimeout(a.ctx, time.Duration(seconds)*time.Second+30*time.Second)
	defer cancel()

	path := filepath.Join(os.TempDir(), fmt.Sprintf("capri-%d.wav", time.Now().UnixNano()))
	defer os.Remove(path)

	if err := mic.Record(ctx, time.Duration(seconds)*time.Second, path); err != nil {
		return "", err
	}
	return mic.Transcribe(ctx, path)
}

var errJudge = errors.New("penilaian gagal")

// SubmitReason menilai alasan user. eventKey berisi kunci pertanyaan dari pengingat,
// atau kosong jika user mengetik tugas sendiri.
func (a *App) SubmitReason(eventKey, task, reason, lang string) (ReasonResult, error) {
	task = strings.TrimSpace(task)
	reason = strings.TrimSpace(reason)
	if task == "" || reason == "" {
		return ReasonResult{}, errors.New("tugas dan alasan tidak boleh kosong")
	}
	if utf8.RuneCountInString(task) > maxTitleLen || utf8.RuneCountInString(reason) > maxTalkLength {
		return ReasonResult{}, errors.New("tugas maksimal 200 karakter dan alasan maksimal 500 karakter")
	}

	// Tahap 1: ambil snapshot di bawah kunci, lalu lepas kunci sebelum jaringan.
	a.mu.Lock()
	if a.db == nil || a.judge == nil {
		a.mu.Unlock()
		return ReasonResult{}, errors.New("layanan belum siap: cek GROQ_API_KEY dan log startup")
	}
	judge := a.judge
	mood := string(a.mood.Mood)
	a.mu.Unlock()

	if eventKey != "" && reminders.Status(eventKey) == calendar.StatusAnswered {
		return ReasonResult{}, errors.New("pertanyaan ini sudah dijawab")
	}

	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()

	verdict, err := judge.Judge(ctx, llm.JudgeInput{
		Task:   task,
		Reason: reason,
		Mood:   mood,
		Lang:   lang,
	})
	if err != nil {
		// Kesalahan sistem tidak dihitung sebagai pelanggaran user.
		return ReasonResult{}, fmt.Errorf("%w: %w", errJudge, err)
	}

	defer a.emitMood() // didaftarkan sebelum Lock, jadi jalan setelah Unlock

	// Tahap 2: tulis hasil di bawah kunci, memakai status yang terbaru.
	// Status bisa berubah selama menunggu Groq (misalnya sudah expired atau sudah dijawab).
	a.mu.Lock()
	defer a.mu.Unlock()

	state := calendar.StatusUnknown
	if eventKey != "" {
		state = reminders.Status(eventKey)
	}
	if state == calendar.StatusAnswered {
		return ReasonResult{}, errors.New("pertanyaan ini sudah dijawab")
	}

	now := time.Now()
	ev := persona.Missed
	if verdict.Valid {
		ev = persona.Excused
	}
	// Kalau sudah expired, missed sudah dihitung. Alasan terlambat yang tidak valid
	// tidak menghukum dua kali, tapi alasan yang valid tetap memperbaiki mood.
	if !(state == calendar.StatusExpired && !verdict.Valid) {
		a.mood = persona.Apply(a.mood, ev, now)
	}
	if state == calendar.StatusPending || state == calendar.StatusExpired {
		reminders.MarkAnswered(eventKey)
	}

	if err := memory.LogMissedTask(a.db, memory.MissedTask{
		Title:      task,
		Reason:     reason,
		Valid:      verdict.Valid,
		ReasonType: verdict.ReasonType,
		Response:   verdict.Response,
		At:         now,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "capri: catat:", err)
	}

	if err := memory.SaveState(a.db, memory.PersonaRow{
		Mood:       string(a.mood.Mood),
		Streak:     a.mood.Streak,
		Missed:     a.mood.Missed,
		LastChange: a.mood.LastChange,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "capri: simpan state:", err)
	}

	return ReasonResult{
		Response:   verdict.Response,
		Valid:      verdict.Valid,
		ReasonType: verdict.ReasonType,
		Mood:       string(a.mood.Mood),
	}, nil
}
