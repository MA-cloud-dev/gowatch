package worker

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"gowatch/internal/metrics"
	"gowatch/internal/model"
)

type fakeSupervisorSource struct {
	mu      sync.Mutex
	targets []model.Target
}

func (f *fakeSupervisorSource) ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]model.Target, 0, len(f.targets))
	for _, target := range f.targets {
		if enabledOnly && !target.Enabled {
			continue
		}
		out = append(out, target)
	}
	return out, nil
}

func (f *fakeSupervisorSource) GetTarget(ctx context.Context, id int64) (model.Target, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, target := range f.targets {
		if target.ID == id {
			return target, nil
		}
	}
	return model.Target{}, fmt.Errorf("target %d not found", id)
}

func (f *fakeSupervisorSource) set(targets []model.Target) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.targets = targets
}

func TestSupervisorApplyTargetEventStartsAndStopsTarget(t *testing.T) {
	source := &fakeSupervisorSource{}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	supervisor := NewSupervisor(source, time.Hour).WithProbe(func(ctx context.Context, target model.Target) model.ProbeResult {
		return model.ProbeResult{TargetID: target.ID, TargetJob: target.Job, TargetName: target.Name, Success: true, CheckedAt: time.Now()}
	})
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("initial reconcile: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 0 {
		t.Fatalf("runtime count=%d, want 0", got)
	}

	source.set([]model.Target{
		{ID: 10, Job: "payment", Name: "payment-10", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
	})
	if err := supervisor.ApplyTargetEvent(ctx, TargetEvent{Type: TargetCreated, TargetID: 10}, results); err != nil {
		t.Fatalf("apply create event: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 1 {
		t.Fatalf("runtime count=%d, want 1", got)
	}

	if err := supervisor.ApplyTargetEvent(ctx, TargetEvent{Type: TargetDisabled, TargetID: 10}, results); err != nil {
		t.Fatalf("apply disabled event: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 0 {
		t.Fatalf("runtime count=%d, want 0", got)
	}
}

func TestSupervisorSlowTargetDoesNotBlockOtherTargets(t *testing.T) {
	source := &fakeSupervisorSource{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-slow", URL: "http://example.com/slow", Method: "GET", IntervalSec: 1, Enabled: true},
		{ID: 2, Job: "payment", Name: "payment-ok", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
		{ID: 3, Job: "mysql", Name: "mysql-ok", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
	}}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	supervisor := NewSupervisor(source, time.Hour).WithProbe(func(ctx context.Context, target model.Target) model.ProbeResult {
		if target.ID == 1 {
			<-ctx.Done()
			return model.ProbeResult{TargetID: target.ID, TargetJob: target.Job, TargetName: target.Name}
		}
		return model.ProbeResult{TargetID: target.ID, TargetJob: target.Job, TargetName: target.Name, Success: true, CheckedAt: time.Now()}
	})
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	seen := map[int64]bool{}
	deadline := time.After(500 * time.Millisecond)
	for len(seen) < 2 {
		select {
		case result := <-results:
			if result.TargetID != 1 {
				seen[result.TargetID] = true
			}
		case <-deadline:
			t.Fatalf("timed out waiting for healthy targets, seen=%v", seen)
		}
	}
	if !seen[2] || !seen[3] {
		t.Fatalf("healthy targets did not both run, seen=%v", seen)
	}
}

func TestSupervisorReconcileRemovesAndRestartsTargets(t *testing.T) {
	source := &fakeSupervisorSource{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", URL: "http://example.com/v1", Method: "GET", IntervalSec: 1, Enabled: true},
	}}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	supervisor := NewSupervisor(source, time.Hour).WithProbe(func(ctx context.Context, target model.Target) model.ProbeResult {
		return model.ProbeResult{TargetID: target.ID, TargetJob: target.Job, TargetName: target.Name, Success: true, CheckedAt: time.Now()}
	})
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("initial reconcile: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 1 {
		t.Fatalf("runtime count=%d, want 1", got)
	}

	source.set([]model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", URL: "http://example.com/v2", Method: "GET", IntervalSec: 1, Enabled: true},
	})
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("changed reconcile: %v", err)
	}
	got := supervisor.runtimeTarget(1)
	if got.URL != "http://example.com/v2" {
		t.Fatalf("runtime URL=%q, want v2", got.URL)
	}

	source.set(nil)
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("remove reconcile: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 0 {
		t.Fatalf("runtime count=%d, want 0", got)
	}
}

func TestSupervisorSystemStopBlocksEventsAndStartReconcilesEnabledTargets(t *testing.T) {
	source := &fakeSupervisorSource{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
	}}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	supervisor := NewSupervisor(source, time.Hour).WithProbe(func(ctx context.Context, target model.Target) model.ProbeResult {
		return model.ProbeResult{TargetID: target.ID, TargetJob: target.Job, TargetName: target.Name, Success: true, CheckedAt: time.Now()}
	})
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("initial reconcile: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 1 {
		t.Fatalf("runtime count=%d, want 1", got)
	}

	if err := supervisor.SetRunning(ctx, false, results); err != nil {
		t.Fatalf("stop system: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 0 {
		t.Fatalf("runtime count after stop=%d, want 0", got)
	}

	source.set([]model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
		{ID: 2, Job: "payment", Name: "payment-2", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
	})
	if err := supervisor.ApplyTargetEvent(ctx, TargetEvent{Type: TargetCreated, TargetID: 2}, results); err != nil {
		t.Fatalf("apply create while stopped: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 0 {
		t.Fatalf("runtime count while stopped=%d, want 0", got)
	}

	if err := supervisor.SetRunning(ctx, true, results); err != nil {
		t.Fatalf("start system: %v", err)
	}
	if got := supervisor.runtimeCount(); got != 2 {
		t.Fatalf("runtime count after start=%d, want 2", got)
	}
}

func TestSupervisorStopCancelsSlowProbeWithoutWritingResult(t *testing.T) {
	source := &fakeSupervisorSource{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-slow", URL: "http://example.com/slow", Method: "GET", IntervalSec: 1, Enabled: true},
	}}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	probeStarted := make(chan struct{})
	supervisor := NewSupervisor(source, time.Hour).WithProbe(func(ctx context.Context, target model.Target) model.ProbeResult {
		close(probeStarted)
		<-ctx.Done()
		return model.ProbeResult{TargetID: target.ID, TargetJob: target.Job, TargetName: target.Name, Success: false, CheckedAt: time.Now()}
	})
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	select {
	case <-probeStarted:
	case <-time.After(time.Second):
		t.Fatal("probe did not start")
	}

	if err := supervisor.SetRunning(ctx, false, results); err != nil {
		t.Fatalf("stop system: %v", err)
	}
	select {
	case result := <-results:
		t.Fatalf("unexpected result after canceled probe: %#v", result)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestSupervisorSnapshotGroupsTargetsByJob(t *testing.T) {
	source := &fakeSupervisorSource{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
		{ID: 2, Job: "payment", Name: "payment-2", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
		{ID: 3, Job: "mysql", Name: "mysql-1", URL: "http://example.com/ok", Method: "GET", IntervalSec: 1, Enabled: true},
	}}
	results := make(chan model.ProbeResult, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	supervisor := NewSupervisor(source, time.Hour).WithProbe(func(ctx context.Context, target model.Target) model.ProbeResult {
		return model.ProbeResult{TargetID: target.ID, TargetJob: target.Job, TargetName: target.Name, Success: true, StatusCode: 200, CheckedAt: time.Now()}
	})
	if err := supervisor.Reconcile(ctx, results); err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	snapshot := supervisor.Snapshot()
	if snapshot.ActiveTargets != 3 {
		t.Fatalf("active targets=%d, want 3", snapshot.ActiveTargets)
	}
	if snapshot.Jobs["payment"].ActiveTargets != 2 {
		t.Fatalf("payment active=%d, want 2", snapshot.Jobs["payment"].ActiveTargets)
	}
	if snapshot.Jobs["mysql"].ActiveTargets != 1 {
		t.Fatalf("mysql active=%d, want 1", snapshot.Jobs["mysql"].ActiveTargets)
	}
}

func TestTargetEventPublisherCountsPublishedAndDroppedEvents(t *testing.T) {
	counters := &metrics.Counters{}
	events := make(chan TargetEvent, 1)
	publisher := NewTargetEventPublisher(events, counters)

	publisher.PublishTargetEvent(string(TargetCreated), 1)
	publisher.PublishTargetEvent(string(TargetCreated), 2)

	snapshot := counters.Snapshot()
	if snapshot.TargetEventsPublished != 1 {
		t.Fatalf("published=%d, want 1", snapshot.TargetEventsPublished)
	}
	if snapshot.TargetEventsDropped != 1 {
		t.Fatalf("dropped=%d, want 1", snapshot.TargetEventsDropped)
	}
}

func (s *Supervisor) runtimeCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.runtimes)
}

func (s *Supervisor) runtimeTarget(id int64) model.Target {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runtimes[id].target
}
