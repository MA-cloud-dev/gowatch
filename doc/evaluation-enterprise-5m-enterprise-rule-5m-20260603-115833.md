# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-03T12:04:38+08:00`
**window_since:** `2026-06-03T11:59:35+08:00`
**seed_batch:** `enterprise-rule-5m-20260603-115833`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 60006 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 47.62% |
| failure_rate | 52.38% |
| avg_latency_ms | 476.97 |
| p95_latency_ms | 1530 |
| p99_latency_ms | 2089 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| ok | 80 | 4800 | 100.00% | 95.02% | 0-50ms | 197.77 | 454 | 483 | none | 41 | 0.00% | 41 | 51.25% |
| random-500 | 80 | 4800 | 70.00% | 66.73% | 0-50ms | 202.89 | 465 | 524 | failure_rate | 80 | 100.00% | 0 | 0.00% |
| slow | 70 | 4197 | 100.00% | 86.25% | 400-1800ms | 1263.08 | 2089 | 2194 | high_latency | 70 | 100.00% | 0 | 0.00% |
| timeout | 70 | 4200 | 0.00% | 0.00% | 800-900ms | 755.46 | 807 | 810 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| always-500 | 80 | 4800 | 0.00% | 0.00% | 0-50ms | 153.02 | 439 | 473 | failure_rate,consecutive_failures | 80 | 100.00% | 0 | 0.00% |
| latency-jitter | 70 | 4212 | 100.00% | 91.00% | 200-2000ms | 1271.79 | 2200 | 2373 | high_latency | 70 | 100.00% | 0 | 0.00% |
| recovering | 70 | 4200 | 60.00% | 0.00% | 0-50ms | 193.63 | 447 | 473 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| offline-online | 70 | 4200 | 50.00% | 17.98% | 0-50ms | 263.05 | 473 | 532 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| dependency-failure | 70 | 4200 | 0.00% | 0.00% | 0-50ms | 344.59 | 483 | 619 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| alert-storm | 100 | 6000 | 0.00% | 0.00% | 0-50ms | 327.55 | 468 | 496 | failure_rate,consecutive_failures | 100 | 100.00% | 0 | 0.00% |
| db-pressure | 80 | 4797 | 100.00% | 98.42% | 20-100ms | 269.25 | 509 | 546 | none | 4 | 0.00% | 4 | 5.00% |
| borderline-slow | 80 | 4800 | 100.00% | 88.96% | 450-850ms | 793.10 | 1104 | 1263 | none | 54 | 0.00% | 54 | 67.50% |
| minor-flaky | 80 | 4800 | 95.00% | 75.27% | 0-50ms | 354.90 | 483 | 591 | none | 80 | 0.00% | 80 | 100.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| random-500 | failure_rate | 80 | 2026-06-03T11:58:33+08:00 | n/a | 2026-06-03T11:59:42+08:00 | 68964 | n/a | n/a |
| slow | high_latency | 70 | 2026-06-03T11:58:33+08:00 | n/a | 2026-06-03T11:59:42+08:00 | 68964 | n/a | n/a |
| timeout | failure_rate,consecutive_failures | 70 | 2026-06-03T11:58:33+08:00 | n/a | 2026-06-03T12:00:42+08:00 | 128964 | n/a | n/a |
| always-500 | failure_rate,consecutive_failures | 80 | 2026-06-03T11:58:33+08:00 | n/a | 2026-06-03T12:00:32+08:00 | 118964 | n/a | n/a |
| latency-jitter | high_latency | 70 | 2026-06-03T11:58:33+08:00 | n/a | 2026-06-03T11:59:42+08:00 | 68964 | n/a | n/a |
| recovering | failure_rate,consecutive_failures | 70 | 2026-06-03T11:58:33+08:00 | 2026-06-03T12:05:33+08:00 | 2026-06-03T12:00:42+08:00 | 128964 | n/a | n/a |
| offline-online | failure_rate,consecutive_failures | 70 | 2026-06-03T11:58:33+08:00 | 2026-06-03T12:03:33+08:00 | 2026-06-03T12:00:42+08:00 | 128964 | 0.00% | 89.88% |
| dependency-failure | failure_rate,consecutive_failures | 70 | 2026-06-03T11:58:33+08:00 | n/a | 2026-06-03T12:00:42+08:00 | 128964 | n/a | n/a |
| alert-storm | failure_rate,consecutive_failures | 100 | 2026-06-03T11:58:33+08:00 | n/a | 2026-06-03T12:00:42+08:00 | 128964 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| ok | should not alert | 80 | 4800 | 41 | 41 | 51.25% | 197.77 | 454 | 483 |
| db-pressure | should not alert | 80 | 4797 | 4 | 4 | 5.00% | 269.25 | 509 | 546 |
| borderline-slow | should not alert | 80 | 4800 | 54 | 54 | 67.50% | 793.10 | 1104 | 1263 |
| minor-flaky | should not alert | 80 | 4800 | 80 | 80 | 100.00% | 354.90 | 483 | 591 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 680 |
| correctly_alerted_targets | 680 |
| alert_recall | 100.00% |
| false_alert_targets | 179 |
| false_positive_rate | 55.94% |
| avg_alert_latency_ms | 122596.35 |
| max_alert_latency_ms | 128964 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 5297 |
| deduplicated_targets | 859 |
| peak_alerts_per_minute | 1417 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 1779 |
| failure_rate | warning | 2883 |
| high_latency | warning | 635 |

## 结论

| scenario | status | reason |
|---|---|---|
| ok | FAIL | negative sample produced alerts |
| random-500 | PASS | scenario matched expected alert behavior |
| slow | PASS | scenario matched expected alert behavior |
| timeout | PASS | scenario matched expected alert behavior |
| always-500 | PASS | scenario matched expected alert behavior |
| latency-jitter | PASS | scenario matched expected alert behavior |
| recovering | PASS | scenario matched expected alert behavior |
| offline-online | PASS | scenario matched expected alert behavior |
| dependency-failure | PASS | scenario matched expected alert behavior |
| alert-storm | PASS | scenario matched expected alert behavior |
| db-pressure | FAIL | negative sample produced alerts |
| borderline-slow | FAIL | negative sample produced alerts |
| minor-flaky | FAIL | negative sample produced alerts |
