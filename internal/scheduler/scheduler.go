package scheduler

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"gowatch/internal/model"
)

type TargetSource interface {
	ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error)
}

type Scheduler struct {
	source TargetSource
	tick   time.Duration
	next   map[int64]time.Time
	seq    uint64
}

func New(source TargetSource, tick time.Duration) *Scheduler {
	if tick <= 0 {
		tick = time.Second
	}
	return &Scheduler{
		source: source,
		tick:   tick,
		next:   make(map[int64]time.Time),
	}
}

func (s *Scheduler) Run(ctx context.Context, tasks chan<- model.ProbeTask) {
	ticker := time.NewTicker(s.tick)
	defer ticker.Stop()

	if err := s.TickOnce(ctx, time.Now(), tasks); err != nil {
		log.Printf("scheduler initial tick failed: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if err := s.TickOnce(ctx, now, tasks); err != nil {
				log.Printf("scheduler tick failed: %v", err)
			}
		}
	}
}

func (s *Scheduler) TickOnce(ctx context.Context, now time.Time, tasks chan<- model.ProbeTask) error {
	targets, err := s.source.ListTargets(ctx, true)
	if err != nil {
		return err
	}

	seen := make(map[int64]struct{}, len(targets))
	for _, t := range targets {
		seen[t.ID] = struct{}{}
		if t.IntervalSec <= 0 {
			t.IntervalSec = 10
		}

		nextAt, ok := s.next[t.ID]
		if ok && now.Before(nextAt) {
			continue
		}

		taskID := atomic.AddUint64(&s.seq, 1)
		task := model.ProbeTask{
			TaskID:      fmt.Sprintf("%d-%d", now.UnixNano(), taskID),
			Target:      t,
			ScheduledAt: now,
		}

		select {
		case tasks <- task:
			s.next[t.ID] = now.Add(time.Duration(t.IntervalSec) * time.Second)
		case <-ctx.Done():
			return ctx.Err()
		default:
			log.Printf("scheduler dropped task target_id=%d target_name=%s: task queue full", t.ID, t.Name)
		}
	}

	for id := range s.next {
		if _, ok := seen[id]; !ok {
			delete(s.next, id)
		}
	}
	return nil
}
