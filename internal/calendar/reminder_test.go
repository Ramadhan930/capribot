package calendar

import (
	"testing"
	"time"
)

var base = time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

func TestTrackerRemindsOnce(t *testing.T) {
	tr := NewTracker()
	events := []Event{
		{ID: "a", Title: "Rapat", Start: base.Add(10 * time.Minute), End: base.Add(time.Hour)},
	}
	if got := tr.Due(events, base, 15*time.Minute); len(got) != 1 {
		t.Fatalf("pertama kali harus ada 1 pengingat, dapat %d", len(got))
	}
	if got := tr.Due(events, base.Add(time.Minute), 15*time.Minute); len(got) != 0 {
		t.Errorf("pengingat kedua tidak boleh muncul, dapat %d", len(got))
	}
}

func TestTrackerRecurringInstancesAreSeparate(t *testing.T) {
	tr := NewTracker()
	day1 := Event{ID: "standup", Title: "Standup", Start: base.Add(10 * time.Minute), End: base.Add(20 * time.Minute)}
	day2 := Event{ID: "standup", Title: "Standup", Start: base.Add(24*time.Hour + 10*time.Minute), End: base.Add(24*time.Hour + 20*time.Minute)}

	if got := tr.Due([]Event{day1}, base, 15*time.Minute); len(got) != 1 {
		t.Fatalf("instance pertama harus diingatkan, dapat %d", len(got))
	}
	if got := tr.Due([]Event{day2}, base.Add(24*time.Hour), 15*time.Minute); len(got) != 1 {
		t.Errorf("instance berikutnya harus diingatkan, dapat %d", len(got))
	}
}

func TestTrackerMissedAskedOnce(t *testing.T) {
	tr := NewTracker()
	events := []Event{{ID: "c", Title: "Olahraga", Start: base.Add(5 * time.Minute), End: base.Add(30 * time.Minute)}}
	tr.Due(events, base, 15*time.Minute)

	if got := tr.Missed(base.Add(10 * time.Minute)); len(got) != 0 {
		t.Fatalf("event yang belum selesai tidak boleh ditanyakan, dapat %d", len(got))
	}
	if got := tr.Missed(base.Add(31 * time.Minute)); len(got) != 1 {
		t.Fatalf("event selesai harus ditanyakan sekali, dapat %d", len(got))
	}
	if got := tr.Missed(base.Add(40 * time.Minute)); len(got) != 0 {
		t.Errorf("event yang sama tidak boleh ditanyakan dua kali, dapat %d", len(got))
	}
}

func TestTrackerAnsweredBeforeTimeoutIsNotExpired(t *testing.T) {
	tr := NewTracker()
	ev := Event{ID: "d", Title: "Rapat", Start: base.Add(5 * time.Minute), End: base.Add(30 * time.Minute)}
	key := Key(ev)
	tr.Due([]Event{ev}, base, 15*time.Minute)

	asked := base.Add(31 * time.Minute)
	tr.Missed(asked)
	if s := tr.Status(key); s != StatusPending {
		t.Fatalf("status = %s, ingin pending", s)
	}

	tr.MarkAnswered(key)
	if s := tr.Status(key); s != StatusAnswered {
		t.Fatalf("status = %s, ingin answered", s)
	}
	if got := tr.Expire(asked.Add(time.Hour), 10*time.Minute); len(got) != 0 {
		t.Errorf("pertanyaan yang sudah dijawab tidak boleh expired, dapat %d", len(got))
	}
}

func TestTrackerExpiresWithoutAnswerOnce(t *testing.T) {
	tr := NewTracker()
	ev := Event{ID: "e", Title: "Meeting", Start: base.Add(5 * time.Minute), End: base.Add(30 * time.Minute)}
	key := Key(ev)
	tr.Due([]Event{ev}, base, 15*time.Minute)

	asked := base.Add(31 * time.Minute)
	tr.Missed(asked)

	if got := tr.Expire(asked.Add(9*time.Minute), 10*time.Minute); len(got) != 0 {
		t.Fatalf("sebelum 10 menit tidak boleh expired, dapat %d", len(got))
	}
	if got := tr.Expire(asked.Add(10*time.Minute), 10*time.Minute); len(got) != 1 {
		t.Fatalf("tepat 10 menit harus expired, dapat %d", len(got))
	}
	if got := tr.Expire(asked.Add(11*time.Minute), 10*time.Minute); len(got) != 0 {
		t.Errorf("expired hanya boleh sekali, dapat %d", len(got))
	}
	if s := tr.Status(key); s != StatusExpired {
		t.Errorf("status = %s, ingin expired", s)
	}
}

func TestTrackerStatusUnknown(t *testing.T) {
	tr := NewTracker()
	if s := tr.Status("tidak-ada"); s != StatusUnknown {
		t.Errorf("status = %s, ingin unknown", s)
	}
}

func TestTrackerPrunesResolvedEvents(t *testing.T) {
	tr := NewTracker()
	ev := Event{ID: "f", Title: "Sebentar", Start: base.Add(5 * time.Minute), End: base.Add(30 * time.Minute)}
	tr.Due([]Event{ev}, base, 15*time.Minute)
	tr.Missed(base.Add(31 * time.Minute))
	tr.MarkAnswered(Key(ev))

	tr.Due(nil, base.Add(2*time.Hour), 15*time.Minute)
	if len(tr.notified) != 0 || len(tr.asked) != 0 || len(tr.resolved) != 0 {
		t.Errorf("catatan yang sudah selesai harus dibuang: notified=%d asked=%d resolved=%d",
			len(tr.notified), len(tr.asked), len(tr.resolved))
	}
}
