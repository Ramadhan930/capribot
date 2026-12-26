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

	"capri-test/internal/llm"
	"capri-test/internal/memory"
	"capri-test/internal/persona"
)

const defaultModel = "openai/gpt-oss-20b"

// App adalah objek yang diekspos ke frontend lewat Wails.
type App struct {
	ctx   context.Context
	mu    sync.Mutex
	db    *sql.DB
	judge *llm.Client
	mood  persona.State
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

	model := os.Getenv("CAPRI_MODEL")
	if model == "" {
		model = defaultModel
	}
	client, err := llm.NewClient(os.Getenv("GROQ_API_KEY"), model)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capri: llm:", err)
		db.Close()
		return
	}

	a.mu.Lock()
	a.db = db
	a.judge = client
	a.mood = persona.New(time.Now())
	a.mu.Unlock()
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db != nil {
		a.db.Close()
	}
}

// GetMood mengembalikan mood Capri saat ini.
func (a *App) GetMood() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return string(a.mood.Mood)
}

// SubmitReason menilai alasan user untuk satu tugas yang terlewat.
// lang: "id" atau "en".
func (a *App) SubmitReason(task, reason, lang string) (ReasonResult, error) {
	task = strings.TrimSpace(task)
	reason = strings.TrimSpace(reason)
	if task == "" || reason == "" {
		return ReasonResult{}, errors.New("tugas dan alasan tidak boleh kosong")
	}
	if len(task) > 200 || len(reason) > 500 {
		return ReasonResult{}, errors.New("tugas maksimal 200 karakter dan alasan maksimal 500 karakter")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil || a.judge == nil {
		return ReasonResult{}, errors.New("layanan belum siap: cek GROQ_API_KEY dan log startup")
	}

	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()

	verdict, err := a.judge.Judge(ctx, llm.JudgeInput{
		Task:   task,
		Reason: reason,
		Mood:   string(a.mood.Mood),
		Lang:   lang,
	})
	if err != nil {
		// Kesalahan sistem tidak dihitung sebagai pelanggaran user.
		return ReasonResult{}, fmt.Errorf("penilaian gagal: %w", err)
	}

	now := time.Now()
	ev := persona.Missed
	if verdict.Valid {
		ev = persona.Excused
	}
	a.mood = persona.Apply(a.mood, ev, now)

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

	return ReasonResult{
		Response:   verdict.Response,
		Valid:      verdict.Valid,
		ReasonType: verdict.ReasonType,
		Mood:       string(a.mood.Mood),
	}, nil
}
