package memory

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadDashboard(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	if err := LogMissedTask(db, MissedTask{
		Title: "Rapat", Reason: "males", Valid: false,
		ReasonType: "invalid", Response: "x", At: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := LogMissedTask(db, MissedTask{
		Title: "Olahraga", Reason: "sakit", Valid: true,
		ReasonType: "excused", Response: "y", At: now,
	}); err != nil {
		t.Fatal(err)
	}

	s, err := LoadDashboard(db, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.MissedWeek != 1 {
		t.Errorf("MissedWeek = %d, ingin 1 (yang excused tidak dihitung)", s.MissedWeek)
	}
	if len(s.Recent) != 2 {
		t.Fatalf("Recent berisi %d, ingin 2", len(s.Recent))
	}
	if s.Recent[0].Title != "Olahraga" {
		t.Errorf("tugas terbaru = %q, ingin Olahraga", s.Recent[0].Title)
	}
}
