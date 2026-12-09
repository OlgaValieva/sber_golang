# Go Reporting API

A refactored educational HTTP service for storing model reports and calculating the largest time gap between observations. Built with Go, Gin, PostgreSQL and sqlx.

## API

| Method | Route | Input | Success |
| --- | --- | --- | --- |
| GET | /api/v1/get_report | report_id (query) | 200 |
| POST | /api/v1/set_report | report_info, model_id (JSON) | 201, generated report_id |
| GET | /api/v1/get_observation_time | model_id (query) | 200 |

Invalid inputs return 400, missing reports or intervals return 404, and database failures return generic 500/503 responses. The observation query uses LAG and MAX. PostgreSQL identity columns generate report IDs safely under concurrency.

## Local development

Requires Go 1.27.4 or compatible newer Go and a disposable PostgreSQL database. Set DATABASE_URL (see .env.example) in your shell; PORT defaults to 8080. Use a fresh database for the initial migration.

```bash
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/001_reports.sql
go run -mod=mod ./src/cmd
```

```bash
curl -X POST http://localhost:8080/api/v1/set_report -H 'Content-Type: application/json' -d '{"report_info":"demo","model_id":1}'
curl 'http://localhost:8080/api/v1/get_report?report_id=1'
```

## Verification

```bash
go test -mod=mod -race ./...
```

Integration tests run when TEST_DATABASE_URL points to a dedicated empty PostgreSQL database. They create the initial schema and insert records concurrently. Never point them at a database containing real data. GitHub Actions also defines a database-backed test job and Docker build.

## Architecture

- [Configuration](src/config)
- [HTTP handlers and persistence](src/service)
- [Database migration](migrations)
- [C4-style diagrams and ADRs](docs/architecture)

## Scope and compatibility

This is a learning service, not a production deployment. It has no authentication. Use only in an isolated local environment. The refactor intentionally changes POST success status to 201 and validates positive numeric IDs. An existing legacy database needs a separately reviewed migration. Historical third-party dependency versions are retained pending a verified upgrade; Dependabot is configured to propose updates. Previously committed credentials remain in Git history and must be rotated if ever used outside a lab.
