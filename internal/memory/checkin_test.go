package memory

import (
	"path/filepath"
	"testing"
)

func TestCheckinRoundTrip(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := MarkCheckin(db, "morning", "2026-12-27"); err != nil {
		t.Fatal(err)
	}
	if err := MarkCheckin(db, "morning", "2026-12-28"); err != nil {
		t.Fatal(err)
	}

	got, err := LoadCheckins(db)
	if err != nil {
		t.Fatal(err)
	}
	if got["morning"] != "2026-12-28" {
		t.Errorf("morning = %q, want 2026-12-28", got["morning"])
	}
	if _, ok := got["evening"]; ok {
		t.Error("evening seharusnya belum tercatat")
	}
}
