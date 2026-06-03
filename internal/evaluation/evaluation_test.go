package evaluation

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"gowatch/internal/model"
	"gowatch/internal/rule"
)

func TestInferEndpoint(t *testing.T) {
	cases := map[string]string{
		"http://localhost:9000/ok":         EndpointOK,
		"http://localhost:9000/random-500": EndpointRandom500,
		"http://localhost:9000/slow":       EndpointSlow,
		"http://localhost:9000/timeout":    EndpointTimeout,
		"http://localhost:9000/flaky":      EndpointFlaky,
		"http://localhost:9000/always-500": EndpointAlways500,
		"http://localhost:9000/other":      EndpointUnknown,
		"://bad":                           EndpointUnknown,
	}

	for rawURL, want := range cases {
		if got := InferEndpoint(rawURL); got != want {
			t.Fatalf("InferEndpoint(%q)=%q, want %q", rawURL, got, want)
		}
	}
}

func TestAnalyzeProbeAccuracyAndCoverage(t *testing.T) {
	now := time.Unix(1000, 0)
	data := Dataset{
		Targets: []model.Target{
			target(1, "http://localhost:9000/ok"),
			target(2, "http://localhost:9000/timeout"),
			target(3, "http://localhost:9000/random-500"),
		},
		Results: []model.ProbeResult{
			result(1, "http://localhost:9000/ok", true, 200, 10, now.Add(-9*time.Second)),
			result(1, "http://localhost:9000/ok", true, 200, 10, now.Add(-8*time.Second)),
			result(2, "http://localhost:9000/timeout", false, 0, 800, now.Add(-7*time.Second)),
			result(2, "http://localhost:9000/timeout", false, 0, 800, now.Add(-6*time.Second)),
			result(3, "http://localhost:9000/random-500", true, 200, 10, now.Add(-5*time.Second)),
			result(3, "http://localhost:9000/random-500", false, 500, 10, now.Add(-4*time.Second)),
		},
	}

	report := Analyze(data, Config{LatencyThresholdMS: 1000}, now)

	if report.TotalTargets != 3 {
		t.Fatalf("TotalTargets=%d, want 3", report.TotalTargets)
	}
	if report.TargetsWithResults != 3 || report.TargetsWithoutResults != 0 {
		t.Fatalf("coverage targets with=%d without=%d, want 3/0", report.TargetsWithResults, report.TargetsWithoutResults)
	}
	if report.TotalResults != 6 || report.SuccessCount != 3 || report.FailureCount != 3 {
		t.Fatalf("results total/success/failure=%d/%d/%d, want 6/3/3", report.TotalResults, report.SuccessCount, report.FailureCount)
	}
	if report.TheoreticalSuccessRate != (100+0+70)/3.0 {
		t.Fatalf("TheoreticalSuccessRate=%f", report.TheoreticalSuccessRate)
	}
	if report.ObservedSuccessRate != 50 {
		t.Fatalf("ObservedSuccessRate=%f, want 50", report.ObservedSuccessRate)
	}
}

