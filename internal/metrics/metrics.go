package metrics

import (
	"context"
	"log"
	"sync/atomic"
	"time"
)

type Counters struct {
	SchedulerDroppedTasks     uint64
	WorkerDroppedResults      uint64
	ResultBatchFlushes        uint64
	ResultBatchInsertFailures uint64
	ResultBatchRows           uint64
	ResultBatchInsertMillis   uint64
	AlertDetails              uint64
	AlertAggregateEvents      uint64
	AlertDedupSkips           uint64
	TargetEventsPublished     uint64
	TargetEventsDropped       uint64
	TargetEventsApplied       uint64
	TargetEventsFailed        uint64
	SupervisorReconciles      uint64
	SupervisorReconcileFails  uint64
	SupervisorStartedTargets  uint64
	SupervisorStoppedTargets  uint64
	ProbeSuccesses            uint64
	ProbeFailures             uint64
}

func (c *Counters) IncSchedulerDroppedTask() {
	atomic.AddUint64(&c.SchedulerDroppedTasks, 1)
}

func (c *Counters) IncWorkerDroppedResult() {
	atomic.AddUint64(&c.WorkerDroppedResults, 1)
}

func (c *Counters) AddResultBatch(rows int) {
	if rows <= 0 {
		return
	}
	atomic.AddUint64(&c.ResultBatchFlushes, 1)
	atomic.AddUint64(&c.ResultBatchRows, uint64(rows))
}

func (c *Counters) IncResultBatchInsertFailure() {
	atomic.AddUint64(&c.ResultBatchInsertFailures, 1)
}

func (c *Counters) AddResultBatchInsertDuration(d time.Duration) {
	if d <= 0 {
		return
	}
	atomic.AddUint64(&c.ResultBatchInsertMillis, uint64(d.Milliseconds()))
}

func (c *Counters) IncAlertDetail() {
	atomic.AddUint64(&c.AlertDetails, 1)
}

func (c *Counters) IncAlertAggregateEvent() {
	atomic.AddUint64(&c.AlertAggregateEvents, 1)
}

func (c *Counters) IncAlertDedupSkip() {
	atomic.AddUint64(&c.AlertDedupSkips, 1)
}

func (c *Counters) IncTargetEventPublished() {
	atomic.AddUint64(&c.TargetEventsPublished, 1)
}

func (c *Counters) IncTargetEventDropped() {
	atomic.AddUint64(&c.TargetEventsDropped, 1)
}

func (c *Counters) IncTargetEventApplied() {
	atomic.AddUint64(&c.TargetEventsApplied, 1)
}

func (c *Counters) IncTargetEventFailed() {
	atomic.AddUint64(&c.TargetEventsFailed, 1)
}

func (c *Counters) IncSupervisorReconcile() {
	atomic.AddUint64(&c.SupervisorReconciles, 1)
}

func (c *Counters) IncSupervisorReconcileFailure() {
	atomic.AddUint64(&c.SupervisorReconcileFails, 1)
}

func (c *Counters) IncSupervisorStartedTarget() {
	atomic.AddUint64(&c.SupervisorStartedTargets, 1)
}

func (c *Counters) IncSupervisorStoppedTarget() {
	atomic.AddUint64(&c.SupervisorStoppedTargets, 1)
}

func (c *Counters) IncProbeSuccess() {
	atomic.AddUint64(&c.ProbeSuccesses, 1)
}

func (c *Counters) IncProbeFailure() {
	atomic.AddUint64(&c.ProbeFailures, 1)
}

func (c *Counters) Snapshot() Counters {
	return Counters{
		SchedulerDroppedTasks:     atomic.LoadUint64(&c.SchedulerDroppedTasks),
		WorkerDroppedResults:      atomic.LoadUint64(&c.WorkerDroppedResults),
		ResultBatchFlushes:        atomic.LoadUint64(&c.ResultBatchFlushes),
		ResultBatchInsertFailures: atomic.LoadUint64(&c.ResultBatchInsertFailures),
		ResultBatchRows:           atomic.LoadUint64(&c.ResultBatchRows),
		ResultBatchInsertMillis:   atomic.LoadUint64(&c.ResultBatchInsertMillis),
		AlertDetails:              atomic.LoadUint64(&c.AlertDetails),
		AlertAggregateEvents:      atomic.LoadUint64(&c.AlertAggregateEvents),
		AlertDedupSkips:           atomic.LoadUint64(&c.AlertDedupSkips),
		TargetEventsPublished:     atomic.LoadUint64(&c.TargetEventsPublished),
		TargetEventsDropped:       atomic.LoadUint64(&c.TargetEventsDropped),
		TargetEventsApplied:       atomic.LoadUint64(&c.TargetEventsApplied),
		TargetEventsFailed:        atomic.LoadUint64(&c.TargetEventsFailed),
		SupervisorReconciles:      atomic.LoadUint64(&c.SupervisorReconciles),
		SupervisorReconcileFails:  atomic.LoadUint64(&c.SupervisorReconcileFails),
		SupervisorStartedTargets:  atomic.LoadUint64(&c.SupervisorStartedTargets),
		SupervisorStoppedTargets:  atomic.LoadUint64(&c.SupervisorStoppedTargets),
		ProbeSuccesses:            atomic.LoadUint64(&c.ProbeSuccesses),
		ProbeFailures:             atomic.LoadUint64(&c.ProbeFailures),
	}
}

func (c *Counters) RunLogger(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s := c.Snapshot()
			avgBatchSize := float64(0)
			if s.ResultBatchFlushes > 0 {
				avgBatchSize = float64(s.ResultBatchRows) / float64(s.ResultBatchFlushes)
			}
			avgInsertMS := float64(0)
			if s.ResultBatchFlushes > 0 {
				avgInsertMS = float64(s.ResultBatchInsertMillis) / float64(s.ResultBatchFlushes)
			}
			log.Printf("gowatch metrics scheduler_dropped_tasks=%d worker_dropped_results=%d result_batch_flushes=%d result_batch_insert_failures=%d result_batch_avg_size=%.2f result_batch_avg_insert_ms=%.2f target_events_published=%d target_events_dropped=%d target_events_applied=%d target_events_failed=%d supervisor_reconciles=%d supervisor_reconcile_fails=%d supervisor_started_targets=%d supervisor_stopped_targets=%d probe_successes=%d probe_failures=%d alert_details=%d alert_aggregate_events=%d alert_dedup_skips=%d",
				s.SchedulerDroppedTasks,
				s.WorkerDroppedResults,
				s.ResultBatchFlushes,
				s.ResultBatchInsertFailures,
				avgBatchSize,
				avgInsertMS,
				s.TargetEventsPublished,
				s.TargetEventsDropped,
				s.TargetEventsApplied,
				s.TargetEventsFailed,
				s.SupervisorReconciles,
				s.SupervisorReconcileFails,
				s.SupervisorStartedTargets,
				s.SupervisorStoppedTargets,
				s.ProbeSuccesses,
				s.ProbeFailures,
				s.AlertDetails,
				s.AlertAggregateEvents,
				s.AlertDedupSkips,
			)
		}
	}
}
