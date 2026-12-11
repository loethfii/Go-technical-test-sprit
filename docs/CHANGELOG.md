# Catatan perubahan

## Unreleased

### 2026-12-11 — Menyelaraskan perintah startup make up

- Menyelaraskan README, panduan setup/Docker/MCP/Postman/authentication/data, indeks dokumentasi, arsitektur, dan ADR startup dengan target `make up` yang tersedia. Memperjelas bahwa startup memilih backend efektif dan fixture demo hanya tersedia pada database lokal hasil seed.
- Memperbarui AGENTS.md, adapter Copilot/Antigravity dan panduan AI agar memakai perintah yang sama; Claude tetap mengimpor AGENTS.md. Catatan verifikasi lama mempertahankan nama perintah saat dijalankan.
- Memperbaiki deklarasi .PHONY dari setup menjadi up supaya target startup tetap dijalankan walaupun ada berkas bernama up. Tidak mengubah logika aplikasi, pemilihan backend, migrasi, atau seed.
- Verifikasi: go test ./... lulus setelah dijalankan dengan izin akses cache build (percobaan sandbox awal gagal karena cache read-only); tiga tes scripts/test_setup_stack.py, dry run make -n up, make docs-check, make docs-check-changes BASE=2cbb826fe152bbe47dec2a8342c2d5393eb919e0 dan git diff --check lulus.
- Batasan: tes integrasi opt-in tanpa environment uji dilewati. Startup Docker dan koneksi layanan nyata tidak dijalankan dalam pekerjaan ini; perubahan dokumentasi diverifikasi terhadap Makefile dan scripts/setup_stack.py.

### 2026-12-09 — Cache auth/me di Redis DB 0

- Menambahkan cache-aside JSON response auth/me pada auth:<email-lowercase>, tanpa JWT/password hash, dengan expiry absolut exp JWT. Cache hit tidak memperpanjang TTL; token lebih pendek dapat memperpendek TTL key email bersama. Token expired ditolak sebelum cache dan token valid lain dapat mengisi ulang setelah key expired.
- PATCH/DELETE user memakai transaksi FOR UPDATE untuk mengambil email lama yang akurat, lalu DEL email lama/baru sesudah commit, termasuk edit managed user oleh ADMIN. Cache dibandingkan dengan akun PostgreSQL terkini agar DEL gagal/late fill/payload rusak tidak mengembalikan profil/role usang; Redis gagal tetap fallback database. Autentikasi tetap membaca PostgreSQL, sehingga cache ini tidak mengurangi query authorization.
- Binary API memasang client DB 0 terpisah dengan credential/TLS yang sama dan timeout 500 ms tanpa retry; REDIS_DB umum tidak diubah. Memperbarui API/auth/data/arsitektur/setup/workflow/README serta keterangan Postman, menambahkan dokumen cache dan ADR 0004; tidak ada perubahan schema/migrasi/Redis cloud.
- Verifikasi: gofmt, go test ./..., go vet ./..., serta go test -race ./... -count=1 dengan PostgreSQL/Redis disposable lulus (GOCACHE sementara, TEST_DATABASE_URL meeting_room_api_test dan TEST_AUTH_CACHE_REDIS_ADDR loopback khusus). Lima tes auth/me menguji fill/hit tanpa SET ulang, expiry/multi-token, invalidasi nama/password/email/role/status/delete, gagal PATCH tanpa invalidasi, rename bersamaan, late fill/payload asing dan fallback Redis gagal. Unit client membuktikan DB 0 terpisah dari DB umum/TLS. make docs-check, make docs-check-changes BASE=2eac6b672270dc48794bd4b10600d0165428fc33 dan git diff --check lulus. Container/database/Redis uji sudah dibersihkan; tidak ada migrasi/data PostgreSQL cloud yang diubah. Container API berhasil direbuild/dijalankan dengan docker compose up -d --build --no-deps --wait app; smoke check auth/me tanpa token menghasilkan 401. Tidak login/mengisi cache user cloud saat verifikasi; cache nyata baru diisi ketika user memanggil auth/me dengan token valid.
- Batasan: session berarti exp JWT, bukan logout/browser close. Tidak ada transaksi terdistribusi SQL/Redis; key lama dapat tertinggal sampai TTL karena late fill, tetapi response berikutnya tetap divalidasi terhadap PostgreSQL. Tidak ada session registry/revocation baru.

