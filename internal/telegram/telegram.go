package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultBase = "https://api.telegram.org/bot"

// Update adalah satu kejadian dari Telegram. Message hanya terisi untuk pesan teks biasa.
type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

// Message adalah pesan yang masuk ke bot.
type Message struct {
	Text string `json:"text"`
	Chat Chat   `json:"chat"`
}

// Chat identifikasi tempat pesan berasal.
type Chat struct {
	ID int64 `json:"id"`
}

// Client berbicara langsung dengan Telegram Bot API. Tidak memakai Groq.
type Client struct {
	token    string
	chatID   int64
	baseURL  string
	http     *http.Client
	pollHTTP *http.Client // lebih lama dari timeout long polling
}

// NewClient membuat client. Token dan chat id wajib ada.
func NewClient(token string, chatID int64) (*Client, error) {
	if token == "" || chatID == 0 {
		return nil, errors.New("telegram: token atau chat id kosong")
	}
	return &Client{
		token:    token,
		chatID:   chatID,
		baseURL:  defaultBase,
		http:     &http.Client{Timeout: 20 * time.Second},
		pollHTTP: &http.Client{Timeout: 40 * time.Second},
	}, nil
}

// ChatID adalah chat id pemilik bot. Pesan dari chat lain tidak boleh diproses.
func (c *Client) ChatID() int64 { return c.chatID }

// redact menghapus token dari pesan error agar tidak tercetak ke terminal atau log.
func (c *Client) redact(s string) string {
	return strings.ReplaceAll(s, c.token, "***")
}

// Send mengirim teks ke chat pemilik bot.
func (c *Client) Send(ctx context.Context, text string) error {
	body, err := json.Marshal(map[string]any{"chat_id": c.chatID, "text": text})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+c.token+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return errors.New("telegram: buat request gagal")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return errors.New(c.redact("telegram: kirim gagal: " + err.Error()))
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != http.StatusOK {
		return errors.New(c.redact(fmt.Sprintf("telegram: status %d: %s", resp.StatusCode, data)))
	}
	return nil
}

// GetUpdates memakai long polling: server menahan request sampai ada pesan baru atau timeout.
// offset -1 hanya mengembalikan pesan terakhir, dipakai untuk melewati pesan lama saat start.
func (c *Client) GetUpdates(ctx context.Context, offset int64) ([]Update, error) {
	endpoint := fmt.Sprintf("%s%s/getUpdates?timeout=25&offset=%d", c.baseURL, c.token, offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.New("telegram: buat request gagal")
	}
	resp, err := c.pollHTTP.Do(req)
	if err != nil {
		return nil, errors.New(c.redact("telegram: ambil pesan gagal: " + err.Error()))
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(c.redact(fmt.Sprintf("telegram: status %d: %s", resp.StatusCode, data)))
	}
	var out struct {
		OK     bool     `json:"ok"`
		Result []Update `json:"result"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, errors.New("telegram: respons tidak valid")
	}
	return out.Result, nil
}
