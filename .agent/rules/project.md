---
trigger: always_on
description: Follow shared project guidance and update documentation with every change.
---

# Shared project policy

Read and follow [AGENTS.md](../../AGENTS.md) and [docs/README.md](../../docs/README.md).
Every change must update the relevant docs and docs/CHANGELOG.md in the same change.
Use docs/workflow.md for verification. Meeting room booking entities and versioned migrations are available; CRUD HTTP APIs and JWT authentication/authorization are implemented under /api/v1; availability, bounded recurring and transactional booking actions are implemented. Preserve PostgreSQL lock order in docs/booking-workflow.md; delivery/auto-release/completion workers are deferred. Reuse BaseMixin and preserve PostgreSQL overlap constraints.

make setup initializes local PostgreSQL/Redis, migrations and insert-only demo fixtures before the API. Do not route this bootstrap to remote DB_HOST or overwrite existing accounts on seed reruns.

For an exact ping or ping! prompt, follow the two-line project MCP status contract in AGENTS.md. Only live local_postgres/local_redis MCP tool results count; missing tools mean gagal. Their backends follow DB_*/REDIS_* and may be local or cloud. Never infer backend locality from server/database names or substitute terminal access or another MCP server.

Konfigurasi Compose memakai key utama APP_PORT/DB_*/REDIS_* dengan fallback bawaan; jangan menambah LOCAL_* kembali. API dan MCP mengikuti target utama, tetapi migration/seed selalu menuju host postgres lokal dengan port/kredensial/nama DB_* utama.

make setup memilih bootstrap hanya jika DB_HOST efektif adalah postgres. Untuk host eksternal/cloud, lewati bootstrap lokal dan jalankan API/MCP dengan --no-deps. MCP tidak boleh bergantung pada seed/migrate lokal. Jangan menjalankan migrasi ke cloud sebagai perbaikan koneksi MCP.
