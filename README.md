# GoWatch

GoWatch is a small Go + MySQL distributed service monitoring MVP. It implements the core chain:

```text
target -> scheduler -> worker -> result -> storage -> rule -> alert
```

The project intentionally avoids mature monitoring frameworks so the core scheduling, concurrent probing, storage, and rule analysis logic stays visible in the codebase.

## Run

1. Create a MySQL database:

```sql
CREATE DATABASE gowatch DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

2. Copy `config.example.json` to `config.json` and update `mysql_dsn`.

3. Start GoWatch:

```bash
go run ./cmd/gowatch -config config.json
```

4. Start the mock microservice:

```bash
go run ./cmd/mocksvc -mode server -addr :9000
```

5. Seed mock targets:

```bash
go run ./cmd/mocksvc -mode seed -config config.json -admin http://localhost:8080 -base-url http://localhost:9000 -count 1000 -interval 5
```

Seed mode persists the target-to-scenario mapping in MySQL. Each seed run creates a batch id and writes:

- `mock_scenarios`: scenario expectations, expected alert rules, latency range, fault start, recovery time, and negative-sample flag.
- `mock_target_scenarios`: each created target id mapped to its scenario and seed batch.

Use `-batch your-batch-id` to set a stable batch id, or omit it to generate one automatically.

## API

Create a target:

```bash
curl -X POST http://localhost:8080/api/targets \
  -H "Content-Type: application/json" \
  -d '{"name":"demo","url":"http://localhost:9000/ok","method":"GET","timeout_ms":1000,"interval_sec":5,"enabled":true}'
```

List targets:

```bash
curl http://localhost:8080/api/targets
```

Disable a target:

```bash
curl -X PATCH http://localhost:8080/api/targets/1/enabled \
  -H "Content-Type: application/json" \
  -d '{"enabled":false}'
```

## Tests

Run unit tests:

```bash
go test ./...
```

Run MySQL integration tests:

```bash
set GOWATCH_TEST_DSN=root:password@tcp(127.0.0.1:3306)/gowatch_test?parseTime=true&loc=Local
go test ./internal/storage -run Integration
```

## Evaluation

After running a mock service test for the default enterprise window, generate a fixed-format Markdown report:

```bash
go run ./cmd/evaluator -config config.json -since 15m -batch latest -format md -out doc/evaluation-enterprise.md
```

Use a recent time window with text output:

```bash
go run ./cmd/evaluator -config config.json -since 10m -format text
```

The evaluator uses `mock_target_scenarios` as the primary source of truth. URL inference is only a legacy fallback. The Markdown report always keeps the same sections: summary, scenario overview, positive-sample evaluation, negative-sample evaluation, alert quality, alert storm and deduplication, and conclusions.

Enterprise scenarios include persistent errors, random errors, timeouts, high latency, latency jitter, recovery, offline/online transitions, dependency failures, alert storms, database pressure, and two required negative samples:

- `borderline-slow`: latency stays near the threshold but should not alert.
- `minor-flaky`: occasional failures stay below the failure-rate threshold and should not alert.

P95 and P99 latency are required in both the overall summary and every scenario row.
