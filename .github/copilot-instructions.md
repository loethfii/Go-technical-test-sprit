# Repository instructions for GitHub Copilot

Read and follow [AGENTS.md](../AGENTS.md) and [docs/README.md](../docs/README.md) before making changes.
The Go/Fiber/Ent/PostgreSQL/Redis project includes a meeting room booking data model and a versioned SQL migration. CRUD HTTP APIs and JWT authentication/authorization are implemented under /api/v1; complex booking workflows and workers are deferred. Reuse BaseMixin for new entities; preserve custom PostgreSQL constraints.
Every change must include relevant documentation updates and an entry in docs/CHANGELOG.md.
Use docs/workflow.md for implementation and verification. Do not claim checks were run without evidence.
AGENTS.md is the shared policy; keep this adapter aligned with it.
