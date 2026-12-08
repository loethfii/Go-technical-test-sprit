# MCP PostgreSQL dan Redis lokal

## Setup

Jalankan make setup. Compose menyalakan service mcp-postgres/mcp-redis selain database, Redis dan API; setelah semua service siap, make mcp-config menyiapkan profil client dan make mcp-ping menguji kedua tool melalui protokol MCP.
Python 3.11+ dibutuhkan untuk generator konfigurasi, selain Docker/Compose dan Make.

| Nama server pada client | URL default | Tool |
| --- | --- | --- |
| local_postgres | http://127.0.0.1:8081/mcp | postgres_ping, postgres_schema, postgres_query |
| local_redis | http://127.0.0.1:8082/mcp | redis_ping, redis_scan, redis_get |

Implementasi adalah adapter proyek berbasis SDK resmi github.com/modelcontextprotocol/go-sdk v1.8.0, memakai driver pgx/go-redis yang sudah ada. Ini bukan image postgres-mcp pihak ketiga atau distribusi redis/mcp-redis.
Transport adalah Streamable HTTP. Backend PostgreSQL mengikuti service lokal postgres; Redis selalu service redis:6379. DB_HOST remote di .env tidak dipakai Compose.
MCP adalah layanan terpisah dari REST /api/v1, tidak memakai Bearer JWT API. Port hanya dipublish ke loopback; request dengan Origin browser ditolak. Ini endpoint development lokal, bukan konfigurasi publik/produksi.

## Tool dan batas akses

postgres_ping membaca current_database/current_schema; hasil berhasil berstatus ok.
postgres_schema membaca information_schema.columns pada schema aktif. postgres_query menerima sql dan limit (default 100, maksimum 1000), dengan deadline 5 detik, batas input SQL 10000 byte, dan transaksi read-only.
Transaksi melakukan SELECT awal sebelum SQL pengguna, sehingga mode transaksi tidak dapat diubah ke read-write lewat query pengguna. Tidak tersedia tool penulisan data atau migrasi.
Batas row bukan batas byte per nilai, dan query besar tetap perlu dihindari pada database lokal.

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

Port dapat diubah melalui LOCAL_MCP_POSTGRES_PORT / LOCAL_MCP_REDIS_PORT, lalu make setup. Jika Codex sudah memiliki entry global dengan alamat lama, tinjau/hapus hanya entry lokal tersebut melalui codex mcp remove local_postgres / codex mcp remove local_redis sebelum make mcp-config; koneksi lain jangan dihapus.

## Kontrak prompt ping

Jika pesan pengguna setelah trim/lowercase persis ping atau ping!, AI mengikuti AGENTS.md:

1. Cari tools lokal pada sesi AI, lalu panggil postgres_ping dan redis_ping secara independen.
2. PostgreSQL berhasil hanya jika hasil tool dari server local_postgres berstatus ok dan menunjuk database Compose lokal.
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
TEST_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5433/meeting_room_api_test?sslmode=disable' TEST_REDIS_ADDR='127.0.0.1:6380' go test -v ./tests -count=1
python3 scripts/test_configure_mcp.py
```

Database tes harus bernama meeting_room_api_test; fixture schema acak dibersihkan setelah tes. Redis hanya dibaca, tanpa menulis/menghapus key.
Tes mencakup penolakan SQL tulis/perubahan mode transaksi, batas row, schema/ping MCP, Redis SCAN/GET/ping, dan kegagalan backend yang harus menghasilkan error MCP.

## Referensi resmi

- [Konfigurasi MCP Codex](https://developers.openai.com/codex/mcp/)
- [SDK MCP Go](https://github.com/modelcontextprotocol/go-sdk)
- [Konfigurasi MCP VS Code](https://code.visualstudio.com/docs/agents/reference/mcp-configuration)
- [MCP Antigravity](https://antigravity.google/docs/mcp/)
