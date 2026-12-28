package memory

import (
	"database/sql"
	"fmt"
	"time"
)

const chatSchema = `CREATE TABLE IF NOT EXISTS chat_log (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    role       TEXT    NOT NULL CHECK (role IN ('user','capri')),
    text       TEXT    NOT NULL,
    created_at INTEGER NOT NULL
)`

// chatKeep adalah jumlah baris riwayat yang disimpan. Yang lebih lama dibuang.
const chatKeep = 1000

// ChatLine adalah satu baris percakapan. Role: "user" atau "capri".
type ChatLine struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

func ensureChat(db *sql.DB) error {
	if _, err := db.Exec(chatSchema); err != nil {
		return fmt.Errorf("chat table: %w", err)
	}
	return nil
}

// AppendChat menyimpan satu baris dan membuang yang paling lama jika sudah melebihi chatKeep.
func AppendChat(db *sql.DB, role, text string) error {
	if err := ensureChat(db); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT INTO chat_log (role, text, created_at) VALUES (?, ?, ?)`,
		role, text, time.Now().Unix()); err != nil {
		return fmt.Errorf("append chat: %w", err)
	}
	if _, err := db.Exec(`DELETE FROM chat_log WHERE id <= (SELECT MAX(id) FROM chat_log) - ?`,
		chatKeep); err != nil {
		return fmt.Errorf("prune chat: %w", err)
	}
	return nil
}

// RecentChat mengembalikan n baris terakhir, urutan dari yang paling lama ke yang terbaru.
func RecentChat(db *sql.DB, n int) ([]ChatLine, error) {
	if err := ensureChat(db); err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT role, text FROM chat_log ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		return nil, fmt.Errorf("recent chat: %w", err)
	}
	defer rows.Close()

	out := make([]ChatLine, 0, n)
	for rows.Next() {
		var l ChatLine
		if err := rows.Scan(&l.Role, &l.Text); err != nil {
			return nil, fmt.Errorf("scan chat: %w", err)
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}