### 2026-12-09 — Availability dan alur booking transaksional

- Menambahkan availability ruangan, check-in, cancel booking/seri, nested history, dan filter kalender (waktu overlap, ruangan, status). Semua endpoint memerlukan autentikasi dan menjaga scope owner pada query/mutasi.
- POST seri mematerialisasi RRULE DAILY/WEEKLY/MONTHLY terbatas (maksimum 100 occurrence/satu tahun) dalam satu transaksi; konflik satu occurrence membatalkan seluruh seri. PATCH booking memvalidasi status/jadwal, menjaga original_starts_at, dan menulis history serta jobs notifikasi bersama booking. Timestamp lifecycle berasal dari server; cancel/check-in idempotent. Template seri hanya boleh diedit metadata-nya.
- Lock PostgreSQL memakai urutan parent series → room UUID naik → booking; prospective owner dikunci FOR SHARE. Feature sql/lock ditambahkan lewat generator Ent; exclusion constraint/migrasi tetap dipertahankan. Serialization/deadlock dipetakan 409 untuk retry. Tidak memakai lock Redis atau mengirim email pada request.
- Memperbarui API, model/data/arsitektur, workflow, panduan AI/adapters, README dan collection Postman (40 request). Menambahkan workflow booking dan ADR 0003; dependency rrule-go v1.8.2 untuk aturan kalender.
- Verifikasi: gofmt/generator Ent, go test ./..., go vet ./... dan pemeriksaan akhir go test -race ./... -count=1 lulus (GOCACHE sementara; TEST_DATABASE_URL khusus PostgreSQL 16 disposable meeting_room_api_test). Tes meliputi CRUD lama, owner/authorization, availability/filter, batas check-in, rollback seri/reschedule/notifikasi, idempotensi, check-in versus cancel, update snapshot serial, cancel seri versus edit occurrence, dan preservasi occurrence yang sudah mulai. make docs-check, make docs-check-changes BASE=26389a3bfe723e38bf646c11f7f99f0b640d1aa8 dan git diff --check lulus. Postman JSON, 40 request, variabel environment dan sintaks 46 script valid; collection belum dijalankan di Postman/Newman. Container/database uji dibersihkan setelah tes; database cloud tidak dimigrasikan/disentuh.
- Batasan: worker email/reminder/retry/auto-release/complete belum diimplementasikan; pekerjaan hanya dijadwalkan di PostgreSQL. CRUD manual ADMIN history/notifikasi masih dipertahankan sehingga audit belum immutable. Availability tidak menahan slot; perubahan jadwal template seri memerlukan cancel/recreate atau edit occurrence.

### 2026-12-09 — Memperbaiki MCP PostgreSQL cloud tertahan migration lokal

- Diagnosis aktual: migrate lokal gagal autentikasi 28P01; seed, API dan MCP PostgreSQL tertahan created. Ini akibat dependency lokal, sebelum koneksi cloud dicoba.
- Menghapus dependency kedua service MCP terhadap seed/Redis lokal. make setup kini memakai konfigurasi efektif Compose: bootstrap hanya untuk DB_HOST=postgres, Redis lokal hanya untuk REDIS_HOST=redis, dan API/MCP dijalankan dengan --no-deps. Tidak mengarahkan migration/seed ke cloud, mengubah credential volume, atau menghapus data.
- Memperbarui panduan MCP/setup/Docker/data/arsitektur/workflow, README, AGENTS.md dan adapter AI; menambahkan ADR 0002. docker compose up seluruh service masih mencakup bootstrap lokal; make setup adalah jalur cloud otomatis.
- Verifikasi: GOCACHE=/tmp/go-mcp-env-build-cache go test ./... lulus; tiga tes pemilihan startup, empat tes Compose, dua tes status migrasi dan lima tes profil MCP lulus. make docs-check, make docs-check-changes terhadap commit dasar bd754979ea122a7bbb50d0f22b844fa901c53b4d dan git diff --check lulus. make setup dengan env cloud aktif berhasil, melewati bootstrap lokal, menyalakan API/MCP, dan client diagnostik MCP menghasilkan PostgreSQL/Redis berhasil. Tidak ada migrasi/seed/data/volume yang diubah.
- Batasan: tool local_postgres masih tidak tersedia pada sesi AI ini setelah perbaikan server, sehingga ping sesi PostgreSQL belum dapat diverifikasi. Tool Redis sesi aktif menghasilkan PONG. Muat ulang koneksi client/sesi lalu uji tool PostgreSQL kembali; keberhasilan diagnostik tidak disamakan dengan keberhasilan tool sesi. Bootstrap lokal diuji melalui regresi konfigurasi/pemilihan startup, tanpa menjalankan ulang migrasi pada volume lokal yang credential-nya berbeda.


