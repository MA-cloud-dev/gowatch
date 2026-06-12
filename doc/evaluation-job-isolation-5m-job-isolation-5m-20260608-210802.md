# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-08T21:14:24+08:00`
**window_since:** `2026-06-08T21:09:23+08:00`
**seed_batch:** `job-isolation-5m-20260608-210802`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 39544 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 60.45% |
| failure_rate | 39.55% |
| avg_latency_ms | 227.69 |
| p95_latency_ms | 1246 |
| p99_latency_ms | 1740 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| inventory-alert-storm | 41 | 1226 | 0.00% | 0.00% | 0-50ms | 0.14 | 1 | 2 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-minor-flaky | 41 | 1227 | 95.00% | 96.66% | 0-50ms | 0.11 | 1 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| inventory-offline-online | 41 | 1226 | 50.00% | 13.38% | 0-50ms | 0.16 | 1 | 2 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-ok | 42 | 1256 | 100.00% | 100.00% | 0-50ms | 0.11 | 1 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| inventory-random-500 | 41 | 1226 | 70.00% | 72.02% | 0-50ms | 0.14 | 1 | 3 | failure_rate | 41 | 100.00% | 0 | 0.00% |
| mysql-borderline-slow | 42 | 1195 | 100.00% | 100.00% | 450-850ms | 551.41 | 629 | 830 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-db-pressure | 42 | 1249 | 100.00% | 100.00% | 20-100ms | 61.55 | 96 | 100 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-ok | 42 | 1256 | 100.00% | 100.00% | 0-50ms | 0.14 | 1 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-slow | 42 | 1148 | 100.00% | 56.01% | 400-1800ms | 982.21 | 1200 | 1201 | high_latency | 42 | 40.48% | 0 | 0.00% |
| mysql-timeout | 42 | 1124 | 0.00% | 0.00% | 800-900ms | 1200.08 | 1201 | 1201 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-dependency-failure | 42 | 2512 | 0.00% | 0.00% | 0-50ms | 0.07 | 0 | 1 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-minor-flaky | 42 | 2511 | 95.00% | 94.98% | 0-50ms | 0.08 | 1 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| order-ok | 42 | 2511 | 100.00% | 100.00% | 0-50ms | 0.07 | 1 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| order-random-500 | 42 | 2512 | 70.00% | 71.54% | 0-50ms | 0.09 | 1 | 2 | failure_rate | 42 | 100.00% | 0 | 0.00% |
| order-recovering | 42 | 2512 | 60.00% | 0.00% | 0-50ms | 0.08 | 0 | 2 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-always-500 | 42 | 2513 | 0.00% | 0.00% | 0-50ms | 0.09 | 1 | 2 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-dependency-failure | 42 | 2512 | 0.00% | 0.00% | 0-50ms | 0.10 | 1 | 2 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-latency-jitter | 42 | 2063 | 100.00% | 99.95% | 200-2000ms | 1095.56 | 1918 | 1985 | high_latency | 42 | 100.00% | 0 | 0.00% |
| payment-ok | 42 | 2512 | 100.00% | 100.00% | 0-50ms | 0.08 | 1 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| payment-slow | 42 | 2061 | 100.00% | 100.00% | 400-1800ms | 1103.49 | 1729 | 1784 | high_latency | 42 | 100.00% | 0 | 0.00% |
| user-borderline-slow | 41 | 789 | 100.00% | 100.00% | 450-850ms | 551.82 | 630 | 839 | none | 0 | 0.00% | 0 | 0.00% |
| user-ok | 41 | 817 | 100.00% | 100.00% | 0-50ms | 0.20 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| user-random-500 | 41 | 818 | 70.00% | 67.73% | 0-50ms | 0.19 | 2 | 3 | failure_rate | 38 | 92.68% | 0 | 0.00% |
| user-slow | 41 | 768 | 100.00% | 76.17% | 400-1800ms | 1066.27 | 1500 | 1501 | high_latency | 40 | 90.24% | 0 | 0.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| inventory-alert-storm | failure_rate,consecutive_failures | 41 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| inventory-offline-online | failure_rate,consecutive_failures | 41 | 2026-06-08T21:08:43+08:00 | 2026-06-08T21:13:43+08:00 | 2026-06-08T21:09:36+08:00 | 52296 | 0.38% | 100.00% |
| inventory-random-500 | failure_rate | 41 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| mysql-slow | high_latency | 17 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| mysql-timeout | failure_rate,consecutive_failures | 42 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| order-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| order-random-500 | failure_rate | 42 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| order-recovering | failure_rate,consecutive_failures | 42 | 2026-06-08T21:08:43+08:00 | 2026-06-08T21:15:43+08:00 | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| payment-always-500 | failure_rate,consecutive_failures | 42 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| payment-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| payment-latency-jitter | high_latency | 42 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:46+08:00 | 62296 | n/a | n/a |
| payment-slow | high_latency | 42 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:36+08:00 | 52296 | n/a | n/a |
| user-random-500 | failure_rate | 38 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:26+08:00 | 42296 | n/a | n/a |
| user-slow | high_latency | 37 | 2026-06-08T21:08:43+08:00 | n/a | 2026-06-08T21:09:26+08:00 | 42296 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| inventory-minor-flaky | should not alert | 41 | 1227 | 0 | 0 | 0.00% | 0.11 | 1 | 2 |
| inventory-ok | should not alert | 42 | 1256 | 0 | 0 | 0.00% | 0.11 | 1 | 2 |
| mysql-borderline-slow | should not alert | 42 | 1195 | 0 | 0 | 0.00% | 551.41 | 629 | 830 |
| mysql-db-pressure | should not alert | 42 | 1249 | 0 | 0 | 0.00% | 61.55 | 96 | 100 |
| mysql-ok | should not alert | 42 | 1256 | 0 | 0 | 0.00% | 0.14 | 1 | 3 |
| order-minor-flaky | should not alert | 42 | 2511 | 0 | 0 | 0.00% | 0.08 | 1 | 2 |
| order-ok | should not alert | 42 | 2511 | 0 | 0 | 0.00% | 0.07 | 1 | 2 |
| payment-ok | should not alert | 42 | 2512 | 0 | 0 | 0.00% | 0.08 | 1 | 2 |
| user-borderline-slow | should not alert | 41 | 789 | 0 | 0 | 0.00% | 551.82 | 630 | 839 |
| user-ok | should not alert | 41 | 817 | 0 | 0 | 0.00% | 0.20 | 2 | 3 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 583 |
| correctly_alerted_targets | 551 |
| alert_recall | 94.51% |
| false_alert_targets | 0 |
| false_positive_rate | 0.00% |
| avg_alert_latency_ms | 69156.25 |
| max_alert_latency_ms | 322296 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 72 |
| deduplicated_targets | 4129 |
| peak_alerts_per_minute | 13 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 27 |
| failure_rate | incident | 29 |
| high_latency | warning | 16 |

