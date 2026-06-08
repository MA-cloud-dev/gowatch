package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gowatch/internal/config"
	"gowatch/internal/evaluation"
	"gowatch/internal/rule"
)

type targetRequest struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Method      string `json:"method"`
	TimeoutMS   int    `json:"timeout_ms"`
	IntervalSec int    `json:"interval_sec"`
	Enabled     bool   `json:"enabled"`
}

var flakyCount uint64
var minorFlakyCounts sync.Map

func main() {
	mode := flag.String("mode", "server", "server or seed")
	addr := flag.String("addr", ":9000", "mock service listen address")
	admin := flag.String("admin", "http://localhost:8080", "gowatch admin API base URL")
	baseURL := flag.String("base-url", "http://localhost:9000", "mock service base URL used by seed mode")
	count := flag.Int("count", 1000, "number of targets to seed")
	interval := flag.Int("interval", 5, "target interval seconds")
	configPath := flag.String("config", "config.json", "path to gowatch config json")
	mysqlDSN := flag.String("mysql-dsn", "", "mysql dsn used to persist target-scenario mapping; defaults to config mysql_dsn")
	batchID := flag.String("batch", "", "seed batch id; generated when empty")
	flag.Parse()

	switch *mode {
	case "server":
		runServer(*addr)
	case "seed":
		dsn := strings.TrimSpace(*mysqlDSN)
		if dsn == "" {
			cfg, err := config.Load(*configPath)
			if err != nil {
				log.Fatalf("load config: %v", err)
			}
			dsn = cfg.MySQLDSN
		}
		if err := seedTargets(*admin, *baseURL, *count, *interval, dsn, *batchID); err != nil {
			log.Fatalf("seed targets: %v", err)
		}
	default:
		log.Fatalf("unknown mode %q", *mode)
	}
}

