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
			job VARCHAR(64) NOT NULL DEFAULT 'default',
			name VARCHAR(128) NOT NULL,
			url VARCHAR(512) NOT NULL,
			method VARCHAR(16) NOT NULL DEFAULT 'GET',
			timeout_ms INT NOT NULL DEFAULT 2000,
			interval_sec INT NOT NULL DEFAULT 10,
			enabled TINYINT(1) NOT NULL DEFAULT 1,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			INDEX idx_job_enabled(job, enabled)
		)`,
		`CREATE TABLE IF NOT EXISTS probe_results (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			target_id BIGINT NOT NULL,
			target_job VARCHAR(64) NOT NULL DEFAULT 'default',
			target_name VARCHAR(128) NOT NULL,
			url VARCHAR(512) NOT NULL,
			success TINYINT(1) NOT NULL,
			status_code INT NOT NULL DEFAULT 0,
			latency_ms BIGINT NOT NULL DEFAULT 0,
			error_msg VARCHAR(1024) NOT NULL DEFAULT '',
			checked_at DATETIME(3) NOT NULL,
			INDEX idx_target_time(target_id, checked_at),
			INDEX idx_target_job_time(target_job, checked_at),
			INDEX idx_checked_at(checked_at)
		)`,
		`CREATE TABLE IF NOT EXISTS alerts (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			target_id BIGINT NOT NULL,
			target_job VARCHAR(64) NOT NULL DEFAULT 'default',
			target_name VARCHAR(128) NOT NULL,
			rule_name VARCHAR(64) NOT NULL,
			level VARCHAR(32) NOT NULL,
			message VARCHAR(1024) NOT NULL,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			INDEX idx_target_rule_time(target_id, rule_name, created_at),
			INDEX idx_alert_created(created_at),
			INDEX idx_alert_job_time(target_job, created_at)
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
		`CREATE TABLE IF NOT EXISTS system_state (
			name VARCHAR(64) PRIMARY KEY,
			running TINYINT(1) NOT NULL DEFAULT 1,
			updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
		)`,
		`INSERT IGNORE INTO system_state (name, running) VALUES ('default', 1)`,
	}
	for _, stmt := range statements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	if err := s.ensureSchemaMigration(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensureSchemaMigration(ctx context.Context) error {
	columns := []struct {
		table string
		name  string
		ddl   string
	}{
		{"targets", "job", `ALTER TABLE targets ADD COLUMN job VARCHAR(64) NOT NULL DEFAULT 'default' AFTER id`},
		{"probe_results", "target_job", `ALTER TABLE probe_results ADD COLUMN target_job VARCHAR(64) NOT NULL DEFAULT 'default' AFTER target_id`},
		{"alerts", "target_job", `ALTER TABLE alerts ADD COLUMN target_job VARCHAR(64) NOT NULL DEFAULT 'default' AFTER target_id`},
	}
	for _, col := range columns {
		exists, err := s.columnExists(ctx, col.table, col.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := s.db.ExecContext(ctx, col.ddl); err != nil {
			return err
		}
	}

	exists, err := s.indexExists(ctx, "targets", "idx_job_enabled")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE targets ADD INDEX idx_job_enabled(job, enabled)`); err != nil {
			return err
		}
	}
	exists, err = s.indexExists(ctx, "probe_results", "idx_target_job_time")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE probe_results ADD INDEX idx_target_job_time(target_job, checked_at)`); err != nil {
			return err
		}
	}
	exists, err = s.indexExists(ctx, "alerts", "idx_alert_created")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE alerts ADD INDEX idx_alert_created(created_at)`); err != nil {
			return err
		}
	}
	exists, err = s.indexExists(ctx, "alerts", "idx_alert_job_time")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE alerts ADD INDEX idx_alert_job_time(target_job, created_at)`); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) columnExists(ctx context.Context, tableName string, columnName string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1)
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		tableName, columnName,
	).Scan(&count)
	return count > 0, err
}

