package evaluation

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"gowatch/internal/model"
	"gowatch/internal/rule"
)

const (
	EndpointOK                = "ok"
	EndpointRandom500         = "random-500"
	EndpointSlow              = "slow"
	EndpointTimeout           = "timeout"
	EndpointFlaky             = "flaky"
	EndpointAlways500         = "always-500"
	EndpointLatencyJitter     = "latency-jitter"
	EndpointRecovering        = "recovering"
	EndpointOfflineOnline     = "offline-online"
	EndpointDependencyFailure = "dependency-failure"
	EndpointAlertStorm        = "alert-storm"
	EndpointDBPressure        = "db-pressure"
	EndpointBorderlineSlow    = "borderline-slow"
	EndpointMinorFlaky        = "minor-flaky"
	EndpointUnknown           = "unknown"
)

var endpointOrder = map[string]int{
	EndpointOK:                0,
	EndpointRandom500:         1,
	EndpointSlow:              2,
	EndpointTimeout:           3,
	EndpointFlaky:             4,
	EndpointAlways500:         5,
	EndpointLatencyJitter:     6,
	EndpointRecovering:        7,
	EndpointOfflineOnline:     8,
	EndpointDependencyFailure: 9,
	EndpointAlertStorm:        10,
	EndpointDBPressure:        11,
	EndpointBorderlineSlow:    12,
	EndpointMinorFlaky:        13,
	EndpointUnknown:           14,
}

type Repository struct {
	db *sql.DB
}

type Config struct {
	LatencyThresholdMS int64
}

type Dataset struct {
	Targets         []model.Target
	Results         []model.ProbeResult
	Alerts          []model.Alert
	AlertEvents     []model.AlertEvent
	Since           *time.Time
	BatchID         string
	TargetScenarios map[int64]ScenarioDefinition
}

type Report struct {
	GeneratedAt time.Time
	Since       *time.Time
	BatchID     string

	TotalTargets          int
	TargetsWithResults    int
	TargetsWithoutResults int
	CoverageRate          float64

	TotalResults              int
	SuccessCount              int
	FailureCount              int
	TheoreticalSuccessRate    float64
	ObservedSuccessRate       float64
	SuccessRateDeviation      float64
	OverallAverageLatencyMS   float64
	LatencyP95MS              int64
	LatencyP99MS              int64
	EndpointStats             []EndpointStat
	ScenarioStats             []ScenarioStat
	ExpectedAlertTargets      int
	CorrectlyAlertedTargets   int
	AlertRecall               float64
	NormalTargets             int
	FalseAlertTargets         int
	FalsePositiveRate         float64
	AverageAlertLatencyMillis float64
	MaxAlertLatencyMillis     int64
	AlertRuleStats            []AlertRuleStat
	StormStats                StormStats
	Conclusions               []Conclusion
}

type EndpointStat struct {
	Endpoint                string
	TargetCount             int
	ResultCount             int
	SuccessCount            int
	FailureCount            int
	ExpectedSuccessRate     float64
	ObservedSuccessRate     float64
	FailureRate             float64
	AverageLatencyMillis    float64
	AlertedTargets          int
	CorrectlyAlertedTargets int
	FalseAlertTargets       int
}

type AlertRuleStat struct {
	Endpoint string
	RuleName string
	Level    string
	Count    int
}

type ScenarioDefinition struct {
	ID                  int64
	BatchID             string
	Name                string
	Description         string
	ExpectedSuccessRate float64
	LatencyMinMS        int64
	LatencyMaxMS        int64
	ExpectedAlertRules  string
	FaultStartsAt       *time.Time
	RecoversAt          *time.Time
	NegativeSample      bool
	CreatedAt           time.Time
}

type ScenarioStat struct {
	ScenarioName            string
	Description             string
	TargetCount             int
	ResultCount             int
	SuccessCount            int
	FailureCount            int
	ExpectedSuccessRate     float64
	ObservedSuccessRate     float64
	FailureRate             float64
	ExpectedLatencyRange    string
	AverageLatencyMillis    float64
	LatencyP95MS            int64
	LatencyP99MS            int64
	ExpectedAlertRules      string
	AlertedTargets          int
	CorrectlyAlertedTargets int
	FalseAlertTargets       int
	AlertRecall             float64
	FalsePositiveRate       float64
	FirstFaultAt            *time.Time
	RecoveryAt              *time.Time
	FirstAlertAt            *time.Time
	AlertLatencyMillis      int64
	AlertLatencyAvailable   bool
	PreRecoverySuccessRate  float64
	PostRecoverySuccessRate float64
	RecoveryStatsAvailable  bool
	NegativeSample          bool
}

type StormStats struct {
	TotalAlerts         int
	DeduplicatedTargets int
	PeakAlertsPerMinute int
	AlertsByRule        []AlertRuleStat
}

type Conclusion struct {
	ScenarioName string
	Status       string
	Reason       string
}

type expectation struct {
	successRate float64
	normal      bool
}

