package calendar

import (
	"testing"
	"time"
)

func TestUpcoming(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	lead := 15 * time.Minute

	events := []Event{
		{ID: "lewat", Start: now.Add(-2 * time.Hour), End: now.Add(-1 * time.Hour)},
		{ID: "sedang", Start: now.Add(-10 * time.Minute), End: now.Add(20 * time.Minute)},
		{ID: "sebentar", Start: now.Add(10 * time.Minute), End: now.Add(40 * time.Minute)},
		{ID: "jauh", Start: now.Add(3 * time.Hour), End: now.Add(4 * time.Hour)},
		{ID: "tepat", Start: now.Add(lead), End: now.Add(lead + time.Hour)},
	}

	got := Upcoming(events, now, lead)

	want := map[string]bool{"sedang": true, "sebentar": true, "tepat": true}
	if len(got) != len(want) {
		t.Fatalf("dapat %d event, ingin %d", len(got), len(want))
	}
	for _, e := range got {
		if !want[e.ID] {
			t.Errorf("event %q seharusnya tidak muncul", e.ID)
		}
	}
}

func TestUpcomingEmpty(t *testing.T) {
	now := time.Now()
	if got := Upcoming(nil, now, DefaultLeadTime); len(got) != 0 {
		t.Errorf("tanpa event harus kosong, dapat %d", len(got))
	}
}
