package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// fakeServer meniru Groq. Ia mengecek API key dan menghitung request yang masuk.
func fakeServer(t *testing.T, status int, content string, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if status != http.StatusOK {
			w.WriteHeader(status)
			w.Write([]byte(`{"error":"rate limit"}`))
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{
				map[string]any{"message": map[string]string{"role": "assistant", "content": content}},
			},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func testClient(t *testing.T, url string) *Client {
	t.Helper()
	c, err := NewClient("test-key", "test-model")
	if err != nil {
		t.Fatal(err)
	}
	c.endpoint = url
	c.minGap = 0
	return c
}

func TestJudgeExcused(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"valid":true,"reason_type":"excused","response":"Semoga cepat sembuh."}`, &hits)
	c := testClient(t, srv.URL)

	v, err := c.Judge(context.Background(), JudgeInput{Task: "Rapat", Reason: "Saya demam", Mood: "netral"})
	if err != nil {
		t.Fatal(err)
	}
	if !v.Valid || v.ReasonType != "excused" {
		t.Errorf("ingin excused valid, dapat %+v", v)
	}
}

func TestJudgeInvalid(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"valid":false,"reason_type":"invalid","response":"Lupa lagi? Serius?"}`, &hits)
	c := testClient(t, srv.URL)

	v, err := c.Judge(context.Background(), JudgeInput{Task: "Olahraga", Reason: "males", Mood: "kesal"})
	if err != nil {
		t.Fatal(err)
	}
	if v.Valid || v.ReasonType != "invalid" {
		t.Errorf("ingin invalid, dapat %+v", v)
	}
}

func TestJudgeRejectsUnknownReasonType(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"valid":true,"reason_type":"maybe","response":"hmm"}`, &hits)
	c := testClient(t, srv.URL)

	_, err := c.Judge(context.Background(), JudgeInput{Task: "x", Reason: "y", Mood: "netral"})
	if !errors.Is(err, ErrBadVerdict) {
		t.Errorf("ingin ErrBadVerdict, dapat %v", err)
	}
}

func TestJudgeRejectsNonJSON(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK, `bukan json sama sekali`, &hits)
	c := testClient(t, srv.URL)

	_, err := c.Judge(context.Background(), JudgeInput{Task: "x", Reason: "y", Mood: "netral"})
	if !errors.Is(err, ErrBadVerdict) {
		t.Errorf("ingin ErrBadVerdict, dapat %v", err)
	}
}

func TestJudgeRejectsEmptyResponse(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"valid":false,"reason_type":"invalid","response":"   "}`, &hits)
	c := testClient(t, srv.URL)

	_, err := c.Judge(context.Background(), JudgeInput{Task: "x", Reason: "y", Mood: "netral"})
	if !errors.Is(err, ErrBadVerdict) {
		t.Errorf("ingin ErrBadVerdict untuk response kosong, dapat %v", err)
	}
}

func TestJudgeHTTPErrorIsReturned(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusTooManyRequests, "", &hits)
	c := testClient(t, srv.URL)

	_, err := c.Judge(context.Background(), JudgeInput{Task: "x", Reason: "y", Mood: "netral"})
	if err == nil {
		t.Fatal("status 429 seharusnya menghasilkan error")
	}
}

func TestJudgeCachesSameInput(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"valid":true,"reason_type":"excused","response":"Oke."}`, &hits)
	c := testClient(t, srv.URL)
	in := JudgeInput{Task: "Rapat", Reason: "Sakit", Mood: "netral"}

	if _, err := c.Judge(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Judge(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load(); n != 1 {
		t.Errorf("input sama harus dari cache, request terkirim %d kali", n)
	}
}

func TestJudgeDailyLimitBlocksWithoutCalling(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"valid":false,"reason_type":"invalid","response":"Oke."}`, &hits)
	c := testClient(t, srv.URL)
	poolLimits[PoolJudge] = 1
	defer func() { poolLimits[PoolJudge] = 30 }()

	if _, err := c.Judge(context.Background(), JudgeInput{Task: "a", Reason: "1", Mood: "netral"}); err != nil {
		t.Fatal(err)
	}
	_, err := c.Judge(context.Background(), JudgeInput{Task: "b", Reason: "2", Mood: "netral"})
	if !errors.Is(err, ErrRateLimited) {
		t.Errorf("ingin ErrRateLimited, dapat %v", err)
	}
	if n := hits.Load(); n != 1 {
		t.Errorf("setelah kuota habis tidak boleh ada request baru, dapat %d", n)
	}
}

func TestNewClientRequiresKeyAndModel(t *testing.T) {
	if _, err := NewClient("", "m"); err == nil {
		t.Error("API key kosong harus error")
	}
	if _, err := NewClient("k", ""); err == nil {
		t.Error("model kosong harus error")
	}
}

func TestJudgeRejectsPromisedAction(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"valid":true,"reason_type":"excused","response":"Get well soon. We'll reschedule the meeting."}`, &hits)
	c := testClient(t, srv.URL)

	_, err := c.Judge(context.Background(), JudgeInput{Task: "Meeting", Reason: "Sick", Mood: "netral"})
	if !errors.Is(err, ErrBadVerdict) {
		t.Errorf("ingin ErrBadVerdict untuk janji tindakan, dapat %v", err)
	}
}
