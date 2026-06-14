package rule

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"gowatch/internal/metrics"
	"gowatch/internal/model"
)

const (
	RuleFailureRate        = "failure_rate"
	RuleConsecutiveFailure = "consecutive_failures"
	RuleHighLatency        = "high_latency"
)

type Storage interface {
	ListWindowResults(ctx context.Context, since time.Time) ([]model.ProbeResult, error)
	RecentAlertExists(ctx context.Context, targetID int64, ruleName string, since time.Time) (bool, error)
}

type AlertSender interface {
	Send(ctx context.Context, alert model.Alert) error
}

type RunningSource interface {
	IsRunning() bool
}

type Config struct {
	Interval               time.Duration
	Window                 time.Duration
	DedupWindow            time.Duration
	FailureRateThreshold   int
	ConsecutiveFailures    int
	LatencyThresholdMillis int64
	MinSamples             int
	ConfirmWindows         int
	RequiredBadWindows     int
}

type Engine struct {
	store   Storage
	alerts  AlertSender
	cfg     Config
	metrics *metrics.Counters
	running RunningSource
}

func NewEngine(store Storage, alerts AlertSender, cfg Config, counters ...*metrics.Counters) *Engine {
	cfg = normalizeConfig(cfg)
	var m *metrics.Counters
	if len(counters) > 0 {
		m = counters[0]
	}
	return &Engine{store: store, alerts: alerts, cfg: cfg, metrics: m}
}

func (e *Engine) WithRunningSource(running RunningSource) *Engine {
	e.running = running
	return e
}

func normalizeConfig(cfg Config) Config {
	if cfg.Interval <= 0 {
		cfg.Interval = 10 * time.Second
	}
	if cfg.Window <= 0 {
		cfg.Window = 60 * time.Second
	}
	if cfg.DedupWindow <= 0 {
		cfg.DedupWindow = 60 * time.Second
	}
	if cfg.FailureRateThreshold <= 0 {
		cfg.FailureRateThreshold = 20
	}
	if cfg.ConsecutiveFailures <= 0 {
		cfg.ConsecutiveFailures = 5
	}
	if cfg.LatencyThresholdMillis <= 0 {
		cfg.LatencyThresholdMillis = 1000
	}
	if cfg.MinSamples <= 0 {
		cfg.MinSamples = 10
	}
	if cfg.ConfirmWindows <= 0 {
		cfg.ConfirmWindows = 3
	}
	if cfg.RequiredBadWindows <= 0 {
		cfg.RequiredBadWindows = 2
	}
	if cfg.RequiredBadWindows > cfg.ConfirmWindows {
		cfg.RequiredBadWindows = cfg.ConfirmWindows
	}
	return cfg
}

func (e *Engine) Run(ctx context.Context) {
	ticker := time.NewTicker(e.cfg.Interval)
	defer ticker.Stop()

	if err := e.RunOnce(ctx, time.Now()); err != nil {
		log.Printf("rule initial run failed: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if err := e.RunOnce(ctx, now); err != nil {
				log.Printf("rule run failed: %v", err)
			}
		}
	}
}

func (e *Engine) RunOnce(ctx context.Context, now time.Time) error {
	if e.running != nil && !e.running.IsRunning() {
		return nil
	}

	results, err := e.store.ListWindowResults(ctx, now.Add(-e.cfg.Window))
	if err != nil {
		return err
	}

	alerts := Evaluate(results, now, e.cfg)
	for _, alert := range alerts {
		exists, err := e.store.RecentAlertExists(ctx, alert.TargetID, alert.RuleName, now.Add(-e.cfg.DedupWindow))
		if err != nil {
			return err
		}
		if exists {
			if e.metrics != nil {
				e.metrics.IncAlertDedupSkip()
			}
			continue
		}
		if err := e.alerts.Send(ctx, alert); err != nil {
			return err
		}
	}
	return nil
}

