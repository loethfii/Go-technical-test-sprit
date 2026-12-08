# Meeting Room Booking API

A Go REST API built with Fiber, Ent ORM, PostgreSQL, Redis connectivity, and Atlas migrations.
This phase implements CRUD for all six tables, registration, login, and USER/ADMIN authorization under `/api/v1`.

## Quick start: complete local Docker stack

Requirements: Docker Engine, Docker Compose v2+ with `--wait` support, and Make.

```sh
make setup
```

This runs `docker compose up -d --build --wait` and automatically:

1. Starts local PostgreSQL 16 and Redis 7 and waits for their health checks.
2. Applies the versioned SQL migrations with Atlas to the **local Compose database**.
3. Runs the local demo seeder in one transaction.
4. Starts the API after migrations and seeding succeed.

You do **not** need to run migrations, create an admin, or run `make run` separately for this Docker setup.
Running `docker compose up --build` directly uses the same automatic initialization sequence (attached logs).
The existing remote `DB_HOST`/`DB_*` settings in `.env` are not used by Compose: the container database host is always the local `postgres` service.

The API is available at **http://localhost:3000/api/v1**. Log in with `POST /api/v1/auth/login`:

| Role | Email | Password |
| --- | --- | --- |
| ADMIN | admin@example.com | Admin123! |
| USER | user@example.com | User123! |

These are public **local development demo credentials**. The seeder also creates one room, one recurring series, one booking owned by the demo USER, one history event, and one notification.
The booking starts tomorrow at 09:00 Asia/Jakarta on first initialization. It is a fixture, not automatic recurrence expansion.

The seeder uses stable IDs and insert-only conflict handling. Repeating `make setup` does not duplicate records, reset passwords, restore soft-deleted fixtures, or overwrite edits. Existing PostgreSQL/Redis data lives in named volumes and survives restarts and `make down`.
If an unrelated account already owns a demo email (or another row owns a demo unique value), seeding fails and rolls back instead of changing that account.

### Local connection details

| Service | Host address | Credentials / database |
| --- | --- | --- |
| API | localhost:3000 | Demo accounts above |
| PostgreSQL | localhost:5433 | User postgres, password postgres, database meeting_room_booking, SSL disabled |
| Redis | localhost:6380 | No password, database 0 |

Ports bind to localhost. Containers use postgres:5432 and redis:6379 internally.
You can override `LOCAL_APP_PORT`, `LOCAL_DB_PORT`, `LOCAL_REDIS_PORT`, `LOCAL_DB_USER`, `LOCAL_DB_PASSWORD`, and `LOCAL_DB_NAME` through `.env` or your shell.
Use URL-safe local database credentials because the Atlas connection URL interpolates them directly.
Existing `.env` is preserved; copying it is optional for Compose. Compose uses `JWT_SECRET` from the environment/`.env` when provided, otherwise a public local-only development signing key. Set a private random secret for any non-demo deployment.

```sh
make logs                    # Follow API, migration and seed logs
make local-status            # Show services, including completed initialization jobs
make local-migration-status  # Inspect Atlas against local Compose PostgreSQL
make down                    # Stop services; keep local data
```

`migrate` and `seed` exiting with code 0 is expected: they are one-shot jobs. A failure blocks API startup. After editing Go code or migrations, rerun `make setup` to rebuild/reapply pending initialization work.

## Run Go on the host (optional)

`make run` remains a separate host workflow. It reads `DB_*`/`REDIS_*` from `.env`, so it may target your existing external database. It does not automatically migrate or seed.

1. Install Go 1.26.2 and copy `.env.example` to `.env` only if needed.
2. Set connection values and a random `JWT_SECRET` of at least 32 bytes (for example, `openssl rand -hex 32`).
3. If using the Compose database from the host, set DB_HOST=localhost, DB_PORT=5433, DB_NAME=meeting_room_booking, DB_USER=postgres, DB_PASSWORD=postgres, DB_SSLMODE=disable, REDIS_HOST=localhost and REDIS_PORT=6380. Adjust overridden local values as needed.
4. For an external database, create it first, then use `make init-atlas` (Linux amd64, once), `make migration-run`, and `make migration-status`.
5. To provision a new admin outside the local demo, set ADMIN_NAME/ADMIN_EMAIL/ADMIN_PASSWORD and run `make create-admin`. It never promotes/overwrites an existing email.
6. Run `make run`. Stop with Ctrl+C. Stop the Docker API or use another APP_PORT if port 3000 is occupied.

Never commit `.env`. Demo seeding is explicitly enabled only in the Compose seed service; the seed command does not load the host `.env`.

## API and Postman

Import both files into Postman, select the local environment, and use the demo accounts after `make setup` (or your own accounts for an external database):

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
JWTs use HS256; passwords use bcrypt. Account role and active/deleted state are loaded from PostgreSQL on each authenticated request.

Two robustness choices are already implemented:

- PostgreSQL exclusion constraints prevent concurrent double-booking at the database boundary, rather than relying on a preflight availability query.
- Ownership predicates are applied in SQL updates/deletes, while current account state is checked on every request to avoid stale role authorization.

DELETE is a soft delete. Deleting a booking also cancels it and releases its slot. Deleting a series with remaining occurrences returns a conflict.
Recurring expansion, automatic history/notification creation, check-in workflows, auto-release, notification delivery, status transition rules, availability search, and cross-table booking transactions are deferred.
ADMIN history edits/deletes are temporarily available for the requested CRUD phase; append-only audit enforcement remains future work.

See the [design decision](docs/decisions/0001-crud-foundation.md), [architecture](docs/architecture.md), and [data model](docs/meeting-room-booking.md).

## Libraries and AI assistance

Primary libraries: Fiber v2, Ent, pgx v5, go-redis v9, golang-jwt v5, x/crypto bcrypt, google/uuid, godotenv, and Atlas. Exact versions are pinned in `go.mod`.
Codex assisted with project cleanup, schema/code generation, API implementation, documentation, Postman exports, and tests. The implementation and its trade-offs should be reviewed and understood before extending it.

[AGENTS.md](AGENTS.md) contains shared AI instructions. Every change must update the relevant documentation and changelog; see the [documentation index](docs/README.md) and [workflow](docs/workflow.md).
