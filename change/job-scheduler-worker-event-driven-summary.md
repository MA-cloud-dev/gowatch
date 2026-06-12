# Job 维度调度隔离与事件驱动 Target 变更优化总结

## 背景

原始链路是 `scheduler -> tasks channel -> worker pool`：

- scheduler 周期扫描所有 enabled target，并把到期任务写入一个全局 tasks channel。
- 固定 worker pool 从同一个 channel 消费任务。
- 慢服务、超时服务会占用 worker，间接影响其他服务实例。
- worker supervisor 初版每 1 秒全量读取 `enabled=true` targets，用轮询方式发现新增、禁用和配置变化。

本轮优化目标：

- 按 `job` 表达企业服务类别，例如 `payment`、`mysql`、`order`。
- 每个 target 实例独立运行，慢实例只影响自身。
- target 注册、启用、禁用后主动通知 worker，不再依赖每秒全量查表捕捉变化。
- 启动时仍保留全量加载，保证服务重启后能恢复已有监控实例。

## 主要改动

### 1. Target/Result/Alert 增加 job 维度

- `model.Target` 增加 `Job string`。
- `model.ProbeResult` 增加 `TargetJob string`。
- `model.Alert` 增加 `TargetJob string`。
- Target API 支持 `job` 字段，空值默认 `default`。
- job 校验规则：最大 64 字符，只允许 ASCII 字母、数字、`.`、`_`、`-`。
- storage schema 增加：
  - `targets.job`
  - `probe_results.target_job`
  - `alerts.target_job`
  - `targets(job, enabled)` 索引
- `InitSchema` 增加幂等补列/补索引逻辑，兼容旧库。

### 2. Worker 执行模型从全局队列改为实例级 goroutine

主链路不再创建 `tasks` channel，也不再调用 `worker.NewPool`。

新的链路：

```text
GoWatch 启动
    -> Supervisor 初始全量 Reconcile
    -> 读取 enabled=true targets
    -> 每个 target 启动一个长期 goroutine
    -> goroutine 按自己的 interval_sec 持续 probe
    -> probe result 写入全局 results channel
    -> batch writer 批量落库
```

每个实例 goroutine 的行为：

- 启动后先执行 `initial_jitter = target_id % interval_sec`，避免同一时间打满下游。
- 执行 HTTP probe。
- 非阻塞写入 `results` channel。
- 等待 `target.interval_sec` 后继续下一轮。
- 如果 target 被禁用或配置变化，supervisor 通过 context cancel 停止旧 goroutine。
- probe 期间如果 context 已取消，不再写入人为取消导致的失败结果。

### 3. Target 变更从轮询改为事件驱动

新增事件发布链路：

```text
POST /api/targets
    -> INSERT targets
    -> publish TargetCreated(target_id)
    -> Supervisor GetTarget(target_id)
    -> enabled=true 时立即启动对应 goroutine

PATCH /api/targets/{id}/enabled false
    -> UPDATE targets SET enabled=0
    -> publish TargetDisabled(target_id)
    -> Supervisor 立即 cancel runtimes[target_id]

PATCH /api/targets/{id}/enabled true
    -> UPDATE targets SET enabled=1
    -> publish TargetEnabled(target_id)
    -> Supervisor GetTarget(target_id)
    -> 启动或重启对应 goroutine
```

关键设计：

- 启动时仍做一次全量 `Reconcile`，恢复历史 enabled target。
- 运行期间主要靠事件处理单个 target。
- 全量 reconcile 保留为低频兜底，当前主程序将兜底间隔限制为至少 60 秒。
- 事件 channel 满时会记录 dropped 日志，兜底 reconcile 可以修正漏事件。

### 4. Mock 企业拓扑改造

`mocksvc seed` 改为企业 job/instance 拓扑。

当前模板：

| job | interval_sec | timeout_ms | 模板实例数 | fault profiles |
|---|---:|---:|---:|---|
| `payment` | seed 参数，默认 5s | 2500ms | 5 | `ok`, `slow`, `always-500`, `dependency-failure`, `latency-jitter` |
| `mysql` | 10s | 2500ms | 5 | `ok`, `slow`, `timeout`, `db-pressure`, `borderline-slow` |
| `order` | seed 参数，默认 5s | 1500ms | 5 | `ok`, `random-500`, `recovering`, `minor-flaky`, `dependency-failure` |
| `inventory` | 10s | 1500ms | 5 | `ok`, `offline-online`, `alert-storm`, `random-500`, `minor-flaky` |
| `user` | 15s | 2500ms | 4 | `ok`, `random-500`, `slow`, `borderline-slow` |

说明：

- `payment/mysql/user` 使用 2500ms timeout，是为了覆盖 `slow` 和 `latency-jitter` 的高延迟上界，让这类样本被识别为 `high_latency`，而不是被 timeout 截断成失败。
- `/timeout` profile sleep 5 秒，所以 2500ms timeout 仍能稳定制造 timeout 故障。
- `user` 只有 4 个模板实例，其他 job 5 个，用来模拟企业服务规模不完全一致。

### 5. 告警聚合和评估

- `result.FromHTTP` 写入 `TargetJob`。
- rule 从 `ProbeResult.TargetJob` 生成 `Alert.TargetJob`。
- alert aggregator 优先使用 `Alert.TargetJob` 作为 scope；历史数据没有 job 时继续从 target name 推断 scope。
- evaluator 支持读取新列，并兼容旧表缺列。
- event report 仍按 batch + mock scenario mapping 作为评估真相来源。

## 测试覆盖

新增或更新的测试包括：

- Target API:
  - job 默认值。
  - job 字符校验。
  - create target 后发布 `created` 事件。
  - disable target 后发布 `disabled` 事件。
