package model

import "time"

type Target struct {
	ID          int64     `json:"id"`
	Job         string    `json:"job"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Method      string    `json:"method"`
	TimeoutMS   int       `json:"timeout_ms"`
	IntervalSec int       `json:"interval_sec"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

type SystemState struct {
	Running   bool      `json:"running"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProbeResult struct {
	TargetID   int64     `json:"target_id"`
	TargetJob  string    `json:"target_job"`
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
	TargetJob  string    `json:"target_job"`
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

type AlertFilter struct {
	Since time.Time
	Job   string
	Level string
	Rule  string
	Limit int
}

type AlertEventFilter struct {
	Since time.Time
	Scope string
	Level string
	Rule  string
	Limit int
}

type OverviewStats struct {
	WindowSeconds       int64   `json:"window_seconds"`
	TotalTargets        int     `json:"total_targets"`
	EnabledTargets      int     `json:"enabled_targets"`
	ActiveTargets       int     `json:"active_targets"`
	ServiceCount        int     `json:"service_count"`
	TotalResults        int     `json:"total_results"`
	SuccessCount        int     `json:"success_count"`
	FailureCount        int     `json:"failure_count"`
	SuccessRate         float64 `json:"success_rate"`
	FailureRate         float64 `json:"failure_rate"`
	AverageLatencyMS    float64 `json:"average_latency_ms"`
	P95LatencyMS        int64   `json:"p95_latency_ms"`
	P99LatencyMS        int64   `json:"p99_latency_ms"`
	ActiveAlertCount    int     `json:"active_alert_count"`
	ActiveIncidentCount int     `json:"active_incident_count"`
}

type JobStats struct {
	Job              string  `json:"job"`
	TotalTargets     int     `json:"total_targets"`
	EnabledTargets   int     `json:"enabled_targets"`
	ActiveTargets    int     `json:"active_targets"`
	TotalResults     int     `json:"total_results"`
	SuccessCount     int     `json:"success_count"`
	FailureCount     int     `json:"failure_count"`
	SuccessRate      float64 `json:"success_rate"`
	AverageLatencyMS float64 `json:"average_latency_ms"`
	P95LatencyMS     int64   `json:"p95_latency_ms"`
	P99LatencyMS     int64   `json:"p99_latency_ms"`
	AlertCount       int     `json:"alert_count"`
}

type TargetSeriesPoint struct {
	Time             time.Time `json:"time"`
	TotalResults     int       `json:"total_results"`
	SuccessCount     int       `json:"success_count"`
	FailureCount     int       `json:"failure_count"`
	SuccessRate      float64   `json:"success_rate"`
	AverageLatencyMS float64   `json:"average_latency_ms"`
	P95LatencyMS     int64     `json:"p95_latency_ms"`
}

type TargetSeries struct {
	TargetID      int64               `json:"target_id"`
	WindowSeconds int64               `json:"window_seconds"`
	StepSeconds   int64               `json:"step_seconds"`
	Points        []TargetSeriesPoint `json:"points"`
}

type DashboardTrendPoint struct {
	Time             time.Time `json:"time"`
	TotalResults     int       `json:"total_results"`
	SuccessCount     int       `json:"success_count"`
	FailureCount     int       `json:"failure_count"`
	SuccessRate      float64   `json:"success_rate"`
	AverageLatencyMS float64   `json:"average_latency_ms"`
	P95LatencyMS     int64     `json:"p95_latency_ms"`
}

type ServiceSummary struct {
	Job              string  `json:"job"`
	Status           string  `json:"status"`
	TotalTargets     int     `json:"total_targets"`
	EnabledTargets   int     `json:"enabled_targets"`
	ActiveTargets    int     `json:"active_targets"`
	TotalResults     int     `json:"total_results"`
	SuccessCount     int     `json:"success_count"`
	FailureCount     int     `json:"failure_count"`
	SuccessRate      float64 `json:"success_rate"`
	FailureRate      float64 `json:"failure_rate"`
	AverageLatencyMS float64 `json:"average_latency_ms"`
	P95LatencyMS     int64   `json:"p95_latency_ms"`
	AlertCount       int     `json:"alert_count"`
	IncidentCount    int     `json:"incident_count"`
}

type InstanceSummary struct {
	TargetID            int64     `json:"target_id"`
	TargetJob           string    `json:"target_job"`
	TargetName          string    `json:"target_name"`
	URL                 string    `json:"url"`
	Method              string    `json:"method"`
	TimeoutMS           int       `json:"timeout_ms"`
	IntervalSec         int       `json:"interval_sec"`
	Enabled             bool      `json:"enabled"`
	Status              string    `json:"status"`
	StartedAt           time.Time `json:"started_at,omitempty"`
	LastProbeAt         time.Time `json:"last_probe_at,omitempty"`
	LastSuccess         bool      `json:"last_success"`
	LastStatus          int       `json:"last_status"`
	LastLatency         int64     `json:"last_latency_ms"`
	LastError           string    `json:"last_error,omitempty"`
	ProbeCount          uint64    `json:"probe_count"`
	SuccessCount        uint64    `json:"success_count"`
	FailureCount        uint64    `json:"failure_count"`
	WindowResults       int       `json:"window_results"`
	WindowSuccessCount  int       `json:"window_success_count"`
	WindowFailureCount  int       `json:"window_failure_count"`
	WindowSuccessRate   float64   `json:"window_success_rate"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
}

type InstanceProbePoint struct {
	CheckedAt  time.Time `json:"checked_at"`
	Success    bool      `json:"success"`
	StatusCode int       `json:"status_code"`
	LatencyMS  int64     `json:"latency_ms"`
	ErrorMsg   string    `json:"error_msg"`
}

type DashboardOverview struct {
	WindowSeconds       int64                 `json:"window_seconds"`
	GeneratedAt         time.Time             `json:"generated_at"`
	Stats               OverviewStats         `json:"stats"`
	ResultQueueLen      int                   `json:"result_queue_len"`
	ResultQueueCapacity int                   `json:"result_queue_capacity"`
	TopServices         []ServiceSummary      `json:"top_services"`
	Trend               []DashboardTrendPoint `json:"trend"`
	RecentAlertEvents   []AlertEvent          `json:"recent_alert_events"`
}

type ServiceDashboard struct {
	WindowSeconds    int64                `json:"window_seconds"`
	GeneratedAt      time.Time            `json:"generated_at"`
	SelectedJob      string               `json:"selected_job"`
	Services         []ServiceSummary     `json:"services"`
	Instances        []InstanceSummary    `json:"instances"`
	SelectedInstance *InstanceSummary     `json:"selected_instance,omitempty"`
	InstancePoints   []InstanceProbePoint `json:"instance_points"`
}
