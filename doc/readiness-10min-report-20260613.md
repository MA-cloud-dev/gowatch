# GoWatch 10 分钟上线前运行测试报告

测试时间：2026-06-13 18:14:04 - 18:30:47（Asia/Shanghai）

## 结论

本轮运行测试通过。系统在 10 分钟持续运行窗口内，后端 API、前端入口、mock 微服务、认证接口、Dashboard 查询、实例查询、指标接口、数据库写入与删除链路均工作正常。

当前状态可进入内网/预生产上线部署验收。生产上线前必须替换默认 `session_secret` 和管理员密码，建议使用 bcrypt 哈希；如果通过 HTTPS 反向代理发布，应开启 `auth.cookie_secure=true`；如果不是专门监控内网服务，应关闭 `probe_allow_private_targets`。

## 测试环境

| 组件 | 地址 / 进程 | 状态 |
|---|---:|---|
| GoWatch 后端 | `127.0.0.1:8080`, PID `25628` | 正常 |
| Vite 前端 | `127.0.0.1:5173`, PID `32780` | 正常 |
| Mock 微服务 | `127.0.0.1:9000`, PID `15652` | 正常 |
| 登录账号 | `admin` / `admin123` | 可登录 |

## 覆盖范围

| 类别 | 验证项 | 结果 |
|---|---|---|
| 接口访问 | `/healthz`、前端 `/`、mock `/ok`、`/api/auth/login`、`/api/dashboard/overview`、`/api/dashboard/services`、`/api/metrics` | 通过 |
| 认证链路 | 使用管理员账号登录，携带 cookie 访问受保护 API | 通过 |
| 数据库写入 | 新增临时目标 `codex-readiness-20260613-181314`，ID `13001` | 通过 |
| 数据库读取 | Dashboard 和服务实例 API 持续读到该目标的探测结果 | 通过 |
| 数据库删除 | 删除目标 `13001` 后，`codex-readiness` 查询剩余 0 条 | 通过 |
| Worker / Supervisor | 新增事件和删除事件均被消费；无 event drop、无 reconcile fail | 通过 |
| 队列 | result queue 和 target event queue 全程无积压 | 通过 |
| 运行稳定性 | GoWatch 线程数 84-85，工作集约 36.8-42.7 MB | 通过 |
| 日志 | 未发现 `panic`、`fatal`、队列满、批量写入失败、reconcile 失败 | 通过 |

## 10 分钟采样数据

| # | 时间 | health/front/mock | 活动实例 | 结果队列 | 事件队列 | 写入失败 | Worker 丢弃 | Reconcile 失败 | 测试实例状态 | 测试实例 1m 结果 | GoWatch 内存 MB | 线程 |
|---:|---|---|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|
| 1 | 18:15:42 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 41.6 | 85 |
| 2 | 18:17:06 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 36.8 | 85 |
| 3 | 18:18:29 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 41.6 | 85 |
| 4 | 18:19:53 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 41.8 | 85 |
| 5 | 18:21:15 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 11 | 39.8 | 85 |
| 6 | 18:22:38 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 40.4 | 85 |
| 7 | 18:26:05 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 39.9 | 85 |
| 8 | 18:27:41 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 41.5 | 84 |
| 9 | 18:29:02 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 42.7 | 85 |
| 10 | 18:30:25 | 200/200/200 | 501 | 0 | 0 | 0 | 0 | 0 | healthy | 12 | 41.1 | 85 |

说明：Go 运行时当前未暴露 `runtime.NumGoroutine()` 指标，本轮以进程线程数、Worker/Supervisor 指标、队列长度、探测成功增长、日志错误扫描作为运行健康判断依据。建议上线前增加 goroutine 数、GC、heap、open fd/handle 指标或受控 pprof 端点，便于长期运行观测。

## 数据库读写验证

| 操作 | 结果 |
|---|---|
| `POST /api/targets` 新增测试目标 | 成功，生成 ID `13001` |
| Worker 对 `http://127.0.0.1:9000/ok` 连续探测 | 成功，测试实例 1 分钟窗口保持 11-12 条结果，成功率 100% |
| `ResultBatchRows` 增长 | 从 168818 增至 185160，说明探测结果持续批量入库 |
| `ResultBatchInsertFailures` | 全程 0 |
| `DELETE /api/targets/13001` 清理测试目标 | 成功 |
| 清理后状态 | 活动实例从 501 回到 500，`SupervisorStoppedTargets=1`，`codex-readiness` 剩余 0 条 |

## 运行指标摘要

最后三条后台运行指标：

```text
18:29:59 worker_dropped_results=0 result_batch_insert_failures=0 target_events_dropped=0 target_events_failed=0 supervisor_reconcile_fails=0 supervisor_started_targets=501 supervisor_stopped_targets=0
18:30:59 worker_dropped_results=0 result_batch_insert_failures=0 target_events_dropped=0 target_events_failed=0 supervisor_reconcile_fails=0 supervisor_started_targets=501 supervisor_stopped_targets=1
18:31:59 worker_dropped_results=0 result_batch_insert_failures=0 target_events_dropped=0 target_events_failed=0 supervisor_reconcile_fails=0 supervisor_started_targets=501 supervisor_stopped_targets=1
```

最终即时状态：

```json
{
  "time": "2026-06-13T18:32:42",
  "health": 200,
  "frontend": 200,
  "mock": 200,
  "active_targets": 500,
  "result_queue_len": 0,
  "target_event_queue_len": 0,
  "batch_failures": 0,
  "worker_drops": 0,
  "reconcile_fails": 0,
  "event_fails": 0,
  "gowatch_threads": 85,
  "gowatch_ws_mb": 37.0
}
```

## 构建与静态检查

| 命令 | 结果 |
|---|---|
| `npm.cmd run build` | 通过 |
| `go test ./...` | 通过 |
| `go vet ./...` | 通过 |

备注：第一次并行执行 `go test`/`go vet` 时，Go embed 在前端 `dist` 生成前读取文件，出现 `web/dist/index.html` 不存在的构建失败；前端 build 完成后重新执行 Go 测试和 vet 均通过。上线流水线应按 `npm run build` -> `go test ./...` -> `go vet ./...` 的顺序执行。

## 风险与上线条件

| 项目 | 当前状态 | 上线要求 |
|---|---|---|
| 管理员密码 | 本地为 `admin123` | 生产必须更换 |
| 密码存储 | 支持明文或 bcrypt hash | 生产必须使用 bcrypt hash |
| Session secret | 当前为测试值 | 生产必须替换为高强度随机值 |
| Cookie Secure | 本地 HTTP 未开启 | HTTPS 反代发布时开启 |
| 内网探测 | 本地为 mock 开启 `probe_allow_private_targets=true` | 按部署场景确认；公网环境建议关闭 |
| goroutine 观测 | 未直接暴露 | 建议增加运行时指标，便于长期稳定性监控 |
| 前端包体 | Vite 提示 JS chunk 超 500 kB | 不阻塞上线，后续可做 code splitting |

## 验收判断

本轮 10 分钟运行测试未发现接口不可用、认证失效、数据库写入失败、结果队列积压、事件队列积压、Supervisor 异常、进程线程异常增长或致命日志。按当前本地验证结果，系统达到上线部署前的功能和稳定性验收要求；生产发布前按上表完成密钥、密码、HTTPS cookie 和内网探测策略配置即可。
