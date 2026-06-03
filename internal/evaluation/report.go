package evaluation

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"
)

func WriteText(w io.Writer, r Report) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	fmt.Fprintln(tw, "GoWatch Evaluation Report")
	fmt.Fprintln(tw, "=========================")
	fmt.Fprintf(tw, "generated_at:\t%s\n", r.GeneratedAt.Format(time.RFC3339))
	if r.Since == nil {
		fmt.Fprintln(tw, "window:\tall")
	} else {
		fmt.Fprintf(tw, "window_since:\t%s\n", r.Since.Format(time.RFC3339))
	}

	fmt.Fprintln(tw)
	fmt.Fprintln(tw, "Target Coverage")
	fmt.Fprintln(tw, "---------------")
	fmt.Fprintf(tw, "total_targets:\t%d\n", r.TotalTargets)
	fmt.Fprintf(tw, "targets_with_results:\t%d\n", r.TargetsWithResults)
	fmt.Fprintf(tw, "targets_without_results:\t%d\n", r.TargetsWithoutResults)
	fmt.Fprintf(tw, "coverage_rate:\t%s\n", Percent(r.CoverageRate))

	fmt.Fprintln(tw)
	fmt.Fprintln(tw, "Probe Accuracy")
	fmt.Fprintln(tw, "--------------")
	fmt.Fprintf(tw, "total_results:\t%d\n", r.TotalResults)
	fmt.Fprintf(tw, "success_count:\t%d\n", r.SuccessCount)
	fmt.Fprintf(tw, "failure_count:\t%d\n", r.FailureCount)
	fmt.Fprintf(tw, "theoretical_success_rate:\t%s\n", Percent(r.TheoreticalSuccessRate))
	fmt.Fprintf(tw, "observed_success_rate:\t%s\n", Percent(r.ObservedSuccessRate))
	fmt.Fprintf(tw, "success_rate_deviation:\t%s\n", Percent(r.SuccessRateDeviation))
	fmt.Fprintf(tw, "overall_avg_latency_ms:\t%.2f\n", r.OverallAverageLatencyMS)
	fmt.Fprintf(tw, "p95_latency_ms:\t%d\n", r.LatencyP95MS)
	fmt.Fprintf(tw, "p99_latency_ms:\t%d\n", r.LatencyP99MS)

	fmt.Fprintln(tw)
	fmt.Fprintln(tw, "Endpoint Breakdown")
	fmt.Fprintln(tw, "------------------")
	fmt.Fprintln(tw, "endpoint\ttargets\tresults\texpected_success\tobserved_success\tfailure_rate\tavg_latency_ms\talerted_targets\tcorrect_alerts\tfalse_alerts")
	for _, stat := range r.EndpointStats {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%s\t%s\t%s\t%.2f\t%d\t%d\t%d\n",
			stat.Endpoint,
			stat.TargetCount,
			stat.ResultCount,
			Percent(stat.ExpectedSuccessRate),
			Percent(stat.ObservedSuccessRate),
			Percent(stat.FailureRate),
			stat.AverageLatencyMillis,
			stat.AlertedTargets,
			stat.CorrectlyAlertedTargets,
			stat.FalseAlertTargets,
		)
	}

	fmt.Fprintln(tw)
	fmt.Fprintln(tw, "Alert Quality")
	fmt.Fprintln(tw, "-------------")
	fmt.Fprintf(tw, "expected_alert_targets:\t%d\n", r.ExpectedAlertTargets)
	fmt.Fprintf(tw, "correctly_alerted_targets:\t%d\n", r.CorrectlyAlertedTargets)
	fmt.Fprintf(tw, "alert_recall:\t%s\n", Percent(r.AlertRecall))
	fmt.Fprintf(tw, "normal_targets:\t%d\n", r.NormalTargets)
	fmt.Fprintf(tw, "false_alert_targets:\t%d\n", r.FalseAlertTargets)
	fmt.Fprintf(tw, "false_positive_rate:\t%s\n", Percent(r.FalsePositiveRate))
	fmt.Fprintf(tw, "avg_alert_latency_ms:\t%.2f\n", r.AverageAlertLatencyMillis)
	fmt.Fprintf(tw, "max_alert_latency_ms:\t%d\n", r.MaxAlertLatencyMillis)

	fmt.Fprintln(tw)
	fmt.Fprintln(tw, "Alert Rule Coverage")
	fmt.Fprintln(tw, "-------------------")
	if len(r.AlertRuleStats) == 0 {
		fmt.Fprintln(tw, "no alerts")
	} else {
		fmt.Fprintln(tw, "endpoint\trule\tlevel\tcount")
		for _, stat := range r.AlertRuleStats {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\n", stat.Endpoint, stat.RuleName, stat.Level, stat.Count)
		}
	}

	return tw.Flush()
}

