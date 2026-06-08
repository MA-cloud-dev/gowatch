package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"gowatch/internal/model"
)

type Store struct {
	db *sql.DB
}

func Open(dsn string, maxOpen, maxIdle int, maxLifetime time.Duration) (*Store, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(maxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) InitSchema(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS targets (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(128) NOT NULL,
			url VARCHAR(512) NOT NULL,
			method VARCHAR(16) NOT NULL DEFAULT 'GET',
			timeout_ms INT NOT NULL DEFAULT 2000,
			interval_sec INT NOT NULL DEFAULT 10,
			enabled TINYINT(1) NOT NULL DEFAULT 1,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
		)`,
		`CREATE TABLE IF NOT EXISTS probe_results (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			target_id BIGINT NOT NULL,
			target_name VARCHAR(128) NOT NULL,
			url VARCHAR(512) NOT NULL,
			success TINYINT(1) NOT NULL,
			status_code INT NOT NULL DEFAULT 0,
			latency_ms BIGINT NOT NULL DEFAULT 0,
			error_msg VARCHAR(1024) NOT NULL DEFAULT '',
			checked_at DATETIME(3) NOT NULL,
			INDEX idx_target_time(target_id, checked_at),
			INDEX idx_checked_at(checked_at)
		)`,
		`CREATE TABLE IF NOT EXISTS alerts (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			target_id BIGINT NOT NULL,
			target_name VARCHAR(128) NOT NULL,
			rule_name VARCHAR(64) NOT NULL,
			level VARCHAR(32) NOT NULL,
			message VARCHAR(1024) NOT NULL,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			INDEX idx_target_rule_time(target_id, rule_name, created_at)
		)`,
		`CREATE TABLE IF NOT EXISTS alert_events (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			event_key VARCHAR(255) NOT NULL,
			rule_name VARCHAR(64) NOT NULL,
			level VARCHAR(32) NOT NULL,
			scope VARCHAR(128) NOT NULL,
			affected_count INT NOT NULL DEFAULT 0,
			sample_targets VARCHAR(1024) NOT NULL DEFAULT '',
			message VARCHAR(1024) NOT NULL DEFAULT '',
			first_seen_at DATETIME(3) NOT NULL,
			last_seen_at DATETIME(3) NOT NULL,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			UNIQUE KEY uniq_event_key(event_key),
			INDEX idx_rule_scope_time(rule_name, scope, last_seen_at)
		)`,
	}
	for _, stmt := range statements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CreateTarget(ctx context.Context, t model.Target) (model.Target, error) {
	if t.Method == "" {
		t.Method = "GET"
	}
	if t.TimeoutMS <= 0 {
		t.TimeoutMS = 2000
	}
	if t.IntervalSec <= 0 {
		t.IntervalSec = 10
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO targets (name, url, method, timeout_ms, interval_sec, enabled) VALUES (?, ?, ?, ?, ?, ?)`,
		t.Name, t.URL, t.Method, t.TimeoutMS, t.IntervalSec, t.Enabled,
	)
	if err != nil {
		return model.Target{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Target{}, err
	}
	t.ID = id
	return t, nil
}

func (s *Store) ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error) {
	query := `SELECT id, name, url, method, timeout_ms, interval_sec, enabled, created_at FROM targets`
	if enabledOnly {
		query += ` WHERE enabled = 1`
	}
	query += ` ORDER BY id`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []model.Target
	for rows.Next() {
		var t model.Target
		if err := rows.Scan(&t.ID, &t.Name, &t.URL, &t.Method, &t.TimeoutMS, &t.IntervalSec, &t.Enabled, &t.CreatedAt); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, rows.Err()
}

func (s *Store) SetTargetEnabled(ctx context.Context, id int64, enabled bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE targets SET enabled = ? WHERE id = ?`, enabled, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("target %d not found", id)
	}
	return nil
}

func (s *Store) InsertProbeResult(ctx context.Context, r model.ProbeResult) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO probe_results
		(target_id, target_name, url, success, status_code, latency_ms, error_msg, checked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		r.TargetID, r.TargetName, r.URL, r.Success, r.StatusCode, r.LatencyMS, r.ErrorMsg, r.CheckedAt,
	)
	return err
}

func (s *Store) InsertProbeResults(ctx context.Context, results []model.ProbeResult) error {
	if len(results) == 0 {
		return nil
	}
	placeholders := make([]string, 0, len(results))
	args := make([]any, 0, len(results)*8)
	for _, r := range results {
		placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?)")
		args = append(args, r.TargetID, r.TargetName, r.URL, r.Success, r.StatusCode, r.LatencyMS, r.ErrorMsg, r.CheckedAt)
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO probe_results
		(target_id, target_name, url, success, status_code, latency_ms, error_msg, checked_at)
		VALUES `+strings.Join(placeholders, ","),
		args...,
	)
	return err
}

func (s *Store) ListWindowResults(ctx context.Context, since time.Time) ([]model.ProbeResult, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT target_id, target_name, url, success, status_code, latency_ms, error_msg, checked_at
		FROM probe_results
		WHERE checked_at >= ?
		ORDER BY target_id, checked_at ASC`,
		since,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.ProbeResult
	for rows.Next() {
		var r model.ProbeResult
		if err := rows.Scan(&r.TargetID, &r.TargetName, &r.URL, &r.Success, &r.StatusCode, &r.LatencyMS, &r.ErrorMsg, &r.CheckedAt); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

func (s *Store) InsertAlert(ctx context.Context, a model.Alert) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO alerts (target_id, target_name, rule_name, level, message, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		a.TargetID, a.TargetName, a.RuleName, a.Level, a.Message, a.CreatedAt,
	)
	return err
}

func (s *Store) UpsertAlertEvent(ctx context.Context, event model.AlertEvent) error {
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}
	if event.FirstSeenAt.IsZero() {
		event.FirstSeenAt = event.CreatedAt
	}
	if event.LastSeenAt.IsZero() {
		event.LastSeenAt = event.CreatedAt
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO alert_events
		(event_key, rule_name, level, scope, affected_count, sample_targets, message, first_seen_at, last_seen_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			level = VALUES(level),
			affected_count = VALUES(affected_count),
			sample_targets = VALUES(sample_targets),
			message = VALUES(message),
			last_seen_at = VALUES(last_seen_at)`,
		event.EventKey, event.RuleName, event.Level, event.Scope, event.AffectedCount,
		event.SampleTargets, event.Message, event.FirstSeenAt, event.LastSeenAt, event.CreatedAt,
	)
	return err
}

func (s *Store) RecentAlertExists(ctx context.Context, targetID int64, ruleName string, since time.Time) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM alerts WHERE target_id = ? AND rule_name = ? AND created_at >= ?`,
		targetID, ruleName, since,
	).Scan(&count)
	return count > 0, err
}
