# Arsitektur dan logika saat ini

## Bootstrap Compose lokal

make setup membaca konfigurasi efektif Compose melalui scripts/setup_stack.py. Hanya DB_HOST=postgres yang menyalakan bootstrap PostgreSQL lokal (migrate lalu seed); semua host lain melewati bootstrap. Redis lokal hanya dinyalakan bila REDIS_HOST=redis. Setelah backend yang dibutuhkan siap, API/MCP dijalankan dengan --no-deps agar dependency lokal tidak ikut berjalan saat target cloud. Dependency API di Compose tetap menjaga urutan bootstrap untuk workflow Compose lokal langsung; server MCP tidak memiliki dependency pada seed/migrate/Redis lokal.
API dan MCP menerima DB_*/REDIS_* dari .env/environment dan dapat mengakses cloud. Tanpa env, Compose memakai postgres/redis lokal. Job migrate/seed selalu menuju postgres lokal, memakai port/kredensial/nama dari DB_*; named volume mempertahankan data lokal. APP_PORT/DB_PORT/REDIS_PORT dipakai juga untuk port server dan mapping host lokal. Tidak ada key LOCAL_*; endpoint MCP tetap 8081/8082.
Service mcp-postgres/mcp-redis mengekspos adapter read-only dengan SDK resmi MCP Go melalui Streamable HTTP. make setup membuat profil client dan melakukan pemeriksaan tool dari client diagnostik. make mcp-up membangun dan membuat ulang hanya service MCP tanpa menjalankan dependency migrate/seed; environment dibaca saat startup, bukan hot reload.
Seed demo satu transaksi menggunakan UUID tetap dan ON CONFLICT(id) DO NOTHING. Akun/fixture lama tidak diperbarui atau dipromosikan.
Lihat [Docker lokal](local-docker.md) untuk akun, port, dan cara menjalankan ulang.

## Startup binary API

1. main.go mencoba memuat .env, lalu memvalidasi konfigurasi JWT. Secret tidak valid menghentikan startup.
2. InitDB membuka pgx, membungkusnya dengan driver SQL dan client Ent hasil generate, lalu ping dengan timeout 5 detik. Kegagalan menghentikan proses.
3. InitRedis membuat client Redis dan ping dengan timeout 5 detik; kegagalan dicatat sebagai peringatan dan startup berlanjut.
4. Fiber dibuat dengan error handler JSON konsisten, batas body 1 MiB, recovery middleware dan CORS default.
5. SetupRoutes merakit repository/service/handler, register/login publik dan semua resource terlindungi di /api/v1.
6. Server mendengarkan APP_PORT (default 3000). Jika Listen gagal, error dicatat lalu main selesai. Defer menutup koneksi ketika main selesai normal; belum ada graceful shutdown sinyal.

## Struktur dan tanggung jawab

| Lokasi | Tanggung jawab |
| --- | --- |
| main.go | Startup dan konfigurasi HTTP |
| database/ | Koneksi PostgreSQL/Redis, tanpa auto-migration |
| routes/ | Wiring resource dan prefix /api/v1 |
| middlewares/ | Bearer JWT dan pemuatan akun aktif |
| handlers/ | JSON decode strict, UUID/pagination, response dan pemetaan error |
| dto/ | Input bertipe dengan pembeda omitted/null/value pada PATCH, validasi dasar, principal/error |
| services/ | Auth, role/policy resource, validasi ownership dan relasi |
| repositories/ | Callback Ent bertipe per entity, predicate owner/deleted, query referensi, audit dan soft delete |
| cmd/create-admin/ | Bootstrap admin eksplisit untuk workflow host |
| cmd/mcp-server/, cmd/mcp-ping/, internal/localmcp/ | Adapter MCP dan client diagnostik protokol |
| scripts/configure_mcp.py | Merge profil client dan pendaftaran Codex opsional |
| cmd/seed/ dan seeds/ | Seeder fixture lokal dengan opt-in SEED_LOCAL_DATA |
| ent/schema/ | Enam schema, BaseMixin dan test kontrak |
| ent/ | Entity/client/query builder hasil generator; tidak diedit manual |
| ent/migrate/migrations/ | SQL awal dan checksum Atlas |
| tests/ | Integration test opt-in dengan PostgreSQL sementara |
| postman/ | Collection v2.1 dan environment lokal tanpa secret nyata |
| docs/ | Kontrak, keputusan, panduan operasional dan changelog |
| scripts/ | Pemeriksaan dokumentasi |

Folder services/whatsapp_logic_layer adalah placeholder lama tanpa implementasi dan tidak terkait fitur booking.

## Request dan batas transaksi

HTTP → middleware autentikasi → handler → service policy/validasi → repository → Ent/PostgreSQL.
Middleware memvalidasi JWT lalu membaca akun aktif, sehingga perubahan role berlaku pada request berikutnya. Middleware juga meneruskan expiry token ke handler auth/me. Service auth/me membaca cache response Redis DB 0 auth:<email> bila cocok dengan snapshot akun terkini; miss/stale/error memakai snapshot database. Repository user melakukan PATCH/DELETE dalam transaksi ber-lock lalu menghapus cache email lama/baru sesudah commit. SQL dan Redis tidak satu transaksi; snapshot guard mempertahankan konsistensi bila DEL gagal/late fill. Lihat [cache auth/me](auth-me-cache.md).
Repository menambahkan predicate owner pada query dan mutasi; service mencegah perubahan owner oleh USER.
Handler CRUD bersama memakai generic Go; setiap repository tetap memakai builder Ent yang bertipe konkret.

Mutasi booking melalui BookingWorkflow/SeriesWorkflow memakai repository transaksi Ent; booking/history/jobs notification commit atau rollback bersama. Lock parent seri → ruangan terurut → booking mencegah race pada edit/check-in/cancel/recurring; owner create/edit dikunci FOR SHARE. Exclusion constraint tetap penjaga final konflik. Generic handler memakai interface service sehingga policy CRUD lama tetap dapat dipakai dalam transaksi.
Availability, filter kalender, recurring terbatas, check-in/cancel, dan history otomatis tersedia; worker auto-release/complete/email belum tersedia. Histories/notifications masih memiliki CRUD ADMIN manual. Lihat [workflow booking](booking-workflow.md).
Lihat [ADR](decisions/0001-crud-foundation.md), [API](api.md), [auth](authentication.md), dan [data](data.md).
