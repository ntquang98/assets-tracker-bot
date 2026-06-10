package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"assets-tracker/internal/domain"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, path string) (*Store, error) {
	if path == "" {
		path = "data/assets-tracker.db"
	}
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys=ON;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.Init(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Init(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS quotes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_code TEXT NOT NULL,
			product_name TEXT NOT NULL,
			source_code TEXT NOT NULL,
			observed_at TEXT NOT NULL,
			source_updated_at TEXT,
			buy_vnd_per_tael INTEGER NOT NULL,
			sell_vnd_per_tael INTEGER NOT NULL,
			source_product_code TEXT NOT NULL,
			source_product_name TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_quotes_product_observed
			ON quotes(product_code, observed_at DESC, id DESC);`,
		`CREATE TABLE IF NOT EXISTS alert_baselines (
			product_code TEXT PRIMARY KEY,
			quote_id INTEGER NOT NULL,
			decision_price INTEGER NOT NULL,
			observed_at TEXT NOT NULL,
			source_code TEXT NOT NULL,
			source_quote_ref TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS source_failures (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_code TEXT NOT NULL,
			occurred_at TEXT NOT NULL,
			message TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS source_state (
			source_code TEXT PRIMARY KEY,
			consecutive_failures INTEGER NOT NULL,
			updated_at TEXT NOT NULL,
			last_error TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS signal_records (
			product_code TEXT NOT NULL,
			signal_date TEXT NOT NULL,
			created_at TEXT NOT NULL,
			PRIMARY KEY(product_code, signal_date)
		);`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	defaults := map[string]string{
		"watcher_mode":       domain.ModeActive,
		"alert_threshold":    strconv.FormatInt(domain.DefaultThreshold, 10),
		"canonical_source":   domain.SourcePNJEdge,
		"last_summary_date":  "",
		"schema_initialized": time.Now().UTC().Format(time.RFC3339),
	}
	for key, value := range defaults {
		if _, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO settings(key, value) VALUES(?, ?)`, key, value); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Settings(ctx context.Context) (domain.Settings, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return domain.Settings{}, err
	}
	defer rows.Close()

	values := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return domain.Settings{}, err
		}
		values[key] = value
	}
	if err := rows.Err(); err != nil {
		return domain.Settings{}, err
	}
	threshold, err := strconv.ParseInt(values["alert_threshold"], 10, 64)
	if err != nil || threshold <= 0 {
		threshold = domain.DefaultThreshold
	}
	mode := values["watcher_mode"]
	if mode != domain.ModeQuiet {
		mode = domain.ModeActive
	}
	source := values["canonical_source"]
	if source == "" {
		source = domain.SourcePNJEdge
	}
	return domain.Settings{
		WatcherMode:       mode,
		AlertThreshold:    threshold,
		CanonicalSource:   source,
		LastSummaryDateVN: values["last_summary_date"],
	}, nil
}

func (s *Store) SetWatcherMode(ctx context.Context, mode string) error {
	if mode != domain.ModeQuiet {
		mode = domain.ModeActive
	}
	return s.setSetting(ctx, "watcher_mode", mode)
}

func (s *Store) SetAlertThreshold(ctx context.Context, threshold int64) error {
	if threshold <= 0 {
		return fmt.Errorf("threshold must be positive")
	}
	return s.setSetting(ctx, "alert_threshold", strconv.FormatInt(threshold, 10))
}

func (s *Store) SetCanonicalSource(ctx context.Context, sourceCode string) error {
	if sourceCode == "" {
		return fmt.Errorf("source code must not be empty")
	}
	return s.setSetting(ctx, "canonical_source", sourceCode)
}

func (s *Store) SetLastSummaryDate(ctx context.Context, date string) error {
	return s.setSetting(ctx, "last_summary_date", date)
}

func (s *Store) setSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, key, value)
	return err
}

func (s *Store) InsertQuote(ctx context.Context, quote domain.Quote) (domain.Quote, error) {
	var sourceUpdated any
	if !quote.SourceUpdatedAt.IsZero() {
		sourceUpdated = quote.SourceUpdatedAt.UTC().Format(time.RFC3339)
	}
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO quotes(
			product_code, product_name, source_code, observed_at, source_updated_at,
			buy_vnd_per_tael, sell_vnd_per_tael, source_product_code, source_product_name
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, quote.ProductCode, quote.ProductName, quote.SourceCode, quote.ObservedAt.UTC().Format(time.RFC3339), sourceUpdated,
		quote.BuyVNDPerTael, quote.SellVNDPerTael, quote.SourceProductCode, quote.SourceProductName)
	if err != nil {
		return domain.Quote{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return domain.Quote{}, err
	}
	quote.ID = id
	return quote, nil
}

func (s *Store) LatestQuotes(ctx context.Context) ([]domain.Quote, error) {
	quotes := make([]domain.Quote, 0, len(domain.FixedProducts))
	for _, product := range domain.FixedProducts {
		quote, err := s.LatestQuote(ctx, product)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		quotes = append(quotes, quote)
	}
	return quotes, nil
}

func (s *Store) LatestQuote(ctx context.Context, productCode string) (domain.Quote, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, product_code, product_name, source_code, observed_at, source_updated_at,
			buy_vnd_per_tael, sell_vnd_per_tael, source_product_code, source_product_name
		FROM quotes
		WHERE product_code = ?
		ORDER BY observed_at DESC, id DESC
		LIMIT 1
	`, productCode)
	return scanQuote(row)
}

func (s *Store) AlertBaseline(ctx context.Context, productCode string) (domain.AlertBaseline, bool, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT product_code, quote_id, decision_price, observed_at, source_code, source_quote_ref
		FROM alert_baselines
		WHERE product_code = ?
	`, productCode)
	var baseline domain.AlertBaseline
	var observed string
	if err := row.Scan(&baseline.ProductCode, &baseline.QuoteID, &baseline.DecisionPrice, &observed, &baseline.SourceCode, &baseline.SourceQuoteRef); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AlertBaseline{}, false, nil
		}
		return domain.AlertBaseline{}, false, err
	}
	baseline.ObservedAt = parseDBTime(observed)
	return baseline, true, nil
}