func Open(dsn string, maxOpen, maxIdle int, maxLifetime time.Duration) (*Repository, error) {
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
	return &Repository{db: db}, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) InitEvaluationSchema(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS mock_scenarios (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			batch_id VARCHAR(64) NOT NULL,
			name VARCHAR(64) NOT NULL,
			description VARCHAR(512) NOT NULL DEFAULT '',
			expected_success_rate DOUBLE NOT NULL DEFAULT 0,
			latency_min_ms BIGINT NOT NULL DEFAULT 0,
			latency_max_ms BIGINT NOT NULL DEFAULT 0,
			expected_alert_rules VARCHAR(256) NOT NULL DEFAULT '',
			fault_starts_at DATETIME(3) NULL,
			recovers_at DATETIME(3) NULL,
			negative_sample TINYINT(1) NOT NULL DEFAULT 0,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			UNIQUE KEY uniq_batch_scenario(batch_id, name),
			INDEX idx_batch_created(batch_id, created_at)
		)`,
		`CREATE TABLE IF NOT EXISTS mock_target_scenarios (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			target_id BIGINT NOT NULL,
			scenario_id BIGINT NOT NULL,
			batch_id VARCHAR(64) NOT NULL,
			base_url VARCHAR(512) NOT NULL DEFAULT '',
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			UNIQUE KEY uniq_target_scenario(target_id),
			INDEX idx_batch_target(batch_id, target_id),
			INDEX idx_scenario(scenario_id)
		)`,
		`CREATE TABLE IF NOT EXISTS evaluation_runs (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			batch_id VARCHAR(64) NOT NULL DEFAULT '',
			report_path VARCHAR(1024) NOT NULL DEFAULT '',
			window_start DATETIME(3) NULL,
			generated_at DATETIME(3) NOT NULL,
			total_targets INT NOT NULL DEFAULT 0,
			total_results INT NOT NULL DEFAULT 0,
			coverage_rate DOUBLE NOT NULL DEFAULT 0,
			observed_success_rate DOUBLE NOT NULL DEFAULT 0,
			false_positive_rate DOUBLE NOT NULL DEFAULT 0,
			alert_recall DOUBLE NOT NULL DEFAULT 0,
			avg_latency_ms DOUBLE NOT NULL DEFAULT 0,
			p95_latency_ms BIGINT NOT NULL DEFAULT 0,
			p99_latency_ms BIGINT NOT NULL DEFAULT 0,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			INDEX idx_batch_generated(batch_id, generated_at)
		)`,
		`CREATE TABLE IF NOT EXISTS evaluation_scenario_stats (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			run_id BIGINT NOT NULL,
			scenario_name VARCHAR(64) NOT NULL,
			target_count INT NOT NULL DEFAULT 0,
			result_count INT NOT NULL DEFAULT 0,
			expected_success_rate DOUBLE NOT NULL DEFAULT 0,
			observed_success_rate DOUBLE NOT NULL DEFAULT 0,
			avg_latency_ms DOUBLE NOT NULL DEFAULT 0,
			p95_latency_ms BIGINT NOT NULL DEFAULT 0,
			p99_latency_ms BIGINT NOT NULL DEFAULT 0,
			expected_alert_rules VARCHAR(256) NOT NULL DEFAULT '',
			alerted_targets INT NOT NULL DEFAULT 0,
			correctly_alerted_targets INT NOT NULL DEFAULT 0,
			false_alert_targets INT NOT NULL DEFAULT 0,
			alert_recall DOUBLE NOT NULL DEFAULT 0,
			false_positive_rate DOUBLE NOT NULL DEFAULT 0,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			INDEX idx_run(run_id)
		)`,
	}
	for _, stmt := range statements {
		if _, err := r.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) UpsertScenario(ctx context.Context, s ScenarioDefinition) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO mock_scenarios
		(batch_id, name, description, expected_success_rate, latency_min_ms, latency_max_ms, expected_alert_rules, fault_starts_at, recovers_at, negative_sample)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			description = VALUES(description),
			expected_success_rate = VALUES(expected_success_rate),
			latency_min_ms = VALUES(latency_min_ms),
			latency_max_ms = VALUES(latency_max_ms),
			expected_alert_rules = VALUES(expected_alert_rules),
			fault_starts_at = VALUES(fault_starts_at),
			recovers_at = VALUES(recovers_at),
			negative_sample = VALUES(negative_sample)`,
		s.BatchID, s.Name, s.Description, s.ExpectedSuccessRate, s.LatencyMinMS, s.LatencyMaxMS,
		s.ExpectedAlertRules, nullableTime(s.FaultStartsAt), nullableTime(s.RecoversAt), s.NegativeSample,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if id != 0 {
		return id, nil
	}
	err = r.db.QueryRowContext(ctx, `SELECT id FROM mock_scenarios WHERE batch_id = ? AND name = ?`, s.BatchID, s.Name).Scan(&id)
	return id, err
}

func (r *Repository) SaveTargetScenario(ctx context.Context, targetID int64, scenarioID int64, batchID string, baseURL string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO mock_target_scenarios (target_id, scenario_id, batch_id, base_url)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			scenario_id = VALUES(scenario_id),
			batch_id = VALUES(batch_id),
			base_url = VALUES(base_url)`,
		targetID, scenarioID, batchID, baseURL,
	)
	return err
}

func (r *Repository) LatestBatchID(ctx context.Context) (string, error) {
	var batchID string
	err := r.db.QueryRowContext(ctx, `SELECT batch_id FROM mock_scenarios ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&batchID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return batchID, err
}

func (r *Repository) Load(ctx context.Context, since *time.Time) (Dataset, error) {
	return r.LoadBatch(ctx, since, "")
}

func (r *Repository) LoadBatch(ctx context.Context, since *time.Time, batchID string) (Dataset, error) {
	targets, err := r.loadTargets(ctx)
	if err != nil {
		return Dataset{}, err
	}
	results, err := r.loadResults(ctx, since)
	if err != nil {
		return Dataset{}, err
	}
	alerts, err := r.loadAlerts(ctx, since)
	if err != nil {
		return Dataset{}, err
	}
	alertEvents, err := r.loadAlertEvents(ctx, since)
	if err != nil {
		return Dataset{}, err
	}
	targetScenarios, resolvedBatchID, err := r.loadTargetScenarios(ctx, batchID)
	if err != nil {
		return Dataset{}, err
	}
	if strings.TrimSpace(batchID) != "" && len(targetScenarios) > 0 {
		targets = filterTargetsByScenario(targets, targetScenarios)
		results = filterResultsByScenario(results, targetScenarios)
		alerts = filterAlertsByScenario(alerts, targetScenarios)
		alertEvents = filterAlertEventsByScenario(alertEvents, targetScenarios)
	}
	return Dataset{
		Targets:         targets,
		Results:         results,
		Alerts:          alerts,
		AlertEvents:     alertEvents,
		Since:           since,
		BatchID:         resolvedBatchID,
		TargetScenarios: targetScenarios,
	}, nil
}

