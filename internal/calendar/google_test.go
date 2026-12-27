package calendar

import (
	"testing"
	"time"

	gcal "google.golang.org/api/calendar/v3"
)

var wib = time.FixedZone("WIB", 7*3600)

func TestFromGoogleTimed(t *testing.T) {
	item := &gcal.Event{
		Id: "1", Summary: "Rapat", Status: "confirmed",
		Start: &gcal.EventDateTime{DateTime: "2026-12-26T09:00:00+07:00"},
		End:   &gcal.EventDateTime{DateTime: "2026-12-26T10:00:00+07:00"},
	}
	e, ok := FromGoogle(item, wib)
	if !ok {
		t.Fatal("event berwaktu harus diterima")
	}
	if e.Title != "Rapat" {
		t.Errorf("judul = %q", e.Title)
	}
	if !e.Start.Equal(time.Date(2026, 12, 26, 9, 0, 0, 0, wib)) {
		t.Errorf("start = %v", e.Start)
	}
	if e.End.Sub(e.Start) != time.Hour {
		t.Errorf("durasi = %v, ingin 1 jam", e.End.Sub(e.Start))
	}
}

func TestFromGoogleAllDay(t *testing.T) {
	item := &gcal.Event{
		Id: "2", Summary: "Libur", Status: "confirmed",
		Start: &gcal.EventDateTime{Date: "2026-12-26"},
		End:   &gcal.EventDateTime{Date: "2026-12-27"},
	}
	e, ok := FromGoogle(item, wib)
	if !ok {
		t.Fatal("event seharian harus diterima")
	}
	if !e.Start.Equal(time.Date(2026, 12, 26, 0, 0, 0, 0, wib)) {
		t.Errorf("start = %v", e.Start)
	}
}

func TestFromGoogleSkipsCancelled(t *testing.T) {
	item := &gcal.Event{
		Id: "3", Status: "cancelled",
		Start: &gcal.EventDateTime{DateTime: "2026-12-26T09:00:00+07:00"},
		End:   &gcal.EventDateTime{DateTime: "2026-12-26T10:00:00+07:00"},
	}
	if _, ok := FromGoogle(item, wib); ok {
		t.Error("event yang dibatalkan harus dilewati")
	}
}

func TestFromGoogleSkipsMissingStart(t *testing.T) {
	item := &gcal.Event{Id: "4", Status: "confirmed", End: &gcal.EventDateTime{Date: "2026-12-27"}}
	if _, ok := FromGoogle(item, wib); ok {
		t.Error("event tanpa start harus dilewati")
	}
}

func TestFromGoogleDefaultTitle(t *testing.T) {
	item := &gcal.Event{
		Id: "5", Status: "confirmed",
		Start: &gcal.EventDateTime{DateTime: "2026-12-26T09:00:00+07:00"},
		End:   &gcal.EventDateTime{DateTime: "2026-12-26T10:00:00+07:00"},
	}
	e, ok := FromGoogle(item, wib)
	if !ok || e.Title != "(tanpa judul)" {
		t.Errorf("judul kosong harus diberi default, dapat %q ok=%v", e.Title, ok)
	}
}
