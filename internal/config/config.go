package config

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Config struct {
	MySQLDSN              string `json:"mysql_dsn"`
	AdminAddr             string `json:"admin_addr"`
	WorkerCount           int    `json:"worker_count"`
	TaskQueueSize         int    `json:"task_queue_size"`
	ResultQueueSize       int    `json:"result_queue_size"`
	SchedulerTickSeconds  int    `json:"scheduler_tick_seconds"`
	RuleIntervalSeconds   int    `json:"rule_interval_seconds"`
	RuleWindowSeconds     int    `json:"rule_window_seconds"`
	AlertDedupSeconds     int    `json:"alert_dedup_seconds"`
	FailureRateThreshold  int    `json:"failure_rate_threshold"`
	ConsecutiveFailures   int    `json:"consecutive_failures"`
	LatencyThresholdMS    int64  `json:"latency_threshold_ms"`
	StorageMaxOpenConns   int    `json:"storage_max_open_conns"`
	StorageMaxIdleConns   int    `json:"storage_max_idle_conns"`
	StorageConnMaxMinutes int    `json:"storage_conn_max_minutes"`
}

func Defaults() Config {
	return Config{
		AdminAddr:             ":8080",
		WorkerCount:           100,
		TaskQueueSize:         10000,
		ResultQueueSize:       10000,
		SchedulerTickSeconds:  1,
		RuleIntervalSeconds:   10,
		RuleWindowSeconds:     60,
		AlertDedupSeconds:     60,
		FailureRateThreshold:  20,
		ConsecutiveFailures:   3,
		LatencyThresholdMS:    1000,
		StorageMaxOpenConns:   20,
		StorageMaxIdleConns:   10,
		StorageConnMaxMinutes: 5,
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
