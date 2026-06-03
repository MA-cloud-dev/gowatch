package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gowatch/internal/alert"
	"gowatch/internal/config"
	"gowatch/internal/model"
	"gowatch/internal/rule"
	"gowatch/internal/scheduler"
	"gowatch/internal/storage"
	"gowatch/internal/target"
	"gowatch/internal/worker"
)

func main() {
	configPath := flag.String("config", "config.json", "path to config json")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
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

	tasks := make(chan model.ProbeTask, cfg.TaskQueueSize)
	results := make(chan model.ProbeResult, cfg.ResultQueueSize)

	go scheduler.New(store, cfg.SchedulerTick()).Run(ctx, tasks)
	worker.NewPool(cfg.WorkerCount).Run(ctx, tasks, results)
	for i := 0; i < cfg.ResultWriterCount; i++ {
		go writeResults(ctx, store, results, i)
	}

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
	go rule.NewEngine(store, alert.NewLogger(store), ruleCfg).Run(ctx)

	server := &http.Server{
		Addr:              cfg.AdminAddr,
		Handler:           target.NewAPI(store).Handler(),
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
}, results <-chan model.ProbeResult, writerID int) {
	for {
		select {
		case <-ctx.Done():
			return
		case r := <-results:
			if err := store.InsertProbeResult(ctx, r); err != nil {
				log.Printf("writer=%d insert probe result failed target_id=%d target_name=%s: %v", writerID, r.TargetID, r.TargetName, err)
			}
		}
	}
}
