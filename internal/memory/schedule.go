package memory

import (
	"database/sql"
	"fmt"
	"time"
)

const scheduleSchema = `CREATE TABLE IF NOT EXISTS schedule (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    title      TEXT    NOT NULL,
    start_at   INTEGER NOT NULL,
    end_at     INTEGER NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s','now'))
)`

// ScheduleItem adalah jadwal yang dibuat lewat chat, disimpan lokal tanpa Google Calendar.
type ScheduleItem struct {
	ID    int64
	Title string
	Start time.Time
	End   time.Time
}

func ensureSchedule(db *sql.DB) error {
	if _, err := db.Exec(scheduleSchema); err != nil {
		return fmt.Errorf("schedule table: %w", err)
	}
	return nil
}

// AddSchedule menyimpan satu jadwal dan mengembalikan ID-nya.
func AddSchedule(db *sql.DB, title string, start, end time.Time) (int64, error) {
	if err := ensureSchedule(db); err != nil {
		return 0, err
	}
	res, err := db.Exec(`INSERT INTO schedule (title, start_at, end_at) VALUES (?, ?, ?)`,
		title, start.Unix(), end.Unix())
	if err != nil {
		return 0, fmt.Errorf("add schedule: %w", err)
	}
	return res.LastInsertId()
}

// UpcomingSchedule mengembalikan jadwal yang belum selesai dan dimulai sebelum to.
func UpcomingSchedule(db *sql.DB, now, to time.Time) ([]ScheduleItem, error) {
	if err := ensureSchedule(db); err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, title, start_at, end_at FROM schedule
        WHERE end_at >= ? AND start_at <= ? ORDER BY start_at`, now.Unix(), to.Unix())
	if err != nil {
		return nil, fmt.Errorf("upcoming schedule: %w", err)
	}
	defer rows.Close()

	out := make([]ScheduleItem, 0)
	for rows.Next() {
		var it ScheduleItem
		var s, e int64
		if err := rows.Scan(&it.ID, &it.Title, &s, &e); err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}
		it.Start = time.Unix(s, 0)
		it.End = time.Unix(e, 0)
		out = append(out, it)
	}
	return out, rows.Err()
}

// DeleteSchedule menghapus satu jadwal lokal.
func DeleteSchedule(db *sql.DB, id int64) error {
	if err := ensureSchedule(db); err != nil {
		return err
	}
	res, err := db.Exec(`DELETE FROM schedule WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete schedule: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("jadwal %d tidak ditemukan", id)
	}
	return nil
}

// UpdateSchedule mengubah waktu satu jadwal lokal.
func UpdateSchedule(db *sql.DB, id int64, start, end time.Time) error {
	if err := ensureSchedule(db); err != nil {
		return err
	}
	res, err := db.Exec(`UPDATE schedule SET start_at = ?, end_at = ? WHERE id = ?`,
		start.Unix(), end.Unix(), id)
	if err != nil {
		return fmt.Errorf("update schedule: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("jadwal %d tidak ditemukan", id)
	}
	return nil
}
