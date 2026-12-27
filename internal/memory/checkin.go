package memory

import (
	"database/sql"
	"fmt"
)

const checkinSchema = `CREATE TABLE IF NOT EXISTS checkin_log (
    slot TEXT PRIMARY KEY,
    day  TEXT NOT NULL
)`

func ensureCheckinTable(db *sql.DB) error {
	if _, err := db.Exec(checkinSchema); err != nil {
		return fmt.Errorf("checkin table: %w", err)
	}
	return nil
}

// LoadCheckins mengembalikan hari terakhir tiap slot check-in, kunci berupa nama slot.
func LoadCheckins(db *sql.DB) (map[string]string, error) {
	if err := ensureCheckinTable(db); err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT slot, day FROM checkin_log`)
	if err != nil {
		return nil, fmt.Errorf("load checkin: %w", err)
	}
	defer rows.Close()

	out := make(map[string]string)
	for rows.Next() {
		var slot, day string
		if err := rows.Scan(&slot, &day); err != nil {
			return nil, fmt.Errorf("scan checkin: %w", err)
		}
		out[slot] = day
	}
	return out, rows.Err()
}

// MarkCheckin mencatat bahwa slot sudah dijalankan pada hari tersebut.
func MarkCheckin(db *sql.DB, slot, day string) error {
	if err := ensureCheckinTable(db); err != nil {
		return err
	}
	_, err := db.Exec(`
        INSERT INTO checkin_log (slot, day) VALUES (?, ?)
        ON CONFLICT(slot) DO UPDATE SET day = excluded.day`,
		slot, day)
	if err != nil {
		return fmt.Errorf("mark checkin: %w", err)
	}
	return nil
}