func TestAnalyzeAlertQualityAndLatency(t *testing.T) {
	now := time.Unix(1000, 0)
	data := Dataset{
		Targets: []model.Target{
			target(1, "http://localhost:9000/ok"),
			target(2, "http://localhost:9000/timeout"),
			target(3, "http://localhost:9000/slow"),
		},
		Results: []model.ProbeResult{
			result(1, "http://localhost:9000/ok", true, 200, 10, now.Add(-30*time.Second)),
			result(2, "http://localhost:9000/timeout", false, 0, 800, now.Add(-20*time.Second)),
			result(3, "http://localhost:9000/slow", true, 200, 1200, now.Add(-10*time.Second)),
		},
		Alerts: []model.Alert{
			alert(1, rule.RuleFailureRate, "warning", now.Add(-25*time.Second)),
			alert(2, rule.RuleFailureRate, "warning", now.Add(-15*time.Second)),
			alert(3, rule.RuleHighLatency, "warning", now.Add(-4*time.Second)),
		},
	}

	report := Analyze(data, Config{LatencyThresholdMS: 1000}, now)

	if report.ExpectedAlertTargets != 2 {
		t.Fatalf("ExpectedAlertTargets=%d, want 2", report.ExpectedAlertTargets)
	}
	if report.CorrectlyAlertedTargets != 2 {
		t.Fatalf("CorrectlyAlertedTargets=%d, want 2", report.CorrectlyAlertedTargets)
	}
	if report.NormalTargets != 1 || report.FalseAlertTargets != 1 {
		t.Fatalf("normal/false alerts=%d/%d, want 1/1", report.NormalTargets, report.FalseAlertTargets)
	}
	if report.AlertRecall != 100 {
		t.Fatalf("AlertRecall=%f, want 100", report.AlertRecall)
	}
	if report.FalsePositiveRate != 100 {
		t.Fatalf("FalsePositiveRate=%f, want 100", report.FalsePositiveRate)
	}
	if report.AverageAlertLatencyMillis != 5500 {
		t.Fatalf("AverageAlertLatencyMillis=%f, want 5500", report.AverageAlertLatencyMillis)
	}
	if report.MaxAlertLatencyMillis != 6000 {
		t.Fatalf("MaxAlertLatencyMillis=%d, want 6000", report.MaxAlertLatencyMillis)
	}
}

func TestAnalyzeUsesTargetScenarioMappingAndPercentiles(t *testing.T) {
	now := time.Unix(2000, 0)
	faultAt := now.Add(-30 * time.Second)
	recoveryAt := now.Add(-10 * time.Second)
	data := Dataset{
		BatchID: "enterprise-test",
		Targets: []model.Target{
			target(1, "http://localhost:9000/other"),
			target(2, "http://localhost:9000/other"),
			target(3, "http://localhost:9000/other"),
		},
		TargetScenarios: map[int64]ScenarioDefinition{
			1: {
				Name:                EndpointBorderlineSlow,
				Description:         "near threshold negative sample",
				ExpectedSuccessRate: 100,
				LatencyMinMS:        820,
				LatencyMaxMS:        1100,
				NegativeSample:      true,
			},
			2: {
				Name:                EndpointAlways500,
				Description:         "persistent failure",
				ExpectedSuccessRate: 0,
				ExpectedAlertRules:  rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure,
				FaultStartsAt:       &faultAt,
			},
			3: {
				Name:                EndpointRecovering,
				Description:         "failure then recovery",
				ExpectedSuccessRate: 60,
				ExpectedAlertRules:  rule.RuleFailureRate,
				FaultStartsAt:       &faultAt,
				RecoversAt:          &recoveryAt,
			},
		},
		Results: []model.ProbeResult{
			result(1, "http://localhost:9000/other", true, 200, 880, now.Add(-25*time.Second)),
			result(1, "http://localhost:9000/other", true, 200, 930, now.Add(-20*time.Second)),
			result(1, "http://localhost:9000/other", true, 200, 1060, now.Add(-15*time.Second)),
			result(2, "http://localhost:9000/other", false, 500, 12, now.Add(-25*time.Second)),
			result(2, "http://localhost:9000/other", false, 500, 14, now.Add(-20*time.Second)),
			result(3, "http://localhost:9000/other", false, 500, 15, now.Add(-25*time.Second)),
			result(3, "http://localhost:9000/other", true, 200, 11, now.Add(-5*time.Second)),
		},
		Alerts: []model.Alert{
			alert(2, rule.RuleFailureRate, "warning", now.Add(-18*time.Second)),
			alert(3, rule.RuleFailureRate, "warning", now.Add(-16*time.Second)),
		},
	}

	report := Analyze(data, Config{LatencyThresholdMS: 1000}, now)

	if report.BatchID != "enterprise-test" {
		t.Fatalf("BatchID=%q", report.BatchID)
	}
	if report.LatencyP95MS != 1060 || report.LatencyP99MS != 1060 {
		t.Fatalf("latency percentiles p95/p99=%d/%d, want 1060/1060", report.LatencyP95MS, report.LatencyP99MS)
	}
	borderline := findScenario(report, EndpointBorderlineSlow)
	if borderline == nil {
		t.Fatal("missing borderline-slow scenario")
	}
	if !borderline.NegativeSample || borderline.FalseAlertTargets != 0 || borderline.FalsePositiveRate != 0 {
		t.Fatalf("borderline negative sample false alerts=%d rate=%f", borderline.FalseAlertTargets, borderline.FalsePositiveRate)
	}
	if borderline.LatencyP95MS != 1060 || borderline.LatencyP99MS != 1060 {
		t.Fatalf("borderline p95/p99=%d/%d", borderline.LatencyP95MS, borderline.LatencyP99MS)
	}
	recovering := findScenario(report, EndpointRecovering)
	if recovering == nil || !recovering.RecoveryStatsAvailable {
		t.Fatalf("missing recovering stats: %#v", recovering)
	}
	if recovering.PreRecoverySuccessRate != 0 || recovering.PostRecoverySuccessRate != 100 {
		t.Fatalf("recovery rates pre/post=%f/%f", recovering.PreRecoverySuccessRate, recovering.PostRecoverySuccessRate)
	}
}

