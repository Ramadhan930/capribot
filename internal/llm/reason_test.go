package llm

import "testing"

func TestParseAcceptsReasonAction(t *testing.T) {
	got, err := parseUnderstanding(`{"action":"reason","reason":"sakit perut"}`, 0)
	if err != nil {
		t.Fatalf("action reason harus diterima: %v", err)
	}
	if got.Intent != IntentReason || got.Reason != "sakit perut" {
		t.Errorf("hasil = %+v", got)
	}
}

func TestParseMissedMayHaveEmptyReply(t *testing.T) {
	got, err := parseUnderstanding(`{"action":"missed","task":"morning testing","reason":""}`, 0)
	if err != nil {
		t.Fatalf("missed tanpa reply harus diterima: %v", err)
	}
	if got.Intent != IntentMissed || got.Task != "morning testing" {
		t.Errorf("hasil = %+v", got)
	}
}
