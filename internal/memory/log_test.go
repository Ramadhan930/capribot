package memory

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLogMissedTaskWritesBothTables(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "capri.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	err = LogMissedTask(db, MissedTask{
		Title: "Rapat", Reason: "Sakit", Valid: true,
		ReasonType: "excused", Response: "Get well soon.", At: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}

	var status string
	if err := db.QueryRow(`SELECT status FROM task_log`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "excused" {
		t.Errorf("status = %s, ingin excused", status)
	}

	var n int
	db.QueryRow(`SELECT COUNT(*) FROM excuse_log`).Scan(&n)
	if n != 1 {
		t.Errorf("excuse_log berisi %d baris, ingin 1", n)
	}
}
