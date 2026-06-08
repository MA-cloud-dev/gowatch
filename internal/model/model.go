package model

import "time"

type Target struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Method      string    `json:"method"`
	TimeoutMS   int       `json:"timeout_ms"`
	IntervalSec int       `json:"interval_sec"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

type ProbeTask struct {
	TaskID      string    `json:"task_id"`
	Target      Target    `json:"target"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

type ProbeResult struct {
	TargetID   int64     `json:"target_id"`
	TargetName string    `json:"target_name"`
	URL        string    `json:"url"`
	Success    bool      `json:"success"`
	StatusCode int       `json:"status_code"`
	LatencyMS  int64     `json:"latency_ms"`
	ErrorMsg   string    `json:"error_msg"`
	CheckedAt  time.Time `json:"checked_at"`
}

type Alert struct {
	ID         int64     `json:"id"`
	TargetID   int64     `json:"target_id"`
	TargetName string    `json:"target_name"`
	RuleName   string    `json:"rule_name"`
	Level      string    `json:"level"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
}

type AlertEvent struct {
	ID            int64     `json:"id"`
	EventKey      string    `json:"event_key"`
	RuleName      string    `json:"rule_name"`
	Level         string    `json:"level"`
	Scope         string    `json:"scope"`
	AffectedCount int       `json:"affected_count"`
	SampleTargets string    `json:"sample_targets"`
	Message       string    `json:"message"`
	FirstSeenAt   time.Time `json:"first_seen_at"`
	LastSeenAt    time.Time `json:"last_seen_at"`
	CreatedAt     time.Time `json:"created_at"`
}
