# MCP PostgreSQL dan Redis melalui environment

## Setup

Jalankan make setup. Target ini memilih backend sesuai env, melewati migration/seed lokal bila DB_HOST bukan postgres, lalu menyalakan API/MCP. Setelah service siap, make mcp-config menyiapkan profil client dan make mcp-ping menguji kedua tool melalui protokol MCP. MCP PostgreSQL/Redis tidak memiliki dependency bootstrap lokal sehingga tetap dapat dimulai saat migrate lokal gagal.
Python 3.11+ dibutuhkan untuk generator konfigurasi, selain Docker/Compose dan Make.

| Nama server pada client | URL default | Tool |
| --- | --- | --- |
| local_postgres | http://127.0.0.1:8081/mcp | postgres_ping, postgres_schema, postgres_query |
| local_redis | http://127.0.0.1:8082/mcp | redis_ping, redis_scan, redis_get |

Implementasi adalah adapter proyek berbasis SDK resmi github.com/modelcontextprotocol/go-sdk v1.8.0, memakai driver pgx/go-redis yang sudah ada. Ini bukan image postgres-mcp pihak ketiga atau distribusi redis/mcp-redis.
Transport adalah Streamable HTTP. Endpoint MCP berjalan lokal; backend PostgreSQL dan Redis mengikuti DB_*/REDIS_* yang diteruskan Compose dari .env atau shell. Nama local_postgres/local_redis dipertahankan agar profil client tetap kompatibel; nama ini tidak membuktikan backend lokal. API memakai konfigurasi utama yang sama. Job migrate/seed selalu menuju host postgres Compose lokal; tidak mengikuti DB_HOST cloud.
MCP adalah layanan terpisah dari REST /api/v1, tidak memakai Bearer JWT API. Port hanya dipublish ke loopback; request dengan Origin browser ditolak. Ini endpoint development lokal, bukan konfigurasi publik/produksi.

## Backend lokal atau cloud

MCP PostgreSQL memakai DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME dan DB_SSLMODE. Redis memakai REDIS_HOST, REDIS_PORT, REDIS_USERNAME, REDIS_PASSWORD, REDIS_DB dan REDIS_TLS. Kredensial PostgreSQL di-encode agar spasi, kutip dan karakter URL tidak mengubah DSN. Pesan error konfigurasi tidak mencetak DSN/kredensial.

Compose membaca .env untuk interpolasi; shell yang sudah diekspor memiliki prioritas. Tidak ada env_file berisi seluruh secret yang diteruskan. Jika tidak diisi, fallback Compose adalah postgres:5432, user/password/nama postgres/postgres/meeting_room_booking, DB_SSLMODE=disable; Redis redis:6379, tanpa autentikasi, DB 0 dan TLS false. DB_PASSWORD kosong eksplisit dipertahankan; variabel lain yang kosong memakai fallback.

Untuk cloud, isi host/port, kredensial, nama database dan DB_SSLMODE sesuai provider (require atau verify-full); aktifkan REDIS_TLS=true bila diperlukan. TLS Redis memverifikasi sertifikat dan hostname, minimum TLS 1.2. DB_SSLMODE=require mengenkripsi PostgreSQL; gunakan verify-full bila membutuhkan verifikasi hostname. Provider harus mengizinkan akses jaringan dari container dan role/ACL harus mengizinkan operasi baca yang dipakai. Gunakan akun baca-saja. Jangan menempelkan secret ke chat/log.

Untuk backend Compose dari MCP, gunakan DB_HOST=postgres, DB_PORT sesuai port PostgreSQL lokal (default 5432), DB_NAME/DB_USER/DB_PASSWORD sesuai database Compose, DB_SSLMODE=disable, REDIS_HOST=redis, REDIS_PORT sesuai port Redis lokal (default 6379), REDIS_DB=0, REDIS_TLS=false. localhost di dalam container berarti container MCP sendiri, bukan host laptop. .env.example awal ditujukan untuk workflow host; sesuaikan host/port ketika memakai MCP Docker.

Setelah perubahan .env:

```sh
make mcp-up
```

Target ini menjalankan `docker compose up -d --build --no-deps --force-recreate --wait mcp-postgres mcp-redis`, lalu konfigurasi client dan ping diagnostik. Tidak menjalankan API/migrate/seed dan tidak perlu down seluruh stack. Untuk fallback lokal, service postgres/redis harus sudah hidup karena --no-deps. Environment dibaca saat startup; docker compose restart saja tidak memperbarui env container. Kegagalan healthcheck/ping harus diperiksa sebelum mengklaim target cloud tersambung.

