# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-08T22:21:08+08:00`
**window_since:** `2026-06-08T22:18:08+08:00`
**seed_batch:** `event-driven-3m-20260608-221636`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 23705 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 61.42% |
| failure_rate | 38.58% |
| avg_latency_ms | 261.57 |
| p95_latency_ms | 1611 |
| p99_latency_ms | 2500 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| inventory-alert-storm | 41 | 738 | 0.00% | 0.00% | 0-50ms | 0.27 | 2 | 3 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-minor-flaky | 41 | 738 | 95.00% | 88.89% | 0-50ms | 0.24 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| inventory-offline-online | 41 | 738 | 50.00% | 0.00% | 0-50ms | 0.30 | 2 | 3 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-ok | 42 | 756 | 100.00% | 100.00% | 0-50ms | 0.27 | 2 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| inventory-random-500 | 41 | 738 | 70.00% | 69.51% | 0-50ms | 0.30 | 2 | 2 | failure_rate | 40 | 97.56% | 0 | 0.00% |
| mysql-borderline-slow | 42 | 716 | 100.00% | 100.00% | 450-850ms | 561.02 | 779 | 839 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-db-pressure | 42 | 750 | 100.00% | 100.00% | 20-100ms | 60.79 | 96 | 101 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-ok | 42 | 756 | 100.00% | 100.00% | 0-50ms | 0.21 | 2 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-slow | 42 | 682 | 100.00% | 100.00% | 400-1800ms | 1089.06 | 1705 | 1781 | high_latency | 42 | 100.00% | 0 | 0.00% |
| mysql-timeout | 42 | 602 | 0.00% | 0.00% | 800-900ms | 2500.05 | 2501 | 2501 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-dependency-failure | 42 | 1512 | 0.00% | 0.00% | 0-50ms | 0.29 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-minor-flaky | 42 | 1512 | 95.00% | 93.39% | 0-50ms | 0.34 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| order-ok | 42 | 1512 | 100.00% | 100.00% | 0-50ms | 0.38 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| order-random-500 | 42 | 1512 | 70.00% | 68.92% | 0-50ms | 0.36 | 2 | 3 | failure_rate | 42 | 100.00% | 0 | 0.00% |
| order-recovering | 42 | 1512 | 60.00% | 0.00% | 0-50ms | 0.27 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-always-500 | 42 | 1512 | 0.00% | 0.00% | 0-50ms | 0.27 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-dependency-failure | 42 | 1512 | 0.00% | 0.00% | 0-50ms | 0.28 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-latency-jitter | 42 | 1237 | 100.00% | 100.00% | 200-2000ms | 1094.09 | 1911 | 1980 | high_latency | 42 | 100.00% | 0 | 0.00% |
| payment-ok | 42 | 1512 | 100.00% | 100.00% | 0-50ms | 0.32 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| payment-slow | 42 | 1242 | 100.00% | 100.00% | 400-1800ms | 1099.59 | 1726 | 1780 | high_latency | 42 | 100.00% | 0 | 0.00% |
| user-borderline-slow | 41 | 475 | 100.00% | 100.00% | 450-850ms | 547.55 | 629 | 822 | none | 0 | 0.00% | 0 | 0.00% |
| user-ok | 41 | 492 | 100.00% | 100.00% | 0-50ms | 0.27 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| user-random-500 | 41 | 492 | 70.00% | 71.14% | 0-50ms | 0.33 | 2 | 3 | failure_rate | 30 | 73.17% | 0 | 0.00% |
| user-slow | 41 | 457 | 100.00% | 100.00% | 400-1800ms | 1140.18 | 1738 | 1787 | high_latency | 41 | 100.00% | 0 | 0.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| inventory-alert-storm | failure_rate,consecutive_failures | 41 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| inventory-offline-online | failure_rate,consecutive_failures | 41 | 2026-06-08T22:17:19+08:00 | 2026-06-08T22:22:19+08:00 | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| inventory-random-500 | failure_rate | 40 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| mysql-slow | high_latency | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| mysql-timeout | failure_rate,consecutive_failures | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| order-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| order-random-500 | failure_rate | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| order-recovering | failure_rate,consecutive_failures | 42 | 2026-06-08T22:17:19+08:00 | 2026-06-08T22:24:19+08:00 | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| payment-always-500 | failure_rate,consecutive_failures | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| payment-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| payment-latency-jitter | high_latency | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:18+08:00 | 58387 | n/a | n/a |
| payment-slow | high_latency | 42 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:18+08:00 | 58387 | n/a | n/a |
| user-random-500 | failure_rate | 30 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |
| user-slow | high_latency | 41 | 2026-06-08T22:17:19+08:00 | n/a | 2026-06-08T22:18:08+08:00 | 48387 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| inventory-minor-flaky | should not alert | 41 | 738 | 0 | 0 | 0.00% | 0.24 | 2 | 3 |
| inventory-ok | should not alert | 42 | 756 | 0 | 0 | 0.00% | 0.27 | 2 | 2 |
| mysql-borderline-slow | should not alert | 42 | 716 | 0 | 0 | 0.00% | 561.02 | 779 | 839 |
| mysql-db-pressure | should not alert | 42 | 750 | 0 | 0 | 0.00% | 60.79 | 96 | 101 |
| mysql-ok | should not alert | 42 | 756 | 0 | 0 | 0.00% | 0.21 | 2 | 2 |
| order-minor-flaky | should not alert | 42 | 1512 | 0 | 0 | 0.00% | 0.34 | 2 | 3 |
| order-ok | should not alert | 42 | 1512 | 0 | 0 | 0.00% | 0.38 | 2 | 3 |
| payment-ok | should not alert | 42 | 1512 | 0 | 0 | 0.00% | 0.32 | 2 | 3 |
| user-borderline-slow | should not alert | 41 | 475 | 0 | 0 | 0.00% | 547.55 | 629 | 822 |
| user-ok | should not alert | 41 | 492 | 0 | 0 | 0.00% | 0.27 | 2 | 3 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 583 |
| correctly_alerted_targets | 571 |
| alert_recall | 97.94% |
| false_alert_targets | 0 |
| false_positive_rate | 0.00% |
| avg_alert_latency_ms | 64604.16 |
| max_alert_latency_ms | 218387 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 46 |
| deduplicated_targets | 4268 |
| peak_alerts_per_minute | 19 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 17 |
| failure_rate | incident | 19 |
| high_latency | warning | 10 |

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
| mysql-slow | PASS | scenario matched expected alert behavior |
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
| user-random-500 | WARN | alert recall below 80% |
| user-slow | PASS | scenario matched expected alert behavior |
