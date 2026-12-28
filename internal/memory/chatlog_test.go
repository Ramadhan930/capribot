package memory

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestChatLogRecentAndPrune(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for i := 0; i < chatKeep+5; i++ {
		if err := AppendChat(db, "user", fmt.Sprintf("m%d", i)); err != nil {
			t.Fatal(err)
		}
	}

	got, err := RecentChat(db, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		fmt.Sprintf("m%d", chatKeep+2),
		fmt.Sprintf("m%d", chatKeep+3),
		fmt.Sprintf("m%d", chatKeep+4),
	}
	if len(got) != 3 {
		t.Fatalf("dapat %d baris, ingin 3", len(got))
	}
	for i := range want {
		if got[i].Text != want[i] {
			t.Errorf("baris %d = %q, ingin %q", i, got[i].Text, want[i])
		}
	}

	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM chat_log`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != chatKeep {
		t.Errorf("jumlah baris = %d, ingin %d", n, chatKeep)
	}
}
