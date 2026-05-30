package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"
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

func main() {
	mode := flag.String("mode", "server", "server or seed")
	addr := flag.String("addr", ":9000", "mock service listen address")
	admin := flag.String("admin", "http://localhost:8080", "gowatch admin API base URL")
	baseURL := flag.String("base-url", "http://localhost:9000", "mock service base URL used by seed mode")
	count := flag.Int("count", 100, "number of targets to seed")
	interval := flag.Int("interval", 5, "target interval seconds")
	flag.Parse()

	switch *mode {
	case "server":
		runServer(*addr)
	case "seed":
		if err := seedTargets(*admin, *baseURL, *count, *interval); err != nil {
			log.Fatalf("seed targets: %v", err)
		}
	default:
		log.Fatalf("unknown mode %q", *mode)
	}
}

func runServer(addr string) {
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

func seedTargets(adminURL, baseURL string, count int, interval int) error {
	if count <= 0 {
		return fmt.Errorf("count must be positive")
	}
	if interval <= 0 {
		interval = 5
	}

	paths := []string{"/ok", "/random-500", "/slow", "/timeout", "/flaky", "/always-500"}
	client := &http.Client{Timeout: 5 * time.Second}
	for i := 0; i < count; i++ {
		path := paths[i%len(paths)]
		req := targetRequest{
			Name:        "mock-service-" + strconv.Itoa(i+1),
			URL:         baseURL + path,
			Method:      http.MethodGet,
			TimeoutMS:   timeoutForPath(path),
			IntervalSec: interval,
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
		_ = resp.Body.Close()
		fmt.Fprintf(os.Stdout, "created target %d/%d %s %s\n", i+1, count, req.Name, req.URL)
	}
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

func writeText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