func (s *Store) indexExists(ctx context.Context, tableName string, indexName string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1)
		FROM INFORMATION_SCHEMA.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ?`,
		tableName, indexName,
	).Scan(&count)
	return count > 0, err
}

func (s *Store) GetSystemState(ctx context.Context) (model.SystemState, error) {
	var state model.SystemState
	err := s.db.QueryRowContext(ctx,
		`SELECT running, updated_at FROM system_state WHERE name = 'default'`,
	).Scan(&state.Running, &state.UpdatedAt)
	if err == sql.ErrNoRows {
		if _, insertErr := s.db.ExecContext(ctx, `INSERT INTO system_state (name, running) VALUES ('default', 1)`); insertErr != nil {
			return model.SystemState{}, insertErr
		}
		return s.GetSystemState(ctx)
	}
	if err != nil {
		return model.SystemState{}, err
	}
	return state, nil
}

func (s *Store) SetSystemRunning(ctx context.Context, running bool) (model.SystemState, error) {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO system_state (name, running, updated_at)
		VALUES ('default', ?, CURRENT_TIMESTAMP(3))
		ON DUPLICATE KEY UPDATE running = VALUES(running), updated_at = CURRENT_TIMESTAMP(3)`,
		running,
	)
	if err != nil {
		return model.SystemState{}, err
	}
	return s.GetSystemState(ctx)
}

func (s *Store) CreateTarget(ctx context.Context, t model.Target) (model.Target, error) {
	if strings.TrimSpace(t.Job) == "" {
		t.Job = "default"
	}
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
		`INSERT INTO targets (job, name, url, method, timeout_ms, interval_sec, enabled) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.Job, t.Name, t.URL, t.Method, t.TimeoutMS, t.IntervalSec, t.Enabled,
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
	query := `SELECT id, job, name, url, method, timeout_ms, interval_sec, enabled, created_at FROM targets`
	if enabledOnly {
		query += ` WHERE enabled = 1`
	}
	query += ` ORDER BY job, id`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	targets := make([]model.Target, 0)
	for rows.Next() {
		var t model.Target
		if err := rows.Scan(&t.ID, &t.Job, &t.Name, &t.URL, &t.Method, &t.TimeoutMS, &t.IntervalSec, &t.Enabled, &t.CreatedAt); err != nil {
			return nil, err
		}
		if strings.TrimSpace(t.Job) == "" {
			t.Job = "default"
		}
		targets = append(targets, t)
	}
	return targets, rows.Err()
}

func (s *Store) GetTarget(ctx context.Context, id int64) (model.Target, error) {
	var t model.Target
	err := s.db.QueryRowContext(ctx,
		`SELECT id, job, name, url, method, timeout_ms, interval_sec, enabled, created_at
		FROM targets
		WHERE id = ?`,
		id,
	).Scan(&t.ID, &t.Job, &t.Name, &t.URL, &t.Method, &t.TimeoutMS, &t.IntervalSec, &t.Enabled, &t.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Target{}, fmt.Errorf("target %d not found", id)
		}
		return model.Target{}, err
	}
	t.Job = normalizeJob(t.Job)
	return t, nil
}

func (s *Store) UpdateTarget(ctx context.Context, t model.Target) (model.Target, error) {
	if t.ID <= 0 {
		return model.Target{}, fmt.Errorf("target id is required")
	}
	t.Job = normalizeJob(t.Job)
	if strings.TrimSpace(t.Method) == "" {
		t.Method = "GET"
	}
	if t.TimeoutMS <= 0 {
		t.TimeoutMS = 2000
	}
	if t.IntervalSec <= 0 {
		t.IntervalSec = 10
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE targets
		SET job = ?, name = ?, url = ?, method = ?, timeout_ms = ?, interval_sec = ?, enabled = ?
		WHERE id = ?`,
		t.Job, t.Name, t.URL, t.Method, t.TimeoutMS, t.IntervalSec, t.Enabled, t.ID,
	)
	if err != nil {
		return model.Target{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return model.Target{}, err
	}
	if affected == 0 {
		return model.Target{}, fmt.Errorf("target %d not found", t.ID)
	}
	return s.GetTarget(ctx, t.ID)
}