func (r *Repository) loadTargets(ctx context.Context) ([]model.Target, error) {
	hasJob, err := r.columnExists(ctx, "targets", "job")
	if err != nil {
		return nil, err
	}
	query := `SELECT id, name, url, method, timeout_ms, interval_sec, enabled, created_at FROM targets ORDER BY id`
	if hasJob {
		query = `SELECT id, job, name, url, method, timeout_ms, interval_sec, enabled, created_at FROM targets ORDER BY job, id`
	}
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []model.Target
	for rows.Next() {
		var t model.Target
		if hasJob {
			if err := rows.Scan(&t.ID, &t.Job, &t.Name, &t.URL, &t.Method, &t.TimeoutMS, &t.IntervalSec, &t.Enabled, &t.CreatedAt); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&t.ID, &t.Name, &t.URL, &t.Method, &t.TimeoutMS, &t.IntervalSec, &t.Enabled, &t.CreatedAt); err != nil {
				return nil, err
			}
		}
		t.Job = normalizeJob(t.Job)
		targets = append(targets, t)
	}
	return targets, rows.Err()
}

func (r *Repository) loadResults(ctx context.Context, since *time.Time) ([]model.ProbeResult, error) {
	hasJob, err := r.columnExists(ctx, "probe_results", "target_job")
	if err != nil {
		return nil, err
	}
	query := `SELECT target_id, target_name, url, success, status_code, latency_ms, error_msg, checked_at FROM probe_results`
	if hasJob {
		query = `SELECT target_id, target_job, target_name, url, success, status_code, latency_ms, error_msg, checked_at FROM probe_results`
	}
	args := []any{}
	if since != nil {
		query += ` WHERE checked_at >= ?`
		args = append(args, *since)
	}
	query += ` ORDER BY target_id, checked_at ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.ProbeResult
	for rows.Next() {
		var p model.ProbeResult
		if hasJob {
			if err := rows.Scan(&p.TargetID, &p.TargetJob, &p.TargetName, &p.URL, &p.Success, &p.StatusCode, &p.LatencyMS, &p.ErrorMsg, &p.CheckedAt); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&p.TargetID, &p.TargetName, &p.URL, &p.Success, &p.StatusCode, &p.LatencyMS, &p.ErrorMsg, &p.CheckedAt); err != nil {
				return nil, err
			}
		}
		p.TargetJob = normalizeJob(p.TargetJob)
		results = append(results, p)
	}
	return results, rows.Err()
}

func (r *Repository) loadAlerts(ctx context.Context, since *time.Time) ([]model.Alert, error) {
	hasJob, err := r.columnExists(ctx, "alerts", "target_job")
	if err != nil {
		return nil, err
	}
	query := `SELECT id, target_id, target_name, rule_name, level, message, created_at FROM alerts`
	if hasJob {
		query = `SELECT id, target_id, target_job, target_name, rule_name, level, message, created_at FROM alerts`
	}
	args := []any{}
	if since != nil {
		query += ` WHERE created_at >= ?`
		args = append(args, *since)
	}
	query += ` ORDER BY target_id, created_at ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []model.Alert
	for rows.Next() {
		var a model.Alert
		if hasJob {
			if err := rows.Scan(&a.ID, &a.TargetID, &a.TargetJob, &a.TargetName, &a.RuleName, &a.Level, &a.Message, &a.CreatedAt); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&a.ID, &a.TargetID, &a.TargetName, &a.RuleName, &a.Level, &a.Message, &a.CreatedAt); err != nil {
				return nil, err
			}
		}
		a.TargetJob = normalizeJob(a.TargetJob)
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (r *Repository) loadAlertEvents(ctx context.Context, since *time.Time) ([]model.AlertEvent, error) {
	query := `SELECT id, event_key, rule_name, level, scope, affected_count, sample_targets, message, first_seen_at, last_seen_at, created_at FROM alert_events`
	args := []any{}
	if since != nil {
		query += ` WHERE last_seen_at >= ?`
		args = append(args, *since)
	}
	query += ` ORDER BY last_seen_at ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		if isMissingTable(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	var events []model.AlertEvent
	for rows.Next() {
		var e model.AlertEvent
		if err := rows.Scan(&e.ID, &e.EventKey, &e.RuleName, &e.Level, &e.Scope, &e.AffectedCount, &e.SampleTargets, &e.Message, &e.FirstSeenAt, &e.LastSeenAt, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *Repository) loadTargetScenarios(ctx context.Context, batchID string) (map[int64]ScenarioDefinition, string, error) {
	batchID = strings.TrimSpace(batchID)
	if batchID == "" {
		return map[int64]ScenarioDefinition{}, "", nil
	}
	if batchID == "latest" {
		latest, err := r.LatestBatchID(ctx)
		if err != nil {
			return nil, "", err
		}
		batchID = latest
		if batchID == "" {
			return map[int64]ScenarioDefinition{}, "", nil
		}
	}

	query := `SELECT mts.target_id, ms.id, ms.batch_id, ms.name, ms.description, ms.expected_success_rate,
		ms.latency_min_ms, ms.latency_max_ms, ms.expected_alert_rules, ms.fault_starts_at, ms.recovers_at,
		ms.negative_sample, ms.created_at
		FROM mock_target_scenarios mts
		JOIN mock_scenarios ms ON ms.id = mts.scenario_id`
	args := []any{}
	if batchID != "" && batchID != "all" {
		query += ` WHERE mts.batch_id = ?`
		args = append(args, batchID)
	}
	query += ` ORDER BY mts.target_id`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		if isMissingTable(err) {
			return map[int64]ScenarioDefinition{}, "", nil
		}
		return nil, "", err
	}
	defer rows.Close()

	scenarios := map[int64]ScenarioDefinition{}
	resolvedBatchID := batchID
	for rows.Next() {
		var targetID int64
		var s ScenarioDefinition
		var faultAt sql.NullTime
		var recoversAt sql.NullTime
		if err := rows.Scan(
			&targetID, &s.ID, &s.BatchID, &s.Name, &s.Description, &s.ExpectedSuccessRate,
			&s.LatencyMinMS, &s.LatencyMaxMS, &s.ExpectedAlertRules, &faultAt, &recoversAt,
			&s.NegativeSample, &s.CreatedAt,
		); err != nil {
			return nil, "", err
		}
		if faultAt.Valid {
			s.FaultStartsAt = &faultAt.Time
		}
		if recoversAt.Valid {
			s.RecoversAt = &recoversAt.Time
		}
		if resolvedBatchID == "" || resolvedBatchID == "all" {
			resolvedBatchID = s.BatchID
		}
		scenarios[targetID] = s
	}
	return scenarios, resolvedBatchID, rows.Err()
}

func (r *Repository) SaveReport(ctx context.Context, reportPath string, report Report) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO evaluation_runs
		(batch_id, report_path, window_start, generated_at, total_targets, total_results, coverage_rate,
		 observed_success_rate, false_positive_rate, alert_recall, avg_latency_ms, p95_latency_ms, p99_latency_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		report.BatchID, reportPath, nullableTime(report.Since), report.GeneratedAt, report.TotalTargets,
		report.TotalResults, report.CoverageRate, report.ObservedSuccessRate, report.FalsePositiveRate,
		report.AlertRecall, report.OverallAverageLatencyMS, report.LatencyP95MS, report.LatencyP99MS,
	)
	if err != nil {
		return err
	}
	runID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for _, s := range report.ScenarioStats {
		_, err := r.db.ExecContext(ctx,
			`INSERT INTO evaluation_scenario_stats
			(run_id, scenario_name, target_count, result_count, expected_success_rate, observed_success_rate,
			 avg_latency_ms, p95_latency_ms, p99_latency_ms, expected_alert_rules, alerted_targets,
			 correctly_alerted_targets, false_alert_targets, alert_recall, false_positive_rate)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			runID, s.ScenarioName, s.TargetCount, s.ResultCount, s.ExpectedSuccessRate,
			s.ObservedSuccessRate, s.AverageLatencyMillis, s.LatencyP95MS, s.LatencyP99MS,
			s.ExpectedAlertRules, s.AlertedTargets, s.CorrectlyAlertedTargets,
			s.FalseAlertTargets, s.AlertRecall, s.FalsePositiveRate,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func Analyze(data Dataset, cfg Config, now time.Time) Report {
	if cfg.LatencyThresholdMS <= 0 {
		cfg.LatencyThresholdMS = 1000
	}

	targetEndpoint := make(map[int64]string, len(data.Targets))
	targetScenario := make(map[int64]ScenarioDefinition, len(data.TargetScenarios))
	targetsByEndpoint := map[string]int{}
	resultsByTarget := map[int64][]model.ProbeResult{}
	alertsByTarget := map[int64][]model.Alert{}
	alertRulesByTarget := map[int64]map[string]bool{}
	alertRuleStats := map[string]AlertRuleStat{}
	endpoints := map[string]*EndpointStat{}
	scenarios := map[string]*ScenarioStat{}
	scenarioLatencies := map[string][]int64{}
	allLatencies := make([]int64, 0, len(data.Results))

	report := Report{GeneratedAt: now, Since: data.Since, BatchID: data.BatchID, TotalTargets: len(data.Targets)}
	for _, t := range data.Targets {
		endpoint := InferEndpoint(t.URL)
		scenario := scenarioForTarget(t, endpoint, data.TargetScenarios)
		targetScenario[t.ID] = scenario
		targetEndpoint[t.ID] = endpoint
		targetsByEndpoint[endpoint]++
		stat := ensureEndpointStat(endpoints, endpoint)
		stat.TargetCount++
		scenarioStat := ensureScenarioStat(scenarios, scenario)
		scenarioStat.TargetCount++

		exp := expectationForScenario(scenario, endpoint)
		if exp.normal {
			report.NormalTargets++
		} else {
			report.ExpectedAlertTargets++
		}
		report.TheoreticalSuccessRate += exp.successRate
	}
	if report.TotalTargets > 0 {
		report.TheoreticalSuccessRate = report.TheoreticalSuccessRate / float64(report.TotalTargets)
	}

	for _, p := range data.Results {
		resultsByTarget[p.TargetID] = append(resultsByTarget[p.TargetID], p)
		endpoint := endpointForResult(p, targetEndpoint)
		scenario := targetScenario[p.TargetID]
		if scenario.Name == "" {
			scenario = scenarioForTarget(model.Target{URL: p.URL}, endpoint, nil)
		}
		stat := ensureEndpointStat(endpoints, endpoint)
		scenarioStat := ensureScenarioStat(scenarios, scenario)
		stat.ResultCount++
		scenarioStat.ResultCount++
		report.TotalResults++
		report.OverallAverageLatencyMS += float64(p.LatencyMS)
		allLatencies = append(allLatencies, p.LatencyMS)
		scenarioLatencies[scenario.Name] = append(scenarioLatencies[scenario.Name], p.LatencyMS)
		if p.Success {
			stat.SuccessCount++
			scenarioStat.SuccessCount++
			report.SuccessCount++
		} else {
			stat.FailureCount++
			scenarioStat.FailureCount++
			report.FailureCount++
		}
		stat.AverageLatencyMillis += float64(p.LatencyMS)
		scenarioStat.AverageLatencyMillis += float64(p.LatencyMS)
	}
	if report.TotalResults > 0 {
		report.ObservedSuccessRate = float64(report.SuccessCount) * 100 / float64(report.TotalResults)
		report.OverallAverageLatencyMS = report.OverallAverageLatencyMS / float64(report.TotalResults)
		report.LatencyP95MS = percentile(allLatencies, 95)
		report.LatencyP99MS = percentile(allLatencies, 99)
	}
	report.SuccessRateDeviation = math.Abs(report.ObservedSuccessRate - report.TheoreticalSuccessRate)
	report.TargetsWithResults = len(resultsByTarget)
	report.TargetsWithoutResults = report.TotalTargets - report.TargetsWithResults
	if report.TotalTargets > 0 {
		report.CoverageRate = float64(report.TargetsWithResults) * 100 / float64(report.TotalTargets)
	}

	for _, a := range data.Alerts {
		alertsByTarget[a.TargetID] = append(alertsByTarget[a.TargetID], a)
		if _, ok := alertRulesByTarget[a.TargetID]; !ok {
			alertRulesByTarget[a.TargetID] = map[string]bool{}
		}
		alertRulesByTarget[a.TargetID][a.RuleName] = true

		endpoint := targetEndpoint[a.TargetID]
		if endpoint == "" {
			endpoint = EndpointUnknown
		}
		key := endpoint + "\x00" + a.RuleName + "\x00" + a.Level
		stat := alertRuleStats[key]
		stat.Endpoint = endpoint
		stat.RuleName = a.RuleName
		stat.Level = a.Level
		stat.Count++
		alertRuleStats[key] = stat

		scenario := targetScenario[a.TargetID]
		if scenario.Name != "" {
			scenarioStat := ensureScenarioStat(scenarios, scenario)
			if scenarioStat.FirstAlertAt == nil || a.CreatedAt.Before(*scenarioStat.FirstAlertAt) {
				t := a.CreatedAt
				scenarioStat.FirstAlertAt = &t
			}
		}
	}
	report.StormStats = buildStormStats(data.Alerts, data.AlertEvents)

	var alertLatencyTotal int64
	var alertLatencyCount int64
	for _, t := range data.Targets {
		endpoint := targetEndpoint[t.ID]
		scenario := targetScenario[t.ID]
		stat := ensureEndpointStat(endpoints, endpoint)
		scenarioStat := ensureScenarioStat(scenarios, scenario)
		alerts := alertsByTarget[t.ID]
		if len(alerts) > 0 {
			stat.AlertedTargets++
			scenarioStat.AlertedTargets++
		}

		exp := expectationForScenario(scenario, endpoint)
		if exp.normal {
			if len(alerts) > 0 {
				report.FalseAlertTargets++
				stat.FalseAlertTargets++
				scenarioStat.FalseAlertTargets++
			}
			continue
		}

		if isCorrectAlertForScenario(scenario, endpoint, alertRulesByTarget[t.ID]) {
			report.CorrectlyAlertedTargets++
			stat.CorrectlyAlertedTargets++
			scenarioStat.CorrectlyAlertedTargets++
			if latency, ok := alertLatencyForScenario(resultsByTarget[t.ID], alerts, scenario, endpoint, cfg.LatencyThresholdMS); ok {
				alertLatencyTotal += latency
				alertLatencyCount++
				if latency > report.MaxAlertLatencyMillis {
					report.MaxAlertLatencyMillis = latency
				}
				if !scenarioStat.AlertLatencyAvailable || latency < scenarioStat.AlertLatencyMillis {
					scenarioStat.AlertLatencyMillis = latency
					scenarioStat.AlertLatencyAvailable = true
				}
			}
		}
	}
	if report.ExpectedAlertTargets > 0 {
		report.AlertRecall = float64(report.CorrectlyAlertedTargets) * 100 / float64(report.ExpectedAlertTargets)
	}
	if report.NormalTargets > 0 {
		report.FalsePositiveRate = float64(report.FalseAlertTargets) * 100 / float64(report.NormalTargets)
	}
	if alertLatencyCount > 0 {
		report.AverageAlertLatencyMillis = float64(alertLatencyTotal) / float64(alertLatencyCount)
	}

	for endpoint, stat := range endpoints {
		stat.ExpectedSuccessRate = expectationFor(endpoint).successRate
		if stat.ResultCount > 0 {
			stat.ObservedSuccessRate = float64(stat.SuccessCount) * 100 / float64(stat.ResultCount)
			stat.FailureRate = float64(stat.FailureCount) * 100 / float64(stat.ResultCount)
			stat.AverageLatencyMillis = stat.AverageLatencyMillis / float64(stat.ResultCount)
		}
		report.EndpointStats = append(report.EndpointStats, *stat)
	}
	sort.Slice(report.EndpointStats, func(i, j int) bool {
		return endpointLess(report.EndpointStats[i].Endpoint, report.EndpointStats[j].Endpoint)
	})

	for _, stat := range alertRuleStats {
		report.AlertRuleStats = append(report.AlertRuleStats, stat)
	}
	sort.Slice(report.AlertRuleStats, func(i, j int) bool {
		if report.AlertRuleStats[i].Endpoint != report.AlertRuleStats[j].Endpoint {
			return endpointLess(report.AlertRuleStats[i].Endpoint, report.AlertRuleStats[j].Endpoint)
		}
		if report.AlertRuleStats[i].RuleName != report.AlertRuleStats[j].RuleName {
			return report.AlertRuleStats[i].RuleName < report.AlertRuleStats[j].RuleName
		}
		return report.AlertRuleStats[i].Level < report.AlertRuleStats[j].Level
	})

	for name, stat := range scenarios {
		if stat.ResultCount > 0 {
			stat.ObservedSuccessRate = float64(stat.SuccessCount) * 100 / float64(stat.ResultCount)
			stat.FailureRate = float64(stat.FailureCount) * 100 / float64(stat.ResultCount)
			stat.AverageLatencyMillis = stat.AverageLatencyMillis / float64(stat.ResultCount)
			stat.LatencyP95MS = percentile(scenarioLatencies[name], 95)
			stat.LatencyP99MS = percentile(scenarioLatencies[name], 99)
		}
		if stat.TargetCount > 0 && !stat.NegativeSample {
			stat.AlertRecall = float64(stat.CorrectlyAlertedTargets) * 100 / float64(stat.TargetCount)
		}
		if stat.TargetCount > 0 && stat.NegativeSample {
			stat.FalsePositiveRate = float64(stat.FalseAlertTargets) * 100 / float64(stat.TargetCount)
		}
		applyRecoveryStats(stat, targetScenario, resultsByTarget)
		report.ScenarioStats = append(report.ScenarioStats, *stat)
	}
	sort.Slice(report.ScenarioStats, func(i, j int) bool {
		return scenarioLess(report.ScenarioStats[i].ScenarioName, report.ScenarioStats[j].ScenarioName)
	})
	report.Conclusions = buildConclusions(report.ScenarioStats)

	_ = targetsByEndpoint
	return report
}

func InferEndpoint(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return EndpointUnknown
	}
	path := strings.Trim(parsed.Path, "/")
	if path == "" {
		return EndpointUnknown
	}
	parts := strings.Split(path, "/")
	endpoint := parts[len(parts)-1]
	switch endpoint {
	case EndpointOK, EndpointRandom500, EndpointSlow, EndpointTimeout, EndpointFlaky, EndpointAlways500,
		EndpointLatencyJitter, EndpointRecovering, EndpointOfflineOnline, EndpointDependencyFailure,
		EndpointAlertStorm, EndpointDBPressure, EndpointBorderlineSlow, EndpointMinorFlaky:
		return endpoint
	default:
		return EndpointUnknown
	}
}

func expectationFor(endpoint string) expectation {
	switch endpoint {
	case EndpointOK:
		return expectation{successRate: 100, normal: true}
	case EndpointRandom500:
		return expectation{successRate: 70}
	case EndpointSlow:
		return expectation{successRate: 100}
	case EndpointTimeout:
		return expectation{successRate: 0}
	case EndpointFlaky:
		return expectation{successRate: 60}
	case EndpointAlways500:
		return expectation{successRate: 0}
	case EndpointLatencyJitter:
		return expectation{successRate: 100}
	case EndpointRecovering:
		return expectation{successRate: 60}
	case EndpointOfflineOnline:
		return expectation{successRate: 50}
	case EndpointDependencyFailure:
		return expectation{successRate: 0}
	case EndpointAlertStorm:
		return expectation{successRate: 0}
	case EndpointDBPressure:
		return expectation{successRate: 100, normal: true}
	case EndpointBorderlineSlow:
		return expectation{successRate: 100, normal: true}
	case EndpointMinorFlaky:
		return expectation{successRate: 90, normal: true}
	default:
		return expectation{successRate: 0}
	}
}

func isCorrectAlert(endpoint string, rules map[string]bool) bool {
	switch endpoint {
	case EndpointRandom500, EndpointFlaky:
		return rules[rule.RuleFailureRate]
	case EndpointSlow:
		return rules[rule.RuleHighLatency]
	case EndpointTimeout, EndpointAlways500:
		return rules[rule.RuleFailureRate] || rules[rule.RuleConsecutiveFailure]
	case EndpointLatencyJitter:
		return rules[rule.RuleHighLatency]
	case EndpointRecovering, EndpointOfflineOnline, EndpointDependencyFailure, EndpointAlertStorm:
		return rules[rule.RuleFailureRate] || rules[rule.RuleConsecutiveFailure]
	default:
		return false
	}
}

func alertLatency(results []model.ProbeResult, alerts []model.Alert, endpoint string, latencyThreshold int64) (int64, bool) {
	if len(results) == 0 || len(alerts) == 0 {
		return 0, false
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].CheckedAt.Before(results[j].CheckedAt)
	})
	sort.Slice(alerts, func(i, j int) bool {
		return alerts[i].CreatedAt.Before(alerts[j].CreatedAt)
	})

	var firstBad *time.Time
	for _, r := range results {
		bad := !r.Success
		if endpoint == EndpointSlow {
			bad = r.LatencyMS >= latencyThreshold
		}
		if bad {
			t := r.CheckedAt
			firstBad = &t
			break
		}
	}
	if firstBad == nil {
		return 0, false
	}
	for _, a := range alerts {
		if a.CreatedAt.Before(*firstBad) {
			continue
		}
		return a.CreatedAt.Sub(*firstBad).Milliseconds(), true
	}
	return 0, false
}