### 2026-12-09 — Konfigurasi utama untuk API, Docker dan MCP

- Server MCP kini membaca DB_*/REDIS_* termasuk kredensial, DB_SSLMODE, REDIS_DB dan REDIS_TLS; binary host juga memuat .env tanpa menimpa environment proses. DSN PostgreSQL meng-encode karakter khusus dan error konfigurasi tidak membocorkan kredensial. Konfigurasi Redis tidak valid ditolak saat startup.
- Menghapus seluruh key konfigurasi LOCAL_* dari .env.example, Compose dan Makefile. API dan MCP memakai APP_PORT/DB_*/REDIS_* yang sama; tanpa env dipakai default Compose. Port utama mengatur server lokal dan mapping host/container; MCP tetap 8081/8082. .env aktif diperiksa tanpa mencetak nilai dan sudah tidak mengandung assignment LOCAL_*; nilai utama dipertahankan.
- Atlas migrate dan seed selalu menuju host postgres lokal memakai port/kredensial/nama DB_* utama, tanpa mengikuti DB_HOST cloud. Status migrasi lokal membaca URL hasil render Compose dan meneruskannya sebagai argumen proses, tanpa interpolasi secret ke shell. make mcp-up tetap hanya memperbarui MCP tanpa dependency atau menghapus volume.
- Menyesuaikan deskripsi tool, README, docs MCP/setup/data/arsitektur/Docker/workflow dan panduan AI. Nama local_postgres/local_redis dipertahankan untuk kompatibilitas endpoint; AGENTS.md dan adapter menjelaskan backend dapat lokal/cloud sehingga nama tool/database bukan bukti lokasi backend.
- Verifikasi: gofmt; GOCACHE=/tmp/go-mcp-env-build-cache go test ./... lulus (cache default sempat gagal menemukan package testmain); tiga tes Compose dengan env sintetis lulus untuk forwarding API/MCP, fallback lokal, port utama, password kosong dan isolasi host bootstrap; dua tes status migrasi lokal lulus untuk argumen URL tanpa shell dan penyembunyian output gagal; lima tes profil MCP Python lulus; make docs-check dan git diff --check lulus. Tes konfigurasi Go mencakup TLS, hostname verification, kredensial berkarakter khusus, default dan penolakan env tidak valid. Tes integrasi opt-in dilewati tanpa environment uji.
- Penerapan: make mcp-up berhasil membangun dan membuat ulang hanya kedua container MCP, keduanya healthy; ping client diagnostik dan tools MCP sesi aktif sama-sama berhasil (PostgreSQL ok, Redis PONG). Target efektif kedua service berasal dari env eksternal/cloud, bukan host service Compose; kredensial/hostname tidak dicetak. Tidak ada migration/seed ke cloud.
- Setelah penghapusan key LOCAL_*, konfigurasi diterapkan ulang dengan docker compose up --no-deps --force-recreate --wait app mcp-postgres mcp-redis. API berjalan dan kedua MCP healthy; tools MCP sesi aktif kembali menghasilkan PostgreSQL ok dan Redis PONG pada target env cloud. Tidak menjalankan ulang migration/seed, tidak mengganti konfigurasi container PostgreSQL/Redis yang sudah berjalan, dan tidak menghapus volume. Endpoint HTTP API belum diuji ulang dalam penerapan ini.
- Batasan: env tidak hot reload dan perlu recreate service; Compose tidak otomatis memasang CA privat. SSL/TLS serta akses jaringan/ACL harus disesuaikan provider. Ping membuktikan koneksi, bukan pengujian semua query/ACL cloud. Volume PostgreSQL lama tidak otomatis mengikuti perubahan DB_USER/DB_PASSWORD/DB_NAME; tidak ada data/volume dihapus. Full setup dengan kredensial volume baru belum dijalankan.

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
