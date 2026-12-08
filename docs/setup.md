# Menjalankan dan memverifikasi proyek

## Prasyarat

Untuk workflow host: Go 1.26.2 sesuai go.mod, PostgreSQL yang dapat diakses, serta Redis untuk koneksi cache. Workflow make setup memakai Docker/Compose, Make, dan Python 3.11+ untuk konfigurasi client MCP.
Docker dan Docker Compose diperlukan untuk menjalankan container. Python 3 diperlukan untuk pemeriksaan dokumentasi.
Atlas CLI dan Docker diperlukan untuk workflow pembuatan migrasi yang tersedia di Makefile.

## Lokal

```sh
cp .env.example .env
# Edit koneksi layanan dan JWT_SECRET acak minimal 32 byte.
make run
```

`make run` menjalankan `go run main.go`. Hentikan aplikasi dengan Ctrl+C.

Endpoint tersedia di /api/v1; lihat [API](api.md). Tidak ada health check khusus. Semua CRUD membutuhkan Bearer token.
Buat admin pertama dengan mengisi ADMIN_EMAIL/ADMIN_PASSWORD di .env lalu menjalankan `make create-admin`. Lihat [Postman](postman.md) untuk mencoba API.
Jangan memasukkan `.env` ke Git. Contoh nilai di `.env.example` bukan secret atau layanan yang otomatis disediakan.

## Environment

| Variabel | Arti / perilaku |
| --- | --- |
| APP_PORT | Port Fiber; default kode 3000 |
| JWT_SECRET | Wajib, secret acak minimal 32 byte untuk JWT HS256 |
| JWT_TTL_MINUTES | Masa berlaku token: default 60, rentang 1–10080 |
| ADMIN_NAME, ADMIN_EMAIL, ADMIN_PASSWORD | Hanya dipakai CLI make create-admin; tidak dipakai startup aplikasi |
| LOCAL_APP_PORT, LOCAL_DB_PORT, LOCAL_REDIS_PORT | Port host Compose; default 3000/5433/6380 |
| LOCAL_DB_USER, LOCAL_DB_PASSWORD, LOCAL_DB_NAME | Database Compose; default postgres/postgres/meeting_room_booking |
| LOCAL_MCP_POSTGRES_PORT, LOCAL_MCP_REDIS_PORT | Port MCP localhost; default 8081/8082 |
| DB_HOST, DB_PORT | Host dan port PostgreSQL; wajib diisi |
| DB_USER, DB_PASSWORD, DB_NAME | Kredensial dan nama database |
| DB_SSLMODE | Default kode require; contoh lokal disable |
| REDIS_HOST, REDIS_PORT | Host dan port Redis; wajib diisi untuk koneksi yang benar |
| REDIS_USERNAME, REDIS_PASSWORD | Opsional, sesuai server |
| REDIS_DB | Indeks database; kosong/tidak valid menjadi 0 |
| REDIS_TLS | TLS hanya aktif jika nilainya persis true; sertifikat dan hostname diverifikasi |

.env.example adalah daftar konfigurasi yang perlu diselaraskan saat menambah variabel.

## Docker lokal (rekomendasi untuk demo)

```sh
make setup
```

Perintah ini menjalankan docker compose up -d --build --wait: PostgreSQL/Redis lokal sehat → Atlas migration sukses → seed demo sukses → API dan server MCP. Setelah itu profil client MCP dikonfigurasi dan kedua tools ping diuji oleh client diagnostik.
Database remote dari DB_* pada .env tidak dipakai Compose. Tidak perlu make migration-run atau make create-admin untuk stack lokal.
Login demo: admin@example.com / Admin123! (ADMIN), user@example.com / User123! (USER).
Ada satu row contoh pada kelima tabel lainnya. Seed memakai UUID tetap, satu transaksi, dan tidak menimpa data saat rerun.

API: localhost:3000/api/v1. PostgreSQL: localhost:5433 (postgres/postgres, database meeting_room_booking). Redis: localhost:6380 (tanpa password).
Ubah LOCAL_APP_PORT/LOCAL_DB_PORT/LOCAL_REDIS_PORT bila port dipakai layanan lain.
Compose memakai JWT_SECRET dari .env jika tersedia; fallback hanya key demo publik. Host make run tetap membutuhkan secret sendiri.
Data bertahan dalam named volume. make down menghentikan stack tanpa menghapus datanya.

Lihat [panduan Docker lokal](local-docker.md) untuk semua pengaturan, idempotensi seeder, dan pemeriksaan status migrasi lokal.
Dockerfile menyertakan binary API, seed, server MCP dan client diagnostik MCP, CA certificates, serta data zona IANA dari time/tzdata untuk validasi zona di Alpine.

## Pemeriksaan

```sh
go test ./...
go build -o /tmp/go-app .
make docs-check
```

Pada salinan dengan folder `.git` yang bukan repository valid, build dapat gagal saat membaca metadata VCS.
Untuk memeriksa kompilasi pada kondisi itu gunakan `go build -buildvcs=false -o /tmp/go-app .`.
Build dan go test tanpa integration test tidak membuktikan koneksi database/Redis berfungsi.

## Tes integrasi opsional

`go test ./...` menjalankan unit/contract test; integration test dilewati jika TEST_DATABASE_URL tidak diisi.
Untuk menguji HTTP, auth dan constraint nyata, gunakan PostgreSQL disposable dengan nama database tepat meeting_room_api_test:

```sh
TEST_DATABASE_URL='postgres://postgres:test-password@localhost:5432/meeting_room_api_test?sslmode=disable' go test -v ./tests -count=1
```

Tes membuat schema acak, menerapkan migrasi hanya pada schema uji, dan menghapus schema uji sesudahnya. Jangan arahkan ke database kerja/produksi.
Tes tidak membaca .env. Database nama lain ditolak. Role uji perlu izin CREATE SCHEMA/EXTENSION.

Panduan koneksi AI dan kontrak prompt ping ada di [MCP lokal](mcp.md). Sesi client yang sudah terbuka mungkin perlu reload sebelum tools muncul.
