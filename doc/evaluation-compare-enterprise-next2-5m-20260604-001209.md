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
| total_results | 60000 | 34413 | -25587 |
| observed_success_rate | 49.13% | 43.45% | -5.68% |
| alert_recall | 99.56% | 99.85% | 0.29% |
| false_positive_rate | 7.81% | 0.00% | -7.81% |
| total_alerts | 5572 | 75 | -5497 |
| peak_alerts_per_minute | 1131 | 15 | -1116 |
| p95_latency_ms | 1563 | 1272 | -291 |
| p99_latency_ms | 2114 | 1780 | -334 |

## 场景变化

| scenario | baseline | current |
|---|---|---|
| ok | PASS | PASS |
| random-500 | PASS | PASS |
| timeout | PASS | PASS |
| always-500 | PASS | PASS |
| latency-jitter | PASS | PASS |
| recovering | PASS | PASS |
| dependency-failure | PASS | PASS |
| alert-storm | PASS | PASS |
| slow | PASS | PASS |
| offline-online | PASS | PASS |
| db-pressure | FAIL | PASS |
| borderline-slow | PASS | PASS |
| minor-flaky | FAIL | PASS |
