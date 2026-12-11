# Meeting Room Booking API

A Go REST API built with Fiber, Ent ORM, PostgreSQL, Redis connectivity, and Atlas migrations.
This phase implements CRUD for all six tables, registration, login, and USER/ADMIN authorization under `/api/v1`.

## Quick start: complete local Docker stack

Requirements: Docker Engine, Docker Compose v2+ with `--wait` support, Make, and Python 3.11+ for MCP client configuration.

```sh
make up
```

This reads the effective Compose configuration through `scripts/setup_stack.py`. With the default local backends, it automatically:

1. Starts local PostgreSQL 16 and Redis 7 and waits for their health checks.
2. Applies the versioned SQL migrations with Atlas to the **local Compose database**.
3. Runs the local demo seeder in one transaction.
4. Starts the API after migrations and seeding succeed, plus local PostgreSQL and Redis MCP servers.
5. Generates project MCP profiles, registers missing local endpoints in Codex when its CLI is available, and tests both MCP tools using a separate protocol client.

You do **not** need to run migrations, create an admin, or run `make run` separately for this Docker setup.
Running `docker compose up --build` directly starts the services and database initialization with attached logs; run `make mcp-config` and `make mcp-ping` separately for client registration and protocol diagnostics. `make up` includes those steps automatically. Use `make up` for cloud targets: it skips local migration/seeding when DB_HOST is not postgres and starts API/MCP with --no-deps. A raw docker compose up of all services still includes the local bootstrap and is not the cloud startup workflow.
Migrations and seed always target the local Compose postgres service using the main DB_* port/credentials/database settings. The API and MCP adapters follow `DB_*`/`REDIS_*` from `.env` or the shell, so they can read cloud backends. Set SSL/TLS as required by your provider; run `make mcp-up` after changes to rebuild/recreate only MCP, without migrations or seeding. See [MCP configuration](docs/mcp.md) for defaults and container networking.

With the default port, the API is available at **http://localhost:3000/api/v1**. For the local seeded database, log in with `POST /api/v1/auth/login`:

| Role | Email | Password |
| --- | --- | --- |
| ADMIN | admin@example.com | Admin123! |
| USER | user@example.com | User123! |

These are public **local development demo credentials**. The seeder also creates one room, one recurring series, one booking owned by the demo USER, one history event, and one notification.
The booking starts tomorrow at 09:00 Asia/Jakarta on first initialization. It is a fixture, not automatic recurrence expansion.

The seeder uses stable IDs and insert-only conflict handling. Repeating `make up` does not duplicate records, reset passwords, restore soft-deleted fixtures, or overwrite edits. Existing PostgreSQL/Redis data lives in named volumes and survives restarts and `make down`.
If an unrelated account already owns a demo email (or another row owns a demo unique value), seeding fails and rolls back instead of changing that account.

### Local connection details

| Service | Host address | Credentials / database |
| --- | --- | --- |
| API | localhost:3000 | Demo accounts above |
| PostgreSQL | localhost:5432 | User postgres, password postgres, database meeting_room_booking, SSL disabled |
| Redis | localhost:6379 | No password, database 0 |
| PostgreSQL MCP | http://127.0.0.1:8081/mcp | local_postgres |
| Redis MCP | http://127.0.0.1:8082/mcp | local_redis |

Ports bind to localhost. API/MCP containers use the configured DB_*/REDIS_* targets; without env they default to postgres:5432 and redis:6379. Bootstrap always targets local postgres.
Use only `APP_PORT`, `DB_*`, and `REDIS_*` in `.env` or your shell. Main port keys control both local server ports and host mappings. With no env, the defaults above apply. MCP ports are fixed at 8081/8082; there are no LOCAL_* settings.
Use URL-safe local database credentials because the Atlas connection URL interpolates them directly.
Existing `.env` is preserved; copying it is optional for Compose. Compose uses `JWT_SECRET` from the environment/`.env` when provided, otherwise a public local-only development signing key. Set a private random secret for any non-demo deployment.

```sh
make logs                    # Follow API, migration and seed logs
make local-status            # Show services, including completed initialization jobs
make local-migration-status  # Inspect Atlas against local Compose PostgreSQL
make mcp-ping                # Test actual MCP tool calls from a diagnostic client
make mcp-config              # Regenerate client connection profiles / register Codex
make down                    # Stop services; keep local data
```

