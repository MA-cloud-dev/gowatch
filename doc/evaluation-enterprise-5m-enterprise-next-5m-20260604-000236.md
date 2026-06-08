# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-04T00:08:13+08:00`
**window_since:** `2026-06-04T00:03:13+08:00`
**seed_batch:** `enterprise-next-5m-20260604-000236`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 34287 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 43.53% |
| failure_rate | 56.47% |
| avg_latency_ms | 265.49 |
| p95_latency_ms | 1259 |
| p99_latency_ms | 1767 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| ok | 80 | 4769 | 100.00% | 100.00% | 0-50ms | 16.37 | 46 | 57 | none | 0 | 0.00% | 0 | 0.00% |
| random-500 | 80 | 4768 | 70.00% | 70.09% | 0-50ms | 24.71 | 52 | 74 | failure_rate | 78 | 97.50% | 0 | 0.00% |
| slow | 70 | 2091 | 100.00% | 100.00% | 400-1800ms | 1110.49 | 1747 | 1805 | high_latency | 0 | 0.00% | 0 | 0.00% |
| timeout | 70 | 4172 | 0.00% | 0.00% | 800-900ms | 800.10 | 801 | 801 | failure_rate,consecutive_failures | 70 | 100.00% | 0 | 0.00% |
| always-500 | 80 | 4769 | 0.00% | 0.00% | 0-50ms | 22.81 | 51 | 73 | failure_rate,consecutive_failures | 80 | 100.00% | 0 | 0.00% |
| latency-jitter | 70 | 2088 | 100.00% | 100.00% | 200-2000ms | 1122.86 | 1925 | 2008 | high_latency | 0 | 0.00% | 0 | 0.00% |
| recovering | 70 | 2086 | 60.00% | 0.00% | 0-50ms | 25.95 | 52 | 73 | failure_rate,consecutive_failures | 0 | 0.00% | 0 | 0.00% |
| offline-online | 70 | 2086 | 50.00% | 11.70% | 0-50ms | 25.92 | 51 | 76 | failure_rate,consecutive_failures | 0 | 0.00% | 0 | 0.00% |
| dependency-failure | 70 | 2086 | 0.00% | 0.00% | 0-50ms | 26.49 | 51 | 71 | failure_rate,consecutive_failures | 0 | 0.00% | 0 | 0.00% |
| alert-storm | 100 | 2980 | 0.00% | 0.00% | 0-50ms | 27.40 | 52 | 73 | failure_rate,consecutive_failures | 0 | 0.00% | 0 | 0.00% |
| db-pressure | 80 | 797 | 100.00% | 100.00% | 20-100ms | 87.36 | 130 | 147 | none | 0 | 0.00% | 0 | 0.00% |
| borderline-slow | 80 | 798 | 100.00% | 100.00% | 450-850ms | 581.58 | 689 | 868 | none | 0 | 0.00% | 0 | 0.00% |
| minor-flaky | 80 | 797 | 95.00% | 100.00% | 0-50ms | 18.74 | 48 | 68 | none | 0 | 0.00% | 0 | 0.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| random-500 | failure_rate | 78 | 2026-06-04T00:02:36+08:00 | n/a | 2026-06-04T00:03:31+08:00 | 55046 | n/a | n/a |
| slow | high_latency | 0 | 2026-06-04T00:02:36+08:00 | n/a | n/a | n/a | n/a | n/a |
| timeout | failure_rate,consecutive_failures | 70 | 2026-06-04T00:02:36+08:00 | n/a | 2026-06-04T00:03:31+08:00 | 55046 | n/a | n/a |
| always-500 | failure_rate,consecutive_failures | 80 | 2026-06-04T00:02:36+08:00 | n/a | 2026-06-04T00:03:31+08:00 | 55046 | n/a | n/a |
| latency-jitter | high_latency | 0 | 2026-06-04T00:02:36+08:00 | n/a | n/a | n/a | n/a | n/a |
| recovering | failure_rate,consecutive_failures | 0 | 2026-06-04T00:02:36+08:00 | 2026-06-04T00:09:36+08:00 | n/a | n/a | n/a | n/a |
| offline-online | failure_rate,consecutive_failures | 0 | 2026-06-04T00:02:36+08:00 | 2026-06-04T00:07:36+08:00 | n/a | n/a | 0.00% | 100.00% |
| dependency-failure | failure_rate,consecutive_failures | 0 | 2026-06-04T00:02:36+08:00 | n/a | n/a | n/a | n/a | n/a |
| alert-storm | failure_rate,consecutive_failures | 0 | 2026-06-04T00:02:36+08:00 | n/a | n/a | n/a | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| ok | should not alert | 80 | 4769 | 0 | 0 | 0.00% | 16.37 | 46 | 57 |
| db-pressure | should not alert | 80 | 797 | 0 | 0 | 0.00% | 87.36 | 130 | 147 |
| borderline-slow | should not alert | 80 | 798 | 0 | 0 | 0.00% | 581.58 | 689 | 868 |
| minor-flaky | should not alert | 80 | 797 | 0 | 0 | 0.00% | 18.74 | 48 | 68 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 680 |
| correctly_alerted_targets | 228 |
| alert_recall | 33.53% |
| false_alert_targets | 0 |
| false_positive_rate | 0.00% |
| avg_alert_latency_ms | 66668.81 |
| max_alert_latency_ms | 315046 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 26 |
| deduplicated_targets | 1719 |
| peak_alerts_per_minute | 5 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 10 |
| failure_rate | incident | 16 |

## 结论

| scenario | status | reason |
|---|---|---|
| ok | PASS | negative sample produced no false alerts |
| random-500 | PASS | scenario matched expected alert behavior |
| slow | FAIL | expected alert did not trigger |
| timeout | PASS | scenario matched expected alert behavior |
| always-500 | PASS | scenario matched expected alert behavior |
| latency-jitter | FAIL | expected alert did not trigger |
| recovering | FAIL | expected alert did not trigger |
| offline-online | FAIL | expected alert did not trigger |
| dependency-failure | FAIL | expected alert did not trigger |
| alert-storm | FAIL | expected alert did not trigger |
| db-pressure | PASS | negative sample produced no false alerts |
| borderline-slow | PASS | negative sample produced no false alerts |
| minor-flaky | PASS | negative sample produced no false alerts |
