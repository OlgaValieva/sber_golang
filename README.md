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

The project expects a PostgreSQL database containing a reports table with report_id, report_info, creation_time and model_id columns. No database migration is currently included.

Before running locally, review the configuration and replace historical defaults with disposable local settings. The current startup code sets environment variables itself and logs connection information, so it must be corrected before any use with real credentials.

Once configured for an isolated local database, run from the repository root:

```bash
go run ./src/cmd
```

The original default HTTP port is 8080. Docker build and runtime instructions have not been validated.

## Status and improvement opportunities

This is a historical learning project, not a production-ready service.

- Externalize configuration and remove credential logging.
- Add database migrations and use database-generated IDs instead of max-ID allocation.
- Improve input validation, not-found handling and error responses.
- Add automated tests, context-aware database operations and graceful shutdown.
- Update dependencies and validate the container build.
