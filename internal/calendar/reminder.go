package calendar

import (
	"sync"
	"time"
)

// Status pertanyaan untuk satu kemunculan event.
const (
	StatusUnknown  = "unknown"  // tidak pernah ditanyakan
	StatusPending  = "pending"  // ditanyakan, belum dijawab
	StatusAnswered = "answered" // sudah dijawab user
	StatusExpired  = "expired"  // batas waktu lewat tanpa jawaban
)

// pruneAfter menjaga catatan tetap ada sebentar setelah event selesai,
// supaya jawaban yang terlambat masih dikenali.
const pruneAfter = time.Hour

// Tracker menyimpan pengingat dan pertanyaan per kemunculan event.
// Aman dipakai dari banyak goroutine.
type Tracker struct {
	mu       sync.Mutex
	notified map[string]Event     // kunci -> event yang sudah diingatkan
	asked    map[string]time.Time // kunci -> waktu pertanyaan diajukan
	resolved map[string]string    // kunci -> StatusAnswered atau StatusExpired
}

// NewTracker membuat tracker kosong.
func NewTracker() *Tracker {
	return &Tracker{
		notified: make(map[string]Event),
		asked:    make(map[string]time.Time),
		resolved: make(map[string]string),
	}
}

// Key adalah identitas satu kemunculan event. Instance berulang punya waktu mulai berbeda,
// jadi kuncinya juga berbeda.
func Key(e Event) string {
	return e.ID + "|" + e.Start.UTC().Format(time.RFC3339)
}

// Due mengembalikan event yang perlu diingatkan pada waktu now, lalu menandainya.
func (t *Tracker) Due(events []Event, now time.Time, lead time.Duration) []Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune(now)
	var out []Event
	for _, e := range Upcoming(events, now, lead) {
		k := Key(e)
		if _, seen := t.notified[k]; seen {
			continue
		}
		t.notified[k] = e
		out = append(out, e)
	}
	return out
}

// Missed mengembalikan event yang sudah selesai, pernah diingatkan, dan belum ditanyakan.
// Setiap event hanya dikembalikan sekali, dan pertanyaannya mulai dihitung dari now.
func (t *Tracker) Missed(now time.Time) []Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune(now)
	var out []Event
	for k, e := range t.notified {
		if now.Before(e.End) {
			continue
		}
		if _, ok := t.asked[k]; ok {
			continue
		}
		t.asked[k] = now
		out = append(out, e)
	}
	return out
}

// Status mengembalikan status pertanyaan untuk kunci tersebut.
func (t *Tracker) Status(key string) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.asked[key]; !ok {
		return StatusUnknown
	}
	if s, ok := t.resolved[key]; ok {
		return s
	}
	return StatusPending
}

// MarkAnswered menandai pertanyaan sebagai sudah dijawab.
// Dipanggil setelah penilaian berhasil, bukan sebelumnya, supaya kegagalan LLM tidak membuang kesempatan menjawab.
func (t *Tracker) MarkAnswered(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.asked[key]; ok {
		t.resolved[key] = StatusAnswered
	}
}

// Expire mengembalikan pertanyaan yang sudah melewati timeout tanpa jawaban.
// Setiap pertanyaan hanya dikembalikan sekali.
func (t *Tracker) Expire(now time.Time, timeout time.Duration) []Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune(now)
	var out []Event
	for k, at := range t.asked {
		if _, done := t.resolved[k]; done {
			continue
		}
		if now.Sub(at) < timeout {
			continue
		}
		t.resolved[k] = StatusExpired
		if e, ok := t.notified[k]; ok {
			out = append(out, e)
		}
	}
	return out
}

// prune membuang catatan yang sudah selesai dan sudah terjawab atau kedaluwarsa.
// Pertanyaan yang masih pending tidak pernah dibuang.
func (t *Tracker) prune(now time.Time) {
	for k, e := range t.notified {
		if _, done := t.resolved[k]; !done {
			continue
		}
		if now.After(e.End.Add(pruneAfter)) {
			delete(t.notified, k)
			delete(t.asked, k)
			delete(t.resolved, k)
		}
	}
}
