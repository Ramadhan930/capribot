package calendar

import (
	"context"
	"fmt"
	"time"

	gcal "google.golang.org/api/calendar/v3"
)

// Create menambahkan satu event ke kalender utama dan mengembalikan ID event dari Google.
func Create(ctx context.Context, svc *gcal.Service, title string, start, end time.Time) (string, error) {
	ev := &gcal.Event{
		Summary: title,
		Start:   &gcal.EventDateTime{DateTime: start.Format(time.RFC3339)},
		End:     &gcal.EventDateTime{DateTime: end.Format(time.RFC3339)},
	}
	created, err := svc.Events.Insert("primary", ev).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("calendar: buat event: %w", err)
	}
	return created.Id, nil
}

// Delete menghapus satu event dari kalender utama.
func Delete(ctx context.Context, svc *gcal.Service, eventID string) error {
	if err := svc.Events.Delete("primary", eventID).Context(ctx).Do(); err != nil {
		return fmt.Errorf("calendar: hapus event: %w", err)
	}
	return nil
}

// Move memindahkan satu event ke waktu baru.
func Move(ctx context.Context, svc *gcal.Service, eventID string, start, end time.Time) error {
	patch := &gcal.Event{
		Start: &gcal.EventDateTime{DateTime: start.Format(time.RFC3339)},
		End:   &gcal.EventDateTime{DateTime: end.Format(time.RFC3339)},
	}
	if _, err := svc.Events.Patch("primary", eventID, patch).Context(ctx).Do(); err != nil {
		return fmt.Errorf("calendar: pindahkan event: %w", err)
	}
	return nil
}
