# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-08T23:29:46+08:00`
**window_since:** `2026-06-08T23:26:41+08:00`
**seed_batch:** `control-runtime-3m-20260608-232610`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 23634 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 61.43% |
| failure_rate | 38.57% |
| avg_latency_ms | 274.70 |
| p95_latency_ms | 1635 |
| p99_latency_ms | 2500 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| inventory-alert-storm | 41 | 735 | 0.00% | 0.00% | 0-50ms | 15.76 | 32 | 425 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-minor-flaky | 41 | 738 | 95.00% | 93.90% | 0-50ms | 13.23 | 26 | 259 | none | 1 | 0.00% | 1 | 2.44% |
| inventory-offline-online | 41 | 737 | 50.00% | 0.00% | 0-50ms | 10.20 | 45 | 196 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-ok | 42 | 756 | 100.00% | 99.47% | 0-50ms | 11.01 | 36 | 289 | none | 0 | 0.00% | 0 | 0.00% |
| inventory-random-500 | 41 | 738 | 70.00% | 70.05% | 0-50ms | 18.34 | 34 | 665 | failure_rate | 40 | 97.56% | 0 | 0.00% |
| mysql-borderline-slow | 42 | 714 | 100.00% | 99.72% | 450-850ms | 567.96 | 787 | 940 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-db-pressure | 42 | 749 | 100.00% | 99.20% | 20-100ms | 77.36 | 149 | 496 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-ok | 42 | 756 | 100.00% | 99.07% | 0-50ms | 10.15 | 33 | 279 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-slow | 42 | 680 | 100.00% | 99.56% | 400-1800ms | 1122.58 | 1755 | 1916 | high_latency | 42 | 100.00% | 0 | 0.00% |
| mysql-timeout | 42 | 608 | 0.00% | 0.00% | 800-900ms | 2491.89 | 2584 | 2706 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-dependency-failure | 42 | 1503 | 0.00% | 0.00% | 0-50ms | 13.88 | 29 | 300 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-minor-flaky | 42 | 1505 | 95.00% | 94.68% | 0-50ms | 12.95 | 31 | 341 | none | 1 | 0.00% | 1 | 2.38% |
| order-ok | 42 | 1507 | 100.00% | 99.40% | 0-50ms | 11.49 | 28 | 239 | none | 0 | 0.00% | 0 | 0.00% |
| order-random-500 | 42 | 1504 | 70.00% | 70.55% | 0-50ms | 17.91 | 50 | 542 | failure_rate | 42 | 100.00% | 0 | 0.00% |
| order-recovering | 42 | 1507 | 60.00% | 0.00% | 0-50ms | 14.70 | 42 | 363 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-always-500 | 42 | 1504 | 0.00% | 0.00% | 0-50ms | 15.56 | 31 | 425 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-dependency-failure | 42 | 1503 | 0.00% | 0.00% | 0-50ms | 16.23 | 41 | 467 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-latency-jitter | 42 | 1242 | 100.00% | 99.84% | 200-2000ms | 1087.44 | 1923 | 1993 | high_latency | 42 | 100.00% | 0 | 0.00% |
| payment-ok | 42 | 1504 | 100.00% | 99.40% | 0-50ms | 14.09 | 36 | 398 | none | 0 | 0.00% | 0 | 0.00% |
| payment-slow | 42 | 1232 | 100.00% | 99.51% | 400-1800ms | 1124.06 | 1742 | 1798 | high_latency | 42 | 100.00% | 0 | 0.00% |
| user-borderline-slow | 41 | 471 | 100.00% | 99.79% | 450-850ms | 567.96 | 774 | 929 | none | 0 | 0.00% | 0 | 0.00% |
| user-ok | 41 | 492 | 100.00% | 99.19% | 0-50ms | 18.49 | 48 | 470 | none | 0 | 0.00% | 0 | 0.00% |
| user-random-500 | 41 | 491 | 70.00% | 64.97% | 0-50ms | 14.95 | 56 | 545 | failure_rate | 39 | 95.12% | 0 | 0.00% |
| user-slow | 41 | 458 | 100.00% | 98.91% | 400-1800ms | 1084.93 | 1725 | 1790 | high_latency | 41 | 100.00% | 0 | 0.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| inventory-alert-storm | failure_rate,consecutive_failures | 41 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| inventory-offline-online | failure_rate,consecutive_failures | 41 | 2026-06-08T23:26:10+08:00 | 2026-06-08T23:31:10+08:00 | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| inventory-random-500 | failure_rate | 40 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| mysql-slow | high_latency | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:27:07+08:00 | 56595 | n/a | n/a |
| mysql-timeout | failure_rate,consecutive_failures | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| order-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| order-random-500 | failure_rate | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| order-recovering | failure_rate,consecutive_failures | 42 | 2026-06-08T23:26:10+08:00 | 2026-06-08T23:33:10+08:00 | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| payment-always-500 | failure_rate,consecutive_failures | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:57+08:00 | 46595 | n/a | n/a |
| payment-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:27:07+08:00 | 56595 | n/a | n/a |
| payment-latency-jitter | high_latency | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:27:07+08:00 | 56595 | n/a | n/a |
| payment-slow | high_latency | 42 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:27:07+08:00 | 56595 | n/a | n/a |
| user-random-500 | failure_rate | 39 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:47+08:00 | 36595 | n/a | n/a |
| user-slow | high_latency | 41 | 2026-06-08T23:26:10+08:00 | n/a | 2026-06-08T23:26:47+08:00 | 36595 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| inventory-minor-flaky | should not alert | 41 | 738 | 1 | 1 | 2.44% | 13.23 | 26 | 259 |
| inventory-ok | should not alert | 42 | 756 | 0 | 0 | 0.00% | 11.01 | 36 | 289 |
| mysql-borderline-slow | should not alert | 42 | 714 | 0 | 0 | 0.00% | 567.96 | 787 | 940 |
| mysql-db-pressure | should not alert | 42 | 749 | 0 | 0 | 0.00% | 77.36 | 149 | 496 |
| mysql-ok | should not alert | 42 | 756 | 0 | 0 | 0.00% | 10.15 | 33 | 279 |
| order-minor-flaky | should not alert | 42 | 1505 | 1 | 1 | 2.38% | 12.95 | 31 | 341 |
| order-ok | should not alert | 42 | 1507 | 0 | 0 | 0.00% | 11.49 | 28 | 239 |
| payment-ok | should not alert | 42 | 1504 | 0 | 0 | 0.00% | 14.09 | 36 | 398 |
| user-borderline-slow | should not alert | 41 | 471 | 0 | 0 | 0.00% | 567.96 | 774 | 929 |
| user-ok | should not alert | 41 | 492 | 0 | 0 | 0.00% | 18.49 | 48 | 470 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 583 |
| correctly_alerted_targets | 580 |
| alert_recall | 99.49% |
| false_alert_targets | 2 |
| false_positive_rate | 0.48% |
| avg_alert_latency_ms | 65095.00 |
| max_alert_latency_ms | 196595 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 52 |
| deduplicated_targets | 7669 |
| peak_alerts_per_minute | 13 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 20 |
| failure_rate | incident | 20 |
| high_latency | warning | 12 |

## 结论

| scenario | status | reason |
|---|---|---|
| inventory-alert-storm | PASS | scenario matched expected alert behavior |
| inventory-minor-flaky | FAIL | negative sample produced alerts |
| inventory-offline-online | PASS | scenario matched expected alert behavior |
| inventory-ok | PASS | negative sample produced no false alerts |
| inventory-random-500 | PASS | scenario matched expected alert behavior |
| mysql-borderline-slow | PASS | negative sample produced no false alerts |
| mysql-db-pressure | PASS | negative sample produced no false alerts |
| mysql-ok | PASS | negative sample produced no false alerts |
| mysql-slow | PASS | scenario matched expected alert behavior |
| mysql-timeout | PASS | scenario matched expected alert behavior |
| order-dependency-failure | PASS | scenario matched expected alert behavior |
| order-minor-flaky | FAIL | negative sample produced alerts |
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
