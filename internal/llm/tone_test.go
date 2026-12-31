package llm

import "testing"

func TestParseToneDefaultsAndValues(t *testing.T) {
	got, err := parseUnderstanding(`{"action":"chat","reply":"Hm.","tone":"rude"}`, 0)
	if err != nil || got.Tone != "rude" {
		t.Errorf("tone rude harus diterima, dapat %q err=%v", got.Tone, err)
	}
	got, _ = parseUnderstanding(`{"action":"chat","reply":"Hm.","tone":"aneh"}`, 0)
	if got.Tone != "neutral" {
		t.Errorf("tone tak dikenal harus neutral, dapat %q", got.Tone)
	}
	got, _ = parseUnderstanding(`{"action":"chat","reply":"Hm."}`, 0)
	if got.Tone != "neutral" {
		t.Errorf("tanpa tone harus neutral, dapat %q", got.Tone)
	}
}
