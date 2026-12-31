package memory

import (
	"database/sql"
	"fmt"
	"time"
)

// MissedTask adalah satu kejadian tugas terlewat beserta penilaian alasannya.
type MissedTask struct {
	Title      string
	Reason     string
	Valid      bool
	ReasonType string
	Response   string
	At         time.Time
}

// LogMissedTask mencatat tugas dan penilaiannya dalam satu transaksi.
func LogMissedTask(db *sql.DB, t MissedTask) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	status := "missed"
	if t.ReasonType == "excused" {
		status = "excused"
	}
	res, err := tx.Exec(
		`INSERT INTO task_log (title, due_at, status) VALUES (?, ?, ?)`,
		t.Title, t.At.Unix(), status,
	)
	if err != nil {
		return fmt.Errorf("insert task: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last id: %w", err)
	}

	valid := 0
	if t.Valid {
		valid = 1
	}
	_, err = tx.Exec(
		`INSERT INTO excuse_log (task_id, reason_text, valid, reason_type, response) VALUES (?, ?, ?, ?, ?)`,
		id, t.Reason, valid, t.ReasonType, t.Response,
	)
	if err != nil {
		return fmt.Errorf("insert excuse: %w", err)
	}
	return tx.Commit()
}

// LogDoneTask mencatat tugas yang selesai tepat waktu.
func LogDoneTask(db *sql.DB, title string, due, at time.Time) error {
	if _, err := db.Exec(`INSERT INTO task_log (title, due_at, status, completed_at) VALUES (?, ?, 'done', ?)`,
		title, due.Unix(), at.Unix()); err != nil {
		return fmt.Errorf("insert done: %w", err)
	}
	return nil
}

// IsDone melaporkan apakah kemunculan tugas ini sudah dicatat selesai.
func IsDone(db *sql.DB, title string, due time.Time) (bool, error) {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM task_log WHERE title = ? AND due_at = ? AND status = 'done'`,
		title, due.Unix()).Scan(&n); err != nil {
		return false, fmt.Errorf("cek done: %w", err)
	}
	return n > 0, nil
}