func WriteMarkdown(w io.Writer, r Report) error {
	if _, err := fmt.Fprintln(w, "# GoWatch Enterprise Evaluation Report"); err != nil {
		return err
	}
	writeLine(w)
	writeKV(w, "generated_at", r.GeneratedAt.Format(time.RFC3339))
	if r.Since == nil {
		writeKV(w, "window", "all")
	} else {
		writeKV(w, "window_since", r.Since.Format(time.RFC3339))
	}
	writeKV(w, "seed_batch", emptyAsNA(r.BatchID))

	writeLine(w)
	fmt.Fprintln(w, "## 测试摘要")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| metric | value |")
	fmt.Fprintln(w, "|---|---:|")
	fmt.Fprintf(w, "| total_targets | %d |\n", r.TotalTargets)
	fmt.Fprintf(w, "| total_results | %d |\n", r.TotalResults)
	fmt.Fprintf(w, "| targets_with_results | %d |\n", r.TargetsWithResults)
	fmt.Fprintf(w, "| targets_without_results | %d |\n", r.TargetsWithoutResults)
	fmt.Fprintf(w, "| coverage_rate | %s |\n", Percent(r.CoverageRate))
	fmt.Fprintf(w, "| observed_success_rate | %s |\n", Percent(r.ObservedSuccessRate))
	fmt.Fprintf(w, "| failure_rate | %s |\n", Percent(rate(r.FailureCount, r.TotalResults)))
	fmt.Fprintf(w, "| avg_latency_ms | %.2f |\n", r.OverallAverageLatencyMS)
	fmt.Fprintf(w, "| p95_latency_ms | %d |\n", r.LatencyP95MS)
	fmt.Fprintf(w, "| p99_latency_ms | %d |\n", r.LatencyP99MS)

	writeLine(w)
	fmt.Fprintln(w, "## 场景总览")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |")
	fmt.Fprintln(w, "|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|")
	for _, stat := range r.ScenarioStats {
		fmt.Fprintf(w, "| %s | %d | %d | %s | %s | %s | %.2f | %d | %d | %s | %d | %s | %d | %s |\n",
			escapeMD(stat.ScenarioName),
			stat.TargetCount,
			stat.ResultCount,
			Percent(stat.ExpectedSuccessRate),
			Percent(stat.ObservedSuccessRate),
			escapeMD(stat.ExpectedLatencyRange),
			stat.AverageLatencyMillis,
			stat.LatencyP95MS,
			stat.LatencyP99MS,
			escapeMD(emptyAsNone(stat.ExpectedAlertRules)),
			stat.AlertedTargets,
			Percent(stat.AlertRecall),
			stat.FalseAlertTargets,
			Percent(stat.FalsePositiveRate),
		)
	}

	writeLine(w)
	fmt.Fprintln(w, "## 正样本场景评价")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |")
	fmt.Fprintln(w, "|---|---|---:|---|---|---|---:|---:|---:|")
	for _, stat := range r.ScenarioStats {
		if stat.NegativeSample || stat.ExpectedAlertRules == "" {
			continue
		}
		fmt.Fprintf(w, "| %s | %s | %d | %s | %s | %s | %s | %s | %s |\n",
			escapeMD(stat.ScenarioName),
			escapeMD(stat.ExpectedAlertRules),
			stat.CorrectlyAlertedTargets,
			formatTime(stat.FirstFaultAt),
			formatTime(stat.RecoveryAt),
			formatTime(stat.FirstAlertAt),
			formatLatency(stat.AlertLatencyMillis, stat.AlertLatencyAvailable),
			formatPercent(stat.PreRecoverySuccessRate, stat.RecoveryStatsAvailable),
			formatPercent(stat.PostRecoverySuccessRate, stat.RecoveryStatsAvailable),
		)
	}

	writeLine(w)
	fmt.Fprintln(w, "## 负样本场景评价")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |")
	fmt.Fprintln(w, "|---|---|---:|---:|---:|---:|---:|---:|---:|---:|")
	for _, stat := range r.ScenarioStats {
		if !stat.NegativeSample {
			continue
		}
		fmt.Fprintf(w, "| %s | should not alert | %d | %d | %d | %d | %s | %.2f | %d | %d |\n",
			escapeMD(stat.ScenarioName),
			stat.TargetCount,
			stat.ResultCount,
			stat.AlertedTargets,
			stat.FalseAlertTargets,
			Percent(stat.FalsePositiveRate),
			stat.AverageLatencyMillis,
			stat.LatencyP95MS,
			stat.LatencyP99MS,
		)
	}

	writeLine(w)
	fmt.Fprintln(w, "## 告警质量")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| metric | value |")
	fmt.Fprintln(w, "|---|---:|")
	fmt.Fprintf(w, "| expected_alert_targets | %d |\n", r.ExpectedAlertTargets)
	fmt.Fprintf(w, "| correctly_alerted_targets | %d |\n", r.CorrectlyAlertedTargets)
	fmt.Fprintf(w, "| alert_recall | %s |\n", Percent(r.AlertRecall))
	fmt.Fprintf(w, "| false_alert_targets | %d |\n", r.FalseAlertTargets)
	fmt.Fprintf(w, "| false_positive_rate | %s |\n", Percent(r.FalsePositiveRate))
	fmt.Fprintf(w, "| avg_alert_latency_ms | %.2f |\n", r.AverageAlertLatencyMillis)
	fmt.Fprintf(w, "| max_alert_latency_ms | %d |\n", r.MaxAlertLatencyMillis)

	writeLine(w)
	fmt.Fprintln(w, "## 告警风暴与去重")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| metric | value |")
	fmt.Fprintln(w, "|---|---:|")
	fmt.Fprintf(w, "| total_alerts | %d |\n", r.StormStats.TotalAlerts)
	fmt.Fprintf(w, "| deduplicated_targets | %d |\n", r.StormStats.DeduplicatedTargets)
	fmt.Fprintf(w, "| peak_alerts_per_minute | %d |\n", r.StormStats.PeakAlertsPerMinute)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| rule | level | count |")
	fmt.Fprintln(w, "|---|---|---:|")
	for _, stat := range r.StormStats.AlertsByRule {
		fmt.Fprintf(w, "| %s | %s | %d |\n", escapeMD(stat.RuleName), escapeMD(stat.Level), stat.Count)
	}

	writeLine(w)
	fmt.Fprintln(w, "## 结论")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| scenario | status | reason |")
	fmt.Fprintln(w, "|---|---|---|")
	for _, c := range r.Conclusions {
		fmt.Fprintf(w, "| %s | %s | %s |\n", escapeMD(c.ScenarioName), c.Status, escapeMD(c.Reason))
	}
	return nil
}

func writeLine(w io.Writer) {
	fmt.Fprintln(w)
}

func writeKV(w io.Writer, key, value string) {
	fmt.Fprintf(w, "**%s:** `%s`\n", key, value)
}

func rate(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) * 100 / float64(d)
}

func emptyAsNA(v string) string {
	if strings.TrimSpace(v) == "" {
		return "n/a"
	}
	return v
}

func emptyAsNone(v string) string {
	if strings.TrimSpace(v) == "" {
		return "none"
	}
	return v
}

func escapeMD(v string) string {
	v = strings.ReplaceAll(v, "|", "\\|")
	v = strings.ReplaceAll(v, "\n", " ")
	return v
}

func formatTime(t *time.Time) string {
	if t == nil {
		return "n/a"
	}
	return t.Format(time.RFC3339)
}

func formatLatency(v int64, ok bool) string {
	if !ok {
		return "n/a"
	}
	return fmt.Sprintf("%d", v)
}

func formatPercent(v float64, ok bool) string {
	if !ok {
		return "n/a"
	}
	return Percent(v)
}
