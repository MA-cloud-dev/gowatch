# GoWatch Enterprise Evaluation Report

**generated_at:** `2026-06-08T23:38:46+08:00`
**window_since:** `2026-06-08T23:35:46+08:00`
**seed_batch:** `control-runtime-clean-3m-20260608-233525`

## 测试摘要

| metric | value |
|---|---:|
| total_targets | 1000 |
| total_results | 23663 |
| targets_with_results | 1000 |
| targets_without_results | 0 |
| coverage_rate | 100.00% |
| observed_success_rate | 61.69% |
| failure_rate | 38.31% |
| avg_latency_ms | 262.63 |
| p95_latency_ms | 1618 |
| p99_latency_ms | 2500 |

## 场景总览

| scenario | targets | results | expected_success | observed_success | expected_latency | avg_latency_ms | p95 | p99 | expected_alert | alerted_targets | recall | false_alerts | false_positive |
|---|---:|---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|
| inventory-alert-storm | 41 | 737 | 0.00% | 0.00% | 0-50ms | 0.29 | 2 | 3 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-minor-flaky | 41 | 736 | 95.00% | 95.52% | 0-50ms | 0.15 | 1 | 2 | none | 0 | 0.00% | 0 | 0.00% |
| inventory-offline-online | 41 | 738 | 50.00% | 0.00% | 0-50ms | 0.25 | 2 | 3 | failure_rate,consecutive_failures | 41 | 100.00% | 0 | 0.00% |
| inventory-ok | 42 | 754 | 100.00% | 100.00% | 0-50ms | 0.21 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| inventory-random-500 | 41 | 737 | 70.00% | 69.74% | 0-50ms | 0.25 | 2 | 3 | failure_rate | 40 | 97.56% | 0 | 0.00% |
| mysql-borderline-slow | 42 | 715 | 100.00% | 100.00% | 450-850ms | 550.79 | 628 | 826 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-db-pressure | 42 | 750 | 100.00% | 100.00% | 20-100ms | 60.16 | 97 | 99 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-ok | 42 | 754 | 100.00% | 100.00% | 0-50ms | 0.14 | 1 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| mysql-slow | 42 | 678 | 100.00% | 100.00% | 400-1800ms | 1102.21 | 1734 | 1792 | high_latency | 41 | 97.62% | 0 | 0.00% |
| mysql-timeout | 42 | 609 | 0.00% | 0.00% | 800-900ms | 2500.05 | 2500 | 2501 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-dependency-failure | 42 | 1507 | 0.00% | 0.00% | 0-50ms | 0.26 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| order-minor-flaky | 42 | 1510 | 95.00% | 95.63% | 0-50ms | 0.23 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| order-ok | 42 | 1508 | 100.00% | 100.00% | 0-50ms | 0.26 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| order-random-500 | 42 | 1511 | 70.00% | 69.36% | 0-50ms | 0.27 | 2 | 3 | failure_rate | 42 | 100.00% | 0 | 0.00% |
| order-recovering | 42 | 1511 | 60.00% | 0.00% | 0-50ms | 0.22 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-always-500 | 42 | 1512 | 0.00% | 0.00% | 0-50ms | 0.26 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-dependency-failure | 42 | 1510 | 0.00% | 0.00% | 0-50ms | 0.23 | 2 | 3 | failure_rate,consecutive_failures | 42 | 100.00% | 0 | 0.00% |
| payment-latency-jitter | 42 | 1235 | 100.00% | 100.00% | 200-2000ms | 1105.63 | 1907 | 1984 | high_latency | 42 | 100.00% | 0 | 0.00% |
| payment-ok | 42 | 1507 | 100.00% | 100.00% | 0-50ms | 0.23 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| payment-slow | 42 | 1235 | 100.00% | 100.00% | 400-1800ms | 1108.36 | 1738 | 1785 | high_latency | 42 | 100.00% | 0 | 0.00% |
| user-borderline-slow | 41 | 473 | 100.00% | 100.00% | 450-850ms | 555.68 | 770 | 825 | none | 0 | 0.00% | 0 | 0.00% |
| user-ok | 41 | 490 | 100.00% | 100.00% | 0-50ms | 0.19 | 2 | 3 | none | 0 | 0.00% | 0 | 0.00% |
| user-random-500 | 41 | 492 | 70.00% | 68.29% | 0-50ms | 0.25 | 2 | 3 | failure_rate | 32 | 78.05% | 0 | 0.00% |
| user-slow | 41 | 454 | 100.00% | 100.00% | 400-1800ms | 1111.71 | 1736 | 1791 | high_latency | 40 | 97.56% | 0 | 0.00% |

