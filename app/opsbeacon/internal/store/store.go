package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver: no CGO, static binaries work
)

type Check struct {
	ID         int64     `json:"id"`
	MonitorID  string    `json:"monitor_id"`
	CheckedAt  time.Time `json:"checked_at"`
	Up         bool      `json:"up"`
	StatusCode int       `json:"status_code"`
	LatencyMS  int64     `json:"latency_ms"`
	Error      string    `json:"error,omitempty"`
}

type Stats struct {
	Total      int64   `json:"total_checks"`
	Successful int64   `json:"successful_checks"`
	AvgLatency float64 `json:"average_latency_ms"`
}

type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS checks (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	monitor_id  TEXT    NOT NULL,
	checked_at  INTEGER NOT NULL,
	is_up       INTEGER NOT NULL CHECK (is_up IN (0, 1)),
	status_code INTEGER NOT NULL DEFAULT 0,
	latency_ms  INTEGER NOT NULL DEFAULT 0,
	error       TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_checks_monitor_id_id ON checks(monitor_id, id DESC);`

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite has one writer; serialise access instead of fighting locks
	for _, stmt := range []string{`PRAGMA journal_mode=WAL`, `PRAGMA busy_timeout=5000`, schema} {
		if _, err := db.Exec(stmt); err != nil {
			db.Close()
			return nil, fmt.Errorf("initialise SQLite: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error                   { return s.db.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) Insert(ctx context.Context, c Check) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO checks
		(monitor_id, checked_at, is_up, status_code, latency_ms, error) VALUES (?, ?, ?, ?, ?, ?)`,
		c.MonitorID, c.CheckedAt.UTC().UnixNano(), c.Up, c.StatusCode, c.LatencyMS, c.Error)
	return err
}

func (s *Store) Latest(ctx context.Context) (map[string]Check, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.monitor_id, c.checked_at, c.is_up,
		c.status_code, c.latency_ms, c.error
		FROM checks c JOIN (SELECT MAX(id) AS id FROM checks GROUP BY monitor_id) l ON l.id = c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]Check)
	for rows.Next() {
		c, err := scanCheck(rows)
		if err != nil {
			return nil, err
		}
		out[c.MonitorID] = c
	}
	return out, rows.Err()
}

func (s *Store) StatsSince(ctx context.Context, monitorID string, since time.Time) (Stats, error) {
	var st Stats
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(is_up), 0),
		COALESCE(AVG(CASE WHEN is_up = 1 THEN latency_ms END), 0)
		FROM checks WHERE monitor_id = ? AND checked_at >= ?`,
		monitorID, since.UTC().UnixNano()).Scan(&st.Total, &st.Successful, &st.AvgLatency)
	return st, err
}

// Prune deletes history older than the cutoff so the database does not grow forever.
func (s *Store) Prune(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM checks WHERE checked_at < ?`, before.UTC().UnixNano())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func scanCheck(rows *sql.Rows) (Check, error) {
	var c Check
	var checkedAt int64
	if err := rows.Scan(&c.ID, &c.MonitorID, &checkedAt, &c.Up, &c.StatusCode, &c.LatencyMS, &c.Error); err != nil {
		return Check{}, err
	}
	c.CheckedAt = time.Unix(0, checkedAt).UTC()
	return c, nil
}
