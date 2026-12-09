# Ent, PostgreSQL, Redis, dan migrasi

## PostgreSQL dan Ent

Sumber koneksi: database/db.go. Driver pgx memakai default_query_exec_mode=cache_describe dan DB_SSLMODE (default require).
Global database.Client sekarang bertipe *ent.Client hasil generate, dengan akses User, Room, BookingSeries, Booking, BookingHistory, dan Notification.
Koneksi database dimiliki client Ent dan ditutup melalui database.Close(). Binary API tidak memanggil Schema.Create atau menjalankan migrasi otomatis. Compose menjalankan job migrate terpisah sebelum seed dan API.

## Schema dan kolom bersama

Sumber schema: [ent/schema](../ent/schema). Detail desain: [meeting room booking](meeting-room-booking.md).
Seluruh entity memakai BaseMixin di [base.go](../ent/schema/base.go):

| Kolom | Kontrak |
| --- | --- |
| id | UUID v4, primary key, NOT NULL; Go uuid.New, SQL uuid_generate_v4() |
| deleted_at | timestamptz nullable; pointer pada entity Go |
| created_at | timestamptz NOT NULL, default now() |
| updated_at | timestamptz NOT NULL, default now(); Ent UpdateDefault(time.Now) |
| is_active | boolean NOT NULL, default true |
| created_by, updated_by | varchar NOT NULL, default SYSTEM |

Pemakaian pada entity baru:

```go
func (YourEntity) Mixin() []ent.Mixin {
    return []ent.Mixin{BaseMixin{}}
}
```

Buat schema baru di package schema dan jalankan `make ent-gen`; jangan menulis ulang kolom audit.
Mixin menggunakan komposisi Go/Ent, bukan PostgreSQL table inheritance.
Mixin sendiri tidak memasang hook/filter soft delete. API CRUD menerapkan deleted_at pada SELECT dan melakukan UPDATE deleted_at/is_active pada DELETE melalui repository; created_by/updated_by diisi UUID actor.
Pemanggilan client Ent langsung tetap dapat hard delete atau membaca row deleted; gunakan repository untuk perilaku API yang konsisten. DELETE booking sekaligus menandai CANCELLED agar slot dilepas.
Ent memperbarui updated_at saat update. Raw SQL harus mengisi updated_at sendiri; tidak ada trigger UPDATE.

## Atlas migrations

Migrasi awal tersedia di [20261208000000_initial_booking_schema.sql](../ent/migrate/migrations/20261208000000_initial_booking_schema.sql), disertai atlas.sum.
Migrasi membuat dua extension (uuid-ossp dan btree_gist), lima enum PostgreSQL, enam tabel, sepuluh FK RESTRICT, semua indeks/check dari DBML, dan exclusion constraint bentrok jadwal.
File awal ditujukan untuk database baru; jangan menganggap tabel lama yang sudah ada kompatibel. Status penerapan bergantung pada database tujuan.

Jalankan sendiri setelah memeriksa target koneksi di .env/DB_URL:

```sh
make init-atlas  # hanya bila bin/atlas belum tersedia
make migration-run
```

Periksa status tanpa mengubah database:

```sh
make migration-status
```

Pesan No migration files to execute berarti tidak ada file yang perlu diterapkan. Bila status menunjukkan versi 20261208000000, Executed Files 1 dan Pending Files 0, migrasi awal sudah tercatat selesai.
Jika tabel belum terlihat di GUI, refresh/reconnect dan periksa database tujuan serta schema public.
Query baca-saja untuk melihat tabel:

```sql
SELECT schemaname, tablename
FROM pg_catalog.pg_tables
WHERE schemaname = 'public'
ORDER BY tablename;
```

Target migration-run dan migration-status menyembunyikan echo perintah yang mengandung DB_URL agar kredensial tidak dicetak oleh Make.

User PostgreSQL perlu izin membuat extension/type/table. Tidak ada migrasi rollback otomatis atau penghapusan extension yang disediakan.
Untuk menambah migrasi SQL berikutnya:

```sh
make migration-create name=nama_perubahan
# Isi SQL dan tinjau perubahan.
./bin/atlas migrate hash --dir file://ent/migrate/migrations
```