func TestWriteMarkdownStableSections(t *testing.T) {
	now := time.Unix(3000, 0)
	report := Analyze(Dataset{
		BatchID: "enterprise-test",
		Targets: []model.Target{
			target(1, "http://localhost:9000/borderline-slow"),
		},
		Results: []model.ProbeResult{
			result(1, "http://localhost:9000/borderline-slow", true, 200, 920, now.Add(-time.Second)),
		},
		TargetScenarios: map[int64]ScenarioDefinition{
			1: {
				Name:                EndpointBorderlineSlow,
				ExpectedSuccessRate: 100,
				LatencyMinMS:        820,
				LatencyMaxMS:        1100,
				NegativeSample:      true,
			},
		},
	}, Config{LatencyThresholdMS: 1000}, now)

	var buf bytes.Buffer
	if err := WriteMarkdown(&buf, report); err != nil {
		t.Fatalf("WriteMarkdown: %v", err)
	}
	body := buf.String()
	for _, want := range []string{
		"## 测试摘要",
		"## 场景总览",
		"## 正样本场景评价",
		"## 负样本场景评价",
		"## 告警质量",
		"## 告警风暴与去重",
		"## 结论",
		"| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |",
		"| borderline-slow | should not alert |",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("markdown missing %q\n%s", want, body)
		}
	}
}

func target(id int64, rawURL string) model.Target {
	return model.Target{ID: id, Name: "target", URL: rawURL, Method: "GET", Enabled: true}
}

func result(targetID int64, rawURL string, success bool, status int, latency int64, checkedAt time.Time) model.ProbeResult {
	return model.ProbeResult{
		TargetID:   targetID,
		TargetName: "target",
		URL:        rawURL,
		Success:    success,
		StatusCode: status,
		LatencyMS:  latency,
		CheckedAt:  checkedAt,
	}
}

func findScenario(report Report, name string) *ScenarioStat {
	for i := range report.ScenarioStats {
		if report.ScenarioStats[i].ScenarioName == name {
			return &report.ScenarioStats[i]
		}
	}
	return nil
}

func alert(targetID int64, ruleName string, level string, createdAt time.Time) model.Alert {
	return model.Alert{
		TargetID:   targetID,
		TargetName: "target",
		RuleName:   ruleName,
		Level:      level,
		Message:    "test",
		CreatedAt:  createdAt,
	}
}
