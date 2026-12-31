package calendar

import "time"

// Event adalah bentuk internal dari satu item jadwal.
// Dibuat terpisah dari tipe Google supaya logika dan test tidak bergantung pada API.
type Event struct {
	ID     string
	Title  string
	Start  time.Time
	End    time.Time
	AllDay bool
}

// DefaultLeadTime adalah waktu pengingat sebelum jadwal dimulai.
const DefaultLeadTime = 15 * time.Minute

// Upcoming mengembalikan event yang perlu diingatkan pada waktu now.
//
// Event masuk jika:
//   - sedang berlangsung (Start <= now < End), atau
//   - akan mulai dalam rentang lead time (now < Start <= now+lead).
//
// Event yang sudah selesai dan event yang masih jauh di depan tidak dikembalikan.
func Upcoming(events []Event, now time.Time, lead time.Duration) []Event {
	horizon := now.Add(lead)
	var out []Event
	for _, e := range events {
		ongoing := !now.Before(e.Start) && now.Before(e.End)
		soon := e.Start.After(now) && !e.Start.After(horizon)
		if ongoing || soon {
			out = append(out, e)
		}
	}
	return out
}