func (s *Store) SetAlertBaseline(ctx context.Context, quote domain.Quote) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO alert_baselines(product_code, quote_id, decision_price, observed_at, source_code, source_quote_ref)
		VALUES(?, ?, ?, ?, ?, ?)
		ON CONFLICT(product_code) DO UPDATE SET
			quote_id = excluded.quote_id,
			decision_price = excluded.decision_price,
			observed_at = excluded.observed_at,
			source_code = excluded.source_code,
			source_quote_ref = excluded.source_quote_ref
	`, quote.ProductCode, quote.ID, quote.DecisionPrice(), quote.ObservedAt.UTC().Format(time.RFC3339), quote.SourceCode, quote.SourceProductCode)
	return err
}

func (s *Store) RecordSourceSuccess(ctx context.Context, sourceCode string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO source_state(source_code, consecutive_failures, updated_at, last_error)
		VALUES(?, 0, ?, '')
		ON CONFLICT(source_code) DO UPDATE SET
			consecutive_failures = 0,
			updated_at = excluded.updated_at,
			last_error = ''
	`, sourceCode, at.UTC().Format(time.RFC3339))
	return err
}

func (s *Store) RecordSourceFailure(ctx context.Context, sourceCode, message string, at time.Time) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `INSERT INTO source_failures(source_code, occurred_at, message) VALUES(?, ?, ?)`,
		sourceCode, at.UTC().Format(time.RFC3339), message); err != nil {
		return 0, err
	}
	var current int
	err = tx.QueryRowContext(ctx, `SELECT consecutive_failures FROM source_state WHERE source_code = ?`, sourceCode).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	next := current + 1
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO source_state(source_code, consecutive_failures, updated_at, last_error)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(source_code) DO UPDATE SET
			consecutive_failures = excluded.consecutive_failures,
			updated_at = excluded.updated_at,
			last_error = excluded.last_error
	`, sourceCode, next, at.UTC().Format(time.RFC3339), message); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return next, nil
}

func (s *Store) SourceState(ctx context.Context, sourceCode string) (int, string, error) {
	row := s.db.QueryRowContext(ctx, `SELECT consecutive_failures, last_error FROM source_state WHERE source_code = ?`, sourceCode)
	var failures int
	var lastError string
	if err := row.Scan(&failures, &lastError); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", nil
		}
		return 0, "", err
	}
	return failures, lastError, nil
}

func (s *Store) RecentDailyCloses(ctx context.Context, productCode string, loc *time.Location, maxDays int) ([]domain.DailyClose, error) {
	if maxDays <= 0 {
		maxDays = domain.RequiredSignalDays
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, product_code, product_name, source_code, observed_at, source_updated_at,
			buy_vnd_per_tael, sell_vnd_per_tael, source_product_code, source_product_name
		FROM quotes
		WHERE product_code = ?
		ORDER BY observed_at ASC, id ASC
	`, productCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byDate := map[string]domain.DailyClose{}
	for rows.Next() {
		quote, err := scanQuoteRows(rows)
		if err != nil {
			return nil, err
		}
		date := quote.ObservedAt.In(loc).Format("2006-01-02")
		byDate[date] = domain.DailyClose{
			ProductCode:   quote.ProductCode,
			Date:          date,
			DecisionPrice: quote.DecisionPrice(),
			ObservedAt:    quote.ObservedAt,
			QuoteID:       quote.ID,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	dates := make([]string, 0, len(byDate))
	for date := range byDate {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	if len(dates) > maxDays {
		dates = dates[len(dates)-maxDays:]
	}
	closes := make([]domain.DailyClose, 0, len(dates))
	for _, date := range dates {
		closes = append(closes, byDate[date])
	}
	return closes, nil
}

func (s *Store) HasSignalRecord(ctx context.Context, productCode, date string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM signal_records WHERE product_code = ? AND signal_date = ?`, productCode, date).Scan(&one)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *Store) InsertSignalRecord(ctx context.Context, productCode, date string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO signal_records(product_code, signal_date, created_at)
		VALUES(?, ?, ?)
	`, productCode, date, at.UTC().Format(time.RFC3339))
	return err
}

type quoteScanner interface {
	Scan(dest ...any) error
}

func scanQuote(scanner quoteScanner) (domain.Quote, error) {
	var quote domain.Quote
	var observed string
	var sourceUpdated sql.NullString
	err := scanner.Scan(
		&quote.ID, &quote.ProductCode, &quote.ProductName, &quote.SourceCode, &observed, &sourceUpdated,
		&quote.BuyVNDPerTael, &quote.SellVNDPerTael, &quote.SourceProductCode, &quote.SourceProductName,
	)
	if err != nil {
		return domain.Quote{}, err
	}
	quote.ObservedAt = parseDBTime(observed)
	if sourceUpdated.Valid {
		quote.SourceUpdatedAt = parseDBTime(sourceUpdated.String)
	}
	return quote, nil
}

func scanQuoteRows(rows *sql.Rows) (domain.Quote, error) {
	return scanQuote(rows)
}

func parseDBTime(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return t
}
