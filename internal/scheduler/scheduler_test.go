package scheduler

import (
	"context"
	"testing"
	"time"

	"gowatch/internal/model"
)

type fakeTargetSource struct {
	targets []model.Target
}

func (f fakeTargetSource) ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error) {
	return f.targets, nil
}

func TestTickOnceSchedulesTargetsByInterval(t *testing.T) {
	source := fakeTargetSource{targets: []model.Target{
		{ID: 1, Name: "fast", URL: "http://example.com/fast", IntervalSec: 5, Enabled: true},
		{ID: 2, Name: "slow", URL: "http://example.com/slow", IntervalSec: 10, Enabled: true},
	}}
	s := New(source, time.Second)
	tasks := make(chan model.ProbeTask, 10)
	ctx := context.Background()
	now := time.Unix(100, 0)

	if err := s.TickOnce(ctx, now, tasks); err != nil {
		t.Fatalf("first tick: %v", err)
	}
	if got := len(tasks); got != 0 {
		t.Fatalf("first tick scheduled %d tasks, want 0 because initial jitter applies", got)
	}

	if err := s.TickOnce(ctx, now.Add(time.Second), tasks); err != nil {
		t.Fatalf("second tick: %v", err)
	}
	if got := len(tasks); got != 1 {
		t.Fatalf("second tick queue len %d, want 1", got)
	}
	task := drainLast(tasks)
	if task.Target.ID != 1 {
		t.Fatalf("expected fast target after 1s jitter, got target_id=%d", task.Target.ID)
	}

	if err := s.TickOnce(ctx, now.Add(2*time.Second), tasks); err != nil {
		t.Fatalf("third tick: %v", err)
	}
	if got := len(tasks); got != 1 {
		t.Fatalf("third tick queue len %d, want 1", got)
	}
	task = drainLast(tasks)
	if task.Target.ID != 2 {
		t.Fatalf("expected slow target after 2s jitter, got target_id=%d", task.Target.ID)
	}

	if err := s.TickOnce(ctx, now.Add(6*time.Second), tasks); err != nil {
		t.Fatalf("fourth tick: %v", err)
	}
	if got := len(tasks); got != 1 {
		t.Fatalf("fourth tick queue len %d, want 1", got)
	}
	task = drainLast(tasks)
	if task.Target.ID != 1 {
		t.Fatalf("expected fast target due at 6s after interval, got target_id=%d", task.Target.ID)
	}
}

func TestInitialJitterIsDeterministic(t *testing.T) {
	if got := initialJitter(model.Target{ID: 17, IntervalSec: 10}); got != 7*time.Second {
		t.Fatalf("initialJitter=%v, want 7s", got)
	}
	if got := initialJitter(model.Target{ID: 17, IntervalSec: 1}); got != 0 {
		t.Fatalf("initialJitter=%v, want 0 for interval <= 1", got)
	}
}

func drainLast(tasks <-chan model.ProbeTask) model.ProbeTask {
	var last model.ProbeTask
	for len(tasks) > 0 {
		last = <-tasks
	}
	return last
}
