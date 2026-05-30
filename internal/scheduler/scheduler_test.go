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
	if got := len(tasks); got != 2 {
		t.Fatalf("first tick scheduled %d tasks, want 2", got)
	}

	if err := s.TickOnce(ctx, now.Add(4*time.Second), tasks); err != nil {
		t.Fatalf("second tick: %v", err)
	}
	if got := len(tasks); got != 2 {
		t.Fatalf("early second tick scheduled extra tasks, queue len %d want 2", got)
	}

	if err := s.TickOnce(ctx, now.Add(5*time.Second), tasks); err != nil {
		t.Fatalf("third tick: %v", err)
	}
	if got := len(tasks); got != 3 {
		t.Fatalf("third tick queue len %d, want 3", got)
	}

	task := drainLast(tasks)
	if task.Target.ID != 1 {
		t.Fatalf("expected fast target due at 5s, got target_id=%d", task.Target.ID)
	}
}

func drainLast(tasks <-chan model.ProbeTask) model.ProbeTask {
	var last model.ProbeTask
	for len(tasks) > 0 {
		last = <-tasks
	}
	return last
}
