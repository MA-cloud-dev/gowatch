package main

import (
	"context"
	"sync"
	"testing"
	"time"

	"gowatch/internal/metrics"
	"gowatch/internal/model"
)

type fakeResultStore struct {
	mu      sync.Mutex
	batches [][]model.ProbeResult
}

type fakeRunningSource struct {
	mu      sync.Mutex
	running bool
}

func (f *fakeRunningSource) IsRunning() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.running
}

func (f *fakeRunningSource) set(running bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running = running
}

func (f *fakeResultStore) InsertProbeResult(ctx context.Context, r model.ProbeResult) error {
	return f.InsertProbeResults(ctx, []model.ProbeResult{r})
}

func (f *fakeResultStore) InsertProbeResults(ctx context.Context, rows []model.ProbeResult) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.batches = append(f.batches, append([]model.ProbeResult(nil), rows...))
	return nil
}

func (f *fakeResultStore) batchCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.batches)
}

func (f *fakeResultStore) batchSize(index int) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.batches[index])
}

func TestWriteResultsFlushesWhenBatchFull(t *testing.T) {
	store := &fakeResultStore{}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	counters := &metrics.Counters{}

	go writeResults(ctx, store, results, 0, 3, time.Hour, counters)
	for i := 0; i < 3; i++ {
		results <- model.ProbeResult{TargetID: int64(i + 1), CheckedAt: time.Now()}
	}

	waitFor(t, func() bool { return store.batchCount() == 1 })
	if got := store.batchSize(0); got != 3 {
		t.Fatalf("batch size=%d, want 3", got)
	}
	snapshot := counters.Snapshot()
	if snapshot.ResultBatchFlushes != 1 || snapshot.ResultBatchRows != 3 {
		t.Fatalf("result batch metrics flushes=%d rows=%d, want 1/3", snapshot.ResultBatchFlushes, snapshot.ResultBatchRows)
	}
}

func TestWriteResultsFlushesOnInterval(t *testing.T) {
	store := &fakeResultStore{}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go writeResults(ctx, store, results, 0, 100, 20*time.Millisecond, &metrics.Counters{})
	results <- model.ProbeResult{TargetID: 1, CheckedAt: time.Now()}

	waitFor(t, func() bool { return store.batchCount() == 1 })
	if got := store.batchSize(0); got != 1 {
		t.Fatalf("batch size=%d, want 1", got)
	}
}

func TestWriteResultsDropsQueuedRowsWhenSystemStopped(t *testing.T) {
	store := &fakeResultStore{}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	running := &fakeRunningSource{running: true}

	go writeResults(ctx, store, results, 0, 100, 20*time.Millisecond, &metrics.Counters{}, running)
	results <- model.ProbeResult{TargetID: 1, CheckedAt: time.Now()}
	running.set(false)

	time.Sleep(80 * time.Millisecond)
	if got := store.batchCount(); got != 0 {
		t.Fatalf("batch count=%d, want 0", got)
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}
