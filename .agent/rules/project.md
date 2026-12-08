---
trigger: always_on
description: Follow shared project guidance and update documentation with every change.
---

# Shared project policy

Read and follow [AGENTS.md](../../AGENTS.md) and [docs/README.md](../../docs/README.md).
Every change must update the relevant docs and docs/CHANGELOG.md in the same change.
Use docs/workflow.md for verification. Meeting room booking entities and versioned migrations are available; CRUD HTTP APIs and JWT authentication/authorization are implemented under /api/v1; complex booking workflows and workers are deferred. Reuse BaseMixin and preserve PostgreSQL overlap constraints.

make setup initializes local PostgreSQL/Redis, migrations and insert-only demo fixtures before the API. Do not route this bootstrap to remote DB_HOST or overwrite existing accounts on seed reruns.

For an exact ping or ping! prompt, follow the two-line local MCP status contract in AGENTS.md. Only live local MCP tool results count; missing tools mean gagal. Never substitute terminal database access or a cloud MCP.
