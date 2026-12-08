# Menjalankan dan memverifikasi proyek

## Prasyarat

Go 1.26.2 sesuai go.mod, PostgreSQL yang dapat diakses, serta Redis untuk koneksi cache.
Docker dan Docker Compose diperlukan untuk menjalankan container. Python 3 diperlukan untuk pemeriksaan dokumentasi.
Atlas CLI dan Docker diperlukan untuk workflow pembuatan migrasi yang tersedia di Makefile.

## Lokal

```sh
cp .env.example .env
# Edit .env sesuai koneksi layanan sendiri.
go run .
```

Belum ada endpoint, termasuk health check. Respons 404 untuk path yang tidak terdaftar adalah keadaan saat ini.
Jangan memasukkan `.env` ke Git. Contoh nilai di `.env.example` bukan secret atau layanan yang otomatis disediakan.

## Environment

| Variabel | Arti / perilaku |
| --- | --- |
| APP_PORT | Port Fiber; default kode 3000 |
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

Dockerfile membangun binary dengan Go 1.26 Alpine lalu menjalankannya pada Alpine dengan CA certificates.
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
