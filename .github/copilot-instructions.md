# Repository instructions for GitHub Copilot

Read and follow [AGENTS.md](../AGENTS.md) and [docs/README.md](../docs/README.md) before making changes.
The Go/Fiber/Ent/PostgreSQL/Redis project includes a meeting room booking data model and a versioned SQL migration. CRUD HTTP APIs and JWT authentication/authorization are implemented under /api/v1; availability, bounded recurring and transactional booking actions are implemented. Preserve PostgreSQL lock order in docs/booking-workflow.md; delivery/auto-release/completion workers are deferred. Reuse BaseMixin for new entities; preserve custom PostgreSQL constraints.
make setup starts local PostgreSQL/Redis, Atlas migrations, insert-only demo seeding, then the API; never route this bootstrap to the remote DB_HOST from .env.
Every change must include relevant documentation updates and an entry in docs/CHANGELOG.md.
Use docs/workflow.md for implementation and verification. Do not claim checks were run without evidence.
AGENTS.md is the shared policy; keep this adapter aligned with it.

For an exact ping or ping! prompt, follow the two-line project MCP status contract in AGENTS.md. Only live local_postgres/local_redis MCP tool results count; missing tools mean gagal. Their backends follow DB_*/REDIS_* and may be local or cloud. Never infer backend locality from server/database names or substitute terminal access or another MCP server.

Konfigurasi Compose memakai key utama APP_PORT/DB_*/REDIS_* dengan fallback bawaan; jangan menambah LOCAL_* kembali. API dan MCP mengikuti target utama, tetapi migration/seed selalu menuju host postgres lokal dengan port/kredensial/nama DB_* utama.

make setup memilih bootstrap hanya jika DB_HOST efektif adalah postgres. Untuk host eksternal/cloud, lewati bootstrap lokal dan jalankan API/MCP dengan --no-deps. MCP tidak boleh bergantung pada seed/migrate lokal. Jangan menjalankan migrasi ke cloud sebagai perbaikan koneksi MCP.
