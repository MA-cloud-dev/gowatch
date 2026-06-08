package evaluation

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ReportSummary struct {
	CoverageRate        float64
	TotalResults        int
	ObservedSuccessRate float64
	AlertRecall         float64
	FalsePositiveRate   float64
	TotalAlerts         int
	PeakAlertsPerMinute int
	P95LatencyMS        int64
	P99LatencyMS        int64
	ScenarioStatus      map[string]string
}

type CompareReport struct {
	Baseline ReportSummary
	Current  ReportSummary
}

func SummaryFromReport(report Report) ReportSummary {
	status := make(map[string]string, len(report.Conclusions))
	for _, c := range report.Conclusions {
		status[c.ScenarioName] = c.Status
	}
	return ReportSummary{
		CoverageRate:        report.CoverageRate,
		TotalResults:        report.TotalResults,
		ObservedSuccessRate: report.ObservedSuccessRate,
		AlertRecall:         report.AlertRecall,
		FalsePositiveRate:   report.FalsePositiveRate,
		TotalAlerts:         report.StormStats.TotalAlerts,
		PeakAlertsPerMinute: report.StormStats.PeakAlertsPerMinute,
		P95LatencyMS:        report.LatencyP95MS,
		P99LatencyMS:        report.LatencyP99MS,
		ScenarioStatus:      status,
	}
}

func ParseMarkdownSummary(path string) (ReportSummary, error) {
	file, err := os.Open(path)
	if err != nil {
		return ReportSummary{}, err
	}
	defer file.Close()
	return parseMarkdownSummary(file)
}

func parseMarkdownSummary(r io.Reader) (ReportSummary, error) {
	summary := ReportSummary{ScenarioStatus: map[string]string{}}
	section := ""
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "## ") {
			section = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			continue
		}
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cols := markdownColumns(line)
		if len(cols) < 2 || cols[0] == "---" || strings.Contains(cols[0], "metric") {
			continue
		}
		if section == "结论" && len(cols) >= 2 && cols[0] != "scenario" {
			summary.ScenarioStatus[cols[0]] = cols[1]
			continue
		}
		switch cols[0] {
		case "coverage_rate":
			summary.CoverageRate = parsePercent(cols[1])
		case "total_results":
			summary.TotalResults = parseInt(cols[1])
		case "observed_success_rate":
			summary.ObservedSuccessRate = parsePercent(cols[1])
		case "alert_recall":
			summary.AlertRecall = parsePercent(cols[1])
		case "false_positive_rate":
			summary.FalsePositiveRate = parsePercent(cols[1])
		case "total_alerts":
			summary.TotalAlerts = parseInt(cols[1])
		case "peak_alerts_per_minute":
			summary.PeakAlertsPerMinute = parseInt(cols[1])
		case "p95_latency_ms":
			summary.P95LatencyMS = int64(parseInt(cols[1]))
		case "p99_latency_ms":
			summary.P99LatencyMS = int64(parseInt(cols[1]))
		}
	}
	return summary, scanner.Err()
}

func WriteCompareMarkdown(w io.Writer, compare CompareReport) error {
	fmt.Fprintln(w, "# GoWatch Evaluation Compare Report")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 优化说明")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| technique | reason |")
	fmt.Fprintln(w, "|---|---|")
	fmt.Fprintln(w, "| alert aggregation | reduce repeated broadcasts and summarize same-rule same-scope storms |")
	fmt.Fprintln(w, "| scheduler jitter | spread first probes across each target interval to avoid synchronized bursts |")
	fmt.Fprintln(w, "| batch insert | reduce MySQL round trips and disk IO pressure for probe results |")
	fmt.Fprintln(w, "| rule tuning | keep multi-window confirmation and lower sensitivity to short jitter |")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 指标对比")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| metric | baseline | current | delta |")
	fmt.Fprintln(w, "|---|---:|---:|---:|")
	writeComparePercent(w, "coverage_rate", compare.Baseline.CoverageRate, compare.Current.CoverageRate)
	writeCompareInt(w, "total_results", compare.Baseline.TotalResults, compare.Current.TotalResults)
	writeComparePercent(w, "observed_success_rate", compare.Baseline.ObservedSuccessRate, compare.Current.ObservedSuccessRate)
	writeComparePercent(w, "alert_recall", compare.Baseline.AlertRecall, compare.Current.AlertRecall)
	writeComparePercent(w, "false_positive_rate", compare.Baseline.FalsePositiveRate, compare.Current.FalsePositiveRate)
	writeCompareInt(w, "total_alerts", compare.Baseline.TotalAlerts, compare.Current.TotalAlerts)
	writeCompareInt(w, "peak_alerts_per_minute", compare.Baseline.PeakAlertsPerMinute, compare.Current.PeakAlertsPerMinute)
	writeCompareInt64(w, "p95_latency_ms", compare.Baseline.P95LatencyMS, compare.Current.P95LatencyMS)
	writeCompareInt64(w, "p99_latency_ms", compare.Baseline.P99LatencyMS, compare.Current.P99LatencyMS)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 场景变化")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| scenario | baseline | current |")
	fmt.Fprintln(w, "|---|---|---|")
	seen := map[string]bool{}
	for scenario, baseline := range compare.Baseline.ScenarioStatus {
		seen[scenario] = true
		fmt.Fprintf(w, "| %s | %s | %s |\n", escapeMD(scenario), baseline, compare.Current.ScenarioStatus[scenario])
	}
	for scenario, current := range compare.Current.ScenarioStatus {
		if seen[scenario] {
			continue
		}
		fmt.Fprintf(w, "| %s | n/a | %s |\n", escapeMD(scenario), current)
	}
	return nil
}

func markdownColumns(line string) []string {
	raw := strings.Trim(line, "|")
	parts := strings.Split(raw, "|")
	cols := make([]string, 0, len(parts))
	for _, part := range parts {
		cols = append(cols, strings.TrimSpace(part))
	}
	return cols
}

func parsePercent(raw string) float64 {
	return parseFloat(strings.TrimSuffix(raw, "%"))
}

func parseFloat(raw string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	return v
}

func parseInt(raw string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(raw))
	return v
}

func writeComparePercent(w io.Writer, name string, baseline, current float64) {
	fmt.Fprintf(w, "| %s | %s | %s | %s |\n", name, Percent(baseline), Percent(current), Percent(current-baseline))
}

func writeCompareInt(w io.Writer, name string, baseline, current int) {
	fmt.Fprintf(w, "| %s | %d | %d | %+d |\n", name, baseline, current, current-baseline)
}

func writeCompareInt64(w io.Writer, name string, baseline, current int64) {
	fmt.Fprintf(w, "| %s | %d | %d | %+d |\n", name, baseline, current, current-baseline)
}
