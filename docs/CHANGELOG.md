# Catatan perubahan

## Unreleased

### 2026-12-08 — MCP PostgreSQL/Redis lokal dan kontrak ping

- Menambahkan adapter Streamable HTTP dengan SDK MCP Go resmi: tools PostgreSQL ping/schema/query read-only dan Redis ping/scan/get. Service Compose memakai backend lokal dengan port localhost 8081/8082 dan healthcheck.
- make setup kini membangun/menyalakan MCP, menyiapkan profil client proyek, mendaftarkan endpoint Codex yang belum dimuat ketika CLI tersedia, serta menjalankan make mcp-ping melalui client protokol terpisah. Koneksi/config MCP lain dipertahankan; konfigurasi Codex pengguna juga diperbarui untuk kedua endpoint lokal di lingkungan ini.
- Menambahkan profil Codex/Claude/Copilot/Antigravity dan aturan AGENTS.md untuk prompt persis ping/ping!: dua baris status berdasarkan tools MCP lokal pada sesi, tanpa fallback terminal/cloud atau klaim dari hasil lama.
- README Inggris dan dokumentasi setup/arsitektur/AI/data menjelaskan endpoint, tools, profil, reload/trust client, dan perbedaan pemeriksaan server dengan koneksi sesi AI.
- Verifikasi: make setup lengkap berhasil dua kali dan client diagnostik MCP melaporkan PostgreSQL/Redis berhasil. Tes integrasi protokol HTTP, ping/schema/query/scan/get, row limit, penolakan SQL tulis/perubahan mode transaksi dan penanganan backend gagal lulus. go test ./..., lima tes konfigurasi Python (idempotensi/preservasi server lain/konflik), konfigurasi Compose dan pemeriksaan dokumentasi lulus. Codex CLI mengenali dua URL lokal; empat koneksi MCP sebelumnya tetap ada. Daftar tools sesi AI aktif ini belum memuat kedua server, sehingga keberhasilan diagnostik tidak diklaim sebagai keberhasilan tools sesi AI.
- Batasan: konfigurasi baru tidak dapat memaksa tool masuk ke sesi AI yang sudah memuat daftar tools; reload/new session atau approval client mungkin diperlukan. Sukses client diagnostik tidak diklaim sebagai sukses tools sesi AI.

### 2026-12-08 — Bootstrap Docker lokal dan seeder demo

- Menambahkan PostgreSQL 16 dan Redis 7 lokal dengan healthcheck/named volume, job Atlas migrate, job seed, lalu API melalui dependency Compose. make setup menjalankan docker compose up -d --build --wait; helper down/logs/local-status/local-migration-status tersedia.
- Konfigurasi Compose sengaja memakai LOCAL_* dan host postgres/redis, tanpa memuat DB_HOST remote ke container. Konfigurasi .env yang ada tidak ditimpa.
- Menambahkan seeder lokal satu transaksi, dua akun demo (USER/ADMIN) dan satu row pada tabel lain. UUID tetap + ON CONFLICT(id) DO NOTHING mempertahankan edit/password/soft-delete pada rerun; konflik unique lain menggagalkan transaksi.
- Dockerfile membangun API dan seed. README Inggris menjelaskan auto-migration/seed, akun demo, port dan volume; docs/Postman/aturan AI diselaraskan.
- Verifikasi: make setup pada project Compose/port terpisah berhasil dari database kosong dan berhasil dijalankan ulang; Atlas satu revisi/nol pending, Redis PONG, login HTTP USER/ADMIN dan jumlah fixture benar. Integration test CRUD + seed idempotent/preservasi edit + rollback konflik email lulus. go test ./..., validasi Compose/Postman, pemeriksaan dokumentasi dan git diff --check lulus. Stack/volume pengujian dibersihkan; database remote pengguna tidak disentuh.

### 2026-12-08 — CRUD API v1, register/login dan authorization

- Menambahkan 30 endpoint CRUD keenam tabel serta register/login/me di /api/v1 dengan DTO strict, pagination, PATCH nullable, error konsisten, audit actor, dan soft delete.
- Memakai JWT HS256, bcrypt, pembatasan auth per IP, role/state akun dari database, scope owner di SQL, dan bootstrap ADMIN lewat make create-admin; public register hanya USER.
- Menandai password_hash Sensitive pada schema dan meregenerasi entity tanpa mengubah DDL atau migrasi yang sudah ada. DELETE booking sekaligus CANCELLED; delete seri dengan occurrence non-deleted ditolak.
- Menyiapkan collection Postman 34 request dan environment lokal tanpa kredensial nyata, beserta penyimpanan token/UUID otomatis dan folder cleanup opsional.
- Memperbarui dokumentasi API/auth/arsitektur/data/setup, README Inggris, ADR, panduan AI, dan workflow. JWT secret acak ditambahkan ke .env lokal hanya jika key belum ada; nilainya tidak dicetak atau dikomit.
- Verifikasi: unit/contract dan integration test PostgreSQL disposable berhasil, termasuk CRUD, penolakan lintas USER, role/state akun terkini, interval bersambung dan dua booking tumpang tindih bersamaan (satu sukses/satu konflik). Build aplikasi/CLI, pemeriksaan dokumentasi, serta validasi JSON Postman (34 request, sintaks script dan seluruh variabel) berhasil; tes JWT menolak expiry/issuer/subject/algoritma/signature yang tidak valid, semua resource tanpa Bearer ditolak, limiter dan body JSON strict teruji.
- Batasan: tidak mengubah database pengguna. Collection belum dijalankan di aplikasi Postman/Newman. Recurring expansion, history/notifikasi otomatis, append-only audit, worker/check-in/auto-release, state machine dan transaksi booking lintas tabel ditunda sesuai scope pengguna.

