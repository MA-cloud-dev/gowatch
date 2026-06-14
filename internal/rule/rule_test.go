package rule

import (
	"context"
	"testing"
	"time"

	"gowatch/internal/model"
)

func TestEvaluateSustainedFailureRateAndConsecutiveFailures(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	results := rows(1, "checkout", now, []bool{
		false, false, false, false,
		false, false, false, false,
		false, false, false, false,
	}, 100)

	alerts := Evaluate(results, now, cfg)
	if !hasRule(alerts, RuleFailureRate) {
		t.Fatalf("expected %s alert, got %#v", RuleFailureRate, alerts)
	}
	if !hasRule(alerts, RuleConsecutiveFailure) {
		t.Fatalf("expected %s alert, got %#v", RuleConsecutiveFailure, alerts)
	}
}

func TestEvaluateSingleBadWindowDoesNotTriggerFailureRate(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	results := rows(1, "checkout", now, []bool{
		true, true, true, true,
		true, true, true, true,
		true, false, false, false,
	}, 100)

	alerts := Evaluate(results, now, cfg)
	if hasRule(alerts, RuleFailureRate) {
		t.Fatalf("unexpected %s alert for one bad sub-window: %#v", RuleFailureRate, alerts)
	}
	if hasRule(alerts, RuleConsecutiveFailure) {
		t.Fatalf("unexpected %s alert for three consecutive failures: %#v", RuleConsecutiveFailure, alerts)
	}
}

func TestEvaluateMinorFlakyDoesNotTrigger(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	results := rows(1, "minor-flaky", now, []bool{
		true, true, true, true,
		true, false, true, true,
		true, true, true, true,
	}, 100)

	alerts := Evaluate(results, now, cfg)
	if len(alerts) != 0 {
		t.Fatalf("expected no alerts for minor flaky target, got %#v", alerts)
	}
}

func TestEvaluateConsecutiveFailuresRequiresFive(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	threeFailures := rows(1, "checkout", now, []bool{
		true, true, true, true,
		true, true, true, true,
		true, false, false, false,
	}, 100)
	if alerts := Evaluate(threeFailures, now, cfg); hasRule(alerts, RuleConsecutiveFailure) {
		t.Fatalf("unexpected %s alert for three consecutive failures: %#v", RuleConsecutiveFailure, alerts)
	}

	fiveFailures := rows(1, "checkout", now, []bool{
		true, true, true, true,
		true, true, true,
		false, false, false, false, false,
	}, 100)
	if alerts := Evaluate(fiveFailures, now, cfg); !hasRule(alerts, RuleConsecutiveFailure) {
		t.Fatalf("expected %s alert for five consecutive failures, got %#v", RuleConsecutiveFailure, alerts)
	}
}

func TestEvaluateSustainedHighLatency(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	results := latencyRows(2, "payment", now, []int64{
		1200, 1300, 1250, 1220,
		1400, 1350, 1300, 1450,
		780, 820, 800, 790,
	})

	alerts := Evaluate(results, now, cfg)
	if !hasRule(alerts, RuleHighLatency) {
		t.Fatalf("expected %s alert, got %#v", RuleHighLatency, alerts)
	}
	if hasRule(alerts, RuleFailureRate) {
		t.Fatalf("unexpected failure-rate alert: %#v", alerts)
	}
}

func TestEvaluateLowFrequencySustainedFailureRate(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	results := spacedRows(3, "dependency-failure", now, 10*time.Second, []bool{
		false, false, false, false, false, false,
	}, 100)

	alerts := Evaluate(results, now, cfg)
	if !hasRule(alerts, RuleFailureRate) {
		t.Fatalf("expected %s alert for low-frequency sustained failure, got %#v", RuleFailureRate, alerts)
	}
	if !hasRule(alerts, RuleConsecutiveFailure) {
		t.Fatalf("expected %s alert for low-frequency sustained failure, got %#v", RuleConsecutiveFailure, alerts)
	}
}

func TestEvaluateLowFrequencySustainedHighLatency(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	results := spacedLatencyRows(4, "slow", now, 10*time.Second, []int64{
		1200, 1300, 1250, 1220, 1400, 1350,
	})

	alerts := Evaluate(results, now, cfg)
	if !hasRule(alerts, RuleHighLatency) {
		t.Fatalf("expected %s alert for low-frequency sustained latency, got %#v", RuleHighLatency, alerts)
	}
}