func (s *Store) DeleteTarget(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM targets WHERE id = ?`, id)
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

func (s *Store) SetJobEnabled(ctx context.Context, job string, enabled bool) ([]int64, error) {
	job = normalizeJob(job)
	ids, err := s.listTargetIDsByJob(ctx, job)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return ids, nil
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE targets SET enabled = ? WHERE job = ?`, enabled, job); err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *Store) DeleteJob(ctx context.Context, job string) ([]int64, error) {
	job = normalizeJob(job)
	ids, err := s.listTargetIDsByJob(ctx, job)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return ids, nil
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM targets WHERE job = ?`, job); err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *Store) listTargetIDsByJob(ctx context.Context, job string) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM targets WHERE job = ? ORDER BY id`, job)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) InsertProbeResult(ctx context.Context, r model.ProbeResult) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO probe_results
		(target_id, target_job, target_name, url, success, status_code, latency_ms, error_msg, checked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.TargetID, normalizeJob(r.TargetJob), r.TargetName, r.URL, r.Success, r.StatusCode, r.LatencyMS, r.ErrorMsg, r.CheckedAt,
	)
	return err
}

func (s *Store) InsertProbeResults(ctx context.Context, results []model.ProbeResult) error {
	if len(results) == 0 {
		return nil
	}
	placeholders := make([]string, 0, len(results))
	args := make([]any, 0, len(results)*9)
	for _, r := range results {
		placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?, ?)")
		args = append(args, r.TargetID, normalizeJob(r.TargetJob), r.TargetName, r.URL, r.Success, r.StatusCode, r.LatencyMS, r.ErrorMsg, r.CheckedAt)
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO probe_results
		(target_id, target_job, target_name, url, success, status_code, latency_ms, error_msg, checked_at)
		VALUES `+strings.Join(placeholders, ","),
		args...,
	)
	return err
}

func (s *Store) ListWindowResults(ctx context.Context, since time.Time) ([]model.ProbeResult, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT target_id, target_job, target_name, url, success, status_code, latency_ms, error_msg, checked_at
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
		if err := rows.Scan(&r.TargetID, &r.TargetJob, &r.TargetName, &r.URL, &r.Success, &r.StatusCode, &r.LatencyMS, &r.ErrorMsg, &r.CheckedAt); err != nil {
			return nil, err
		}
		r.TargetJob = normalizeJob(r.TargetJob)
		results = append(results, r)
	}
	return results, rows.Err()
}

func (s *Store) ListTargetWindowResults(ctx context.Context, targetID int64, since time.Time, limit int) ([]model.ProbeResult, error) {
	limit = normalizeLimit(limit)
	rows, err := s.db.QueryContext(ctx,
		`SELECT target_id, target_job, target_name, url, success, status_code, latency_ms, error_msg, checked_at
		FROM probe_results
		WHERE target_id = ? AND checked_at >= ?
		ORDER BY checked_at ASC
		LIMIT ?`,
		targetID, since, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProbeResults(rows)
}

func (s *Store) ListServiceWindowResults(ctx context.Context, job string, since time.Time) ([]model.ProbeResult, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT target_id, target_job, target_name, url, success, status_code, latency_ms, error_msg, checked_at
		FROM probe_results
		WHERE target_job = ? AND checked_at >= ?
		ORDER BY target_id, checked_at ASC`,
		normalizeJob(job), since,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProbeResults(rows)
}

type probeResultRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanProbeResults(rows probeResultRows) ([]model.ProbeResult, error) {
	var results []model.ProbeResult
	for rows.Next() {
		var r model.ProbeResult
		if err := rows.Scan(&r.TargetID, &r.TargetJob, &r.TargetName, &r.URL, &r.Success, &r.StatusCode, &r.LatencyMS, &r.ErrorMsg, &r.CheckedAt); err != nil {
			return nil, err
		}
		r.TargetJob = normalizeJob(r.TargetJob)
		results = append(results, r)
	}
	return results, rows.Err()
}

func (s *Store) InsertAlert(ctx context.Context, a model.Alert) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO alerts (target_id, target_job, target_name, rule_name, level, message, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.TargetID, normalizeJob(a.TargetJob), a.TargetName, a.RuleName, a.Level, a.Message, a.CreatedAt,
	)
	return err
}

func (s *Store) ListAlerts(ctx context.Context, filter model.AlertFilter) ([]model.Alert, error) {
	limit := normalizeLimit(filter.Limit)
	query := `SELECT id, target_id, target_job, target_name, rule_name, level, message, created_at FROM alerts WHERE 1=1`
	args := make([]any, 0, 5)
	if !filter.Since.IsZero() {
		query += ` AND created_at >= ?`
		args = append(args, filter.Since)
	}
	if strings.TrimSpace(filter.Job) != "" {
		query += ` AND target_job = ?`
		args = append(args, normalizeJob(filter.Job))
	}
	if strings.TrimSpace(filter.Level) != "" {
		query += ` AND level = ?`
		args = append(args, strings.TrimSpace(filter.Level))
	}
	if strings.TrimSpace(filter.Rule) != "" {
		query += ` AND rule_name = ?`
		args = append(args, strings.TrimSpace(filter.Rule))
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alerts := make([]model.Alert, 0)
	for rows.Next() {
		var alert model.Alert
		if err := rows.Scan(&alert.ID, &alert.TargetID, &alert.TargetJob, &alert.TargetName, &alert.RuleName, &alert.Level, &alert.Message, &alert.CreatedAt); err != nil {
			return nil, err
		}
		alert.TargetJob = normalizeJob(alert.TargetJob)
		alerts = append(alerts, alert)
	}
	return alerts, rows.Err()
}

func normalizeJob(job string) string {
	job = strings.TrimSpace(job)
	if job == "" {
		return "default"
	}
	return job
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

func (s *Store) ListAlertEvents(ctx context.Context, filter model.AlertEventFilter) ([]model.AlertEvent, error) {
	limit := normalizeLimit(filter.Limit)
	query := `SELECT id, event_key, rule_name, level, scope, affected_count, sample_targets, message, first_seen_at, last_seen_at, created_at FROM alert_events WHERE 1=1`
	args := make([]any, 0, 5)
	if !filter.Since.IsZero() {
		query += ` AND last_seen_at >= ?`
		args = append(args, filter.Since)
	}
	if strings.TrimSpace(filter.Scope) != "" {
		query += ` AND scope = ?`
		args = append(args, strings.TrimSpace(filter.Scope))
	}
	if strings.TrimSpace(filter.Level) != "" {
		query += ` AND level = ?`
		args = append(args, strings.TrimSpace(filter.Level))
	}
	if strings.TrimSpace(filter.Rule) != "" {
		query += ` AND rule_name = ?`
		args = append(args, strings.TrimSpace(filter.Rule))
	}
	query += ` ORDER BY last_seen_at DESC, id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]model.AlertEvent, 0)
	for rows.Next() {
		var event model.AlertEvent
		if err := rows.Scan(&event.ID, &event.EventKey, &event.RuleName, &event.Level, &event.Scope, &event.AffectedCount, &event.SampleTargets, &event.Message, &event.FirstSeenAt, &event.LastSeenAt, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (s *Store) RecentAlertExists(ctx context.Context, targetID int64, ruleName string, since time.Time) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM alerts WHERE target_id = ? AND rule_name = ? AND created_at >= ?`,
		targetID, ruleName, since,
	).Scan(&count)
	return count > 0, err
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 100
	}
	if limit > 1000 {
		return 1000
	}
	return limit
}