Binary host `MCP_BACKEND=postgres go run ./cmd/mcp-server` (atau redis) juga memuat .env tanpa menimpa environment proses. Kedua backend memakai port 8080, jadi jalankan satu per proses/port yang tersedia. Pada host DB_HOST/DB_USER/DB_NAME dan REDIS_HOST wajib sesuai backend; DB_PORT default 5432, DB_SSLMODE default require, REDIS_PORT default 6379, DB 0 dan TLS false. Nilai Redis tidak valid menggagalkan startup, tidak diam-diam mengakses DB lain. Sertifikat CA kustom PostgreSQL dapat diberikan melalui konfigurasi pgx/libpq yang didukung pada proses; Compose tidak memasang CA privat secara otomatis.

postgres_ping mengembalikan database/schema dan redis_ping PONG. Hasil itu membuktikan koneksi, bukan lokasi cloud/lokal; pastikan target dari environment service tanpa mencetak password. Verifikasi pada 9 Desember 2026: make mcp-up membangun/membuat ulang kedua service memakai target eksternal dari env aktif; healthcheck, ping diagnostik dan tools MCP sesi aktif berhasil. Tidak ada migration/seed ke cloud. Ping tidak membuktikan seluruh query/ACL cloud; perubahan env berikutnya perlu penerapan dan pemeriksaan ulang.

## Kegagalan cloud akibat bootstrap lokal

Gejala: PostgreSQL lokal healthy tetapi migrate keluar dengan 28P01 (password authentication failed); seed dan mcp-postgres berstatus created. Penyebab yang ditemukan pada 9 Desember 2026 adalah dependency mcp-postgres → seed → migrate, sementara credential DB_* cloud dipakai terhadap volume PostgreSQL lokal yang masih menyimpan credential lama. Ini bukan bukti cloud gagal dijangkau.

Perbaikan diverifikasi dengan make setup pada target cloud: bootstrap dilewati, kedua MCP healthy dan ping client diagnostik berhasil. Tool PostgreSQL sesi AI belum tersedia saat verifikasi akhir, sedangkan Redis sesi menghasilkan PONG.

Dependency MCP ke bootstrap lokal dihapus. Gunakan `make setup` untuk jalur otomatis (cloud melewati bootstrap) atau `make mcp-up` untuk hanya MCP. Jangan menghapus volume/mengubah akun lokal untuk memperbaiki startup cloud. Jika MCP sudah healthy tetapi tool local_postgres tidak tersedia di sesi AI, hasil client diagnostik tetap dilaporkan terpisah; koneksi tool sesi harus diuji lagi ketika tool tersedia.

## Tool dan batas akses

postgres_ping membaca current_database/current_schema; hasil berhasil berstatus ok.
postgres_schema membaca information_schema.columns pada schema aktif. postgres_query menerima sql dan limit (default 100, maksimum 1000), dengan deadline 5 detik, batas input SQL 10000 byte, dan transaksi read-only.
Transaksi melakukan SELECT awal sebelum SQL pengguna, sehingga mode transaksi tidak dapat diubah ke read-write lewat query pengguna. Tidak tersedia tool penulisan data atau migrasi.
Batas row bukan batas byte per nilai, dan query besar tetap perlu dihindari pada backend yang dikonfigurasi.

redis_ping harus menghasilkan PONG. redis_scan memakai SCAN dengan cursor/pattern dan hint count 100, bukan KEYS; ulangi cursor sampai 0 untuk menjelajahi key. redis_get hanya membaca nilai string, dengan found=false untuk key yang tidak ada. Tidak ada tool SET/DEL/FLUSH.
Tool memiliki annotation readOnlyHint. Izin baca tetap dapat menampilkan data yang diminta; jangan menyalin secret ke dokumentasi/chat.

## Konfigurasi client

make mcp-config memperbarui hanya dua entry local_postgres/local_redis dalam:

- [.codex/config.toml](../.codex/config.toml): server Streamable HTTP Codex.
- [.mcp.json](../.mcp.json): Claude Code dan client yang mendukung format mcpServers.
- [.vscode/mcp.json](../.vscode/mcp.json): profil workspace VS Code/Copilot.
- [.agents/mcp_config.json](../.agents/mcp_config.json): profil workspace Antigravity.

