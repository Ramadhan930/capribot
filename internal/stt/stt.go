package stt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultEndpoint = "https://api.groq.com/openai/v1/audio/transcriptions"
	Model           = "whisper-large-v3-turbo"
	MaxDuration     = 15 * time.Second
	wavHeaderSize   = 44
	// Petunjuk ini membantu Whisper menulis istilah campuran dengan benar.
	promptHint = "Percakapan campuran Bahasa Indonesia dan English tentang jadwal, rapat, tugas, dan deadline."
)

// ErrEmptyRecording dikembalikan jika mikrofon tidak menangkap apa pun.
var ErrEmptyRecording = errors.New("stt: rekaman kosong, cek mikrofon dan volume Windows")

// ErrEmptyTranscript dikembalikan jika Whisper tidak mengenali ucapan.
var ErrEmptyTranscript = errors.New("stt: transkripsi kosong")

// Client merekam audio dari mikrofon lalu mengirimkannya ke Groq Whisper.
type Client struct {
	apiKey   string
	endpoint string
	source   string
	http     *http.Client
}

// NewClient membuat client. Sumber mikrofon bisa diubah lewat CAPRI_MIC.
func NewClient(apiKey string) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("stt: GROQ_API_KEY kosong")
	}
	source := os.Getenv("CAPRI_MIC")
	if source == "" {
		source = "RDPSource"
	}
	return &Client{
		apiKey:   apiKey,
		endpoint: defaultEndpoint,
		source:   source,
		http:     &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// Record merekam dari mikrofon selama d lalu menulis WAV ke dst.
// Perekaman berhenti lebih awal jika ctx dibatalkan.
func (c *Client) Record(ctx context.Context, d time.Duration, dst string) error {
	if d <= 0 || d > MaxDuration {
		return fmt.Errorf("stt: durasi harus antara 1 dan %s", MaxDuration)
	}
	cmd := exec.Command("parec", "-d", c.source, "--file-format=wav", dst)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("stt: jalankan parec (sudah pasang pulseaudio-utils?): %w", err)
	}

	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}

	// SIGINT membuat parec menutup header WAV dengan benar. SIGKILL akan merusak file.
	_ = cmd.Process.Signal(os.Interrupt)
	_ = cmd.Wait() // exit karena sinyal memang diharapkan, errornya diabaikan

	if err := ctx.Err(); err != nil {
		return err
	}
	info, err := os.Stat(dst)
	if err != nil {
		return fmt.Errorf("stt: file rekaman tidak ada: %w", err)
	}
	if info.Size() <= wavHeaderSize {
		return ErrEmptyRecording
	}
	return nil
}

// Transcribe mengirim file WAV ke Groq Whisper dan mengembalikan teksnya.
// Bahasa tidak dikunci, jadi Whisper mendeteksi campuran Indonesia dan English.
func (c *Client) Transcribe(ctx context.Context, wavPath string) (string, error) {
	f, err := os.Open(wavPath)
	if err != nil {
		return "", fmt.Errorf("stt: buka rekaman: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", filepath.Base(wavPath))
	if err != nil {
		return "", fmt.Errorf("stt: buat form: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return "", fmt.Errorf("stt: salin rekaman: %w", err)
	}
	fields := map[string]string{
		"model":           Model,
		"response_format": "json",
		"temperature":     "0",
		"prompt":          promptHint,
	}
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			return "", fmt.Errorf("stt: tulis field %s: %w", k, err)
		}
	}
	if err := mw.Close(); err != nil {
		return "", fmt.Errorf("stt: tutup form: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, &buf)
	if err != nil {
		return "", fmt.Errorf("stt: buat request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("stt: request gagal: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("stt: baca respons: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		snippet := data
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return "", fmt.Errorf("stt: status %d: %s", resp.StatusCode, snippet)
	}

	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("stt: parse respons: %w", err)
	}
	text := strings.TrimSpace(out.Text)
	if text == "" {
		return "", ErrEmptyTranscript
	}
	return text, nil
}
