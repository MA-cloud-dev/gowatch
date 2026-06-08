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
	AlertDetails              uint64
	AlertAggregateEvents      uint64
	AlertDedupSkips           uint64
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

func (c *Counters) IncAlertDetail() {
	atomic.AddUint64(&c.AlertDetails, 1)
}

func (c *Counters) IncAlertAggregateEvent() {
	atomic.AddUint64(&c.AlertAggregateEvents, 1)
}

func (c *Counters) IncAlertDedupSkip() {
	atomic.AddUint64(&c.AlertDedupSkips, 1)
}

func (c *Counters) Snapshot() Counters {
	return Counters{
		SchedulerDroppedTasks:     atomic.LoadUint64(&c.SchedulerDroppedTasks),
		WorkerDroppedResults:      atomic.LoadUint64(&c.WorkerDroppedResults),
		ResultBatchFlushes:        atomic.LoadUint64(&c.ResultBatchFlushes),
		ResultBatchInsertFailures: atomic.LoadUint64(&c.ResultBatchInsertFailures),
		ResultBatchRows:           atomic.LoadUint64(&c.ResultBatchRows),
		AlertDetails:              atomic.LoadUint64(&c.AlertDetails),
		AlertAggregateEvents:      atomic.LoadUint64(&c.AlertAggregateEvents),
		AlertDedupSkips:           atomic.LoadUint64(&c.AlertDedupSkips),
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
			log.Printf("gowatch metrics scheduler_dropped_tasks=%d worker_dropped_results=%d result_batch_flushes=%d result_batch_insert_failures=%d result_batch_avg_size=%.2f alert_details=%d alert_aggregate_events=%d alert_dedup_skips=%d",
				s.SchedulerDroppedTasks,
				s.WorkerDroppedResults,
				s.ResultBatchFlushes,
				s.ResultBatchInsertFailures,
				avgBatchSize,
				s.AlertDetails,
				s.AlertAggregateEvents,
				s.AlertDedupSkips,
			)
		}
	}
}