## 正样本场景评价

| scenario | expected_alert | correct_alert_targets | first_fault_at | recovery_at | first_alert_at | alert_latency_ms | pre_recovery_success | post_recovery_success |
|---|---|---:|---|---|---|---:|---:|---:|
| inventory-alert-storm | failure_rate,consecutive_failures | 41 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:08+08:00 | 42637 | n/a | n/a |
| inventory-offline-online | failure_rate,consecutive_failures | 41 | 2026-06-08T23:35:25+08:00 | 2026-06-08T23:40:25+08:00 | 2026-06-08T23:36:08+08:00 | 42637 | n/a | n/a |
| inventory-random-500 | failure_rate | 40 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| mysql-slow | high_latency | 41 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| mysql-timeout | failure_rate,consecutive_failures | 42 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:08+08:00 | 42637 | n/a | n/a |
| order-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| order-random-500 | failure_rate | 42 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| order-recovering | failure_rate,consecutive_failures | 42 | 2026-06-08T23:35:25+08:00 | 2026-06-08T23:42:25+08:00 | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| payment-always-500 | failure_rate,consecutive_failures | 42 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| payment-dependency-failure | failure_rate,consecutive_failures | 42 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| payment-latency-jitter | high_latency | 42 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:18+08:00 | 52637 | n/a | n/a |
| payment-slow | high_latency | 42 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:28+08:00 | 62637 | n/a | n/a |
| user-random-500 | failure_rate | 32 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:08+08:00 | 42637 | n/a | n/a |
| user-slow | high_latency | 40 | 2026-06-08T23:35:25+08:00 | n/a | 2026-06-08T23:36:08+08:00 | 42637 | n/a | n/a |

## 负样本场景评价

| scenario | expectation | targets | results | actual_alerted_targets | false_alert_targets | false_positive_rate | avg_latency_ms | p95 | p99 |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| inventory-minor-flaky | should not alert | 41 | 736 | 0 | 0 | 0.00% | 0.15 | 1 | 2 |
| inventory-ok | should not alert | 42 | 754 | 0 | 0 | 0.00% | 0.21 | 2 | 3 |
| mysql-borderline-slow | should not alert | 42 | 715 | 0 | 0 | 0.00% | 550.79 | 628 | 826 |
| mysql-db-pressure | should not alert | 42 | 750 | 0 | 0 | 0.00% | 60.16 | 97 | 99 |
| mysql-ok | should not alert | 42 | 754 | 0 | 0 | 0.00% | 0.14 | 1 | 3 |
| order-minor-flaky | should not alert | 42 | 1510 | 0 | 0 | 0.00% | 0.23 | 2 | 3 |
| order-ok | should not alert | 42 | 1508 | 0 | 0 | 0.00% | 0.26 | 2 | 3 |
| payment-ok | should not alert | 42 | 1507 | 0 | 0 | 0.00% | 0.23 | 2 | 3 |
| user-borderline-slow | should not alert | 41 | 473 | 0 | 0 | 0.00% | 555.68 | 770 | 825 |
| user-ok | should not alert | 41 | 490 | 0 | 0 | 0.00% | 0.19 | 2 | 3 |

## 告警质量

| metric | value |
|---|---:|
| expected_alert_targets | 583 |
| correctly_alerted_targets | 571 |
| alert_recall | 97.94% |
| false_alert_targets | 0 |
| false_positive_rate | 0.00% |
| avg_alert_latency_ms | 64878.68 |
| max_alert_latency_ms | 192637 |

## 告警风暴与去重

| metric | value |
|---|---:|
| total_alerts | 38 |
| deduplicated_targets | 2184 |
| peak_alerts_per_minute | 13 |

| rule | level | count |
|---|---|---:|
| consecutive_failures | critical | 14 |
| failure_rate | incident | 15 |
| high_latency | warning | 9 |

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
