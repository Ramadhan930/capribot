package memory

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const personaSchema = `CREATE TABLE IF NOT EXISTS persona_state (
    id          INTEGER PRIMARY KEY CHECK (id = 1),
    mood        TEXT    NOT NULL,
    streak      INTEGER NOT NULL DEFAULT 0,
    missed      INTEGER NOT NULL DEFAULT 0,
    last_change INTEGER NOT NULL
)`

// PersonaRow adalah bentuk tersimpan dari state persona.
// Memakai tipe dasar supaya paket memory tidak bergantung pada paket persona.
type PersonaRow struct {
	Mood       string
	Streak     int
	Missed     int
	LastChange time.Time
}

func ensurePersonaTable(db *sql.DB) error {
	if _, err := db.Exec(personaSchema); err != nil {
		return fmt.Errorf("persona table: %w", err)
	}
	return nil
}

// SaveState menyimpan state persona dan memperbarui streak (saat ini dan terbaik)
// dalam satu transaksi.
func SaveState(db *sql.DB, s PersonaRow) error {
	if err := ensurePersonaTable(db); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
        INSERT INTO persona_state (id, mood, streak, missed, last_change)
        VALUES (1, ?, ?, ?, ?)
        ON CONFLICT(id) DO UPDATE SET
            mood = excluded.mood,
            streak = excluded.streak,
            missed = excluded.missed,
            last_change = excluded.last_change`,
		s.Mood, s.Streak, s.Missed, s.LastChange.Unix(),
	)
	if err != nil {
		return fmt.Errorf("save persona: %w", err)
	}

	_, err = tx.Exec(`
        UPDATE streak
        SET current = ?, best = MAX(best, ?), updated_at = strftime('%s','now')
        WHERE id = 1`,
		s.Streak, s.Streak,
	)
	if err != nil {
		return fmt.Errorf("save streak: %w", err)
	}
	return tx.Commit()
}

// LoadState memuat state persona. ok bernilai false jika belum pernah disimpan.
func LoadState(db *sql.DB) (row PersonaRow, ok bool, err error) {
	if err := ensurePersonaTable(db); err != nil {
		return PersonaRow{}, false, err
	}
	var lastChange int64
	err = db.QueryRow(
		`SELECT mood, streak, missed, last_change FROM persona_state WHERE id = 1`,
	).Scan(&row.Mood, &row.Streak, &row.Missed, &lastChange)
	if errors.Is(err, sql.ErrNoRows) {
		return PersonaRow{}, false, nil
	}
	if err != nil {
		return PersonaRow{}, false, fmt.Errorf("load persona: %w", err)
	}
	row.LastChange = time.Unix(lastChange, 0)
	return row, true, nil
}
