package worker

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"gowatch/internal/metrics"
	"gowatch/internal/model"
	"gowatch/internal/result"
)

type Pool struct {
	count   int
	metrics *metrics.Counters
}

func NewPool(count int, counters ...*metrics.Counters) *Pool {
	if count <= 0 {
		count = 100
	}
	var m *metrics.Counters
	if len(counters) > 0 {
		m = counters[0]
	}
	return &Pool{count: count, metrics: m}
}

func (p *Pool) Run(ctx context.Context, tasks <-chan model.ProbeTask, results chan<- model.ProbeResult) {
	for i := 0; i < p.count; i++ {
		go p.runWorker(ctx, i, tasks, results)
	}
}

func (p *Pool) runWorker(ctx context.Context, id int, tasks <-chan model.ProbeTask, results chan<- model.ProbeResult) {
	for {
		select {
		case <-ctx.Done():
			return
		case task := <-tasks:
			r := Probe(ctx, task.Target)
			select {
			case results <- r:
			case <-ctx.Done():
				return
			default:
				if p.metrics != nil {
					p.metrics.IncWorkerDroppedResult()
				}
				log.Printf("worker=%d dropped result target_id=%d target_name=%s: result queue full", id, task.Target.ID, task.Target.Name)
			}
		}
	}
}

func Probe(parent context.Context, target model.Target) model.ProbeResult {
	timeout := time.Duration(target.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	method := strings.ToUpper(strings.TrimSpace(target.Method))
	if method == "" {
		method = http.MethodGet
	}

	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, method, target.URL, nil)
	if err != nil {
		return result.FromHTTP(target, 0, time.Since(start), err, time.Now())
	}

	resp, err := http.DefaultClient.Do(req)
	latency := time.Since(start)
	checkedAt := time.Now()
	if err != nil {
		return result.FromHTTP(target, 0, latency, err, checkedAt)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	return result.FromHTTP(target, resp.StatusCode, latency, nil, checkedAt)
}
