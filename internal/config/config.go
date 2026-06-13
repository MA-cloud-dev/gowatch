package config

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Config struct {
	MySQLDSN                    string `json:"mysql_dsn"`
	AdminAddr                   string `json:"admin_addr"`
	Auth                        Auth   `json:"auth"`
	ResultWriterCount           int    `json:"result_writer_count"`
	ResultBatchSize             int    `json:"result_batch_size"`
	ResultFlushIntervalMS       int    `json:"result_flush_interval_ms"`
	ResultQueueSize             int    `json:"result_queue_size"`
	ProbeAllowPrivateTargets    bool   `json:"probe_allow_private_targets"`
	SchedulerTickSeconds        int    `json:"scheduler_tick_seconds"`
	RuleIntervalSeconds         int    `json:"rule_interval_seconds"`
	RuleWindowSeconds           int    `json:"rule_window_seconds"`
	AlertDedupSeconds           int    `json:"alert_dedup_seconds"`
	FailureRateThreshold        int    `json:"failure_rate_threshold"`
	ConsecutiveFailures         int    `json:"consecutive_failures"`
	LatencyThresholdMS          int64  `json:"latency_threshold_ms"`
	RuleMinSamples              int    `json:"rule_min_samples"`
	RuleConfirmWindows          int    `json:"rule_confirm_windows"`
	RuleRequiredBadWindows      int    `json:"rule_required_bad_windows"`
	AlertAggregateWindowSeconds int    `json:"alert_aggregate_window_seconds"`
	AlertAggregateMinTargets    int    `json:"alert_aggregate_min_targets"`
	MetricsLogSeconds           int    `json:"metrics_log_seconds"`
	StorageMaxOpenConns         int    `json:"storage_max_open_conns"`
	StorageMaxIdleConns         int    `json:"storage_max_idle_conns"`
	StorageConnMaxMinutes       int    `json:"storage_conn_max_minutes"`
}

type Auth struct {
	Enabled           bool   `json:"enabled"`
	AdminUsername     string `json:"admin_username"`
	AdminPassword     string `json:"admin_password"`
	AdminPasswordHash string `json:"admin_password_hash"`
	SessionSecret     string `json:"session_secret"`
	SessionTTLMinutes int    `json:"session_ttl_minutes"`
	CookieSecure      bool   `json:"cookie_secure"`
}

func Defaults() Config {
	return Config{
		AdminAddr: "127.0.0.1:8080",
		Auth: Auth{
			Enabled:           true,
			SessionTTLMinutes: 480,
		},
		ResultWriterCount:           4,
		ResultBatchSize:             500,
		ResultFlushIntervalMS:       1000,
		ResultQueueSize:             10000,
		SchedulerTickSeconds:        1,
		RuleIntervalSeconds:         10,
		RuleWindowSeconds:           60,
		AlertDedupSeconds:           60,
		FailureRateThreshold:        30,
		ConsecutiveFailures:         5,
		LatencyThresholdMS:          1000,
		RuleMinSamples:              10,
		RuleConfirmWindows:          3,
		RuleRequiredBadWindows:      2,
		AlertAggregateWindowSeconds: 60,
		AlertAggregateMinTargets:    3,
		MetricsLogSeconds:           60,
		StorageMaxOpenConns:         20,
		StorageMaxIdleConns:         10,
		StorageConnMaxMinutes:       5,
	}
}

func Load(path string) (Config, error) {
	cfg := Defaults()
	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	if cfg.MySQLDSN == "" {
		return cfg, errors.New("mysql_dsn is required")
	}
	if cfg.Auth.Enabled {
		if cfg.Auth.AdminUsername == "" {
			return cfg, errors.New("auth.admin_username is required when auth is enabled")
		}
		if cfg.Auth.AdminPassword == "" && cfg.Auth.AdminPasswordHash == "" {
			return cfg, errors.New("auth.admin_password or auth.admin_password_hash is required when auth is enabled")
		}
		if cfg.Auth.SessionSecret == "" {
			return cfg, errors.New("auth.session_secret is required when auth is enabled")
		}
		if cfg.Auth.SessionTTLMinutes <= 0 {
			cfg.Auth.SessionTTLMinutes = Defaults().Auth.SessionTTLMinutes
		}
	}
	return cfg, nil
}

func (c Config) SchedulerTick() time.Duration {
	return time.Duration(c.SchedulerTickSeconds) * time.Second
}

func (c Config) RuleInterval() time.Duration {
	return time.Duration(c.RuleIntervalSeconds) * time.Second
}

func (c Config) RuleWindow() time.Duration {
	return time.Duration(c.RuleWindowSeconds) * time.Second
}

func (c Config) AlertDedupWindow() time.Duration {
	return time.Duration(c.AlertDedupSeconds) * time.Second
}

func (c Config) StorageConnMaxLifetime() time.Duration {
	return time.Duration(c.StorageConnMaxMinutes) * time.Minute
}

func (c Config) ResultFlushInterval() time.Duration {
	return time.Duration(c.ResultFlushIntervalMS) * time.Millisecond
}

func (c Config) AlertAggregateWindow() time.Duration {
	return time.Duration(c.AlertAggregateWindowSeconds) * time.Second
}

func (c Config) MetricsLogInterval() time.Duration {
	return time.Duration(c.MetricsLogSeconds) * time.Second
}

func (a Auth) SessionTTL() time.Duration {
	return time.Duration(a.SessionTTLMinutes) * time.Minute
}