func runServer(addr string) {
	serverStartedAt := time.Now()
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		writeText(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("/random-500", func(w http.ResponseWriter, r *http.Request) {
		if rand.Intn(100) < 30 {
			writeText(w, http.StatusInternalServerError, "random failure")
			return
		}
		writeText(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(400+rand.Intn(1400)) * time.Millisecond)
		writeText(w, http.StatusOK, "slow ok")
	})
	mux.HandleFunc("/timeout", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		writeText(w, http.StatusOK, "late ok")
	})
	mux.HandleFunc("/flaky", func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddUint64(&flakyCount, 1)
		if n%4 == 0 || n%5 == 0 {
			writeText(w, http.StatusServiceUnavailable, "flaky failure")
			return
		}
		writeText(w, http.StatusOK, "flaky ok")
	})
	mux.HandleFunc("/always-500", func(w http.ResponseWriter, r *http.Request) {
		writeText(w, http.StatusInternalServerError, "always failure")
	})
	mux.HandleFunc("/latency-jitter", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(200+rand.Intn(1800)) * time.Millisecond)
		writeText(w, http.StatusOK, "jitter ok")
	})
	mux.HandleFunc("/recovering", func(w http.ResponseWriter, r *http.Request) {
		if beforeRecovery(r, serverStartedAt, 7*time.Minute) {
			writeText(w, http.StatusInternalServerError, "recovering failure")
			return
		}
		writeText(w, http.StatusOK, "recovered ok")
	})
	mux.HandleFunc("/offline-online", func(w http.ResponseWriter, r *http.Request) {
		if beforeRecovery(r, serverStartedAt, 5*time.Minute) {
			writeText(w, http.StatusServiceUnavailable, "service offline")
			return
		}
		writeText(w, http.StatusOK, "service online")
	})
	mux.HandleFunc("/dependency-failure", func(w http.ResponseWriter, r *http.Request) {
		writeText(w, http.StatusBadGateway, "downstream dependency failed")
	})
	mux.HandleFunc("/alert-storm", func(w http.ResponseWriter, r *http.Request) {
		writeText(w, http.StatusServiceUnavailable, "storm failure")
	})
	mux.HandleFunc("/db-pressure", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(20+rand.Intn(80)) * time.Millisecond)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(bytes.Repeat([]byte("x"), 4096))
	})
	mux.HandleFunc("/borderline-slow", func(w http.ResponseWriter, r *http.Request) {
		delay := 450 + rand.Intn(180)
		if rand.Intn(100) < 5 {
			delay = 760 + rand.Intn(90)
		}
		time.Sleep(time.Duration(delay) * time.Millisecond)
		writeText(w, http.StatusOK, "borderline slow ok")
	})
	mux.HandleFunc("/minor-flaky", func(w http.ResponseWriter, r *http.Request) {
		n := incrementMinorFlaky(r)
		if n%20 == 0 {
			writeText(w, http.StatusInternalServerError, "minor transient failure")
			return
		}
		writeText(w, http.StatusOK, "minor flaky ok")
	})

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("mock service listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

type scenarioSeedSpec struct {
	Name                string
	Path                string
	Description         string
	Weight              int
	TimeoutMS           int
	IntervalSec         int
	ExpectedSuccessRate float64
	LatencyMinMS        int64
	LatencyMaxMS        int64
	ExpectedAlertRules  string
	FaultOffset         time.Duration
	RecoveryOffset      time.Duration
	NegativeSample      bool
}

func seedTargets(adminURL, baseURL string, count int, interval int, dsn string, batchID string) error {
	if count <= 0 {
		return fmt.Errorf("count must be positive")
	}
	if interval <= 0 {
		interval = 5
	}
	if strings.TrimSpace(batchID) == "" {
		batchID = "enterprise-" + time.Now().Format("20060102-150405")
	}

	repo, err := evaluation.Open(dsn, 10, 5, 5*time.Minute)
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	defer repo.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := repo.InitEvaluationSchema(ctx); err != nil {
		return fmt.Errorf("init evaluation schema: %w", err)
	}

	startAt := time.Now()
	specs := enterpriseScenarioSpecs()
	scenarioIDs := map[string]int64{}
	for _, spec := range specs {
		var faultAt *time.Time
		var recoveryAt *time.Time
		if spec.FaultOffset >= 0 {
			t := startAt.Add(spec.FaultOffset)
			faultAt = &t
		}
		if spec.RecoveryOffset > 0 {
			t := startAt.Add(spec.RecoveryOffset)
			recoveryAt = &t
		}
		id, err := repo.UpsertScenario(ctx, evaluation.ScenarioDefinition{
			BatchID:             batchID,
			Name:                spec.Name,
			Description:         spec.Description,
			ExpectedSuccessRate: spec.ExpectedSuccessRate,
			LatencyMinMS:        spec.LatencyMinMS,
			LatencyMaxMS:        spec.LatencyMaxMS,
			ExpectedAlertRules:  spec.ExpectedAlertRules,
			FaultStartsAt:       faultAt,
			RecoversAt:          recoveryAt,
			NegativeSample:      spec.NegativeSample,
		})
		if err != nil {
			return fmt.Errorf("save scenario %s: %w", spec.Name, err)
		}
		scenarioIDs[spec.Name] = id
	}

	client := &http.Client{Timeout: 5 * time.Second}
	for i := 0; i < count; i++ {
		spec := pickScenario(specs, i)
		req := targetRequest{
			Name:        fmt.Sprintf("mock-%s-%d", spec.Name, i+1),
			URL:         buildScenarioURLForTarget(baseURL, spec.Path, batchID, startAt, i+1),
			Method:      http.MethodGet,
			TimeoutMS:   timeoutForSpec(spec),
			IntervalSec: intervalForSpec(spec, interval),
			Enabled:     true,
		}
		body, err := json.Marshal(req)
		if err != nil {
			return err
		}

		resp, err := client.Post(adminURL+"/api/targets", "application/json", bytes.NewReader(body))
		if err != nil {
			return err
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			_ = resp.Body.Close()
			return fmt.Errorf("create target %s returned status %s", req.Name, resp.Status)
		}
		var created struct {
			ID int64 `json:"id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
			_ = resp.Body.Close()
			return fmt.Errorf("decode created target %s: %w", req.Name, err)
		}
		_ = resp.Body.Close()
		if err := repo.SaveTargetScenario(ctx, created.ID, scenarioIDs[spec.Name], batchID, baseURL); err != nil {
			return fmt.Errorf("save target scenario target_id=%d scenario=%s: %w", created.ID, spec.Name, err)
		}
		fmt.Fprintf(os.Stdout, "created target %d/%d batch=%s scenario=%s target_id=%d %s\n", i+1, count, batchID, spec.Name, created.ID, req.URL)
	}
	fmt.Fprintf(os.Stdout, "seed complete batch=%s targets=%d scenarios=%d\n", batchID, count, len(specs))
	return nil
}

func timeoutForPath(path string) int {
	switch path {
	case "/timeout":
		return 800
	case "/slow":
		return 2500
	default:
		return 1000
	}
}

func enterpriseScenarioSpecs() []scenarioSeedSpec {
	return []scenarioSeedSpec{
		{Name: "ok", Path: "/ok", Description: "healthy baseline services", Weight: 80, TimeoutMS: 5000, IntervalSec: 5, ExpectedSuccessRate: 100, LatencyMinMS: 0, LatencyMaxMS: 50, FaultOffset: -1, NegativeSample: true},
		{Name: "always-500", Path: "/always-500", Description: "persistent HTTP 500 service failure", Weight: 80, TimeoutMS: 1000, IntervalSec: 5, ExpectedSuccessRate: 0, LatencyMinMS: 0, LatencyMaxMS: 50, ExpectedAlertRules: rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure, FaultOffset: 0},
		{Name: "random-500", Path: "/random-500", Description: "random 30% HTTP 500 failure", Weight: 80, TimeoutMS: 1000, IntervalSec: 5, ExpectedSuccessRate: 70, LatencyMinMS: 0, LatencyMaxMS: 50, ExpectedAlertRules: rule.RuleFailureRate, FaultOffset: 0},
		{Name: "timeout", Path: "/timeout", Description: "request timeout under target timeout", Weight: 70, TimeoutMS: 800, IntervalSec: 5, ExpectedSuccessRate: 0, LatencyMinMS: 800, LatencyMaxMS: 900, ExpectedAlertRules: rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure, FaultOffset: 0},
		{Name: "slow", Path: "/slow", Description: "consistently slow service above latency threshold", Weight: 70, TimeoutMS: 2500, IntervalSec: 10, ExpectedSuccessRate: 100, LatencyMinMS: 400, LatencyMaxMS: 1800, ExpectedAlertRules: rule.RuleHighLatency, FaultOffset: 0},
		{Name: "latency-jitter", Path: "/latency-jitter", Description: "large latency jitter with high average latency", Weight: 70, TimeoutMS: 2500, IntervalSec: 10, ExpectedSuccessRate: 100, LatencyMinMS: 200, LatencyMaxMS: 2000, ExpectedAlertRules: rule.RuleHighLatency, FaultOffset: 0},
		{Name: "recovering", Path: "/recovering", Description: "service fails first, then recovers", Weight: 70, TimeoutMS: 1000, IntervalSec: 10, ExpectedSuccessRate: 60, LatencyMinMS: 0, LatencyMaxMS: 50, ExpectedAlertRules: rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure, FaultOffset: 0, RecoveryOffset: 7 * time.Minute},
		{Name: "offline-online", Path: "/offline-online", Description: "service is offline first, then comes online", Weight: 70, TimeoutMS: 1000, IntervalSec: 10, ExpectedSuccessRate: 50, LatencyMinMS: 0, LatencyMaxMS: 50, ExpectedAlertRules: rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure, FaultOffset: 0, RecoveryOffset: 5 * time.Minute},
		{Name: "dependency-failure", Path: "/dependency-failure", Description: "upstream service is alive but downstream dependency fails", Weight: 70, TimeoutMS: 1000, IntervalSec: 10, ExpectedSuccessRate: 0, LatencyMinMS: 0, LatencyMaxMS: 50, ExpectedAlertRules: rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure, FaultOffset: 0},
		{Name: "alert-storm", Path: "/alert-storm", Description: "many services fail at the same time", Weight: 100, TimeoutMS: 1000, IntervalSec: 10, ExpectedSuccessRate: 0, LatencyMinMS: 0, LatencyMaxMS: 50, ExpectedAlertRules: rule.RuleFailureRate + "," + rule.RuleConsecutiveFailure, FaultOffset: 0},
		{Name: "db-pressure", Path: "/db-pressure", Description: "fast successful service with larger response body for result write pressure", Weight: 80, TimeoutMS: 10000, IntervalSec: 30, ExpectedSuccessRate: 100, LatencyMinMS: 20, LatencyMaxMS: 100, FaultOffset: -1, NegativeSample: true},
		{Name: "borderline-slow", Path: "/borderline-slow", Description: "latency near threshold but average should stay below alert threshold", Weight: 80, TimeoutMS: 10000, IntervalSec: 30, ExpectedSuccessRate: 100, LatencyMinMS: 450, LatencyMaxMS: 850, FaultOffset: -1, NegativeSample: true},
		{Name: "minor-flaky", Path: "/minor-flaky", Description: "minor transient failures below failure-rate threshold", Weight: 80, TimeoutMS: 10000, IntervalSec: 30, ExpectedSuccessRate: 95, LatencyMinMS: 0, LatencyMaxMS: 50, FaultOffset: -1, NegativeSample: true},
	}
}

func pickScenario(specs []scenarioSeedSpec, index int) scenarioSeedSpec {
	total := 0
	for _, spec := range specs {
		total += spec.Weight
	}
	pos := index % total
	for _, spec := range specs {
		if pos < spec.Weight {
			return spec
		}
		pos -= spec.Weight
	}
	return specs[len(specs)-1]
}

func buildScenarioURL(baseURL, path, batchID string, startAt time.Time) string {
	return fmt.Sprintf("%s%s?batch=%s&start_unix=%d", strings.TrimRight(baseURL, "/"), path, batchID, startAt.Unix())
}

func buildScenarioURLForTarget(baseURL, path, batchID string, startAt time.Time, index int) string {
	return fmt.Sprintf("%s%s?batch=%s&start_unix=%d&slot=%d", strings.TrimRight(baseURL, "/"), path, batchID, startAt.Unix(), index)
}

func timeoutForSpec(spec scenarioSeedSpec) int {
	if spec.TimeoutMS > 0 {
		return spec.TimeoutMS
	}
	return timeoutForPath(spec.Path)
}

func intervalForSpec(spec scenarioSeedSpec, fallback int) int {
	if spec.IntervalSec > 0 {
		return spec.IntervalSec
	}
	return fallback
}

func beforeRecovery(r *http.Request, fallbackStart time.Time, after time.Duration) bool {
	start := fallbackStart
	if raw := r.URL.Query().Get("start_unix"); raw != "" {
		if unix, err := strconv.ParseInt(raw, 10, 64); err == nil && unix > 0 {
			start = time.Unix(unix, 0)
		}
	}
	return time.Now().Before(start.Add(after))
}

func incrementMinorFlaky(r *http.Request) uint64 {
	key := r.URL.Query().Get("slot")
	if key == "" {
		key = r.RemoteAddr
	}
	value, _ := minorFlakyCounts.LoadOrStore(key, new(uint64))
	counter := value.(*uint64)
	return atomic.AddUint64(counter, 1)
}

func writeText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
