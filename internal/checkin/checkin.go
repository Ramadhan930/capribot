package checkin

import (
	"fmt"
	"time"

	"capri-test/internal/calendar"
)

// Slot adalah satu waktu check-in dalam sehari.
type Slot string

const (
	Morning Slot = "morning"
	Evening Slot = "evening"
)

// DayLayout dipakai untuk mencatat hari terakhir check-in.
const DayLayout = "2006-01-02"

// windows adalah jam lokal [from, to) saat check-in boleh berjalan.
var windows = []struct {
	slot     Slot
	from, to int
}{
	{Morning, 7, 10},
	{Evening, 20, 22},
}

// Due mengembalikan slot yang berlaku pada now dan belum dijalankan hari ini.
// done berisi hari terakhir tiap slot dalam format DayLayout.
func Due(now time.Time, done map[Slot]string) (Slot, bool) {
	today := now.Format(DayLayout)
	for _, w := range windows {
		if now.Hour() < w.from || now.Hour() >= w.to {
			continue
		}
		if done[w.slot] == today {
			continue
		}
		return w.slot, true
	}
	return "", false
}

// Message membuat teks check-in dari jadwal tanpa memanggil LLM.
// Pagi merangkum jadwal hari ini, malam merangkum jadwal besok.
func Message(s Slot, events []calendar.Event, now time.Time) string {
	target := now
	greeting := "Good morning."
	label := "today"
	if s == Evening {
		target = now.AddDate(0, 0, 1)
		greeting = "Good evening."
		label = "tomorrow"
	}
	day := target.Format(DayLayout)

	var mine []calendar.Event
	for _, e := range events {
		start := e.Start.In(now.Location())
		if start.Format(DayLayout) != day {
			continue
		}
		if s == Morning && e.End.Before(now) {
			continue
		}
		mine = append(mine, e)
	}
	if len(mine) == 0 {
		return fmt.Sprintf("%s Nothing on your calendar %s.", greeting, label)
	}

	first := mine[0]
	for _, e := range mine[1:] {
		if e.Start.Before(first.Start) {
			first = e
		}
	}
	noun := "events"
	if len(mine) == 1 {
		noun = "event"
	}
	return fmt.Sprintf("%s You have %d %s %s. First up: \"%s\" at %s.",
		greeting, len(mine), noun, label, first.Title,
		first.Start.In(now.Location()).Format("15:04"))
}