Setting dan server lain dipertahankan. Profil tidak mengandung password database.
Jika CLI codex tersedia, script juga memeriksa daftar MCP dan mendaftarkan server lokal yang belum dimuat menggunakan codex mcp add. Ini menulis konfigurasi Codex pengguna (~/.codex/config.toml) melalui CLI; tidak menghapus entry postman/cloud/dll. Nama yang sudah menunjuk alamat berbeda tidak ditimpa diam-diam.
Jika CLI tidak tersedia, profil proyek tetap dibuat untuk dimuat oleh client yang dipakai.

Client dapat meminta project trust, persetujuan koneksi, reload window, refresh daftar MCP, atau sesi baru. Membuat file konfigurasi/menjalankan Compose tidak dapat memaksa sesi AI yang sudah berjalan memuat tool baru.
Di lingkungan ini konfigurasi project Codex awalnya belum dimuat oleh CLI, sehingga dua endpoint lokal juga didaftarkan lewat konfigurasi pengguna.
Client harus berjalan pada host yang dapat mencapai 127.0.0.1:8081/8082 (atau memakai port forwarding).
Antigravity versi lama yang hanya membaca config global perlu mengimpor entry ke config global melalui UI; generator tidak mengubah config global Antigravity.

Port MCP tetap 8081/8082 pada Compose dan generator profil client. Tidak ada key LOCAL_* atau key port MCP tambahan di .env. Jika port bentrok, sesuaikan mapping Compose dan profil client bersama-sama. Jika client memiliki alamat lama, tinjau hanya entry local_postgres/local_redis; koneksi lain jangan dihapus.

## Kontrak prompt ping

Jika pesan pengguna setelah trim/lowercase persis ping atau ping!, AI mengikuti AGENTS.md:

1. Cari tools lokal pada sesi AI, lalu panggil postgres_ping dan redis_ping secara independen.
2. PostgreSQL berhasil hanya jika hasil tool dari server local_postgres berstatus ok dan memakai backend DB_* yang dikonfigurasi (lokal atau cloud).
3. Redis berhasil hanya jika hasil tool dari server local_redis berstatus PONG.
4. Tool tidak tersedia di sesi, koneksi gagal, atau hasil error berarti gagal, meskipun container/database sebenarnya hidup.
5. Balasan hanya dua bullet dengan satu status per baris:

```text
- mcp postgres berhasil
- mcp redis berhasil
```

Ganti berhasil dengan gagal sesuai hasil masing-masing. Tidak ada fallback ke psql, redis-cli, docker exec, HTTP dari terminal, hasil terdahulu atau MCP cloud lain untuk mengklaim tools sesi AI terhubung.

## Diagnostik yang terpisah

```sh
make mcp-config
make mcp-ping
make local-status
```

make mcp-ping menjalankan binary client MCP diagnostik di jaringan Docker. Ia melakukan negosiasi/initialize dan tools/call menggunakan SDK, bukan query database langsung. Exit nonzero jika salah satu gagal.
Suksesnya diagnostik membuktikan server/tool tersedia dari client diagnostik. Itu tidak membuktikan tool sudah dimuat pada sesi AI yang sedang berbicara.
Healthcheck /healthz hanya untuk readiness service; ia memeriksa backend dan bukan pengganti tes tools/call.

Tes protokol opsional:

```sh
TEST_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/meeting_room_api_test?sslmode=disable' TEST_REDIS_ADDR='127.0.0.1:6379' go test -v ./tests -count=1
python3 scripts/test_configure_mcp.py
```

Database tes harus bernama meeting_room_api_test; fixture schema acak dibersihkan setelah tes. Redis hanya dibaca, tanpa menulis/menghapus key.
Tes mencakup penolakan SQL tulis/perubahan mode transaksi, batas row, schema/ping MCP, Redis SCAN/GET/ping, dan kegagalan backend yang harus menghasilkan error MCP.

## Referensi resmi

- [Konfigurasi MCP Codex](https://developers.openai.com/codex/mcp/)
- [SDK MCP Go](https://github.com/modelcontextprotocol/go-sdk)
- [Konfigurasi MCP VS Code](https://code.visualstudio.com/docs/agents/reference/mcp-configuration)
- [MCP Antigravity](https://antigravity.google/docs/mcp/)
