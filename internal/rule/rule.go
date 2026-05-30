package rule

import (
	"context"
	"fmt"
	"log"
	"sort"
	"time"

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

type Config struct {
	Interval               time.Duration
	Window                 time.Duration
	DedupWindow            time.Duration
	FailureRateThreshold   int
	ConsecutiveFailures    int
	LatencyThresholdMillis int64
}

type Engine struct {
	store  Storage
	alerts AlertSender
	cfg    Config
}

func NewEngine(store Storage, alerts AlertSender, cfg Config) *Engine {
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
		cfg.ConsecutiveFailures = 3
	}
	if cfg.LatencyThresholdMillis <= 0 {
		cfg.LatencyThresholdMillis = 1000
	}
	return &Engine{store: store, alerts: alerts, cfg: cfg}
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
			continue
		}
		if err := e.alerts.Send(ctx, alert); err != nil {
			return err
		}
	}
	return nil
}

func Evaluate(results []model.ProbeResult, now time.Time, cfg Config) []model.Alert {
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
		failures := 0
		var totalLatency int64
		for _, r := range rows {
			if !r.Success {
				failures++
			}
			totalLatency += r.LatencyMS
		}

		failureRate := failures * 100 / len(rows)
		if failureRate >= cfg.FailureRateThreshold {
			alerts = append(alerts, model.Alert{
				TargetID:   targetID,
				TargetName: targetName,
				RuleName:   RuleFailureRate,
				Level:      "warning",
				Message:    fmt.Sprintf("failure rate %d%% in last window, threshold %d%%", failureRate, cfg.FailureRateThreshold),
				CreatedAt:  now,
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
				TargetName: targetName,
				RuleName:   RuleConsecutiveFailure,
				Level:      "critical",
				Message:    fmt.Sprintf("consecutive failures %d, threshold %d", consecutive, cfg.ConsecutiveFailures),
				CreatedAt:  now,
			})
		}

		avgLatency := totalLatency / int64(len(rows))
		if avgLatency >= cfg.LatencyThresholdMillis {
			alerts = append(alerts, model.Alert{
				TargetID:   targetID,
				TargetName: targetName,
				RuleName:   RuleHighLatency,
				Level:      "warning",
				Message:    fmt.Sprintf("average latency %dms in last window, threshold %dms", avgLatency, cfg.LatencyThresholdMillis),
				CreatedAt:  now,
			})
		}
	}

	return alerts
}
