package checkin

import (
	"testing"
	"time"

	"capri-test/internal/calendar"
)

var loc = time.FixedZone("WIB", 7*3600)

func at(h, m int) time.Time { return time.Date(2026, 12, 28, h, m, 0, 0, loc) }

func TestDueWindows(t *testing.T) {
	cases := []struct {
		now  time.Time
		want Slot
		ok   bool
	}{
		{at(6, 59), "", false},
		{at(7, 0), Morning, true},
		{at(9, 59), Morning, true},
		{at(10, 0), "", false},
		{at(20, 0), Evening, true},
		{at(21, 59), Evening, true},
		{at(22, 0), "", false},
	}
	for _, c := range cases {
		s, ok := Due(c.now, map[Slot]string{})
		if s != c.want || ok != c.ok {
			t.Errorf("%s: got (%q,%v), want (%q,%v)", c.now.Format("15:04"), s, ok, c.want, c.ok)
		}
	}
}

func TestDueSkipsDoneToday(t *testing.T) {
	done := map[Slot]string{Morning: at(7, 0).Format(DayLayout)}
	if _, ok := Due(at(8, 0), done); ok {
		t.Error("morning sudah dijalankan hari ini, tidak boleh berjalan lagi")
	}
	if _, ok := Due(at(20, 0), done); !ok {
		t.Error("evening belum dijalankan, harus berlaku")
	}
}

func TestDueYesterdayDoesNotBlockToday(t *testing.T) {
	done := map[Slot]string{Morning: at(7, 0).AddDate(0, 0, -1).Format(DayLayout)}
	if s, ok := Due(at(8, 0), done); !ok || s != Morning {
		t.Errorf("check-in kemarin tidak boleh memblokir hari ini, dapat (%q,%v)", s, ok)
	}
}

func TestMessageMorningEmpty(t *testing.T) {
	got := Message(Morning, nil, at(8, 0))
	want := "Good morning. Nothing on your calendar today."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMessageMorningFirstEvent(t *testing.T) {
	events := []calendar.Event{
		{ID: "2", Title: "Lunch", Start: at(12, 0), End: at(13, 0)},
		{ID: "1", Title: "Standup", Start: at(9, 0), End: at(9, 15)},
	}
	got := Message(Morning, events, at(8, 0))
	want := `Good morning. You have 2 events today. First up: "Standup" at 09:00.`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMessageMorningSkipsFinished(t *testing.T) {
	events := []calendar.Event{
		{ID: "0", Title: "Old", Start: at(6, 0), End: at(6, 30)},
	}
	got := Message(Morning, events, at(8, 0))
	want := "Good morning. Nothing on your calendar today."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMessageEveningUsesTomorrow(t *testing.T) {
	tomorrow := at(10, 0).AddDate(0, 0, 1)
	events := []calendar.Event{
		{ID: "3", Title: "Dentist", Start: tomorrow, End: tomorrow.Add(time.Hour)},
		{ID: "4", Title: "Today thing", Start: at(9, 0), End: at(10, 0)},
	}
	got := Message(Evening, events, at(20, 0))
	want := `Good evening. You have 1 event tomorrow. First up: "Dentist" at 10:00.`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
