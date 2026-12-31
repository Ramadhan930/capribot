package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	defaultEndpoint  = "https://api.groq.com/openai/v1/chat/completions"
	defaultMinGap    = 6 * time.Second // 10 RPM berarti satu request tiap 6 detik
	cacheLimit       = 200
	maxResponseBytes = 1 << 20
)

// Pool kuota harian. Chat dan penilaian alasan dihitung terpisah, supaya chat yang panjang
// tidak menghabiskan jatah penilaian tugas terlewat. Totalnya di bawah limit Groq (100/hari).
const (
	PoolChat  = "chat"
	PoolJudge = "judge"
)

// poolLimits adalah batas harian lokal per pool. Ubah angka di sini untuk menyesuaikan.
var poolLimits = map[string]int{
	PoolChat:  60,
	PoolJudge: 30,
}

// ErrRateLimited dikembalikan saat kuota lokal harian untuk satu pool sudah habis.
var ErrRateLimited = errors.New("llm: kuota lokal harian habis")

// Client memanggil Groq Chat dengan throttling, batas harian per pool, dan cache.
type Client struct {
	apiKey   string
	model    string
	endpoint string
	http     *http.Client

	mu        sync.Mutex
	minGap    time.Duration
	lastCall  time.Time
	dayKey    string         // tanggal lokal (YYYY-MM-DD) dari hitungan yang sedang dipakai
	counts    map[string]int // pemakaian hari ini per pool
	quotaPath string         // file penghitung, kosong berarti tidak disimpan
	cache     map[string]Verdict
}

// NewClient membuat client dengan default untuk free tier Groq.
func NewClient(apiKey, model string) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("llm: GROQ_API_KEY kosong")
	}
	if model == "" {
		return nil, errors.New("llm: model kosong")
	}
	return &Client{
		apiKey:   apiKey,
		model:    model,
		endpoint: defaultEndpoint,
		http:     &http.Client{Timeout: 20 * time.Second},
		minGap:   defaultMinGap,
		counts:   make(map[string]int),
		cache:    make(map[string]Verdict),
	}, nil
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model           string        `json:"model"`
	Messages        []chatMessage `json:"messages"`
	Temperature     float64       `json:"temperature"`
	MaxTokens       int           `json:"max_tokens"`
	ReasoningEffort string        `json:"reasoning_effort,omitempty"`
	ResponseFormat  struct {
		Type string `json:"type"`
	} `json:"response_format"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

// reserve memesan satu slot request dari pool tertentu. Menunggu jika terlalu cepat,
// dan menolak jika kuota harian pool itu sudah habis.
func (c *Client) reserve(ctx context.Context, pool string) error {
	c.mu.Lock()
	now := time.Now()
	if now.Format("2006-01-02") != c.dayKey {
		c.loadQuotaLocked(now)
	}
	if c.counts[pool] >= poolLimits[pool] {
		c.mu.Unlock()
		return fmt.Errorf("%w (%s)", ErrRateLimited, pool)
	}
	c.counts[pool]++
	c.saveQuotaLocked()
	start := c.lastCall.Add(c.minGap)
	if start.Before(now) {
		start = now
	}
	c.lastCall = start
	c.mu.Unlock()

	wait := time.Until(start)
	if wait <= 0 {
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// reasoningEffort menekan token dan latensi pada model gpt-oss; model lain tidak diberi parameter ini.
func reasoningEffort(model string) string {
	if strings.Contains(model, "gpt-oss") {
		return "low"
	}
	return ""
}

// chatJSON mengirim satu pesan system dan user untuk penilaian alasan (pool judge).
func (c *Client) chatJSON(ctx context.Context, system, user string) (string, error) {
	if err := c.reserve(ctx, PoolJudge); err != nil {
		return "", err
	}

	reqBody := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Temperature: 0.4,
		MaxTokens:   1200,

		ReasoningEffort: reasoningEffort(c.model),
	}
	reqBody.ResponseFormat.Type = "json_object"

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("llm: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("llm: buat request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("llm: request gagal: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return "", fmt.Errorf("llm: baca respons: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		snippet := data
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return "", fmt.Errorf("llm: status %d: %s", resp.StatusCode, snippet)
	}

	var cr chatResponse
	if err := json.Unmarshal(data, &cr); err != nil {
		return "", fmt.Errorf("llm: parse respons: %w", err)
	}
	if len(cr.Choices) == 0 {
		return "", errors.New("llm: respons kosong")
	}
	return cr.Choices[0].Message.Content, nil
}

// quotaFile adalah bentuk penghitung di disk. Count hanya dibaca untuk format lama.
type quotaFile struct {
	Date   string         `json:"date"`
	Counts map[string]int `json:"counts"`
	Count  int            `json:"count,omitempty"`
}

// SetQuotaFile membuat penghitung harian bertahan saat aplikasi dibuka ulang.
func (c *Client) SetQuotaFile(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.quotaPath = path
	c.loadQuotaLocked(time.Now())
}

// loadQuotaLocked memuat hitungan untuk tanggal hari ini. Dipanggil dengan c.mu terkunci.
func (c *Client) loadQuotaLocked(now time.Time) {
	today := now.Format("2006-01-02")
	c.dayKey = today
	c.counts = make(map[string]int)
	if c.quotaPath == "" {
		return
	}
	data, err := os.ReadFile(c.quotaPath)
	if err != nil {
		return
	}
	var q quotaFile
	if json.Unmarshal(data, &q) != nil || q.Date != today {
		return
	}
	for pool, n := range q.Counts {
		c.counts[pool] = n
	}
	if q.Count > 0 && len(q.Counts) == 0 {
		c.counts[PoolChat] = q.Count // format lama dianggap pemakaian chat
	}
}

// saveQuotaLocked menulis hitungan hari ini ke file. Dipanggil dengan c.mu terkunci.
func (c *Client) saveQuotaLocked() {
	if c.quotaPath == "" {
		return
	}
	data, err := json.Marshal(quotaFile{Date: c.dayKey, Counts: c.counts})
	if err != nil {
		return
	}
	_ = os.WriteFile(c.quotaPath, data, 0o600)
}

// Remaining mengembalikan sisa kuota lokal hari ini untuk setiap pool.
func (c *Client) Remaining() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if now.Format("2006-01-02") != c.dayKey {
		c.loadQuotaLocked(now)
	}
	out := make(map[string]int, len(poolLimits))
	for pool, limit := range poolLimits {
		left := limit - c.counts[pool]
		if left < 0 {
			left = 0
		}
		out[pool] = left
	}
	return out
}
