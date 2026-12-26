package stt

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeGroq meniru endpoint transkripsi. check menerima isi form yang dikirim.
func fakeGroq(t *testing.T, status int, body string, check func(form string)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		if check != nil {
			check(string(raw))
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newTestClient(t *testing.T, url string) *Client {
	t.Helper()
	c, err := NewClient("test-key")
	if err != nil {
		t.Fatal(err)
	}
	c.endpoint = url
	return c
}

func writeFakeWav(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "rec.wav")
	if err := os.WriteFile(p, make([]byte, 1000), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTranscribeSendsModelWithoutLanguageLock(t *testing.T) {
	srv := fakeGroq(t, http.StatusOK, `{"text":"  meeting jam 9, aku lupa  "}`, func(form string) {
		if !strings.Contains(form, Model) {
			t.Errorf("model %s tidak terkirim", Model)
		}
		if !strings.Contains(form, `name="file"`) {
			t.Error("field file tidak ada")
		}
		if strings.Contains(form, `name="language"`) {
			t.Error("language tidak boleh dikirim untuk ucapan campuran")
		}
	})
	c := newTestClient(t, srv.URL)

	got, err := c.Transcribe(context.Background(), writeFakeWav(t))
	if err != nil {
		t.Fatal(err)
	}
	if got != "meeting jam 9, aku lupa" {
		t.Errorf("teks = %q", got)
	}
}

func TestTranscribeEmptyTextIsError(t *testing.T) {
	srv := fakeGroq(t, http.StatusOK, `{"text":"   "}`, nil)
	c := newTestClient(t, srv.URL)

	_, err := c.Transcribe(context.Background(), writeFakeWav(t))
	if !errors.Is(err, ErrEmptyTranscript) {
		t.Errorf("ingin ErrEmptyTranscript, dapat %v", err)
	}
}

func TestTranscribeHTTPErrorIsReturned(t *testing.T) {
	srv := fakeGroq(t, http.StatusTooManyRequests, `{"error":"rate limit"}`, nil)
	c := newTestClient(t, srv.URL)

	if _, err := c.Transcribe(context.Background(), writeFakeWav(t)); err == nil {
		t.Fatal("status 429 seharusnya menghasilkan error")
	}
}

func TestRecordRejectsBadDuration(t *testing.T) {
	c, err := NewClient("k")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Record(context.Background(), 0, "x.wav"); err == nil {
		t.Error("durasi 0 seharusnya error")
	}
	if err := c.Record(context.Background(), time.Minute, "x.wav"); err == nil {
		t.Error("durasi di atas MaxDuration seharusnya error")
	}
}
