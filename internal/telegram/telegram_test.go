package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/sendMessage") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c, err := NewClient("123:abc", 42)
	if err != nil {
		t.Fatal(err)
	}
	c.baseURL = srv.URL + "/bot"
	if err := c.Send(context.Background(), "halo"); err != nil {
		t.Fatalf("kirim harus berhasil: %v", err)
	}
}

func TestSendErrorDoesNotLeakToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"ok":false}`))
	}))
	defer srv.Close()

	c, _ := NewClient("123:secret", 42)
	c.baseURL = srv.URL + "/bot"
	err := c.Send(context.Background(), "halo")
	if err == nil {
		t.Fatal("status 401 harus error")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Errorf("token bocor di error: %v", err)
	}
}

func TestGetUpdatesParsesMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/getUpdates") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true,"result":[{"update_id":5,"message":{"text":"halo","chat":{"id":42}}}]}`))
	}))
	defer srv.Close()

	c, _ := NewClient("123:abc", 42)
	c.baseURL = srv.URL + "/bot"
	ups, err := c.GetUpdates(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(ups) != 1 || ups[0].UpdateID != 5 || ups[0].Message == nil ||
		ups[0].Message.Text != "halo" || ups[0].Message.Chat.ID != 42 {
		t.Errorf("hasil parse = %+v", ups)
	}
}

func TestNewClientRequiresTokenAndChat(t *testing.T) {
	if _, err := NewClient("", 1); err == nil {
		t.Error("token kosong harus error")
	}
	if _, err := NewClient("x", 0); err == nil {
		t.Error("chat id kosong harus error")
	}
}