func endpointForResult(p model.ProbeResult, targetEndpoint map[int64]string) string {
	if endpoint := targetEndpoint[p.TargetID]; endpoint != "" {
		return endpoint
	}
	return InferEndpoint(p.URL)
}

func ensureEndpointStat(stats map[string]*EndpointStat, endpoint string) *EndpointStat {
	if endpoint == "" {
		endpoint = EndpointUnknown
	}
	stat, ok := stats[endpoint]
	if !ok {
		stat = &EndpointStat{Endpoint: endpoint}
		stats[endpoint] = stat
	}
	return stat
}

func endpointLess(a, b string) bool {
	ai, aok := endpointOrder[a]
	bi, bok := endpointOrder[b]
	if aok && bok {
		return ai < bi
	}
	if aok {
		return true
	}
	if bok {
		return false
	}
	return a < b
}

func Percent(v float64) string {
	return fmt.Sprintf("%.2f%%", v)
}

func filterTargetsByScenario(targets []model.Target, mappings map[int64]ScenarioDefinition) []model.Target {
	filtered := make([]model.Target, 0, len(targets))
	for _, t := range targets {
		if _, ok := mappings[t.ID]; ok {
			filtered = append(filtered, t)
		}
	}
	return filtered
}

func filterResultsByScenario(results []model.ProbeResult, mappings map[int64]ScenarioDefinition) []model.ProbeResult {
	filtered := make([]model.ProbeResult, 0, len(results))
	for _, r := range results {
		if _, ok := mappings[r.TargetID]; ok {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func filterAlertsByScenario(alerts []model.Alert, mappings map[int64]ScenarioDefinition) []model.Alert {
	filtered := make([]model.Alert, 0, len(alerts))
	for _, a := range alerts {
		if _, ok := mappings[a.TargetID]; ok {
			filtered = append(filtered, a)
		}
	}
	return filtered
}

func filterAlertEventsByScenario(events []model.AlertEvent, mappings map[int64]ScenarioDefinition) []model.AlertEvent {
	scopes := map[string]bool{}
	for _, scenario := range mappings {
		scopes[scenario.Name] = true
		if idx := strings.Index(scenario.Name, "-"); idx > 0 {
			scopes[scenario.Name[:idx]] = true
		}
	}
	filtered := make([]model.AlertEvent, 0, len(events))
	for _, event := range events {
		if scopes[event.Scope] {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}

func isMissingTable(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "doesn't exist") || strings.Contains(msg, "1146")
}

func (r *Repository) columnExists(ctx context.Context, tableName string, columnName string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(1)
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		tableName, columnName,
	).Scan(&count)
	return count > 0, err
}

func normalizeJob(job string) string {
	job = strings.TrimSpace(job)
	if job == "" {
		return "default"
	}
	return job
}

func scenarioForTarget(t model.Target, endpoint string, mappings map[int64]ScenarioDefinition) ScenarioDefinition {
	if mappings != nil {
		if scenario, ok := mappings[t.ID]; ok {
			return scenario
		}
	}
	exp := expectationFor(endpoint)
	return ScenarioDefinition{
		Name:                endpoint,
		Description:         "legacy URL-inferred scenario",
		ExpectedSuccessRate: exp.successRate,
		LatencyMinMS:        0,
		LatencyMaxMS:        0,
		ExpectedAlertRules:  fallbackExpectedRules(endpoint),
		NegativeSample:      exp.normal,
	}
}

func ensureScenarioStat(stats map[string]*ScenarioStat, scenario ScenarioDefinition) *ScenarioStat {
	name := scenario.Name
	if name == "" {
		name = EndpointUnknown
	}
	stat, ok := stats[name]
	if ok {
		return stat
	}
	stat = &ScenarioStat{
		ScenarioName:         name,
		Description:          scenario.Description,
		ExpectedSuccessRate:  scenario.ExpectedSuccessRate,
		ExpectedLatencyRange: latencyRange(scenario.LatencyMinMS, scenario.LatencyMaxMS),
		ExpectedAlertRules:   scenario.ExpectedAlertRules,
		NegativeSample:       scenario.NegativeSample,
		FirstFaultAt:         scenario.FaultStartsAt,
		RecoveryAt:           scenario.RecoversAt,
	}
	stats[name] = stat
	return stat
}

func expectationForScenario(s ScenarioDefinition, endpoint string) expectation {
	if s.Name == "" {
		return expectationFor(endpoint)
	}
	return expectation{successRate: s.ExpectedSuccessRate, normal: strings.TrimSpace(s.ExpectedAlertRules) == ""}
}

func isCorrectAlertForScenario(s ScenarioDefinition, endpoint string, rules map[string]bool) bool {
	if s.Name == "" || strings.TrimSpace(s.ExpectedAlertRules) == "" {
		return isCorrectAlert(endpoint, rules)
	}
	for _, expected := range splitRules(s.ExpectedAlertRules) {
		if rules[expected] {
			return true
		}
	}
	return false
}

func alertLatencyForScenario(results []model.ProbeResult, alerts []model.Alert, s ScenarioDefinition, endpoint string, latencyThreshold int64) (int64, bool) {
	if s.FaultStartsAt == nil {
		return alertLatency(results, alerts, endpoint, latencyThreshold)
	}
	if len(alerts) == 0 {
		return 0, false
	}
	sort.Slice(alerts, func(i, j int) bool {
		return alerts[i].CreatedAt.Before(alerts[j].CreatedAt)
	})
	for _, a := range alerts {
		if a.CreatedAt.Before(*s.FaultStartsAt) {
			continue
		}
		return a.CreatedAt.Sub(*s.FaultStartsAt).Milliseconds(), true
	}
	return 0, false
}

func fallbackExpectedRules(endpoint string) string {
	switch endpoint {
	case EndpointSlow, EndpointLatencyJitter:
		return rule.RuleHighLatency
	case EndpointRandom500, EndpointFlaky, EndpointTimeout, EndpointAlways500,
		EndpointRecovering, EndpointOfflineOnline, EndpointDependencyFailure, EndpointAlertStorm:
		return rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure
	default:
		return ""
	}
}

func splitRules(raw string) []string {
	parts := strings.Split(raw, ",")
	rules := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			rules = append(rules, part)
		}
	}
	return rules
}

func latencyRange(minMS, maxMS int64) string {
	if minMS == 0 && maxMS == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%d-%dms", minMS, maxMS)
}

func percentile(values []int64, p int) int64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]int64(nil), values...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})
	rank := int(math.Ceil(float64(p)/100*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(sorted) {
		rank = len(sorted) - 1
	}
	return sorted[rank]
}

func buildStormStats(alerts []model.Alert, events []model.AlertEvent) StormStats {
	if len(events) > 0 {
		return buildStormStatsFromEvents(events)
	}
	stats := StormStats{TotalAlerts: len(alerts)}
	targets := map[int64]bool{}
	byMinute := map[time.Time]int{}
	byRule := map[string]AlertRuleStat{}
	for _, a := range alerts {
		targets[a.TargetID] = true
		minute := a.CreatedAt.Truncate(time.Minute)
		byMinute[minute]++
		if byMinute[minute] > stats.PeakAlertsPerMinute {
			stats.PeakAlertsPerMinute = byMinute[minute]
		}
		key := a.RuleName + "\x00" + a.Level
		stat := byRule[key]
		stat.RuleName = a.RuleName
		stat.Level = a.Level
		stat.Count++
		byRule[key] = stat
	}
	stats.DeduplicatedTargets = len(targets)
	for _, stat := range byRule {
		stats.AlertsByRule = append(stats.AlertsByRule, stat)
	}
	sort.Slice(stats.AlertsByRule, func(i, j int) bool {
		if stats.AlertsByRule[i].RuleName != stats.AlertsByRule[j].RuleName {
			return stats.AlertsByRule[i].RuleName < stats.AlertsByRule[j].RuleName
		}
		return stats.AlertsByRule[i].Level < stats.AlertsByRule[j].Level
	})
	return stats
}

func buildStormStatsFromEvents(events []model.AlertEvent) StormStats {
	stats := StormStats{TotalAlerts: len(events)}
	byMinute := map[time.Time]int{}
	byRule := map[string]AlertRuleStat{}
	for _, e := range events {
		stats.DeduplicatedTargets += e.AffectedCount
		minute := e.LastSeenAt.Truncate(time.Minute)
		byMinute[minute]++
		if byMinute[minute] > stats.PeakAlertsPerMinute {
			stats.PeakAlertsPerMinute = byMinute[minute]
		}
		key := e.RuleName + "\x00" + e.Level
		stat := byRule[key]
		stat.RuleName = e.RuleName
		stat.Level = e.Level
		stat.Count++
		byRule[key] = stat
	}
	for _, stat := range byRule {
		stats.AlertsByRule = append(stats.AlertsByRule, stat)
	}
	sort.Slice(stats.AlertsByRule, func(i, j int) bool {
		if stats.AlertsByRule[i].RuleName != stats.AlertsByRule[j].RuleName {
			return stats.AlertsByRule[i].RuleName < stats.AlertsByRule[j].RuleName
		}
		return stats.AlertsByRule[i].Level < stats.AlertsByRule[j].Level
	})
	return stats
}

func applyRecoveryStats(stat *ScenarioStat, targetScenario map[int64]ScenarioDefinition, resultsByTarget map[int64][]model.ProbeResult) {
	var recoveryAt *time.Time
	for _, scenario := range targetScenario {
		if scenario.Name == stat.ScenarioName && scenario.RecoversAt != nil {
			recoveryAt = scenario.RecoversAt
			break
		}
	}
	if recoveryAt == nil {
		return
	}
	var preTotal, preSuccess, postTotal, postSuccess int
	for targetID, scenario := range targetScenario {
		if scenario.Name != stat.ScenarioName {
			continue
		}
		for _, r := range resultsByTarget[targetID] {
			if r.CheckedAt.Before(*recoveryAt) {
				preTotal++
				if r.Success {
					preSuccess++
				}
			} else {
				postTotal++
				if r.Success {
					postSuccess++
				}
			}
		}
	}
	if preTotal == 0 || postTotal == 0 {
		return
	}
	stat.PreRecoverySuccessRate = float64(preSuccess) * 100 / float64(preTotal)
	stat.PostRecoverySuccessRate = float64(postSuccess) * 100 / float64(postTotal)
	stat.RecoveryStatsAvailable = true
}

func buildConclusions(stats []ScenarioStat) []Conclusion {
	conclusions := make([]Conclusion, 0, len(stats))
	for _, stat := range stats {
		status := "PASS"
		reason := "scenario matched expected alert behavior"
		if stat.ResultCount == 0 {
			status = "FAIL"
			reason = "no probe results"
		} else if stat.NegativeSample {
			if stat.FalseAlertTargets > 0 {
				status = "FAIL"
				reason = "negative sample produced alerts"
			} else {
				reason = "negative sample produced no false alerts"
			}
		} else if stat.TargetCount > 0 && stat.CorrectlyAlertedTargets == 0 {
			status = "FAIL"
			reason = "expected alert did not trigger"
		} else if stat.TargetCount > 0 && stat.AlertRecall < 80 {
			status = "WARN"
			reason = "alert recall below 80%"
		}
		conclusions = append(conclusions, Conclusion{
			ScenarioName: stat.ScenarioName,
			Status:       status,
			Reason:       reason,
		})
	}
	return conclusions
}

func scenarioLess(a, b string) bool {
	return endpointLess(a, b)
}
