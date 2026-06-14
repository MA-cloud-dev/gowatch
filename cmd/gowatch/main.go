package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gowatch/internal/alert"
	"gowatch/internal/auth"
	"gowatch/internal/config"
	"gowatch/internal/events"
	"gowatch/internal/metrics"
	"gowatch/internal/model"
	"gowatch/internal/rule"
	"gowatch/internal/storage"
	"gowatch/internal/target"
	"gowatch/internal/worker"
	webui "gowatch/web"
)

func main() {
	configPath := flag.String("config", "config.json", "path to config json")
	hashPassword := flag.String("hash-password", "", "print bcrypt hash for an admin password and exit")
	flag.Parse()

	if *hashPassword != "" {
		hash, err := auth.HashPassword(*hashPassword)
		if err != nil {
			log.Fatalf("hash password: %v", err)
		}
		fmt.Println(hash)
		return
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	authManager, err := auth.NewManager(cfg.Auth)
	if err != nil {
		log.Fatalf("init auth: %v", err)
	}

	store, err := storage.Open(cfg.MySQLDSN, cfg.StorageMaxOpenConns, cfg.StorageMaxIdleConns, cfg.StorageConnMaxLifetime())
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer store.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := store.InitSchema(ctx); err != nil {
		log.Fatalf("init schema: %v", err)
	}
	systemState, err := store.GetSystemState(ctx)
	if err != nil {
		log.Fatalf("load system state: %v", err)
	}

	results := make(chan model.ProbeResult, cfg.ResultQueueSize)
	targetEvents := make(chan worker.TargetEvent, 4096)
	counters := &metrics.Counters{}
	eventHub := events.NewHub()

	fallbackReconcile := cfg.SchedulerTick()
	if fallbackReconcile < time.Minute {
		fallbackReconcile = time.Minute
	}
	supervisor := worker.NewSupervisor(store, fallbackReconcile, counters)
	supervisor.WithProbe(worker.NewProbeFunc(cfg.ProbeAllowPrivateTargets))
	if !systemState.Running {
		if err := supervisor.SetRunning(ctx, false, results); err != nil {
			log.Fatalf("apply system state: %v", err)
		}
	}
	go supervisor.RunWithEvents(ctx, results, targetEvents)
	for i := 0; i < cfg.ResultWriterCount; i++ {
		go writeResults(ctx, store, results, i, cfg.ResultBatchSize, cfg.ResultFlushInterval(), counters, supervisor)
	}
	go counters.RunLogger(ctx, cfg.MetricsLogInterval())

	ruleCfg := rule.Config{
		Interval:               cfg.RuleInterval(),
		Window:                 cfg.RuleWindow(),
		DedupWindow:            cfg.AlertDedupWindow(),
		FailureRateThreshold:   cfg.FailureRateThreshold,
		ConsecutiveFailures:    cfg.ConsecutiveFailures,
		LatencyThresholdMillis: cfg.LatencyThresholdMS,
		MinSamples:             cfg.RuleMinSamples,
		ConfirmWindows:         cfg.RuleConfirmWindows,
		RequiredBadWindows:     cfg.RuleRequiredBadWindows,
	}
	alerts := alert.NewAggregator(store, cfg.AlertAggregateWindow(), cfg.AlertAggregateMinTargets, counters).WithEventPublisher(eventHub)
	go rule.NewEngine(store, alerts, ruleCfg, counters).WithRunningSource(supervisor).Run(ctx)

	adminAPI := target.NewAPIWithEvents(store, worker.NewTargetEventPublisher(targetEvents, counters)).
		WithEventStream(eventHub).
		WithRuntimeSnapshots(
			func() any {
				snapshot := supervisor.Snapshot()
				return snapshot.Targets
			},
			func() any {
				snapshot := supervisor.Snapshot()
				return map[string]any{
					"active_targets": snapshot.ActiveTargets,
					"jobs":           snapshot.Jobs,
				}
			},
		).
		WithMetricsSnapshot(func() any {
			snapshot := counters.Snapshot()
			avgBatchSize := float64(0)
			if snapshot.ResultBatchFlushes > 0 {
				avgBatchSize = float64(snapshot.ResultBatchRows) / float64(snapshot.ResultBatchFlushes)
			}
			avgInsertMS := float64(0)
			if snapshot.ResultBatchFlushes > 0 {
				avgInsertMS = float64(snapshot.ResultBatchInsertMillis) / float64(snapshot.ResultBatchFlushes)
			}
			return map[string]any{
				"counters":                    snapshot,
				"result_queue_len":            len(results),
				"result_queue_capacity":       cap(results),
				"target_event_queue_len":      len(targetEvents),
				"target_event_queue_capacity": cap(targetEvents),
				"result_batch_avg_size":       avgBatchSize,
				"result_batch_avg_insert_ms":  avgInsertMS,
			}
		}).
		WithSystemRuntime(func(ctx context.Context, running bool) error {
			return supervisor.SetRunning(ctx, running, results)
		}).
		Handler()
	handler := http.NewServeMux()
	handler.Handle("/api/auth/", authManager.AuthHandler())
	handler.Handle("/api/", adminAPI)
	handler.Handle("/healthz", adminAPI)
	handler.Handle("/", webui.Handler())

	server := &http.Server{
		Addr:              cfg.AdminAddr,
		Handler:           authManager.Handler(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("gowatch admin api listening on %s", cfg.AdminAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("admin api failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("shutting down gowatch")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("admin api shutdown failed: %v", err)
	}
}

func writeResults(ctx context.Context, store interface {
	InsertProbeResult(context.Context, model.ProbeResult) error
	InsertProbeResults(context.Context, []model.ProbeResult) error
}, results <-chan model.ProbeResult, writerID int, batchSize int, flushInterval time.Duration, counters *metrics.Counters, runningSources ...interface{ IsRunning() bool }) {
	if batchSize <= 0 {
		batchSize = 500
	}
	if flushInterval <= 0 {
		flushInterval = time.Second
	}
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	batch := make([]model.ProbeResult, 0, batchSize)
	isRunning := func() bool {
		if len(runningSources) == 0 || runningSources[0] == nil {
			return true
		}
		return runningSources[0].IsRunning()
	}
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if !isRunning() {
			batch = batch[:0]
			return
		}
		rows := append([]model.ProbeResult(nil), batch...)
		batch = batch[:0]
		start := time.Now()
		if err := store.InsertProbeResults(ctx, rows); err != nil {
			if counters != nil {
				counters.IncResultBatchInsertFailure()
			}
			log.Printf("writer=%d insert probe result batch failed rows=%d: %v", writerID, len(rows), err)
			return
		}
		if counters != nil {
			counters.AddResultBatch(len(rows))
			counters.AddResultBatchInsertDuration(time.Since(start))
		}
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case r := <-results:
			if !isRunning() {
				continue
			}
			batch = append(batch, r)
			if len(batch) >= batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}
