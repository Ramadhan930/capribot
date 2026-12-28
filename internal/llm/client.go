package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	defaultEndpoint  = "https://api.groq.com/openai/v1/chat/completions"
	defaultMinGap    = 6 * time.Second // 10 RPM berarti satu request tiap 6 detik
	defaultDayLimit  = 90              // di bawah 100 RPD, sisakan ruang
	cacheLimit       = 200
	maxResponseBytes = 1 << 20
)

// ErrRateLimited dikembalikan saat kuota lokal harian sudah habis.
var ErrRateLimited = errors.New("llm: kuota lokal harian habis")

// Client memanggil Groq Chat dengan throttling, batas harian, dan cache.
type Client struct {
	apiKey   string
	model    string
	endpoint string
	http     *http.Client

	mu       sync.Mutex
	minGap   time.Duration
	lastCall time.Time
	dayStart time.Time
	dayCount int
	dayLimit int
	cache    map[string]Verdict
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
		dayLimit: defaultDayLimit,
		cache:    make(map[string]Verdict),
	}, nil
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	Temperature    float64       `json:"temperature"`
	MaxTokens      int           `json:"max_tokens"`
	ResponseFormat struct {
		Type string `json:"type"`
	} `json:"response_format"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

// reserve memesan satu slot request. Ia menunggu jika terlalu cepat
// dan menolak jika kuota harian lokal habis.
func (c *Client) reserve(ctx context.Context) error {
	c.mu.Lock()
	now := time.Now()
	if now.Sub(c.dayStart) >= 24*time.Hour {
		c.dayStart = now
		c.dayCount = 0
	}
	if c.dayCount >= c.dayLimit {
		c.mu.Unlock()
		return ErrRateLimited
	}
	c.dayCount++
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

// chatJSON mengirim satu pesan system dan user, lalu mengembalikan isi jawaban mentah.
func (c *Client) chatJSON(ctx context.Context, system, user string) (string, error) {
	if err := c.reserve(ctx); err != nil {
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
