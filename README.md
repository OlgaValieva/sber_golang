# Go Reporting API

An educational backend project implementing a small HTTP API for storing and retrieving model reports and calculating the maximum time gap between observations.

## Technology

Go (original module targets 1.19), Gin, PostgreSQL, sqlx and lib/pq. A historical Dockerfile is included.

## API

| Method | Route | Input | Purpose |
| --- | --- | --- | --- |
| GET | /api/v1/get_report | report_id (query) | Retrieve report content |
| POST | /api/v1/set_report | report_info and model_id (JSON) | Insert a report |
| GET | /api/v1/get_observation_time | model_id (query) | Calculate the largest interval between consecutive reports |

The observation query uses the PostgreSQL LAG window function and MAX aggregation.

## Structure

- [src/cmd](src/cmd) — application entry point.
- [src/config](src/config) — database and HTTP configuration.
- [src/service](src/service) — Gin routing, database access and startup.

## Local development

Use a disposable local PostgreSQL database. The application reads its settings from the environment and does not overwrite them. Set all seven variables before starting it:

```bash
export PORT=8080
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_NAME=reports_demo
export DB_PASSWORD='replace-with-your-local-password'
export DB_SCHEMA=disable
```

`DB_SCHEMA` is the historical name of the PostgreSQL SSL mode setting, not a database schema. `disable` is only for an isolated local database; use the SSL settings required by your database elsewhere. Do not commit credentials.

Create the database and apply the migration from the repository root:

```bash
PGPASSWORD="$DB_PASSWORD" createdb -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" "$DB_NAME"
PGPASSWORD="$DB_PASSWORD" psql -v ON_ERROR_STOP=1 -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f migrations/001_report_ids.sql
```

The migration creates `reports` for a new database. For an existing training database with the four expected columns (`report_id`, `report_info`, `creation_time`, `model_id`), it preserves rows and sets up sequence-generated IDs. It locks the table while aligning the sequence with existing IDs. Review the schema and back up existing data before applying it. Apply the migration before starting this version of the API.

Then start the API:

```bash
go run ./src/cmd
```

The example HTTP port is 8080. Docker build and runtime instructions have not been validated. Previously committed training credentials may remain in Git history; rotate any that were reused outside a disposable local database.

## Status and improvement opportunities

This is a historical learning project, not a production-ready service.

No automated test suite or CI is included. The current build, ID migration and concurrent-insert behavior still need end-to-end verification in an isolated environment.

- Improve input validation, not-found handling and error responses.
- Add automated tests, context-aware database operations and graceful shutdown.
- Update dependencies and validate the container build.
