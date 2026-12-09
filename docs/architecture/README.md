# Architecture

## Context (C4 level 1)

```mermaid
flowchart LR
 Client[API consumer] -->|HTTP JSON| API[Reporting API]
 API -->|SQL| DB[(PostgreSQL)]
```

## Containers (C4 level 2)

```mermaid
flowchart LR
 Consumer -->|HTTP| Go[Go / Gin application]
 Go -->|sqlx / database driver| PG[(PostgreSQL)]
```

## Components (C4 level 3)

```mermaid
flowchart LR
 Router --> Handler
 Handler --> Store[ReportStore interface]
 Store --> PGStore[PostgresStore]
 PGStore --> DB[(PostgreSQL)]
 Config --> Startup
 Startup --> Router
```

The service is intentionally a single deployable process. API validation belongs in handlers; persistence uses parameterized SQL behind a narrow interface. No authentication is implemented; deploy only in a local lab.
