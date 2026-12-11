# Menjalankan dan memverifikasi proyek

## Prasyarat

Untuk workflow host: Go 1.26.2 sesuai go.mod, PostgreSQL yang dapat diakses, serta Redis untuk koneksi cache. Workflow make up memakai Docker/Compose, Make, dan Python 3.11+ untuk konfigurasi client MCP.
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
| APP_PORT | Port Fiber dan mapping host/container Compose; default 3000 |
| JWT_SECRET | Wajib, secret acak minimal 32 byte untuk JWT HS256 |
| JWT_TTL_MINUTES | Masa berlaku token: default 60, rentang 1–10080 |
| ADMIN_NAME, ADMIN_EMAIL, ADMIN_PASSWORD | Hanya dipakai CLI make create-admin; tidak dipakai startup aplikasi |
| DB_HOST, DB_PORT | Target PostgreSQL API/MCP; default Compose postgres:5432. DB_PORT juga port server/mapping PostgreSQL lokal |
| DB_USER, DB_PASSWORD, DB_NAME | Kredensial/nama database API/MCP dan bootstrap PostgreSQL lokal; default Compose postgres/postgres/meeting_room_booking |
| DB_SSLMODE | Default kode require; contoh lokal disable |
| REDIS_HOST, REDIS_PORT | Target Redis API/MCP; default Compose redis:6379. REDIS_PORT juga port server/mapping Redis lokal |
| REDIS_USERNAME, REDIS_PASSWORD | Opsional, sesuai server |
| REDIS_DB | DB client umum; kosong/tidak valid menjadi 0. Cache auth/me selalu memakai client terpisah DB 0 |
| REDIS_TLS | TLS hanya aktif jika nilainya persis true; sertifikat dan hostname diverifikasi |

.env.example adalah daftar konfigurasi yang perlu diselaraskan saat menambah variabel.

MCP membaca DB_* dan REDIS_* yang sama. Compose meneruskannya secara eksplisit ke API dan MCP; nilai kosong/tidak diisi memakai fallback yang dijelaskan di [MCP](mcp.md). MCP menolak REDIS_DB negatif/tidak valid, port Redis di luar 1–65535, dan REDIS_TLS selain true/false. Ini lebih ketat daripada fallback Redis pada API.

Setelah mengubah env, jalankan `make mcp-up`: hanya MCP yang dibangun/dibuat ulang, tanpa migration/seed. Tidak perlu make down. Restart biasa tidak memperbarui environment container. Untuk cloud, isi DB_SSLMODE sesuai provider (require/verify-full) serta REDIS_TLS=true bila diwajibkan; jaringan dan ACL provider harus mengizinkan koneksi dari container. Jangan memakai localhost untuk menunjuk service lain dari dalam container.

## Docker lokal (rekomendasi untuk demo)

```sh
make up
```

Perintah startup yang tersedia adalah `make up`; `make setup` sudah diganti dan tidak digunakan lagi. Perintah ini membaca target efektif dari Compose. DB_HOST=postgres menjalankan PostgreSQL lokal → Atlas migration → seed sebelum API; host lain melewati bootstrap lokal sepenuhnya. REDIS_HOST=redis menyalakan Redis lokal bila diperlukan. API/MCP dijalankan dengan --no-deps, lalu profil client disiapkan dan tool ping diuji oleh client diagnostik. Server MCP tidak bergantung pada migration/seed. Gunakan make up untuk startup cloud; docker compose up seluruh service tetap menyertakan bootstrap lokal.
API dan MCP mengikuti DB_*/REDIS_* dari .env/environment, termasuk target cloud. Job migrate/seed selalu memakai host postgres lokal, DB_PORT dan kredensial/nama dari DB_* dengan SSL disable; tidak menjalankan migrasi/seed ke DB_HOST cloud. Login/fixture demo hanya tersedia pada backend lokal yang diinisialisasi, bukan otomatis pada cloud.
Login demo: admin@example.com / Admin123! (ADMIN), user@example.com / User123! (USER).
Ada satu row contoh pada kelima tabel lainnya. Seed memakai UUID tetap, satu transaksi, dan tidak menimpa data saat rerun.

Tanpa env: API localhost:3000/api/v1, PostgreSQL localhost:5432 (postgres/postgres, meeting_room_booking), Redis localhost:6379 (tanpa password). Port host dan server lokal mengikuti APP_PORT/DB_PORT/REDIS_PORT bila diisi. MCP tetap localhost:8081/8082; tidak ada key LOCAL_*.
Perubahan DB_USER/DB_PASSWORD/DB_NAME tidak mengubah kredensial/database di volume PostgreSQL yang sudah ada. Jangan menghapus volume untuk menerapkan konfigurasi. Sesuaikan akun/database volume secara eksplisit bila hendak menjalankan bootstrap kembali; make mcp-up tidak menyentuh volume tersebut.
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

Cache auth/me otomatis dipasang oleh binary API memakai Redis DB 0, tanpa env tambahan. Hak akses Redis perlu scripting dan GET/SET/DEL/PTTL/PEXPIREAT/TIME; koneksi cache gagal dilewati dengan fallback PostgreSQL. Detail [cache auth/me](auth-me-cache.md). Rebuild/restart API diperlukan setelah perubahan kode; environment container memerlukan recreate.

Untuk menerapkan kode cache pada API Docker tanpa menjalankan bootstrap lokal/migrasi:

```sh
docker compose up -d --build --no-deps --wait app
```
