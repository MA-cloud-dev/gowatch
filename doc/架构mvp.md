# GoWatch MVP 系统架构

GoWatch 是一个使用 Go + MySQL 实现的轻量级分布式服务监控系统 MVP。当前版本重点打通完整监控链路：

```text
target -> scheduler -> worker -> result -> storage -> rule -> alert
```

系统目标是模拟企业中大量微服务的监控场景：服务可能出现超时、慢响应、随机失败、持续异常等问题，监控系统需要持续发现这些异常，并生成告警。

## 1. 整体架构

```mermaid
flowchart TD
    A["mocksvc server<br/>模拟企业微服务<br/>/ok /slow /timeout /flaky"]

    B["mocksvc seed<br/>批量注册模拟服务"]
    C["Target API<br/>POST /api/targets<br/>注册监控目标"]
    D["MySQL targets 表<br/>保存服务名、URL、频率、超时时间、启用状态"]

    E["Scheduler<br/>定时读取 enabled=true 的 target<br/>判断是否到达 interval_sec"]
    F["tasks channel<br/>任务缓冲队列"]
    G["Worker Pool<br/>固定数量 goroutine<br/>并发执行 HTTP 探测"]
    H["Result<br/>封装原始 HTTP 结果<br/>生成 ProbeResult"]
    I["results channel<br/>结果缓冲队列"]
    J["Storage Writer<br/>串行写入探测结果"]
    K["MySQL probe_results 表<br/>保存成功/失败、状态码、延迟、错误信息"]

    L["Rule Engine<br/>定时读取最近窗口数据<br/>分析失败率、连续失败、平均延迟"]
    M["Alert<br/>打印日志 + 写入告警"]
    N["MySQL alerts 表<br/>保存告警记录"]

    B --> C
    C --> D

    A -. "被 worker 请求" .-> G

    D --> E
    E --> F
    F --> G
    G --> H
    H --> I
    I --> J
    J --> K

    K --> L
    L --> M
    M --> N
```

## 2. 运行时调用关系

```mermaid
sequenceDiagram
    participant Mock as mocksvc 模拟服务
    participant Target as Target API
    participant DB as MySQL
    participant Scheduler as Scheduler
    participant TaskQ as tasks channel
    participant Worker as Worker Pool
    participant Result as Result 封装
    participant ResultQ as results channel
    participant Rule as Rule Engine
    participant Alert as Alert

    Mock->>Target: seed 模式循环 POST /api/targets
    Target->>DB: INSERT targets

    loop 每 1 秒
        Scheduler->>DB: SELECT enabled=true targets
        Scheduler->>Scheduler: 判断 interval_sec / next_run
        Scheduler->>TaskQ: 写入 ProbeTask
    end

    loop worker goroutine 持续运行
        Worker->>TaskQ: 并发获取 ProbeTask
        Worker->>Mock: HTTP 探测 URL
        Mock-->>Worker: status code / timeout / error
        Worker->>Result: FromHTTP 原始结果封装
        Result-->>Worker: ProbeResult
        Worker->>ResultQ: 写入 ProbeResult
    end

    loop 持续写入
        ResultQ->>DB: INSERT probe_results
    end

    loop 每 10 秒
        Rule->>DB: SELECT 最近 60 秒 probe_results
        Rule->>Rule: 按 target 分组分析规则
        Rule->>DB: 查询最近是否已告警
        Rule->>Alert: Send Alert
        Alert->>DB: INSERT alerts
    end
```

## 3. 核心模块职责

### 3.1 mocksvc

`cmd/mocksvc` 用于模拟企业微服务环境。

它有两种模式：

```text
mode=server
启动一个模拟 HTTP 服务，暴露 /ok、/slow、/timeout、/flaky 等接口。

mode=seed
循环调用 GoWatch 的 POST /api/targets，把模拟服务注册进监控系统。
```

当前不是启动 500 个真实微服务进程，而是使用：

```text
1 个 mocksvc 实例
6 类模拟接口
500 条 target 注册记录
```

来模拟 500 个微服务。

### 3.2 target

`target` 模块负责注册和管理需要监控的服务。

主要接口：

```text
POST /api/targets
GET /api/targets
PATCH /api/targets/{id}/enabled
```

注册后的 target 会写入 MySQL 的 `targets` 表。scheduler 后续直接从 MySQL 读取 `enabled=true` 的 target，不通过 HTTP API 读取。

### 3.3 scheduler

`scheduler` 是任务生成器。

它每隔固定时间扫描一次 target 表：

