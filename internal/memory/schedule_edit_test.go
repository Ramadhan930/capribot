package memory

import (
	"path/filepath"
	"testing"
	"time"
)

func TestScheduleDeleteAndUpdate(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	id, err := AddSchedule(db, "Rapat", now.Add(time.Hour), now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := UpdateSchedule(db, id, now.Add(3*time.Hour), now.Add(4*time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, _ := UpcomingSchedule(db, now, now.Add(48*time.Hour))
	if len(got) != 1 || got[0].Start.Before(now.Add(2*time.Hour)) {
		t.Fatalf("update tidak tersimpan: %+v", got)
	}
	if err := DeleteSchedule(db, id); err != nil {
		t.Fatal(err)
	}
	if err := DeleteSchedule(db, id); err == nil {
		t.Error("menghapus dua kali seharusnya error")
	}
}
