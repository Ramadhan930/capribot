package llm

import (
	"errors"
	"testing"
)

func TestParseUnderstandingKnownAction(t *testing.T) {
	raw := `{"action":"create","reply":"Sure.","mood":"happy","title":"Meeting","start":"2026-12-29T09:00:00+07:00","duration_min":60}`
	got, err := parseUnderstanding(raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Intent != IntentCreate || got.Title != "Meeting" || got.Mood != "happy" {
		t.Errorf("hasil = %+v", got)
	}
}

func TestParseUnknownActionFallsBackToChat(t *testing.T) {
	got, err := parseUnderstanding(`{"action":"dance","reply":"Hm.","mood":"weird"}`, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Intent != IntentChat || got.Mood != "neutral" {
		t.Errorf("hasil = %+v, ingin chat dan neutral", got)
	}
}

func TestParseTargetOutOfRangeIsZero(t *testing.T) {
	got, err := parseUnderstanding(`{"action":"cancel","target":5}`, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Target != 0 {
		t.Errorf("target = %d, ingin 0 karena hanya ada 2 event", got.Target)
	}
	got, _ = parseUnderstanding(`{"action":"cancel","target":2}`, 2)
	if got.Target != 2 {
		t.Errorf("target = %d, ingin 2", got.Target)
	}
}

func TestParseChatNeedsReply(t *testing.T) {
	_, err := parseUnderstanding(`{"action":"chat","reply":"   "}`, 0)
	if !errors.Is(err, ErrBadVerdict) {
		t.Errorf("ingin ErrBadVerdict untuk chat tanpa balasan, dapat %v", err)
	}
}

func TestParseConfirmMayHaveEmptyReply(t *testing.T) {
	got, err := parseUnderstanding(`{"action":"confirm"}`, 0)
	if err != nil {
		t.Fatalf("confirm tanpa balasan harus diterima: %v", err)
	}
	if got.Intent != IntentConfirm {
		t.Errorf("intent = %s", got.Intent)
	}
}

func TestParseRejectsNonJSON(t *testing.T) {
	if _, err := parseUnderstanding(`bukan json`, 0); !errors.Is(err, ErrBadVerdict) {
		t.Errorf("ingin ErrBadVerdict, dapat %v", err)
	}
}
