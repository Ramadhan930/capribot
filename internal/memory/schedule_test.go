package memory

import (
	"path/filepath"
	"testing"
	"time"
)

func TestScheduleAddAndUpcoming(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	if _, err := AddSchedule(db, "Meeting", now.Add(time.Hour), now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := AddSchedule(db, "Lama", now.Add(-3*time.Hour), now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	got, err := UpcomingSchedule(db, now, now.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Title != "Meeting" {
		t.Fatalf("jadwal = %+v, ingin hanya Meeting", got)
	}
}
