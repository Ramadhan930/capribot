package memory

import (
	"database/sql"
	"fmt"
	"time"
)

// RecentTask adalah satu tugas terbaru untuk ditampilkan di dashboard.
type RecentTask struct {
	Title  string `json:"title"`
	Status string `json:"status"`
}

// DashboardStats adalah ringkasan yang dibaca dari database.
type DashboardStats struct {
	Streak     int
	Best       int
	MissedWeek int
	Recent     []RecentTask
}

// LoadDashboard membaca streak, jumlah tugas terlewat dalam 7 hari terakhir,
// dan 5 tugas terbaru.
func LoadDashboard(db *sql.DB, now time.Time) (DashboardStats, error) {
	s := DashboardStats{Recent: make([]RecentTask, 0)}

	if err := db.QueryRow(`SELECT current, best FROM streak WHERE id = 1`).
		Scan(&s.Streak, &s.Best); err != nil {
		return s, fmt.Errorf("dashboard streak: %w", err)
	}

	since := now.AddDate(0, 0, -7).Unix()
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM task_log WHERE status = 'missed' AND due_at >= ?`, since,
	).Scan(&s.MissedWeek); err != nil {
		return s, fmt.Errorf("dashboard missed: %w", err)
	}

	rows, err := db.Query(`SELECT title, status FROM task_log ORDER BY id DESC LIMIT 5`)
	if err != nil {
		return s, fmt.Errorf("dashboard recent: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var t RecentTask
		if err := rows.Scan(&t.Title, &t.Status); err != nil {
			return s, fmt.Errorf("scan recent: %w", err)
		}
		s.Recent = append(s.Recent, t)
	}
	return s, rows.Err()
}
