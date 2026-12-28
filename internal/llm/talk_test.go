package llm

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestTalkParsesSchedule(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK,
		`{"intent":"schedule","reply":"Done.","mood":"happy","title":"Meeting","start":"2026-12-29T09:00:00+07:00","duration_min":60}`, &hits)
	c := testClient(t, srv.URL)

	got, err := c.Talk(context.Background(), TalkInput{
		Text: "besok jam 9 ingatkan meeting", Mood: "netral", Now: "2026-12-28T20:00:00+07:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Intent != IntentSchedule || got.Title != "Meeting" || got.Start != "2026-12-29T09:00:00+07:00" {
		t.Errorf("hasil = %+v", got)
	}
}

func TestTalkUnknownIntentFallsBackToChat(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK, `{"intent":"dance","reply":"Hm.","mood":"weird"}`, &hits)
	c := testClient(t, srv.URL)

	got, err := c.Talk(context.Background(), TalkInput{Text: "halo", Mood: "netral", Now: "2026-12-28T20:00:00+07:00"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Intent != IntentChat || got.Mood != "neutral" {
		t.Errorf("hasil = %+v, ingin chat dan neutral", got)
	}
}
