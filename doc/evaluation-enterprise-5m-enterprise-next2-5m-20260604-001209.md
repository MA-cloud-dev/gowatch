# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-04T00:17:43+08:00`
**window_since:** `2026-06-04T00:12:43+08:00`
**seed_batch:** `enterprise-next2-5m-20260604-001209`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 34413 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 43.45% |
| failure_rate | 56.55% |
| avg_latency_ms | 265.36 |
| p95_latency_ms | 1272 |
| p99_latency_ms | 1780 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| ok | 80 | 4785 | 100.00% | 100.00% | 0-50ms | 15.40 | 37 | 46 | none | 0 | 0.00% | 0 | 0.00% |
| random-500 | 80 | 4784 | 70.00% | 69.92% | 0-50ms | 22.15 | 40 | 48 | failure_rate | 79 | 98.75% | 0 | 0.00% |
| slow | 70 | 2099 | 100.00% | 100.00% | 400-1800ms | 1114.41 | 1746 | 1804 | high_latency | 70 | 100.00% | 0 | 0.00% |
| timeout | 70 | 4200 | 0.00% | 0.00% | 800-900ms | 800.08 | 801 | 801 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| always-500 | 80 | 4783 | 0.00% | 0.00% | 0-50ms | 20.04 | 39 | 47 | failure_rate,consecutive_failures | 80 | 100.00% | 0 | 0.00% |
| latency-jitter | 70 | 2098 | 100.00% | 100.00% | 200-2000ms | 1139.31 | 1950 | 2014 | high_latency | 70 | 100.00% | 0 | 0.00% |
| recovering | 70 | 2093 | 60.00% | 0.00% | 0-50ms | 23.42 | 40 | 50 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| offline-online | 70 | 2093 | 50.00% | 10.99% | 0-50ms | 23.10 | 40 | 48 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| dependency-failure | 70 | 2093 | 0.00% | 0.00% | 0-50ms | 24.05 | 40 | 49 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| alert-storm | 100 | 2991 | 0.00% | 0.00% | 0-50ms | 24.45 | 42 | 48 | failure_rate,consecutive_failures | 100 | 100.00% | 0 | 0.00% |
| db-pressure | 80 | 797 | 100.00% | 100.00% | 20-100ms | 84.21 | 126 | 136 | none | 0 | 0.00% | 0 | 0.00% |
| borderline-slow | 80 | 800 | 100.00% | 100.00% | 450-850ms | 581.18 | 797 | 863 | none | 0 | 0.00% | 0 | 0.00% |
| minor-flaky | 80 | 797 | 95.00% | 100.00% | 0-50ms | 17.39 | 39 | 46 | none | 0 | 0.00% | 0 | 0.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| random-500 | failure_rate | 79 | 2026-06-04T00:12:09+08:00 | n/a | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |
| slow | high_latency | 70 | 2026-06-04T00:12:09+08:00 | n/a | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |
| timeout | failure_rate,consecutive_failures | 70 | 2026-06-04T00:12:09+08:00 | n/a | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |
| always-500 | failure_rate,consecutive_failures | 80 | 2026-06-04T00:12:09+08:00 | n/a | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |
| latency-jitter | high_latency | 70 | 2026-06-04T00:12:09+08:00 | n/a | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |
| recovering | failure_rate,consecutive_failures | 70 | 2026-06-04T00:12:09+08:00 | 2026-06-04T00:19:09+08:00 | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |
| offline-online | failure_rate,consecutive_failures | 70 | 2026-06-04T00:12:09+08:00 | 2026-06-04T00:17:09+08:00 | 2026-06-04T00:13:06+08:00 | 57137 | 0.00% | 100.00% |
| dependency-failure | failure_rate,consecutive_failures | 70 | 2026-06-04T00:12:09+08:00 | n/a | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |
| alert-storm | failure_rate,consecutive_failures | 100 | 2026-06-04T00:12:09+08:00 | n/a | 2026-06-04T00:13:06+08:00 | 57137 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| ok | should not alert | 80 | 4785 | 0 | 0 | 0.00% | 15.40 | 37 | 46 |
| db-pressure | should not alert | 80 | 797 | 0 | 0 | 0.00% | 84.21 | 126 | 136 |
| borderline-slow | should not alert | 80 | 800 | 0 | 0 | 0.00% | 581.18 | 797 | 863 |
| minor-flaky | should not alert | 80 | 797 | 0 | 0 | 0.00% | 17.39 | 39 | 46 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 680 |
| correctly_alerted_targets | 679 |
| alert_recall | 99.85% |
| false_alert_targets | 0 |
| false_positive_rate | 0.00% |
| avg_alert_latency_ms | 67402.10 |
| max_alert_latency_ms | 327137 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 75 |
| deduplicated_targets | 5378 |
| peak_alerts_per_minute | 15 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 25 |
| consecutive_failures | incident | 5 |
| failure_rate | incident | 35 |
| high_latency | warning | 10 |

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
| db-pressure | PASS | negative sample produced no false alerts |
| borderline-slow | PASS | negative sample produced no false alerts |
| minor-flaky | PASS | negative sample produced no false alerts |