func Evaluate(results []model.ProbeResult, now time.Time, cfg Config) []model.Alert {
	cfg = normalizeConfig(cfg)

	byTarget := make(map[int64][]model.ProbeResult)
	for _, r := range results {
		byTarget[r.TargetID] = append(byTarget[r.TargetID], r)
	}

	alerts := make([]model.Alert, 0)
	for targetID, rows := range byTarget {
		sort.Slice(rows, func(i, j int) bool {
			return rows[i].CheckedAt.Before(rows[j].CheckedAt)
		})
		if len(rows) == 0 {
			continue
		}

		targetName := rows[len(rows)-1].TargetName
		targetJob := normalizeJob(rows[len(rows)-1].TargetJob)
		minSamples := effectiveMinSamples(rows, cfg)
		if len(rows) < minSamples {
			continue
		}

		failures := 0
		for _, r := range rows {
			if !r.Success {
				failures++
			}
		}

		failureRate := failures * 100 / len(rows)
		failureBadWindows := countFailureRateBadWindows(rows, cfg)
		if failureRate >= cfg.FailureRateThreshold && failureBadWindows >= cfg.RequiredBadWindows {
			alerts = append(alerts, model.Alert{
				TargetID:   targetID,
				TargetJob:  targetJob,
				TargetName: targetName,
				RuleName:   RuleFailureRate,
				Level:      "warning",
				Message: fmt.Sprintf("failure rate %d%% in last window, bad windows %d/%d, threshold %d%%",
					failureRate, failureBadWindows, cfg.ConfirmWindows, cfg.FailureRateThreshold),
				CreatedAt: now,
			})
		}

		consecutive := 0
		for i := len(rows) - 1; i >= 0; i-- {
			if rows[i].Success {
				break
			}
			consecutive++
		}
		if consecutive >= cfg.ConsecutiveFailures {
			alerts = append(alerts, model.Alert{
				TargetID:   targetID,
				TargetJob:  targetJob,
				TargetName: targetName,
				RuleName:   RuleConsecutiveFailure,
				Level:      "critical",
				Message:    fmt.Sprintf("consecutive failures %d, threshold %d", consecutive, cfg.ConsecutiveFailures),
				CreatedAt:  now,
			})
		}

		avgSuccessLatency, hasSuccessLatency := averageSuccessLatency(rows)
		latencyBadWindows := countLatencyBadWindows(rows, cfg)
		if hasSuccessLatency && avgSuccessLatency >= cfg.LatencyThresholdMillis && latencyBadWindows >= cfg.RequiredBadWindows {
			alerts = append(alerts, model.Alert{
				TargetID:   targetID,
				TargetJob:  targetJob,
				TargetName: targetName,
				RuleName:   RuleHighLatency,
				Level:      "warning",
				Message: fmt.Sprintf("average success latency bad windows %d/%d, threshold %dms",
					latencyBadWindows, cfg.ConfirmWindows, cfg.LatencyThresholdMillis),
				CreatedAt: now,
			})
		}
	}

	return alerts
}

func normalizeJob(job string) string {
	job = strings.TrimSpace(job)
	if job == "" {
		return "default"
	}
	return job
}

func averageSuccessLatency(rows []model.ProbeResult) (int64, bool) {
	var totalLatency int64
	successes := 0
	for _, r := range rows {
		if !r.Success {
			continue
		}
		totalLatency += r.LatencyMS
		successes++
	}
	if successes == 0 {
		return 0, false
	}
	return totalLatency / int64(successes), true
}

func effectiveMinSamples(rows []model.ProbeResult, cfg Config) int {
	if len(rows) < 2 || cfg.MinSamples <= cfg.RequiredBadWindows {
		return cfg.MinSamples
	}

	intervals := make([]time.Duration, 0, len(rows)-1)
	for i := 1; i < len(rows); i++ {
		d := rows[i].CheckedAt.Sub(rows[i-1].CheckedAt)
		if d > 0 {
			intervals = append(intervals, d)
		}
	}
	if len(intervals) == 0 {
		return cfg.MinSamples
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i] < intervals[j]
	})

	medianInterval := intervals[len(intervals)/2]
	if medianInterval <= 0 {
		return cfg.MinSamples
	}
	feasibleSamples := int(cfg.Window / medianInterval)
	if feasibleSamples < cfg.RequiredBadWindows {
		feasibleSamples = cfg.RequiredBadWindows
	}
	if feasibleSamples < cfg.MinSamples {
		return feasibleSamples
	}
	return cfg.MinSamples
}

func countFailureRateBadWindows(rows []model.ProbeResult, cfg Config) int {
	bad := 0
	for _, bucket := range splitConfirmWindows(rows, cfg.ConfirmWindows) {
		if len(bucket) == 0 {
			continue
		}
		failures := 0
		for _, r := range bucket {
			if !r.Success {
				failures++
			}
		}
		if failures*100/len(bucket) >= cfg.FailureRateThreshold {
			bad++
		}
	}
	return bad
}

func countLatencyBadWindows(rows []model.ProbeResult, cfg Config) int {
	bad := 0
	for _, bucket := range splitConfirmWindows(rows, cfg.ConfirmWindows) {
		var totalLatency int64
		successes := 0
		for _, r := range bucket {
			if !r.Success {
				continue
			}
			totalLatency += r.LatencyMS
			successes++
		}
		if successes == 0 {
			continue
		}
		if totalLatency/int64(successes) >= cfg.LatencyThresholdMillis {
			bad++
		}
	}
	return bad
}

func splitConfirmWindows(rows []model.ProbeResult, windows int) [][]model.ProbeResult {
	if len(rows) == 0 {
		return nil
	}
	if windows <= 1 {
		return [][]model.ProbeResult{rows}
	}

	start := rows[0].CheckedAt
	end := rows[len(rows)-1].CheckedAt
	span := end.Sub(start)
	if span <= 0 {
		return [][]model.ProbeResult{rows}
	}

	buckets := make([][]model.ProbeResult, windows)
	for _, r := range rows {
		idx := int(r.CheckedAt.Sub(start) * time.Duration(windows) / span)
		if idx >= windows {
			idx = windows - 1
		}
		if idx < 0 {
			idx = 0
		}
		buckets[idx] = append(buckets[idx], r)
	}
	return buckets
}
