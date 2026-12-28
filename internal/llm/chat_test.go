package llm

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestChatReturnsTrimmedText(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK, "  Ayo semangat, kamu pasti bisa.  ", &hits)
	c := testClient(t, srv.URL)

	got, err := c.Chat(context.Background(), "sistem", "halo")
	if err != nil {
		t.Fatal(err)
	}
	if got != "Ayo semangat, kamu pasti bisa." {
		t.Errorf("balasan = %q", got)
	}
}

func TestChatEmptyReplyIsError(t *testing.T) {
	var hits atomic.Int32
	srv := fakeServer(t, http.StatusOK, "   ", &hits)
	c := testClient(t, srv.URL)

	if _, err := c.Chat(context.Background(), "sistem", "halo"); err == nil {
		t.Error("balasan kosong seharusnya error")
	}
}
