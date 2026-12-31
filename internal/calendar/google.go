package calendar

import (
	"context"
	"fmt"
	"time"

	gcal "google.golang.org/api/calendar/v3"
)

const dateLayout = "2006-01-02"

// FromGoogle mengubah event Google menjadi Event internal. ok false berarti event dilewati:
// dibatalkan, atau waktunya tidak bisa dibaca.
func FromGoogle(item *gcal.Event, loc *time.Location) (Event, bool) {
	if item == nil || item.Status == "cancelled" {
		return Event{}, false
	}
	start, ok1 := parseWhen(item.Start, loc)
	end, ok2 := parseWhen(item.End, loc)
	if !ok1 || !ok2 {
		return Event{}, false
	}
	title := item.Summary
	if title == "" {
		title = "(tanpa judul)"
	}
	return Event{ID: item.Id, Title: title, Start: start, End: end, AllDay: item.Start.DateTime == ""}, true
}

func parseWhen(d *gcal.EventDateTime, loc *time.Location) (time.Time, bool) {
	if d == nil {
		return time.Time{}, false
	}
	if d.DateTime != "" {
		t, err := time.Parse(time.RFC3339, d.DateTime)
		if err != nil {
			return time.Time{}, false
		}
		return t, true
	}
	if d.Date != "" {
		t, err := time.ParseInLocation(dateLayout, d.Date, loc)
		if err != nil {
			return time.Time{}, false
		}
		return t, true
	}
	return time.Time{}, false
}

// FetchEvents mengambil event dari kalender utama dalam rentang [from, to].
// Event berulang sudah dibentangkan oleh Google karena SingleEvents(true).
func FetchEvents(ctx context.Context, svc *gcal.Service, from, to time.Time) ([]Event, error) {
	res, err := svc.Events.List("primary").
		Context(ctx).
		TimeMin(from.Format(time.RFC3339)).
		TimeMax(to.Format(time.RFC3339)).
		SingleEvents(true).
		OrderBy("startTime").
		MaxResults(50).
		Do()
	if err != nil {
		return nil, fmt.Errorf("calendar: ambil event: %w", err)
	}
	loc := from.Location()
	out := make([]Event, 0, len(res.Items))
	for _, it := range res.Items {
		if e, ok := FromGoogle(it, loc); ok {
			out = append(out, e)
		}
	}
	return out, nil
}
