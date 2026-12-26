package memory

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS task_log (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    title        TEXT    NOT NULL,
    due_at       INTEGER NOT NULL,
    status       TEXT    NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','done','missed','excused')),
    completed_at INTEGER,
    created_at   INTEGER NOT NULL DEFAULT (strftime('%s','now'))
);
CREATE INDEX IF NOT EXISTS idx_task_due ON task_log(due_at, status);

CREATE TABLE IF NOT EXISTS excuse_log (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id     INTEGER NOT NULL REFERENCES task_log(id) ON DELETE CASCADE,
    reason_text TEXT    NOT NULL,
    valid       INTEGER NOT NULL CHECK (valid IN (0,1)),
    reason_type TEXT    NOT NULL CHECK (reason_type IN ('excused','invalid')),
    response    TEXT,
    created_at  INTEGER NOT NULL DEFAULT (strftime('%s','now'))
);
CREATE INDEX IF NOT EXISTS idx_excuse_task ON excuse_log(task_id);

CREATE TABLE IF NOT EXISTS streak (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    current    INTEGER NOT NULL DEFAULT 0,
    best       INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT (strftime('%s','now'))
);
INSERT OR IGNORE INTO streak (id) VALUES (1);
`

// Open membuka (atau membuat) database SQLite dan menerapkan skema.
func Open(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)",
		path,
	)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite satu penulis; satu koneksi juga menghemat memori.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return db, nil
}