func TestEvaluateBorderlineSlowDoesNotTriggerHighLatency(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := enterpriseRuleConfig()
	results := latencyRows(2, "borderline", now, []int64{
		520, 560, 610, 580,
		760, 810, 840, 790,
		1090, 1060, 1040, 1030,
	})

	alerts := Evaluate(results, now, cfg)
	if hasRule(alerts, RuleHighLatency) {
		t.Fatalf("unexpected %s alert for borderline latency: %#v", RuleHighLatency, alerts)
	}
}

type fakeRuleStore struct {
	listCalls int
}

func (f *fakeRuleStore) ListWindowResults(ctx context.Context, since time.Time) ([]model.ProbeResult, error) {
	f.listCalls++
	return nil, nil
}

func (f *fakeRuleStore) RecentAlertExists(ctx context.Context, targetID int64, ruleName string, since time.Time) (bool, error) {
	return false, nil
}

type fakeAlertSender struct {
	sent int
}

func (f *fakeAlertSender) Send(ctx context.Context, alert model.Alert) error {
	f.sent++
	return nil
}

type staticRunningSource bool

func (s staticRunningSource) IsRunning() bool {
	return bool(s)
}

func TestEngineRunOnceSkipsStorageWhenSystemStopped(t *testing.T) {
	store := &fakeRuleStore{}
	alerts := &fakeAlertSender{}
	engine := NewEngine(store, alerts, Config{}).WithRunningSource(staticRunningSource(false))

	if err := engine.RunOnce(context.Background(), time.Now()); err != nil {
		t.Fatalf("run once: %v", err)
	}
	if store.listCalls != 0 {
		t.Fatalf("list calls=%d, want 0", store.listCalls)
	}
	if alerts.sent != 0 {
		t.Fatalf("sent alerts=%d, want 0", alerts.sent)
	}
}

func enterpriseRuleConfig() Config {
	return Config{
		FailureRateThreshold:   20,
		ConsecutiveFailures:    5,
		LatencyThresholdMillis: 1000,
		MinSamples:             10,
		ConfirmWindows:         3,
		RequiredBadWindows:     2,
	}
}

func rows(targetID int64, name string, now time.Time, successes []bool, latency int64) []model.ProbeResult {
	out := make([]model.ProbeResult, 0, len(successes))
	for i, success := range successes {
		out = append(out, row(targetID, name, success, latency, now.Add(time.Duration(-55+i*5)*time.Second)))
	}
	return out
}

func latencyRows(targetID int64, name string, now time.Time, latencies []int64) []model.ProbeResult {
	out := make([]model.ProbeResult, 0, len(latencies))
	for i, latency := range latencies {
		out = append(out, row(targetID, name, true, latency, now.Add(time.Duration(-55+i*5)*time.Second)))
	}
	return out
}

func spacedRows(targetID int64, name string, now time.Time, interval time.Duration, successes []bool, latency int64) []model.ProbeResult {
	out := make([]model.ProbeResult, 0, len(successes))
	start := now.Add(-time.Duration(len(successes)-1) * interval)
	for i, success := range successes {
		out = append(out, row(targetID, name, success, latency, start.Add(time.Duration(i)*interval)))
	}
	return out
}

func spacedLatencyRows(targetID int64, name string, now time.Time, interval time.Duration, latencies []int64) []model.ProbeResult {
	out := make([]model.ProbeResult, 0, len(latencies))
	start := now.Add(-time.Duration(len(latencies)-1) * interval)
	for i, latency := range latencies {
		out = append(out, row(targetID, name, true, latency, start.Add(time.Duration(i)*interval)))
	}
	return out
}

func row(targetID int64, name string, success bool, latency int64, checkedAt time.Time) model.ProbeResult {
	return model.ProbeResult{
		TargetID:   targetID,
		TargetName: name,
		URL:        "http://example.com",
		Success:    success,
		StatusCode: 200,
		LatencyMS:  latency,
		CheckedAt:  checkedAt,
	}
}

func hasRule(alerts []model.Alert, ruleName string) bool {
	for _, a := range alerts {
		if a.RuleName == ruleName {
			return true
		}
	}
	return false
}
