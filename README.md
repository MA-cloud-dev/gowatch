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
go run ./cmd/mocksvc -mode seed -admin http://localhost:8080 -base-url http://localhost:9000 -count 100 -interval 5
```

Use `-count 300` or `-count 500` for larger concurrency tests.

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
