# GoWatch

GoWatch is a small Go + MySQL distributed service monitoring MVP. It implements the core chain:

```text
target -> supervisor -> worker -> result -> storage -> rule -> alert
```

The project intentionally avoids mature monitoring frameworks so the core runtime supervision, concurrent probing, storage, and rule analysis logic stays visible in the codebase.

## Run

1. Create a MySQL database:

```sql
CREATE DATABASE gowatch DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

2. Copy `config.example.json` to `config.json`, update `mysql_dsn`, replace the admin account password, and replace `auth.session_secret`.

For local development you can set `auth.admin_username` and `auth.admin_password` directly in `config.json`. For production, prefer `auth.admin_password_hash`; when both are set, the hash is used.

Generate a bcrypt password hash:

```bash
go run ./cmd/gowatch -hash-password your-admin-password
```

`admin_addr` defaults to `127.0.0.1:8080`. Use a reverse proxy with HTTPS when exposing the console outside the local machine. Set `auth.cookie_secure` to `true` behind HTTPS.

3. Start GoWatch:

```bash
go run ./cmd/gowatch -config config.json
```

4. Start the mock microservice:

```bash
go run ./cmd/mocksvc -mode server -addr :9000
```

5. For local mock-service demos, set `"probe_allow_private_targets": true` in your local `config.json`. Keep it `false` in production unless GoWatch is intentionally monitoring private network services.

6. Seed mock targets:

```bash
go run ./cmd/mocksvc -mode seed -config config.json -admin http://127.0.0.1:8080 -base-url http://localhost:9000 -profile standard -interval 5 -admin-user admin -admin-password your-admin-password
```

The default seed profile is `standard`, which creates 500 enabled targets. Use `-profile demo` for 100 targets during UI/debug work, or `-profile stress` for 3000 targets during load testing. A manually supplied `-count` overrides the profile default.

Seed mode persists the target-to-scenario mapping in MySQL. Each seed run creates a batch id and writes:

- `mock_scenarios`: scenario expectations, expected alert rules, latency range, fault start, recovery time, and negative-sample flag.
- `mock_target_scenarios`: each created target id mapped to its scenario and seed batch.

Use `-batch your-batch-id` to set a stable batch id, or omit it to generate one automatically.

## API

Login first and keep the session cookie. The login response contains the CSRF token required by write APIs:

```bash
curl -c cookies.txt -X POST http://127.0.0.1:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your-admin-password"}'
```

Create a target:

```bash
curl -b cookies.txt -X POST http://127.0.0.1:8080/api/targets \
  -H "Content-Type: application/json" \
  -H "X-CSRF-Token: <csrf_token_from_login>" \
  -d '{"name":"demo","url":"http://localhost:9000/ok","method":"GET","timeout_ms":1000,"interval_sec":5,"enabled":true}'
```

List targets:

```bash
curl -b cookies.txt http://127.0.0.1:8080/api/targets
```

Disable a target:

```bash
curl -b cookies.txt -X PATCH http://127.0.0.1:8080/api/targets/1/enabled \
  -H "Content-Type: application/json" \
  -H "X-CSRF-Token: <csrf_token_from_login>" \
  -d '{"enabled":false}'
```

Probe targets are restricted to public HTTP/HTTPS addresses. Loopback, private, link-local, multicast, and unspecified addresses are rejected at probe time, including redirects.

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

## Web UI build

The Go binary embeds `web/dist`. Build the frontend before packaging a release:

```bash
cd web
npm install
npm run build
```

Commit frontend source changes and make sure the release workflow either commits or generates `web/dist` before `go build`.

## Docker deployment

The Docker setup runs three services:

- `frontend`: Nginx serving the React `dist` build on `http://localhost:8080`.
- `backend`: the compiled GoWatch backend binary on the internal Compose network.
- `mysql`: MySQL 8 with the `gowatch_mysql_data` named volume mounted at `/var/lib/mysql`.

Build and start the stack:

```bash
docker compose up -d --build
```

Open the console at:

```text
http://localhost:8080
```

The frontend container proxies `/api` and `/healthz` to the backend container, so browser requests stay same-origin and do not require CORS. The default Docker login is:

```text
username: admin
password: admin123
```

Check service status and logs:

```bash
docker compose ps
docker compose logs backend frontend mysql
```

Stop the stack while keeping MySQL data:

```bash
docker compose down
```

Remove the MySQL data volume when you need a clean database:

```bash
docker compose down -v
```

Before exposing this deployment outside a trusted local environment, update `deploy/config.docker.json` and `docker-compose.yml` to replace the MySQL password, admin password or password hash, and `auth.session_secret`. Set `auth.cookie_secure` to `true` when the console is served through HTTPS.
