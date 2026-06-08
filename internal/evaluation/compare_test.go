package evaluation

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseMarkdownSummaryAndWriteCompare(t *testing.T) {
	body := strings.NewReader(`# GoWatch Enterprise Evaluation Report

## 测试摘要

| metric | value |
|---|---:|
| total_results | 100 |
| coverage_rate | 99.00% |
| observed_success_rate | 80.00% |
| p95_latency_ms | 123 |
| p99_latency_ms | 456 |

## 告警质量

| metric | value |
|---|---:|
| alert_recall | 90.00% |
| false_positive_rate | 20.00% |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 50 |
| peak_alerts_per_minute | 10 |

## 结论

| scenario | status | reason |
|---|---|---|
| ok | FAIL | noisy |
`)

	baseline, err := parseMarkdownSummary(body)
	if err != nil {
		t.Fatalf("parseMarkdownSummary: %v", err)
	}
	if baseline.TotalResults != 100 || baseline.FalsePositiveRate != 20 || baseline.ScenarioStatus["ok"] != "FAIL" {
		t.Fatalf("baseline=%#v", baseline)
	}

	var out bytes.Buffer
	err = WriteCompareMarkdown(&out, CompareReport{
		Baseline: baseline,
		Current: ReportSummary{
			TotalResults:      200,
			FalsePositiveRate: 5,
			AlertRecall:       95,
			ScenarioStatus:    map[string]string{"ok": "PASS"},
		},
	})
	if err != nil {
		t.Fatalf("WriteCompareMarkdown: %v", err)
	}
	text := out.String()
	for _, want := range []string{"## 优化说明", "| false_positive_rate | 20.00% | 5.00% | -15.00% |", "| ok | FAIL | PASS |"} {
		if !strings.Contains(text, want) {
			t.Fatalf("compare report missing %q\n%s", want, text)
		}
	}
}