`migrate` and `seed` exiting with code 0 is expected: they are one-shot jobs. A failure blocks API startup. After editing Go code or migrations, rerun `make up` to rebuild/reapply pending initialization work.

## Local MCP connections and the `ping` prompt

`make up` starts two project MCP adapters built with the official Go MCP SDK. These are project adapters, not the separate official Redis MCP distribution.
They connect to the DB_*/REDIS_* backends configured in the environment (local or cloud), use Streamable HTTP, and are published on localhost:

- `local_postgres`: `http://127.0.0.1:8081/mcp` — tools `postgres_ping`, `postgres_schema`, `postgres_query`.
- `local_redis`: `http://127.0.0.1:8082/mcp` — tools `redis_ping`, `redis_scan`, `redis_get`.

PostgreSQL queries run in read-only transactions with a 5-second deadline and at most 1000 returned rows (default 100). Redis tools only read data. These development endpoints do not use the API's JWT and are not intended for public hosting.

Setup prepares client profiles without deleting unrelated MCP entries:

| AI client | Project configuration |
| --- | --- |
| Codex | [.codex/config.toml](.codex/config.toml) |
| Claude Code | [.mcp.json](.mcp.json) |
| VS Code / Copilot | [.vscode/mcp.json](.vscode/mcp.json) |
| Antigravity | [.agents/mcp_config.json](.agents/mcp_config.json) |

When the Codex CLI is installed, setup also registers missing `local_postgres` / `local_redis` endpoints in its user configuration if project entries are not already loaded. Existing conflicting/custom connections are not silently replaced. Other clients consume their project profiles according to their own settings.
**A running AI session may still require a reload/new session, project trust, or connection approval before the tools become available. Compose cannot force tools into a session that has already loaded its tool list.** The client must run on the same host or have these ports forwarded.

After loading the connections, send the AI exactly **`ping`** or **`ping!`**. The repository's AGENTS.md requires live project MCP tool calls and exactly these two response lines, selecting one status per service:

```text
- mcp postgres berhasil
- mcp redis berhasil
```

If a tool is unavailable in that AI session, the connection fails, or the MCP tool returns an error, its line must end with **`gagal`** instead. Each service is tested independently.
The AI must not substitute `psql`, `redis-cli`, Docker status, terminal HTTP checks, old results, or another database MCP for evidence that these project MCP tools work. The local_* names identify the client endpoints, not the backend location.
`make mcp-ping` is a separate protocol diagnostic: it can prove the servers/tools work, but cannot prove the current AI session has loaded them.

See the [MCP setup and troubleshooting guide](docs/mcp.md). Backend database pings and HTTP health checks alone are not reported as an AI MCP connection.

## Run Go on the host (optional)

`make run` remains a separate host workflow. It reads `DB_*`/`REDIS_*` from `.env`, so it may target your existing external database. It does not automatically migrate or seed.

1. Install Go 1.26.2 and copy `.env.example` to `.env` only if needed.
2. Set connection values and a random `JWT_SECRET` of at least 32 bytes (for example, `openssl rand -hex 32`).
3. If using the Compose database from the host, set DB_HOST=localhost, DB_PORT=5432, DB_NAME=meeting_room_booking, DB_USER=postgres, DB_PASSWORD=postgres, DB_SSLMODE=disable, REDIS_HOST=localhost and REDIS_PORT=6379. Adjust overridden local values as needed.
4. For an external database, create it first, then use `make init-atlas` (Linux amd64, once), `make migration-run`, and `make migration-status`.
5. To provision a new admin outside the local demo, set ADMIN_NAME/ADMIN_EMAIL/ADMIN_PASSWORD and run `make create-admin`. It never promotes/overwrites an existing email.
6. Run `make run`. Stop with Ctrl+C. Stop the Docker API or use another APP_PORT if port 3000 is occupied.

Never commit `.env`. Demo seeding is explicitly enabled only in the Compose seed service; the seed command does not load the host `.env`.

## API and Postman

Import both files into Postman, select the local environment, and use the demo accounts after `make up` (or your own accounts for an external database):

- [API collection](postman/meeting-room-booking.postman_collection.json)
- [Local environment](postman/local.postman_environment.json)