Native enum PostgreSQL, extension, dan exclusion constraint memerlukan penanganan SQL khusus; jangan menganggap hasil diff Ent memuat seluruh desain.
Target migration-generate masih tersedia, tetapi hasilnya wajib ditinjau agar tidak menghapus constraint khusus. Jangan memakai auto-migration Ent sebagai pengganti migrasi versioned ini.
make migration-generate memakai dev database Docker PostgreSQL 15. init-atlas mengunduh CLI Linux amd64 ke bin/.
migration-run memakai DB_URL dari Makefile atau override; .env dimuat bila tersedia.
Jangan mengedit migrasi yang sudah diterapkan; buat migrasi lanjutan dan perbarui checksum setelah menulis SQL.

## Redis

Sumber koneksi: database/redis.go. Mendukung username/password, indeks database, dan TLS.
Client global dibuat saat startup; kegagalan ping hanya memberi peringatan.
Cache response auth/me memakai DB 0 dengan key auth:<email-lowercase> dan JSON user aman (tanpa password_hash/JWT). Client DB 0 terpisah dari REDIS_DB umum. TTL absolut mengikuti exp JWT, tidak diperpanjang cache hit; edit/delete user menghapus cache target (email lama/baru pada rename). Cache diverifikasi terhadap akun PostgreSQL tiap request sehingga kegagalan DEL/late fill tidak mengembalikan profil atau role lama. Redis gagal → fallback PostgreSQL; tidak ada session registry, queue atau Pub/Sub. Kontrak lengkap ada di [cache auth/me](auth-me-cache.md).

## Dampak fase API

CRUD memakai schema yang sama; tidak ada migrasi baru. password_hash pada User ditandai Sensitive untuk mencegah serialisasi JSON dan log String() entity.
Mutasi booking otomatis menulis history dan jobs notification pada transaksi Ent yang sama; revisi membatalkan jobs lama yang belum selesai. Tidak ada DDL/migrasi baru dan exclusion constraint tidak berubah. Generator Ent memakai feature sql/lock untuk FOR UPDATE/FOR SHARE. Aturan lock, recurring dan jadwal reminder ada di [workflow booking](booking-workflow.md). Kedua tabel tetap memiliki CRUD ADMIN manual untuk kompatibilitas; worker pengiriman/retry belum tersedia.
History belum dipaksa append-only; ini pengecualian fase CRUD yang dicatat pada [ADR](decisions/0001-crud-foundation.md).

## Bootstrap database lokal Compose

Pada DB_HOST=postgres, make setup menjalankan PostgreSQL lokal → Atlas job migrate → job seed → API. Pada host eksternal/cloud, bootstrap tersebut dilewati; tidak ada migrasi/seed otomatis ke cloud. Job migrate/seed selalu menuju host postgres di jaringan Compose pada DB_PORT (default 5432), dengan DB_USER/DB_PASSWORD/DB_NAME utama dan SSL disable, bukan DB_HOST remote pada .env. API dan MCP memakai target DB_HOST/REDIS_HOST yang dikonfigurasi; fixture lokal tidak otomatis tersedia pada target cloud.
Job seed menggunakan seeder insert-only di seeds/local.go: dua akun dan satu row pada setiap tabel lain, ditulis dalam satu transaksi, UUID tetap, dan tidak memperbarui fixture lama saat dijalankan ulang.
Data yang sudah diedit/soft-deleted tidak di-reset. Detail akun/koneksi dan status ada di [Docker lokal](local-docker.md).

## Inspeksi lewat MCP lokal

make setup menyalakan adapter MCP pada endpoint localhost; backend mengikuti DB_*/REDIS_* dari environment service dan dapat berupa lokal atau cloud. Kredensial, DB_SSLMODE, REDIS_TLS, dan REDIS_DB dipakai saat startup. make mcp-up memperbarui hanya MCP, tanpa migrasi atau seed. PostgreSQL hanya menerima query pada transaksi read-only dengan batas row/deadline. Redis mengekspos ping/scan/get, tanpa mutasi.
Tidak ada perubahan schema/migrasi untuk fitur MCP. Konfigurasi client dan perbedaan status server versus tools sesi AI ada di [MCP lokal](mcp.md).