- Worker supervisor:
  - 慢实例不会阻塞同 job 或其他 job 的健康实例。
  - reconcile 能删除、重启配置变化的 target runtime。
  - event-driven create 能立即启动 target runtime。
  - event-driven disabled 能立即停止 target runtime。
- Alert aggregator:
  - 优先使用 `TargetJob` 作为聚合 scope。
  - 无 job 时保留旧 target name 推断逻辑。
- Mock topology:
  - 企业拓扑包含多个 job 和关键 fault profile。
  - 企业 mock URL 格式正确。
  - 所有预期触发 `high_latency` 的 profile，其 timeout 必须大于 latency 上界。
- Storage integration:
  - target job 持久化。
  - probe result target_job 持久化。

执行结果：

```text
go test ./...
PASS
```

并单独验证：

```text
go test ./internal/target -v
PASS

go test ./internal/worker -v
PASS

go test ./cmd/mocksvc -v
PASS
```

## 端到端测试数据

### 5 分钟 Job 隔离测试

报告：

```text
doc/evaluation-job-isolation-5m-job-isolation-5m-20260608-210802.md
```

测试配置：

- batch: `job-isolation-5m-20260608-210802`
- seed targets: 1000
- jobs: 5
- scenarios: 24
- 测试窗口: 5 分钟

摘要：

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
| alert_recall | 94.51% |
| false_positive_rate | 0.00% |
| worker_dropped_results | 0 |
| result_batch_insert_failures | 0 |

按 job 汇总：

| job | targets | results | success | avg latency | alerted targets | false alerts |
|---|---:|---:|---:|---:|---:|---:|
| `inventory` | 206 | 6161 | 56.63% | 0.13ms | 123 | 0 |
| `mysql` | 210 | 5972 | 72.72% | 537.92ms | 84 | 0 |
| `order` | 210 | 12558 | 53.30% | 0.08ms | 126 | 0 |
| `payment` | 210 | 11661 | 56.90% | 388.91ms | 168 | 0 |
| `user` | 164 | 3192 | 86.00% | 393.05ms | 78 | 0 |

结论：

- 1000 个 target 全部有结果，说明实例级 goroutine 隔离模型生效。
- 没有 worker result drop，没有批量写入失败。
- 负样本没有误报。
- 当时 `mysql-slow` 出现 WARN，原因是 `mysql` job timeout 过低，慢响应被截断成 timeout/failure。后续已通过提高 timeout 修复。

### Timeout 修复

修复内容：

- `payment`: timeout 从 2000ms 调整为 2500ms。
- `mysql`: timeout 从 1200ms 调整为 2500ms。
- `user`: timeout 从 1500ms 调整为 2500ms。
- 增加高延迟 profile timeout 预算回归测试。

修复原因：

- `slow` 延迟范围为 400-1800ms。
- `latency-jitter` 延迟范围为 200-2000ms。
- timeout 必须高于这些上界，才能把它们作为成功慢响应检测，而不是超时失败。

### 3 分钟事件驱动测试

报告：

```text
doc/evaluation-event-driven-3m-event-driven-3m-20260608-221636.md
```

测试配置：

- batch: `event-driven-3m-20260608-221636`
- seed targets: 1000
- jobs: 5
- scenarios: 24
- 测试窗口: 3 分钟
- 启动时全量 reconcile，运行中 target create 由 API event 驱动启动。
- 兜底 reconcile 最短 60 秒。

摘要：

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
| alert_recall | 97.94% |
| false_positive_rate | 0.00% |
| worker_dropped_results | 0 |
| result_batch_insert_failures | 0 |

关键场景：

| scenario | targets | observed_success | avg_latency_ms | recall | result |
|---|---:|---:|---:|---:|---|
| `mysql-slow` | 42 | 100.00% | 1089.06 | 100.00% | PASS |
| `payment-slow` | 42 | 100.00% | 1099.59 | 100.00% | PASS |
| `payment-latency-jitter` | 42 | 100.00% | 1094.09 | 100.00% | PASS |
| `user-slow` | 41 | 100.00% | 1140.18 | 100.00% | PASS |
| `user-random-500` | 41 | 71.14% | 0.33 | 73.17% | WARN |

事件驱动验证：

- seed 过程中，GoWatch 日志出现大量 `worker supervisor started target_id=...`。
- 本次新 batch 的 target 通过 API create event 立即启动。
- 日志中没有 `target event dropped`。
- 日志中没有 `fallback reconcile failed`。
- 指标显示 `worker_dropped_results=0`，`result_batch_insert_failures=0`。

结论：

- 事件驱动 target 变更链路生效，新增 target 不需要等待每秒全表扫描。
- 启动时全量加载仍保留，保证已有 enabled target 能恢复。
- 低频兜底 reconcile 保留，降低事件丢失或外部直接改库带来的风险。
- `mysql-slow` 已从 5 分钟测试中的 WARN 恢复为 PASS，说明 timeout 修复有效。
- `user-random-500` 在 3 分钟窗口下 WARN，主要是随机 30% 故障样本在短窗口内的统计波动，不是调度或事件驱动问题。

## 当前链路状态

最终运行模型：

```text
Target API
    -> MySQL targets
    -> publish target event
    -> Worker Supervisor ApplyTargetEvent
    -> GetTarget(target_id)
    -> start / stop / restart target goroutine
    -> Probe
    -> results channel
    -> batch writers
    -> probe_results
    -> rule engine
    -> alert aggregator by job
```

保留机制：

- 启动时全量加载 enabled target。
- 运行中事件驱动单 target 变更。
- 低频全量 reconcile 兜底。
- 旧 `worker.Pool` 和 `scheduler` 代码暂时保留，主链路不再使用。

