export type Target = {
  id: number
  job: string
  name: string
  url: string
  method: 'GET' | 'HEAD'
  timeout_ms: number
  interval_sec: number
  enabled: boolean
  created_at?: string
}

export type RuntimeTarget = {
  target_id: number
  target_job: string
  target_name: string
  url: string
  method: string
  timeout_ms: number
  interval_sec: number
  started_at: string
  last_probe_at?: string
  last_success: boolean
  last_status: number
  last_latency_ms: number
  last_error?: string
  probe_count: number
  success_count: number
  failure_count: number
}

export type Alert = {
  id: number
  target_id: number
  target_job: string
  target_name: string
  rule_name: string
  level: string
  message: string
  created_at: string
}

export type AlertEvent = {
  id: number
  event_key: string
  rule_name: string
  level: string
  scope: string
  affected_count: number
  sample_targets: string
  message: string
  first_seen_at: string
  last_seen_at: string
  created_at: string
}

export type OverviewStats = {
  window_seconds: number
  total_targets: number
  enabled_targets: number
  active_targets: number
  service_count: number
  total_results: number
  success_count: number
  failure_count: number
  success_rate: number
  failure_rate: number
  average_latency_ms: number
  p95_latency_ms: number
  p99_latency_ms: number
  active_alert_count: number
  active_incident_count: number
}

export type JobStats = {
  job: string
  total_targets: number
  enabled_targets: number
  active_targets: number
  total_results: number
  success_count: number
  failure_count: number
  success_rate: number
  average_latency_ms: number
  p95_latency_ms: number
  p99_latency_ms: number
  alert_count: number
}

export type TargetSeriesPoint = {
  time: string
  total_results: number
  success_count: number
  failure_count: number
  success_rate: number
  average_latency_ms: number
  p95_latency_ms: number
}

export type TargetSeries = {
  target_id: number
  window_seconds: number
  step_seconds: number
  points: TargetSeriesPoint[]
}

export type DashboardTrendPoint = {
  time: string
  total_results: number
  success_count: number
  failure_count: number
  success_rate: number
  average_latency_ms: number
  p95_latency_ms: number
}

export type ServiceSummary = {
  job: string
  status: 'healthy' | 'warning' | 'incident' | 'partial' | 'disabled' | 'unknown'
  total_targets: number
  enabled_targets: number
  active_targets: number
  total_results: number
  success_count: number
  failure_count: number
  success_rate: number
  failure_rate: number
  average_latency_ms: number
  p95_latency_ms: number
  alert_count: number
  incident_count: number
}

export type InstanceSummary = {
  target_id: number
  target_job: string
  target_name: string
  url: string
  method: string
  timeout_ms: number
  interval_sec: number
  enabled: boolean
  status: 'healthy' | 'warning' | 'failing' | 'pending' | 'disabled' | 'partial' | 'unknown'
  started_at?: string
  last_probe_at?: string
  last_success: boolean
  last_status: number
  last_latency_ms: number
  last_error?: string
  probe_count: number
  success_count: number
  failure_count: number
  window_results: number
  window_success_count: number
  window_failure_count: number
  window_success_rate: number
  consecutive_failures: number
}

export type InstanceProbePoint = {
  checked_at: string
  success: boolean
  status_code: number
  latency_ms: number
  error_msg: string
}

export type DashboardOverview = {
  window_seconds: number
  generated_at: string
  stats: OverviewStats
  result_queue_len: number
  result_queue_capacity: number
  top_services: ServiceSummary[]
  trend: DashboardTrendPoint[]
  recent_alert_events: AlertEvent[]
}

export type ServiceDashboard = {
  window_seconds: number
  generated_at: string
  selected_job: string
  services: ServiceSummary[]
  instances: InstanceSummary[]
  selected_instance?: InstanceSummary
  instance_points: InstanceProbePoint[]
}

export type MetricsSnapshot = {
  counters?: Record<string, number>
  result_queue_len?: number
  result_queue_capacity?: number
  target_event_queue_len?: number
  target_event_queue_capacity?: number
  result_batch_avg_size?: number
  result_batch_avg_insert_ms?: number
}

export type RuntimeJobs = {
  active_targets: number
  jobs: Record<string, { job: string; active_targets: number }>
}

export type SystemStatus = {
  running: boolean
  active_targets: number
  updated_at: string
}

export type AuthUser = {
  username: string
  csrf_token?: string
}
