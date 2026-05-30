package rule

import (
	"testing"
	"time"

	"gowatch/internal/model"
)

func TestEvaluateFailureRateAndConsecutiveFailures(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := Config{
		FailureRateThreshold:   20,
		ConsecutiveFailures:    3,
		LatencyThresholdMillis: 1000,
	}
	results := []model.ProbeResult{
		row(1, "checkout", true, 100, now.Add(-50*time.Second)),
		row(1, "checkout", false, 100, now.Add(-40*time.Second)),
		row(1, "checkout", false, 100, now.Add(-30*time.Second)),
		row(1, "checkout", false, 100, now.Add(-20*time.Second)),
	}

	alerts := Evaluate(results, now, cfg)
	if !hasRule(alerts, RuleFailureRate) {
		t.Fatalf("expected %s alert, got %#v", RuleFailureRate, alerts)
	}
	if !hasRule(alerts, RuleConsecutiveFailure) {
		t.Fatalf("expected %s alert, got %#v", RuleConsecutiveFailure, alerts)
	}
}

func TestEvaluateHighLatency(t *testing.T) {
	now := time.Unix(1000, 0)
	cfg := Config{
		FailureRateThreshold:   20,
		ConsecutiveFailures:    3,
		LatencyThresholdMillis: 1000,
	}
	results := []model.ProbeResult{
		row(2, "payment", true, 1200, now.Add(-20*time.Second)),
		row(2, "payment", true, 1400, now.Add(-10*time.Second)),
	}

	alerts := Evaluate(results, now, cfg)
	if !hasRule(alerts, RuleHighLatency) {
		t.Fatalf("expected %s alert, got %#v", RuleHighLatency, alerts)
	}
	if hasRule(alerts, RuleFailureRate) {
		t.Fatalf("unexpected failure-rate alert: %#v", alerts)
	}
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
