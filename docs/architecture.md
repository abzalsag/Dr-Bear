# Dr. Bear backend architecture

The project is a modular monolith. The React frontend uses the REST API for appointments and WebSocket for live updates.

```text
React
  │ HTTP / WebSocket
  ▼
internal/handler ──────────────► Redis event subscription interface
  │
  ▼
internal/service ──────────────► Store, Cache and Events interfaces
  │                               ▲
  └───────────────────────────────┤
                         internal/repository
                             │           │
                          sqlc/pgx     Redis
                             │
                          PostgreSQL
```

| Path | Responsibility |
| --- | --- |
| `backend/cmd/api` | Minimal process entry point |
| `backend/internal/app` | Starts dependencies, wires packages and manages HTTP shutdown |
| `backend/internal/config` | Reads and validates environment variables |
| `backend/internal/domain` | Appointment and doctor models, shared errors |
| `backend/internal/handler` | REST routing, JSON, cookies, WebSocket and HTTP status codes |
| `backend/internal/service` | Available slots, booking, rescheduling, cancellation and event publication |
| `backend/internal/repository` | PostgreSQL and Redis adapters |
| `backend/internal/repository/sqlc` | sqlc-generated Go code |
| `backend/internal/observability` | slog request logs and Prometheus metrics |
| `backend/queries`, `backend/migrations` | SQL definitions and database migrations |
| `build/package`, `configs`, `scripts` | Container build, scrape configuration and API smoke check |
| `frontend` | React and TypeScript web app |

Service interfaces describe what the business logic needs. The PostgreSQL adapter maps SQL errors to domain errors. Handler code maps those errors to HTTP responses. The database enforces the unique active doctor slot, including when two patients select it at the same time. Redis notifications refresh screens after a successful write. They are ephemeral and are not used as the booking record.

## Technology decisions

- **Clean Architecture and environment configuration** are applied to the main dependency boundaries. The app stays in one process and reads settings from environment variables.
- **Prometheus** is available through the optional monitoring profile. The application exposes request count, server error count and request duration at `/metrics`. WebSocket lifetimes and scrape requests are excluded from these HTTP measurements. See [Prometheus exposition formats](https://prometheus.io/docs/instrumenting/exposition_formats/).
- **Apache Kafka** is deferred. If independent reminder or audit services later need durable, replayable booking events, introduce an outbox in the PostgreSQL transaction and publish it to Kafka. See [Apache Kafka introduction](https://kafka.apache.org/intro/).
- **gRPC** is deferred until there is a separate backend service that needs a typed RPC contract. The browser continues to use REST and WebSocket. See [Introduction to gRPC](https://grpc.io/docs/what-is-grpc/introduction/).
- **Apache Cassandra** is deferred. PostgreSQL owns appointments and the constraint that prevents double booking. Revisit Cassandra if a separate workload develops well-defined high-volume partitioned queries. See [Cassandra architecture](https://cassandra.apache.org/doc/latest/cassandra/architecture/overview.html).
