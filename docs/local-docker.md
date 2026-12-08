# Stack lokal Docker dan seed demo

Jalankan `make setup` untuk PostgreSQL + Redis lokal, migrasi, seeder, lalu API. Tidak perlu Go/Atlas terpasang di host; Docker/Compose dan Make cukup.
Perintah tersebut menjalankan docker compose up -d --build --wait. `docker compose up --build` secara langsung memakai dependency service yang sama dengan log attached; jalankan make mcp-config dan make mcp-ping terpisah untuk konfigurasi client/diagnostik. make setup mencakup semua langkah tersebut.

## Urutan service

1. postgres: PostgreSQL 16 Alpine dengan healthcheck dan named volume.
2. redis: Redis 7 Alpine, AOF aktif, healthcheck dan named volume.
3. migrate: Atlas memakai SQL versioned di ent/migrate/migrations (mount read-only), berjalan setelah postgres sehat.
4. seed: binary cmd/seed, hanya setelah migrasi sukses; gagal berarti API belum boleh mulai.
5. app: binary HTTP, hanya setelah seed sukses dan redis sehat.
6. mcp-postgres / mcp-redis: adapter MCP read-only di localhost:8081/mcp dan localhost:8082/mcp, dengan healthcheck backend.
7. make mcp-config membuat profil client dan mendaftarkan Codex jika tersedia; make mcp-ping menguji tool melalui client diagnostik.

Service migrate/seed bersifat one-shot dan normalnya Exited (0). Bukan service crash yang perlu selalu direstart.
Dockerfile membangun binary main, seed, mcp-server dan mcp-ping dari source yang sama. Python 3.11+ diperlukan pada host untuk profil client MCP. Main tetap tidak melakukan auto-migration/seed pada startup biasa.

## Koneksi dan pemisahan konfigurasi

| Layanan | Dari host | Dari container |
| --- | --- | --- |
| API | http://localhost:3000/api/v1 | app:3000 |
| PostgreSQL | localhost:5433, db meeting_room_booking, user/password postgres | postgres:5432 |
| Redis | localhost:6380, db 0, tanpa password | redis:6379 |

Host port memakai LOCAL_APP_PORT/LOCAL_DB_PORT/LOCAL_REDIS_PORT. User/password/database Compose memakai LOCAL_DB_USER/LOCAL_DB_PASSWORD/LOCAL_DB_NAME.
Default sengaja memakai port PostgreSQL 5433 dan Redis 6380 agar tidak mengambil port standar layanan host lain.
Semua port publish terikat 127.0.0.1. Koneksi antar-container tidak bergantung host port.
Compose tidak memuat env_file .env ke dalam container. Nilai DB_HOST/DB_* remote dari .env tidak dipakai; host database ditetapkan postgres pada environment container.
Compose tetap membaca .env untuk interpolasi LOCAL_* dan JWT_SECRET/JWT_TTL_MINUTES. JWT fallback adalah key demo publik bila secret tidak disediakan; ini konfigurasi local-development.
Password database lokal yang di-override harus URL-safe untuk Atlas. Mengubah POSTGRES_* sesudah volume terinisialisasi tidak otomatis mengganti user/password/database yang sudah ada.

make run, make migration-run dan make migration-status pada host tetap menggunakan DB_* yang sudah ada. Gunakan make local-migration-status untuk memeriksa database Compose.
Tidak ada penulisan otomatis ke database remote atau perubahan kredensial .env saat make setup.

## Akun dan isi seed

| Role | Email | Password |
| --- | --- | --- |
| ADMIN | admin@example.com | Admin123! |
| USER | user@example.com | User123! |

Kredensial ini publik dan hanya untuk demo lokal. Password disimpan sebagai bcrypt, bukan plaintext di tabel.
Seed juga membuat satu room DEMO-ROOM-001, satu seri FREQ=DAILY;COUNT=1, satu booking occurrence milik demo USER, satu history CREATED dan satu notification BOOKING_CREATED.
Pada seed pertama booking ada besok pukul 09:00–10:00 Asia/Jakarta dengan deadline check-in 09:10. Fixture tidak berarti worker/ekspansi RRULE sudah diimplementasikan.

## Idempotensi dan kegagalan

Semua row fixture memiliki UUID tetap. Seluruh seed satu transaksi, dengan ON CONFLICT(id) DO NOTHING.
Rerun tidak mereset password, role, nama, waktu booking, atau soft-deleted data. Jika fixture diubah lewat API, perubahan itu dipertahankan.
Konflik unique lain (email akun berbeda, room code, deduplication key) atau slot booking menggagalkan transaksi; tidak ada promosi akun diam-diam atau seed parsial.
Seeder executable tidak membaca .env dan membutuhkan SEED_LOCAL_DATA=true; Compose memberi flag ini hanya pada service seed.
Dua akun dan satu row per tabel lainnya dibuat pada database kosong. Data yang sudah ada tidak dihapus.

## Operasional

```sh
make setup
make local-status
make local-migration-status
make mcp-ping
make logs
make down
```

make down mempertahankan named volume. make setup berikutnya menerapkan migrasi pending dan menjalankan seed kembali secara aman.
Jika port 3000 dipakai service lain, atur LOCAL_APP_PORT ke port kosong dan sesuaikan base_url Postman.
Untuk DBeaver pilih database meeting_room_booking pada localhost:5433, schema public; koneksi remote lama tidak menampilkan data stack lokal ini.

## Verifikasi

Integration test opt-in mencakup login dua akun, jumlah fixture, rerun tanpa duplikasi/overwrite, dan rollback bila email fixture sudah dipakai akun lain.
Stack diuji melalui make setup dengan project Compose/port terpisah: bootstrap database kosong, setup ulang, Atlas satu revisi/nol pending, Redis PONG, login USER/ADMIN lewat HTTP dan jumlah fixture tetap benar. Stack dan volume uji dibersihkan sesudahnya. Hasil dicatat di changelog.

Lihat [MCP lokal](mcp.md) untuk konfigurasi client, keterbatasan reload sesi dan respons prompt ping. Menjalankan Compose saja tidak membuktikan tools tersedia dalam sesi AI.
