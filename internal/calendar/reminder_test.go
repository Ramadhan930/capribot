package calendar

import (
	"testing"
	"time"
)

func TestTrackerRemindsOnce(t *testing.T) {
	tr := NewTracker()
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	events := []Event{
		{ID: "a", Title: "Rapat", Start: now.Add(10 * time.Minute), End: now.Add(time.Hour)},
	}

	if got := tr.Due(events, now, 15*time.Minute); len(got) != 1 {
		t.Fatalf("pertama kali harus ada 1 pengingat, dapat %d", len(got))
	}
	if got := tr.Due(events, now.Add(time.Minute), 15*time.Minute); len(got) != 0 {
		t.Errorf("pengingat kedua untuk event yang sama tidak boleh muncul, dapat %d", len(got))
	}
}

func TestTrackerRecurringInstancesAreSeparate(t *testing.T) {
	tr := NewTracker()
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	day1 := Event{ID: "standup", Title: "Standup", Start: now.Add(10 * time.Minute), End: now.Add(20 * time.Minute)}
	day2 := Event{ID: "standup", Title: "Standup", Start: now.Add(24*time.Hour + 10*time.Minute), End: now.Add(24*time.Hour + 20*time.Minute)}

	if got := tr.Due([]Event{day1}, now, 15*time.Minute); len(got) != 1 {
		t.Fatalf("instance pertama harus diingatkan, dapat %d", len(got))
	}
	// Instance besok dengan ID sama tetap harus diingatkan saat tiba waktunya.
	later := now.Add(24 * time.Hour)
	if got := tr.Due([]Event{day2}, later, 15*time.Minute); len(got) != 1 {
		t.Errorf("instance berulang berikutnya harus diingatkan, dapat %d", len(got))
	}
}

func TestTrackerPrunesEndedEvents(t *testing.T) {
	tr := NewTracker()
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	events := []Event{
		{ID: "b", Title: "Sebentar", Start: now.Add(5 * time.Minute), End: now.Add(30 * time.Minute)},
	}
	tr.Due(events, now, 15*time.Minute)
	if len(tr.notified) != 1 {
		t.Fatalf("harus ada 1 catatan, dapat %d", len(tr.notified))
	}

	tr.Due(nil, now.Add(2*time.Hour), 15*time.Minute)
	if len(tr.notified) != 0 {
		t.Errorf("catatan event yang sudah selesai harus dibuang, sisa %d", len(tr.notified))
	}
}