Run Authentication first, then the resource folders in order. Tokens and created IDs are saved automatically. The final Cleanup folder is optional and soft deletes the test records.
Only public local demo credentials are included in the environment; no actual project credentials are included.

| Endpoint | Purpose |
| --- | --- |
| POST /api/v1/auth/register | Register a USER |
| POST /api/v1/auth/login | Obtain a Bearer JWT |
| GET /api/v1/auth/me | Read the current account |
| /api/v1/users | Account CRUD; USER may only get/update its own profile |
| /api/v1/rooms | Authenticated reads, ADMIN mutations |
| /api/v1/booking-series | Owner-scoped CRUD; ADMIN may manage all |
| /api/v1/bookings | Owner-scoped CRUD; ADMIN may manage all |
| /api/v1/booking-histories | Owner-scoped reads, ADMIN mutations |
| /api/v1/notifications | Recipient-scoped reads, ADMIN mutations |

Each resource supports POST/GET on its collection and GET/PATCH/DELETE on `/:id`. Lists support `page` and `limit`.
See the [API contract](docs/api.md), [authentication guide](docs/authentication.md), and [Postman guide](docs/postman.md) for request fields, response shapes, and permissions. Detailed project documentation is currently in Indonesian.

## Tests

```sh
go test ./...
make docs-check
```

Unit and contract tests run without database credentials. PostgreSQL integration tests are opt-in and use a disposable database named exactly `meeting_room_api_test`:

```sh
TEST_DATABASE_URL='postgres://postgres:test-password@localhost:5432/meeting_room_api_test?sslmode=disable' go test -v ./tests -count=1
```

The suite creates and removes a random test schema. It does not load the project `.env`. It covers CRUD, authentication, ownership/role enforcement, soft deletion, nullable PATCH fields, relation validation, adjacent booking intervals, and concurrent overlapping bookings.

## Design and current scope

HTTP requests pass through authentication middleware, handlers, services, typed repositories, and Ent. All entities share a reusable `BaseMixin` for UUID and audit fields.
JWTs use HS256; passwords use bcrypt. Account role and active/deleted state are loaded from PostgreSQL on each authenticated request. GET /auth/me caches safe response JSON in Redis DB 0 under auth:<email>, expiring at the JWT deadline. User edits/deletion invalidate the profile cache; stale cache and Redis errors fall back to the authoritative database snapshot. This preserves authentication queries. See [auth/me caching](docs/auth-me-cache.md).

Two robustness choices are already implemented:

- PostgreSQL exclusion constraints prevent concurrent double-booking at the database boundary, rather than relying on a preflight availability query.
- Ownership predicates are applied in SQL updates/deletes, while current account state is checked on every request to avoid stale role authorization.

DELETE is a soft delete. Deleting a booking also cancels it and releases its slot. Deleting a series with remaining occurrences returns a conflict.
Availability search, calendar filters, check-in/cancel actions, bounded recurring expansion, and atomic booking/history/notification scheduling are implemented. PostgreSQL locks serialize competing mutations; exclusion constraints remain the final safeguard. Worker auto-release/completion/email delivery and retry are not implemented. See [booking workflow](docs/booking-workflow.md) for API contracts, lock order, recurrence limits, and notification scheduling.
ADMIN history edits/deletes are temporarily available for the requested CRUD phase; append-only audit enforcement remains future work.

See the [design decision](docs/decisions/0001-crud-foundation.md), [architecture](docs/architecture.md), and [data model](docs/meeting-room-booking.md).

## Libraries and AI assistance

Primary libraries: Fiber v2, Ent, pgx v5, go-redis v9, golang-jwt v5, x/crypto bcrypt, google/uuid, godotenv, Atlas, teambition/rrule-go v1.8.2 for bounded calendar recurrence, and the official MCP Go SDK. Exact versions are pinned in `go.mod`.
Codex assisted with project cleanup, schema/code generation, API implementation, documentation, Postman exports, and tests. The implementation and its trade-offs should be reviewed and understood before extending it.

[AGENTS.md](AGENTS.md) contains shared AI instructions. Every change must update the relevant documentation and changelog; see the [documentation index](docs/README.md) and [workflow](docs/workflow.md).
