# Stack lokal Docker dan seed demo

Jalankan `make setup` untuk menyalakan API/MCP sesuai env. Tanpa env, backend default adalah PostgreSQL/Redis Compose lokal. Diperlukan Docker/Compose, Make dan Python 3.11+.
`make setup` memakai scripts/setup_stack.py: DB_HOST=postgres menyalakan seed beserta dependency PostgreSQL/migrate terlebih dahulu, sedangkan host lain (termasuk localhost) melewati bootstrap lokal. REDIS_HOST=redis menyalakan Redis lokal. API/MCP kemudian dijalankan dengan --no-deps, profil client dikonfigurasi, dan ping diagnostik dijalankan.
Gunakan make setup untuk pemilihan lokal/cloud otomatis. docker compose up seluruh service secara langsung tetap memilih bootstrap lokal dan dapat gagal pada volume dengan kredensial lama; jangan pakai perintah tersebut untuk startup cloud. Untuk MCP saja gunakan make mcp-up.

## Urutan service

1. postgres: PostgreSQL 16 Alpine dengan healthcheck dan named volume.
2. redis: Redis 7 Alpine, AOF aktif, healthcheck dan named volume.
3. migrate: Atlas memakai SQL versioned di ent/migrate/migrations (mount read-only), berjalan setelah postgres sehat.
4. seed: binary cmd/seed, hanya setelah migrasi sukses; gagal berarti API belum boleh mulai.
5. app: binary HTTP, hanya setelah seed sukses dan redis sehat.
6. mcp-postgres / mcp-redis: adapter MCP read-only di localhost:8081/mcp dan localhost:8082/mcp, dengan healthcheck backend; tidak menunggu seed/migrate/Redis lokal. Gangguan bootstrap lokal tidak mencegah MCP cloud mulai.
7. make mcp-config membuat profil client dan mendaftarkan Codex jika tersedia; make mcp-ping menguji tool melalui client diagnostik.

Service migrate/seed bersifat one-shot dan normalnya Exited (0). Bukan service crash yang perlu selalu direstart.
Dockerfile membangun binary main, seed, mcp-server dan mcp-ping dari source yang sama. Python 3.11+ diperlukan pada host untuk profil client MCP. Main tetap tidak melakukan auto-migration/seed pada startup biasa.

## Koneksi dan pemisahan konfigurasi

| Layanan | Dari host | Dari container |
| --- | --- | --- |
| API | http://localhost:3000/api/v1 | app:3000 |
| PostgreSQL | localhost:5432, db meeting_room_booking, user/password postgres | postgres:5432 |
| Redis | localhost:6379, db 0, tanpa password | redis:6379 |

Tabel menunjukkan default tanpa env. APP_PORT, DB_PORT dan REDIS_PORT menentukan port server lokal sekaligus mapping host/container. User/password/database PostgreSQL lokal memakai DB_USER/DB_PASSWORD/DB_NAME utama. Tidak ada namespace LOCAL_*; endpoint MCP tetap 8081/8082. Bila port standar dipakai layanan lain, ubah key port utama.
Semua port publish terikat 127.0.0.1. Koneksi antar-container tidak bergantung host port.
Compose tidak memuat env_file .env ke dalam container. API dan MCP meneruskan DB_*/REDIS_* dari .env/environment sehingga targetnya bisa cloud; migrate dan seed tetap menuju host postgres lokal menggunakan port/kredensial/nama DB_* utama. REDIS_HOST/DB_HOST tidak diteruskan ke bootstrap lokal.
Compose membaca .env untuk interpolasi APP_PORT, DB_*, REDIS_* dan JWT_SECRET/JWT_TTL_MINUTES. JWT fallback adalah key demo publik bila secret tidak disediakan; ini konfigurasi local-development.
Password DB_PASSWORD untuk bootstrap lokal harus URL-safe untuk URL Atlas. Mengubah POSTGRES_* sesudah volume terinisialisasi tidak otomatis mengganti user/password/database yang sudah ada.

make run, make migration-run dan make migration-status pada host tetap menggunakan DB_* yang sudah ada. Gunakan make local-migration-status untuk memeriksa database Compose.
Migration/seed otomatis hanya menulis ke lokal; make setup tidak mengubah .env. API dan MCP dapat mengakses target cloud. Fixture demo hanya ada di backend lokal; target cloud harus sudah disiapkan secara terpisah. Redis lokal tetap server tanpa auth/TLS; kredensial/TLS REDIS_* berlaku pada client API/MCP untuk target yang sesuai. Jangan menganggap cloud Redis direplikasi menjadi konfigurasi server lokal. Untuk memperbarui hanya MCP setelah mengubah env, gunakan make mcp-up; dependency migrate/seed tidak dijalankan. Lihat [konfigurasi MCP](mcp.md) untuk fallback, TLS, serta perbedaan localhost host/container.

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

make down mempertahankan named volume. make setup berikutnya menerapkan migrasi pending/seed hanya bila DB_HOST=postgres; pada target eksternal bootstrap dilewati.
Jika port 3000 dipakai service lain, atur APP_PORT ke port kosong dan sesuaikan base_url Postman.
Untuk DBeaver gunakan DB_PORT host (default localhost:5432), DB_NAME dan kredensial DB_* pada PostgreSQL lokal, schema public. Database cloud berbeda dari hasil bootstrap lokal. Volume PostgreSQL yang sudah ada tidak otomatis mengubah akun/password/nama database saat DB_* berubah; penyesuaian volume memerlukan tindakan eksplisit, bukan penghapusan data otomatis.

## Verifikasi

Integration test opt-in mencakup login dua akun, jumlah fixture, rerun tanpa duplikasi/overwrite, dan rollback bila email fixture sudah dipakai akun lain.
Stack diuji melalui make setup dengan project Compose/port terpisah: bootstrap database kosong, setup ulang, Atlas satu revisi/nol pending, Redis PONG, login USER/ADMIN lewat HTTP dan jumlah fixture tetap benar. Stack dan volume uji dibersihkan sesudahnya. Hasil dicatat di changelog.

Lihat [MCP lokal](mcp.md) untuk konfigurasi client, keterbatasan reload sesi dan respons prompt ping. Menjalankan Compose saja tidak membuktikan tools tersedia dalam sesi AI.