## 结论

| scenario | status | reason |
|---|---|---|
| inventory-alert-storm | PASS | scenario matched expected alert behavior |
| inventory-minor-flaky | PASS | negative sample produced no false alerts |
| inventory-offline-online | PASS | scenario matched expected alert behavior |
| inventory-ok | PASS | negative sample produced no false alerts |
| inventory-random-500 | PASS | scenario matched expected alert behavior |
| mysql-borderline-slow | PASS | negative sample produced no false alerts |
| mysql-db-pressure | PASS | negative sample produced no false alerts |
| mysql-ok | PASS | negative sample produced no false alerts |
| mysql-slow | WARN | alert recall below 80% |
| mysql-timeout | PASS | scenario matched expected alert behavior |
| order-dependency-failure | PASS | scenario matched expected alert behavior |
| order-minor-flaky | PASS | negative sample produced no false alerts |
| order-ok | PASS | negative sample produced no false alerts |
| order-random-500 | PASS | scenario matched expected alert behavior |
| order-recovering | PASS | scenario matched expected alert behavior |
| payment-always-500 | PASS | scenario matched expected alert behavior |
| payment-dependency-failure | PASS | scenario matched expected alert behavior |
| payment-latency-jitter | PASS | scenario matched expected alert behavior |
| payment-ok | PASS | negative sample produced no false alerts |
| payment-slow | PASS | scenario matched expected alert behavior |
| user-borderline-slow | PASS | negative sample produced no false alerts |
| user-ok | PASS | negative sample produced no false alerts |
| user-random-500 | PASS | scenario matched expected alert behavior |
| user-slow | PASS | scenario matched expected alert behavior |
