package main

import (
	"testing"
	"time"

	"capri-test/internal/calendar"
	"capri-test/internal/llm"
)

func TestOfflineCommandIsNotAwayMode(t *testing.T) {
	for _, s := range []string{"tambah jadwal pergi ke dokter besok jam 9", "hapus jadwal pulang kampung"} {
		if got := offlineRoute(s, nil).Intent; got == llm.IntentAwayOn || got == llm.IntentAwayOff {
			t.Errorf("%q dianggap %s", s, got)
		}
	}
}

func TestPendingQueueKeepsEveryTask(t *testing.T) {
	p := &pendingState{}
	p.set("a", "Rapat")
	p.set("b", "Olahraga")
	if _, task := p.get(); task != "Rapat" {
		t.Fatalf("pertama = %q", task)
	}
	p.done("a", "Rapat")
	if _, task := p.get(); task != "Olahraga" {
		t.Fatalf("berikutnya = %q", task)
	}
}

func TestDeletedAndAllDayEventsAreNotAsked(t *testing.T) {
	tr := calendar.NewTracker()
	now := time.Now()
	gone := calendar.Event{ID: "local-1", Title: "Dihapus", Start: now.Add(5 * time.Minute), End: now.Add(time.Hour)}
	allDay := calendar.Event{ID: "g", Title: "Libur", Start: now.Add(-time.Hour), End: now.Add(time.Hour), AllDay: true}
	tr.Due([]calendar.Event{gone, allDay}, now, calendar.DefaultLeadTime)
	tr.Reconcile([]calendar.Event{allDay}, now, func(string) bool { return true })
	if got := tr.Missed(now.Add(2 * time.Hour)); len(got) != 0 {
		t.Errorf("masih ditanya: %+v", got)
	}
}
