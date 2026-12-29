package main

import (
	"strings"
	"testing"
	"time"

	"capri-test/internal/llm"
)

func TestSanitizeLeadStripsDigitsAndLongText(t *testing.T) {
	if got := sanitizeLead("You have 3 things today"); got != "Here's what I've got." {
		t.Errorf("kalimat berangka harus diganti, dapat %q", got)
	}
	if got := sanitizeLead("  Looks  like a busy  day, choom.  "); got != "Looks like a busy day, choom." {
		t.Errorf("spasi harus dirapikan, dapat %q", got)
	}
	if got := sanitizeLead(strings.Repeat("a ", 100)); got != "Here's what I've got." {
		t.Error("kalimat terlalu panjang harus diganti")
	}
}

func TestRenderListFromData(t *testing.T) {
	base := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	got := renderList([]candidate{
		{title: "Standup", start: base, end: base.Add(time.Hour), source: "Google"},
		{title: "Tes", start: base.Add(2 * time.Hour), end: base.Add(3 * time.Hour), source: "local"},
	})
	if !strings.Contains(got, "Standup") || !strings.Contains(got, "[local]") {
		t.Errorf("daftar tidak sesuai data: %q", got)
	}
	if renderList(nil) != "Nothing scheduled." {
		t.Error("daftar kosong harus berbunyi tidak ada jadwal")
	}
}

func TestParseRangeDefaultsAndCap(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

	from, to := parseRange(llm.TalkResult{}, now)
	if from.Day() != 28 || to.Sub(from) != 24*time.Hour {
		t.Errorf("default harus hari ini, dapat %v..%v", from, to)
	}

	_, to = parseRange(llm.TalkResult{From: "2026-12-28T00:00:00Z", To: "2030-01-01T00:00:00Z"}, now)
	if to.Sub(time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)) > maxRangeDays*24*time.Hour {
		t.Error("rentang harus dibatasi maxRangeDays")
	}
}
