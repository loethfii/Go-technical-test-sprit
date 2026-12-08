# Meeting Room Booking API

A Go REST API built with Fiber, Ent ORM, PostgreSQL, Redis connectivity, and Atlas migrations.
This phase implements CRUD for all six tables, registration, login, and USER/ADMIN authorization under `/api/v1`.

## Run locally

Requirements: Go 1.26.2, PostgreSQL, and configured Redis connectivity. PostgreSQL must be reachable at startup; a Redis connection failure currently logs a warning.

1. Copy `.env.example` to `.env` if you do not already have one.
2. Configure PostgreSQL/Redis and set `JWT_SECRET` to a random value of at least 32 bytes. For example, generate one with `openssl rand -hex 32`. Never commit `.env`.
3. Create the target PostgreSQL database, then apply migrations:

   ```sh
   make init-atlas       # Linux amd64; only needed if bin/atlas is missing
   make migration-run
   make migration-status
   ```

   The PostgreSQL account needs permission to create the `uuid-ossp` and `btree_gist` extensions.

4. Provision the first admin: set `ADMIN_NAME`, `ADMIN_EMAIL`, and `ADMIN_PASSWORD` in `.env`, then run:

   ```sh
   make create-admin
   ```

   This creates a new account; it never promotes or overwrites an existing email. Public registration always creates a USER.

5. Start the API:

   ```sh
   make run
   ```

Default base URL: `http://localhost:3000/api/v1`. Stop with Ctrl+C. Migrations and admin provisioning do not run automatically at startup.

## Run with Docker

After configuring `.env`, preparing the database, and applying migrations:

```sh
docker compose up --build
```

Compose currently starts only the API container. PostgreSQL and Redis are external services; their hosts must be reachable from the container network.
The default port mapping is `3000:3000`. If `APP_PORT` changes, update the container port mapping too.
A complete self-contained deployment stack and full demo seed data are outside this CRUD phase.

## API and Postman

Import both files into Postman, select the local environment, and fill in your admin credentials locally:

- [API collection](postman/meeting-room-booking.postman_collection.json)
- [Local environment](postman/local.postman_environment.json)

Run Authentication first, then the resource folders in order. Tokens and created IDs are saved automatically. The final Cleanup folder is optional and soft deletes the test records.
No actual project credentials are included in the exports.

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
