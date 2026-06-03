# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-03T00:16:49+08:00`
**window_since:** `2026-06-03T00:01:48+08:00`
**seed_batch:** `enterprise-15m-20260603-000116`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 179971 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 57.13% |
| failure_rate | 42.87% |
| avg_latency_ms | 509.21 |
| p95_latency_ms | 1603 |
| p99_latency_ms | 2139 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| ok | 80 | 14399 | 100.00% | 98.43% | 0-50ms | 175.94 | 480 | 524 | none | 5 | 0.00% | 5 | 6.25% |
| random-500 | 80 | 14400 | 70.00% | 68.94% | 0-50ms | 202.62 | 516 | 604 | failure_rate | 80 | 100.00% | 0 | 0.00% |
| slow | 70 | 12594 | 100.00% | 91.88% | 400-1800ms | 1350.37 | 2134 | 2236 | high_latency | 70 | 100.00% | 0 | 0.00% |
| timeout | 70 | 12600 | 0.00% | 0.00% | 800-900ms | 753.25 | 809 | 814 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| always-500 | 80 | 14396 | 0.00% | 0.00% | 0-50ms | 174.90 | 496 | 574 | failure_rate,consecutive_failures | 80 | 100.00% | 0 | 0.00% |
| latency-jitter | 70 | 12595 | 100.00% | 97.48% | 200-2000ms | 1373.44 | 2256 | 2412 | high_latency | 70 | 100.00% | 0 | 0.00% |
| recovering | 70 | 12600 | 60.00% | 55.83% | 0-50ms | 242.04 | 527 | 607 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| offline-online | 70 | 12600 | 50.00% | 67.41% | 0-50ms | 287.53 | 530 | 609 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| dependency-failure | 70 | 12600 | 0.00% | 0.00% | 0-50ms | 395.96 | 487 | 514 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| alert-storm | 100 | 17992 | 0.00% | 0.00% | 0-50ms | 326.75 | 508 | 575 | failure_rate,consecutive_failures | 100 | 100.00% | 0 | 0.00% |
| db-pressure | 80 | 14400 | 100.00% | 96.09% | 20-100ms | 352.06 | 611 | 689 | none | 68 | 0.00% | 68 | 85.00% |
| borderline-slow | 80 | 14400 | 100.00% | 86.51% | 450-850ms | 860.00 | 1145 | 1277 | none | 79 | 0.00% | 79 | 98.75% |
| minor-flaky | 80 | 14395 | 95.00% | 90.66% | 0-50ms | 339.22 | 513 | 661 | none | 53 | 0.00% | 53 | 66.25% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| random-500 | failure_rate | 80 | 2026-06-03T00:01:16+08:00 | n/a | 2026-06-03T00:01:56+08:00 | 39642 | n/a | n/a |
| slow | high_latency | 70 | 2026-06-03T00:01:16+08:00 | n/a | 2026-06-03T00:01:56+08:00 | 39642 | n/a | n/a |
| timeout | failure_rate,consecutive_failures | 70 | 2026-06-03T00:01:16+08:00 | n/a | 2026-06-03T00:02:26+08:00 | 69642 | n/a | n/a |
| always-500 | failure_rate,consecutive_failures | 80 | 2026-06-03T00:01:16+08:00 | n/a | 2026-06-03T00:02:26+08:00 | 69642 | n/a | n/a |
| latency-jitter | high_latency | 70 | 2026-06-03T00:01:16+08:00 | n/a | 2026-06-03T00:01:56+08:00 | 39642 | n/a | n/a |
| recovering | failure_rate,consecutive_failures | 70 | 2026-06-03T00:01:16+08:00 | 2026-06-03T00:08:16+08:00 | 2026-06-03T00:02:26+08:00 | 69642 | 0.00% | 98.32% |
| offline-online | failure_rate,consecutive_failures | 70 | 2026-06-03T00:01:16+08:00 | 2026-06-03T00:06:16+08:00 | 2026-06-03T00:02:26+08:00 | 69642 | 0.00% | 96.27% |
| dependency-failure | failure_rate,consecutive_failures | 70 | 2026-06-03T00:01:16+08:00 | n/a | 2026-06-03T00:02:36+08:00 | 79642 | n/a | n/a |
| alert-storm | failure_rate,consecutive_failures | 100 | 2026-06-03T00:01:16+08:00 | n/a | 2026-06-03T00:02:36+08:00 | 79642 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| ok | should not alert | 80 | 14399 | 5 | 5 | 6.25% | 175.94 | 480 | 524 |
| db-pressure | should not alert | 80 | 14400 | 68 | 68 | 85.00% | 352.06 | 611 | 689 |
| borderline-slow | should not alert | 80 | 14400 | 79 | 79 | 98.75% | 860.00 | 1145 | 1277 |
| minor-flaky | should not alert | 80 | 14395 | 53 | 53 | 66.25% | 339.22 | 513 | 661 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 680 |
| correctly_alerted_targets | 680 |
| alert_recall | 100.00% |
| false_alert_targets | 205 |
| false_positive_rate | 64.06% |
| avg_alert_latency_ms | 73450.82 |
| max_alert_latency_ms | 139642 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 15653 |
| deduplicated_targets | 885 |
| peak_alerts_per_minute | 1325 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 5796 |
| failure_rate | warning | 7692 |
| high_latency | warning | 2165 |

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
