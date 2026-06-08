package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gowatch/internal/config"
	"gowatch/internal/evaluation"
)

func main() {
	configPath := flag.String("config", "config.json", "path to config json")
	sinceFlag := flag.String("since", "10m", "evaluation window, for example 10m, 1h, or all")
	format := flag.String("format", "text", "report format: text or md")
	out := flag.String("out", "", "report output path, stdout when empty")
	batch := flag.String("batch", "latest", "mock scenario batch id, latest, all, or empty for legacy URL inference")
	baselineReport := flag.String("baseline-report", "", "baseline markdown report path used for compare mode")
	compareOut := flag.String("compare-out", "", "compare markdown report output path")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	since, err := parseSince(*sinceFlag, time.Now())
	if err != nil {
		log.Fatalf("parse since: %v", err)
	}

	repo, err := evaluation.Open(cfg.MySQLDSN, cfg.StorageMaxOpenConns, cfg.StorageMaxIdleConns, cfg.StorageConnMaxLifetime())
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer repo.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := repo.InitEvaluationSchema(ctx); err != nil {
		log.Fatalf("init evaluation schema: %v", err)
	}

	data, err := repo.LoadBatch(ctx, since, strings.TrimSpace(*batch))
	if err != nil {
		log.Fatalf("load evaluation data: %v", err)
	}

	report := evaluation.Analyze(data, evaluation.Config{
		LatencyThresholdMS: cfg.LatencyThresholdMS,
	}, time.Now())

	var writer *os.File
	if strings.TrimSpace(*out) == "" {
		writer = os.Stdout
	} else {
		if err := mkdirParent(*out); err != nil {
			log.Fatalf("create report directory: %v", err)
		}
		writer, err = os.Create(*out)
		if err != nil {
			log.Fatalf("create report: %v", err)
		}
		defer writer.Close()
	}

	switch strings.ToLower(strings.TrimSpace(*format)) {
	case "text", "txt", "":
		err = evaluation.WriteText(writer, report)
	case "md", "markdown":
		err = evaluation.WriteMarkdown(writer, report)
	default:
		log.Fatalf("unknown format %q", *format)
	}
	if err != nil {
		log.Fatalf("write report: %v", err)
	}

	if strings.TrimSpace(*out) != "" {
		if err := repo.SaveReport(ctx, *out, report); err != nil {
			log.Fatalf("save report metadata: %v", err)
		}
		log.Printf("wrote report %s", *out)
	}

	if strings.TrimSpace(*baselineReport) != "" && strings.TrimSpace(*compareOut) != "" {
		baseline, err := evaluation.ParseMarkdownSummary(*baselineReport)
		if err != nil {
			log.Fatalf("parse baseline report: %v", err)
		}
		if err := mkdirParent(*compareOut); err != nil {
			log.Fatalf("create compare report directory: %v", err)
		}
		file, err := os.Create(*compareOut)
		if err != nil {
			log.Fatalf("create compare report: %v", err)
		}
		defer file.Close()
		compare := evaluation.CompareReport{
			Baseline: baseline,
			Current:  evaluation.SummaryFromReport(report),
		}
		if err := evaluation.WriteCompareMarkdown(file, compare); err != nil {
			log.Fatalf("write compare report: %v", err)
		}
		log.Printf("wrote compare report %s", *compareOut)
	}
}

func parseSince(raw string, now time.Time) (*time.Time, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		raw = "10m"
	}
	if raw == "all" {
		return nil, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return nil, fmt.Errorf("expected duration like 10m or all: %w", err)
	}
	if d <= 0 {
		return nil, fmt.Errorf("duration must be positive")
	}
	since := now.Add(-d)
	return &since, nil
}

func mkdirParent(path string) error {
	dir := filepath.Dir(path)
	if dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0755)
}
