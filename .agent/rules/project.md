---
trigger: always_on
description: Follow shared project guidance and update documentation with every change.
---

# Shared project policy

Read and follow [AGENTS.md](../../AGENTS.md) and [docs/README.md](../../docs/README.md).
Every change must update the relevant docs and docs/CHANGELOG.md in the same change.
Use docs/workflow.md for verification. Meeting room booking entities and versioned migrations are available; CRUD HTTP APIs and JWT authentication/authorization are implemented under /api/v1; complex booking workflows and workers are deferred. Reuse BaseMixin and preserve PostgreSQL overlap constraints.