```text
SELECT ... FROM targets WHERE enabled = 1
```

然后根据每个 target 的 `interval_sec` 判断是否应该生成任务。

当前调度器使用单 goroutine 串行生产任务：

```text
读取 enabled target
遍历 target
判断是否到期
生成 ProbeTask
写入 tasks channel
更新 next[target_id]
```

串行生产任务是有意设计：500 个 target 的任务生成只是内存操作，性能足够，真正耗时的是 worker 的网络探测。

### 3.4 worker

`worker` 是任务执行器。

它通过 worker pool 控制最大并发：

```text
worker_count = 100
```

当 scheduler 一次放入 500 个任务时：

```text
100 个 worker 同时执行前 100 个任务
剩余任务留在 tasks channel 中排队
worker 完成后继续取下一个任务
```

这样避免了每个任务都创建 goroutine 导致并发失控。

### 3.5 result

`result` 模块负责把 worker 拿到的原始 HTTP 执行信息封装成统一结构 `ProbeResult`。

原始信息包括：

```text
target
statusCode
latency
error
checkedAt
```

封装后包含：

```text
TargetID
TargetName
URL
Success
StatusCode
LatencyMS
ErrorMsg
CheckedAt
```

成功判断规则：

```text
err == nil 且 HTTP 状态码在 200-399 之间，认为成功。
```

result 本身没有独立 goroutine，它作为无状态函数被 worker 并发调用。

### 3.6 storage

`storage` 模块负责 MySQL 持久化。

当前有三张核心表：

```text
targets
probe_results
alerts
```

`probe_results` 当前是持续追加写入，MVP 版本没有做自动清理、归档或聚合。

如果 500 个 target 每秒探测一次，理论写入量约为：

```text
500 条结果 / 秒
30,000 条结果 / 分钟
1,800,000 条结果 / 小时
43,200,000 条结果 / 天
```

真实长期运行需要增加 retention、归档或聚合策略。

### 3.7 rule

`rule` 模块是规则分析器。

它默认每 10 秒读取最近 60 秒的 `probe_results`：

```text
SELECT ... FROM probe_results
WHERE checked_at >= now - 60s
ORDER BY target_id, checked_at ASC
```

然后按 `target_id` 分组，分析三类规则：

```text
失败率 >= 20%        -> warning
连续失败 >= 3 次     -> critical
平均延迟 >= 1000ms   -> warning
```

触发告警前会做去重：

```text
同一个 target
同一个 rule_name
最近 60 秒内已告警
则不重复发送
```

### 3.8 alert

`alert` 模块负责预警。

当前 MVP 的预警方式是：

```text
打印 ALERT 日志
写入 MySQL alerts 表
```

当前还没有接入飞书、企业微信、邮件、短信等外部通知渠道，但已经通过 `AlertSender` 接口预留扩展能力。

## 4. 并发模型

当前系统的并发重点在 worker 层，而不是 scheduler 层。

```text
scheduler
单 goroutine 串行生产任务

tasks channel
缓冲任务洪峰

worker pool
固定数量 goroutine 并发执行 HTTP 探测

result
跟随 worker 并发封装结果

storage writer
当前单 goroutine 串行写入 probe_results
```

这种设计的原因：

```text
1. scheduler 生产任务很轻，串行足够。
2. worker 负责网络 I/O，是系统真正需要并发的地方。
3. worker pool 可以限制最大并发，避免异常服务拖垮系统。
4. channel 解耦任务生产和任务执行。
5. MySQL 写入当前串行，降低数据库瞬时压力。
```

## 5. 当前 MVP 的边界

当前已经完成：

```text
target 注册
scheduler 定时生成任务
worker pool 并发探测
result 标准化封装
storage MySQL 持久化
rule 窗口分析
alert 日志和入库
mocksvc 模拟微服务
500 target 端到端压测
```

当前尚未实现：

```text
Web UI
TCP/gRPC 探测
外部告警通知
probe_results 自动清理
批量入库
分布式 scheduler
任务失败重试
服务注册中心接入
```

## 6. 后续可扩展方向

后续可以按优先级扩展：

```text
1. retention 模块：定时清理或归档旧 probe_results。
2. batch insert：批量写入探测结果，提高 MySQL 写入吞吐。
3. 多 storage writer：提高结果入库能力。
4. Webhook alert：接入飞书、企业微信、邮件。
5. target 发现：接入 Nacos、Consul、Kubernetes API。
6. scheduler 分片：支持更大规模 target 调度。
7. 指标聚合：按分钟、小时生成聚合表，降低原始数据查询压力。
```