### 2026-12-08 — Pemeriksaan status migrasi

- Pemeriksaan baca-saja pada target pengguna mengonfirmasi versi Atlas 20261208000000, satu file selesai, nol pending, dan enam tabel booking di schema public; tidak ada migrasi/data yang diubah.
- Menambahkan make migration-status dan menyembunyikan echo DB_URL pada target status/run agar kredensial tidak dicetak oleh Make.
- Memperbarui dokumentasi status migrasi dan langkah refresh/schema pada GUI database.
- Verifikasi: Atlas status dan query katalog PostgreSQL baca-saja berhasil; dry run target dengan URL contoh, make docs-check, dan git diff --check lulus.

### 2026-12-08 — Perintah make run

- Menambahkan target phony run untuk menjalankan go run main.go melalui make run.
- Memperbarui README Inggris dan panduan setup dengan perintah startup tersebut.
- Verifikasi: make -n run menampilkan go run main.go; make docs-check dan git diff --check lulus. Server tidak dinyalakan dalam pemeriksaan ini.

### 2026-12-08 — Entity dan migrasi meeting room booking

- Menambahkan enam schema Ent sesuai DBML pengguna, BaseMixin untuk tujuh kolom UUID/audit, serta entity dan query/client Go hasil generator.
- Menyiapkan migrasi SQL awal beserta checksum Atlas: dua extension, lima enum, enam tabel, sepuluh FK RESTRICT, indeks/check, serta exclusion constraint untuk mencegah bentrok ruang/jadwal.
- Menghubungkan database.Client ke client Ent hasil generate tanpa auto-migration. Tidak ada migrasi dijalankan atau koneksi database pengguna diubah.
- Memperbarui panduan AI, README Inggris, arsitektur, dokumentasi data, dan model booking; menyimpan desain DBML asal sebagai rujukan.
- Verifikasi: generator Ent, tes kontrak BaseMixin untuk enam entity dan sepuluh FK RESTRICT, go test ./..., go build, make docs-check, serta git diff --check berhasil. Checksum Atlas dan pemisahan 25 statement SQL valid tanpa mengeksekusi migrasi.
- Batasan: migrasi belum diuji pada PostgreSQL nyata sesuai permintaan untuk menjalankannya sendiri; endpoint, autentikasi, service, dan worker belum dibuat.

### 2026-12-08 — README berbahasa Inggris

- Menerjemahkan README.md utama ke bahasa Inggris sesuai permintaan pengguna; isi dan tautan tetap menjelaskan kerangka yang sama.
- Tidak ada perubahan perilaku aplikasi. Verifikasi: make docs-check lulus.

### 2026-12-08 — Membersihkan folder Ent

- Menghapus seluruh isi dan subfolder ent selain generate.go sesuai permintaan pengguna; generate.go dipertahankan tanpa perubahan.
- Memperbarui dokumentasi data dan arsitektur: folder schema dan migrasi dibuat kembali saat diperlukan, tanpa BaseMixin bawaan.
- Verifikasi: isi folder ent hanya generate.go; make docs-check dan go test ./... lulus. Generator tidak dijalankan karena belum ada schema entity.

### 2026-12-08 — Panduan AI dan dokumentasi kerangka

- Menambahkan AGENTS.md sebagai panduan utama, adapter Claude/Copilot/Antigravity, serta indeks dan dokumentasi arsitektur, setup, data, API, workflow, dan ADR.
- Mewajibkan pembaruan dokumentasi topik dan changelog pada setiap perubahan supaya sesi AI berikutnya memperoleh konteks yang sesuai kode.
- Menambahkan pemeriksaan tautan lokal, pemeriksaan cakupan dokumentasi terhadap diff Git, target Makefile, dan workflow pull request GitHub.
- Dokumentasi ditulis berdasarkan kode kerangka saat ini; tidak menambah fitur bisnis atau mengubah koneksi layanan.
- Verifikasi: `make docs-check` dan `go test ./...` lulus (paket Go belum memiliki test). Pemeriksaan diff lulus 7 skenario pada repository Git sementara: tanpa perubahan, kode tanpa docs, changelog tanpa dokumen topik, kode dengan dokumentasi lengkap, tautan rusak, changelog dihapus, dan source untracked tanpa docs.
- Batasan: pemuatan instruksi pada aplikasi Claude/Copilot/Antigravity dan workflow GitHub belum diuji langsung. Workspace belum memiliki Git valid; pemeriksaan diff diuji memakai repository sementara. Required status check perlu diaktifkan maintainer di GitHub.
