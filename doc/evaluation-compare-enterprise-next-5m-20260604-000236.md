# GoWatch Evaluation Compare Report

## 优化说明

| technique | reason |
|---|---|
| alert aggregation | reduce repeated broadcasts and summarize same-rule same-scope storms |
| scheduler jitter | spread first probes across each target interval to avoid synchronized bursts |
| batch insert | reduce MySQL round trips and disk IO pressure for probe results |
| rule tuning | keep multi-window confirmation and lower sensitivity to short jitter |

## 指标对比

| metric | baseline | current | delta |
|---|---:|---:|---:|
| coverage_rate | 100.00% | 100.00% | 0.00% |
| total_results | 60000 | 34287 | -25713 |
| observed_success_rate | 49.13% | 43.53% | -5.60% |
| alert_recall | 99.56% | 33.53% | -66.03% |
| false_positive_rate | 7.81% | 0.00% | -7.81% |
| total_alerts | 5572 | 26 | -5546 |
| peak_alerts_per_minute | 1131 | 5 | -1126 |
| p95_latency_ms | 1563 | 1259 | -304 |
| p99_latency_ms | 2114 | 1767 | -347 |

## 场景变化

| scenario | baseline | current |
|---|---|---|
| latency-jitter | PASS | FAIL |
| recovering | PASS | FAIL |
| offline-online | PASS | FAIL |
| dependency-failure | PASS | FAIL |
| borderline-slow | PASS | PASS |
| random-500 | PASS | PASS |
| timeout | PASS | PASS |
| always-500 | PASS | PASS |
| alert-storm | PASS | FAIL |
| db-pressure | FAIL | PASS |
| minor-flaky | FAIL | PASS |
| ok | PASS | PASS |
| slow | PASS | FAIL |
