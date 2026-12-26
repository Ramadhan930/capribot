package memory

import (
	"path/filepath"
	"testing"
)

func openTemp(t *testing.T) (string, func()) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "capri.db")
	return path, func() {}
}

func TestOpenCreatesTables(t *testing.T) {
	path, _ := openTemp(t)
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, table := range []string{"task_log", "excuse_log", "streak"} {
		var name string
		err := db.QueryRow(
			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %s tidak ditemukan: %v", table, err)
		}
	}
}

func TestStatusCheckRejectsInvalidValue(t *testing.T) {
	path, _ := openTemp(t)
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`INSERT INTO task_log (title, due_at, status) VALUES ('x', 0, 'bogus')`)
	if err == nil {
		t.Fatal("status tidak valid seharusnya ditolak oleh CHECK")
	}
}

func TestStreakHasSingleRowAcrossReopen(t *testing.T) {
	path, _ := openTemp(t)

	db1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	db1.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()

	var n int
	if err := db2.QueryRow(`SELECT COUNT(*) FROM streak`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("streak harus punya 1 baris, ditemukan %d", n)
	}
}