# Menjalankan dan memverifikasi proyek

## Prasyarat

Go 1.26.2 sesuai go.mod, PostgreSQL yang dapat diakses, serta Redis untuk koneksi cache.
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
| DB_HOST, DB_PORT | Host dan port PostgreSQL; wajib diisi |
| DB_USER, DB_PASSWORD, DB_NAME | Kredensial dan nama database |
| DB_SSLMODE | Default kode require; contoh lokal disable |
| REDIS_HOST, REDIS_PORT | Host dan port Redis; wajib diisi untuk koneksi yang benar |
| REDIS_USERNAME, REDIS_PASSWORD | Opsional, sesuai server |
| REDIS_DB | Indeks database; kosong/tidak valid menjadi 0 |
| REDIS_TLS | TLS hanya aktif jika nilainya persis true; sertifikat dan hostname diverifikasi |

.env.example adalah daftar konfigurasi yang perlu diselaraskan saat menambah variabel.

## Docker

```sh
docker compose up --build
```

Dockerfile membangun binary dengan Go 1.26 Alpine lalu menjalankannya pada Alpine dengan CA certificates. Data zona waktu IANA disertakan melalui time/tzdata agar validasi zona seperti Asia/Jakarta juga berfungsi di container.
Compose hanya menyediakan aplikasi, memuat `.env`, dan memetakan port 3000:3000. PostgreSQL dan Redis harus disediakan terpisah.
Host localhost di dalam container menunjuk container aplikasi. Gunakan host layanan yang dapat dicapai dari jaringan container.
Jika APP_PORT diubah, sesuaikan port container pada Compose dan EXPOSE bila diperlukan.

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
