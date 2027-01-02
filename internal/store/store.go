// Package store keeps the days, the ticks and the logins in SQLite.
package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite" // database driver
)

// ErrNoDay means that a day has no temperature yet, so it isn't a row.
var ErrNoDay = errors.New("day has no temperature yet")

const schema = `
CREATE TABLE IF NOT EXISTS days (
	date    TEXT PRIMARY KEY,
	temp    REAL NOT NULL,
	done_at TEXT
) STRICT;
CREATE TABLE IF NOT EXISTS pictures (
	date TEXT PRIMARY KEY,
	name TEXT NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	expires_at INTEGER NOT NULL
) STRICT;`

// Day is one row of the blanket.
type Day struct {
	Date string
	Temp float64
	Done bool
	// Picture is the name of its picture (package pictures), or "".
	Picture string
}

// Store is the database.
type Store struct{ db *sql.DB }

// Open opens the database and creates its tables when they are missing.
func Open(ctx context.Context, path string) (*Store, error) {
	dsn := "file:" + (&url.URL{Path: path}).EscapedPath() +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if _, err := db.ExecContext(ctx, schema); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("create tables: %w", err)
	}

	return &Store{db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}

	return nil
}

// Ping tells whether the database answers.
func (s *Store) Ping(ctx context.Context) error {
	var n int

	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM days`).Scan(&n); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	return nil
}

// Days returns the days from start to end that have a temperature, oldest first.
func (s *Store) Days(ctx context.Context, start, end string) ([]Day, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT date, temp, done_at IS NOT NULL, coalesce(name, '') FROM days LEFT JOIN pictures USING (date)
			WHERE date BETWEEN ? AND ? ORDER BY date`, start, end)
	if err != nil {
		return nil, fmt.Errorf("read days: %w", err)
	}
	defer rows.Close()

	var days []Day

	for rows.Next() {
		var d Day
		if err := rows.Scan(&d.Date, &d.Temp, &d.Done, &d.Picture); err != nil {
			return nil, fmt.Errorf("read day: %w", err)
		}

		days = append(days, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read days: %w", err)
	}

	return days, nil
}

// SaveTemps stores temperatures. A ticked day keeps the temperature it was made
// with, also when the weather archive corrects it later.
func (s *Store) SaveTemps(ctx context.Context, temps map[string]float64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	for date, temp := range temps {
		if _, err := tx.ExecContext(ctx, `INSERT INTO days (date, temp) VALUES (?, ?)
			ON CONFLICT (date) DO UPDATE SET temp = excluded.temp WHERE done_at IS NULL`, date, temp); err != nil {
			return fmt.Errorf("save %s: %w", date, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// SetDone ticks or unticks days: all of them, or none when one doesn't exist.
func (s *Store) SetDone(ctx context.Context, dates []string, done bool, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	for _, date := range dates {
		var at any
		if done {
			at = now.UTC().Format(time.RFC3339)
		}

		res, err := tx.ExecContext(ctx,
			`UPDATE days SET done_at = CASE WHEN ?1 IS NULL THEN NULL ELSE coalesce(done_at, ?1) END WHERE date = ?2`, at, date)
		if err != nil {
			return fmt.Errorf("tick %s: %w", date, err)
		}

		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(fmt.Errorf("%w: %s", ErrNoDay, date), err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// SetPicture gives a day another picture, or none when name is "". It returns the
// name of the picture the day had, or "".
func (s *Store) SetPicture(ctx context.Context, date, name string) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	var old string

	err = tx.QueryRowContext(ctx,
		`SELECT coalesce(name, '') FROM days LEFT JOIN pictures USING (date) WHERE date = ?`, date).Scan(&old)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: %s", ErrNoDay, date)
	}

	if err != nil {
		return "", fmt.Errorf("find picture of %s: %w", date, err)
	}

	if name == "" {
		_, err = tx.ExecContext(ctx, `DELETE FROM pictures WHERE date = ?`, date)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO pictures (date, name) VALUES (?, ?)
			ON CONFLICT (date) DO UPDATE SET name = excluded.name`, date, name)
	}

	if err != nil {
		return "", fmt.Errorf("set picture of %s: %w", date, err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	return old, nil
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// AddSession stores a login and removes expired ones.
func (s *Store) AddSession(ctx context.Context, token string, now, expires time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return fmt.Errorf("clean sessions: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, `INSERT INTO sessions VALUES (?, ?)`, hash(token), expires.Unix()); err != nil {
		return fmt.Errorf("add session: %w", err)
	}

	return nil
}

// HasSession tells whether a login is valid.
func (s *Store) HasSession(ctx context.Context, token string, now time.Time) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM sessions WHERE token_hash = ? AND expires_at > ?`,
		hash(token), now.Unix()).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("find session: %w", err)
	}

	return n > 0, nil
}

// DeleteSession ends a login.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hash(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// Snapshot writes a complete, consistent copy of the database to a new file.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}

	return nil
}

// Check reports whether a database file is intact and holds a blanket.
func Check(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?mode=ro")
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()

	var result string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&result); err != nil {
		return fmt.Errorf("integrity check: %w", err)
	}

	if result != "ok" {
		return fmt.Errorf("integrity check: %s", result)
	}

	var n int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM days`).Scan(&n); err != nil {
		return fmt.Errorf("count days: %w", err)
	}

	return nil
}
