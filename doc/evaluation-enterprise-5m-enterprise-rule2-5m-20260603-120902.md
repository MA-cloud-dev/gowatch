# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-03T12:14:59+08:00`
**window_since:** `2026-06-03T12:09:56+08:00`
**seed_batch:** `enterprise-rule2-5m-20260603-120902`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 60000 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 49.13% |
| failure_rate | 50.87% |
| avg_latency_ms | 472.52 |
| p95_latency_ms | 1563 |
| p99_latency_ms | 2114 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| ok | 80 | 4800 | 100.00% | 95.33% | 0-50ms | 243.99 | 481 | 506 | none | 0 | 0.00% | 0 | 0.00% |
| random-500 | 80 | 4800 | 70.00% | 67.08% | 0-50ms | 197.36 | 462 | 479 | failure_rate | 77 | 96.25% | 0 | 0.00% |
| slow | 70 | 4200 | 100.00% | 88.07% | 400-1800ms | 1289.49 | 2091 | 2182 | high_latency | 70 | 100.00% | 0 | 0.00% |
| timeout | 70 | 4200 | 0.00% | 0.00% | 800-900ms | 781.83 | 806 | 809 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| always-500 | 80 | 4800 | 0.00% | 0.00% | 0-50ms | 121.08 | 398 | 446 | failure_rate,consecutive_failures | 80 | 100.00% | 0 | 0.00% |
| latency-jitter | 70 | 4199 | 100.00% | 93.19% | 200-2000ms | 1314.94 | 2248 | 2404 | high_latency | 70 | 100.00% | 0 | 0.00% |
| recovering | 70 | 4200 | 60.00% | 0.00% | 0-50ms | 181.63 | 435 | 464 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| offline-online | 70 | 4200 | 50.00% | 16.67% | 0-50ms | 240.70 | 468 | 486 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| dependency-failure | 70 | 4200 | 0.00% | 0.00% | 0-50ms | 278.24 | 474 | 502 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| alert-storm | 100 | 6000 | 0.00% | 0.00% | 0-50ms | 330.73 | 483 | 560 | failure_rate,consecutive_failures | 100 | 100.00% | 0 | 0.00% |
| db-pressure | 80 | 4800 | 100.00% | 94.92% | 20-100ms | 295.77 | 527 | 572 | none | 9 | 0.00% | 9 | 11.25% |
| borderline-slow | 80 | 4801 | 100.00% | 94.86% | 450-850ms | 783.49 | 1069 | 1227 | none | 0 | 0.00% | 0 | 0.00% |
| minor-flaky | 80 | 4800 | 95.00% | 88.73% | 0-50ms | 275.48 | 475 | 494 | none | 16 | 0.00% | 16 | 20.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| random-500 | failure_rate | 77 | 2026-06-03T12:09:02+08:00 | n/a | 2026-06-03T12:10:03+08:00 | 61162 | n/a | n/a |
| slow | high_latency | 70 | 2026-06-03T12:09:02+08:00 | n/a | 2026-06-03T12:10:03+08:00 | 61162 | n/a | n/a |
| timeout | failure_rate,consecutive_failures | 70 | 2026-06-03T12:09:02+08:00 | n/a | 2026-06-03T12:10:53+08:00 | 111162 | n/a | n/a |
| always-500 | failure_rate,consecutive_failures | 80 | 2026-06-03T12:09:02+08:00 | n/a | 2026-06-03T12:10:53+08:00 | 111162 | n/a | n/a |
| latency-jitter | high_latency | 70 | 2026-06-03T12:09:02+08:00 | n/a | 2026-06-03T12:10:03+08:00 | 61162 | n/a | n/a |
| recovering | failure_rate,consecutive_failures | 70 | 2026-06-03T12:09:02+08:00 | 2026-06-03T12:16:02+08:00 | 2026-06-03T12:10:03+08:00 | 61162 | n/a | n/a |
| offline-online | failure_rate,consecutive_failures | 70 | 2026-06-03T12:09:02+08:00 | 2026-06-03T12:14:02+08:00 | 2026-06-03T12:10:03+08:00 | 61162 | 0.00% | 94.21% |
| dependency-failure | failure_rate,consecutive_failures | 70 | 2026-06-03T12:09:02+08:00 | n/a | 2026-06-03T12:10:03+08:00 | 61162 | n/a | n/a |
| alert-storm | failure_rate,consecutive_failures | 100 | 2026-06-03T12:09:02+08:00 | n/a | 2026-06-03T12:10:03+08:00 | 61162 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| ok | should not alert | 80 | 4800 | 0 | 0 | 0.00% | 243.99 | 481 | 506 |
| db-pressure | should not alert | 80 | 4800 | 9 | 9 | 11.25% | 295.77 | 527 | 572 |
| borderline-slow | should not alert | 80 | 4801 | 0 | 0 | 0.00% | 783.49 | 1069 | 1227 |
| minor-flaky | should not alert | 80 | 4800 | 16 | 16 | 20.00% | 275.48 | 475 | 494 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 680 |
| correctly_alerted_targets | 677 |
| alert_recall | 99.56% |
| false_alert_targets | 25 |
| false_positive_rate | 7.81% |
| avg_alert_latency_ms | 83067.47 |
| max_alert_latency_ms | 331162 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 5572 |
| deduplicated_targets | 702 |
| peak_alerts_per_minute | 1131 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 2309 |
| failure_rate | warning | 2565 |
| high_latency | warning | 698 |

## 结论

| scenario | status | reason |
|---|---|---|
| ok | PASS | negative sample produced no false alerts |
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
| borderline-slow | PASS | negative sample produced no false alerts |
| minor-flaky | FAIL | negative sample produced alerts |
