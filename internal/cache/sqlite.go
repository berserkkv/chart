package cache

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"chart/internal/types"

	_ "github.com/mattn/go-sqlite3"
)

// Store persists candlesticks in SQLite.
type Store struct {
	db *sql.DB
}

// Open creates or opens a SQLite cache at the given path.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS candles (
			symbol TEXT NOT NULL,
			interval TEXT NOT NULL,
			open_time INTEGER NOT NULL,
			open REAL NOT NULL,
			high REAL NOT NULL,
			low REAL NOT NULL,
			close REAL NOT NULL,
			volume REAL NOT NULL,
			close_time INTEGER NOT NULL,
			PRIMARY KEY (symbol, interval, open_time)
		);
		CREATE INDEX IF NOT EXISTS idx_candles_lookup
			ON candles(symbol, interval, open_time);
	`)
	return err
}

// Close releases the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// LatestOpenTime returns the newest cached candle open time, or 0 if empty.
func (s *Store) LatestOpenTime(symbol string, interval types.Interval) (int64, error) {
	var t sql.NullInt64
	err := s.db.QueryRow(`
		SELECT MAX(open_time) FROM candles WHERE symbol = ? AND interval = ?
	`, symbol, string(interval)).Scan(&t)
	if err != nil {
		return 0, err
	}
	if !t.Valid {
		return 0, nil
	}
	return t.Int64, nil
}

// OldestOpenTime returns the oldest cached candle open time, or 0 if empty.
func (s *Store) OldestOpenTime(symbol string, interval types.Interval) (int64, error) {
	var t sql.NullInt64
	err := s.db.QueryRow(`
		SELECT MIN(open_time) FROM candles WHERE symbol = ? AND interval = ?
	`, symbol, string(interval)).Scan(&t)
	if err != nil {
		return 0, err
	}
	if !t.Valid {
		return 0, nil
	}
	return t.Int64, nil
}

// Count returns how many candles are cached for a symbol/interval pair.
func (s *Store) Count(symbol string, interval types.Interval) (int, error) {
	var n int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM candles WHERE symbol = ? AND interval = ?
	`, symbol, string(interval)).Scan(&n)
	return n, err
}

// UpsertCandles inserts or replaces candles in a single transaction.
func (s *Store) UpsertCandles(symbol string, interval types.Interval, candles []types.Candle) error {
	if len(candles) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO candles (symbol, interval, open_time, open, high, low, close, volume, close_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(symbol, interval, open_time) DO UPDATE SET
			open = excluded.open,
			high = excluded.high,
			low = excluded.low,
			close = excluded.close,
			volume = excluded.volume,
			close_time = excluded.close_time
	`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	iv := string(interval)
	for _, c := range candles {
		if _, err := stmt.Exec(symbol, iv, c.OpenTime, c.Open, c.High, c.Low, c.Close, c.Volume, c.CloseTime); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

// LoadCandles returns all cached candles ordered by open time ascending.
func (s *Store) LoadCandles(symbol string, interval types.Interval) ([]types.Candle, error) {
	rows, err := s.db.Query(`
		SELECT open_time, open, high, low, close, volume, close_time
		FROM candles
		WHERE symbol = ? AND interval = ?
		ORDER BY open_time ASC
	`, symbol, string(interval))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []types.Candle
	for rows.Next() {
		var c types.Candle
		if err := rows.Scan(&c.OpenTime, &c.Open, &c.High, &c.Low, &c.Close, &c.Volume, &c.CloseTime); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Meta describes cache bounds for a symbol/interval.
type Meta struct {
	Count      int
	OldestTime int64
	LatestTime int64
}

// MetaFor returns cache metadata.
func (s *Store) MetaFor(symbol string, interval types.Interval) (Meta, error) {
	var m Meta
	err := s.db.QueryRow(`
		SELECT COUNT(*), COALESCE(MIN(open_time), 0), COALESCE(MAX(open_time), 0)
		FROM candles WHERE symbol = ? AND interval = ?
	`, symbol, string(interval)).Scan(&m.Count, &m.OldestTime, &m.LatestTime)
	return m, err
}

// DefaultDBPath returns the default SQLite file location.
func DefaultDBPath() string {
	return filepath.Join("data", "candles.db")
}

// TouchSyncLog records last successful sync (optional diagnostics).
func (s *Store) TouchSyncLog(symbol string, interval types.Interval, fetched int) error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS sync_log (
			symbol TEXT NOT NULL,
			interval TEXT NOT NULL,
			synced_at INTEGER NOT NULL,
			fetched INTEGER NOT NULL,
			PRIMARY KEY (symbol, interval)
		);
	`)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		INSERT INTO sync_log (symbol, interval, synced_at, fetched)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(symbol, interval) DO UPDATE SET
			synced_at = excluded.synced_at,
			fetched = excluded.fetched
	`, symbol, string(interval), time.Now().UnixMilli(), fetched)
	return err
}

// StringMeta is a human-readable cache summary.
func StringMeta(symbol string, interval types.Interval, m Meta) string {
	return fmt.Sprintf("%s %s: %d bars [%d .. %d]", symbol, interval, m.Count, m.OldestTime, m.LatestTime)
}
