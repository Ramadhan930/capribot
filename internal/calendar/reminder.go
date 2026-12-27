package calendar

import "time"

// Tracker memastikan setiap kemunculan event hanya diingatkan sekali.
// Kunci memakai ID dan waktu mulai, sehingga instance berulang dihitung terpisah.
// Tracker tidak aman dipakai dari banyak goroutine sekaligus.
type Tracker struct {
	notified map[string]time.Time // kunci -> waktu selesai, dipakai untuk pembersihan
}

// NewTracker membuat tracker kosong.
func NewTracker() *Tracker {
	return &Tracker{notified: make(map[string]time.Time)}
}

// Due mengembalikan event yang perlu diingatkan pada waktu now, lalu menandainya.
func (t *Tracker) Due(events []Event, now time.Time, lead time.Duration) []Event {
	t.prune(now)
	var out []Event
	for _, e := range Upcoming(events, now, lead) {
		key := e.ID + "|" + e.Start.UTC().Format(time.RFC3339)
		if _, seen := t.notified[key]; seen {
			continue
		}
		t.notified[key] = e.End
		out = append(out, e)
	}
	return out
}

// prune membuang catatan event yang sudah selesai agar memori tetap kecil.
func (t *Tracker) prune(now time.Time) {
	for k, end := range t.notified {
		if now.After(end) {
			delete(t.notified, k)
		}
	}
}
