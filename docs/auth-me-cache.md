# Cache profil auth/me di Redis DB 0

## Perilaku

GET /api/v1/auth/me memerlukan Bearer JWT yang valid. Cache memakai Redis DB 0 dengan key `auth:<email-lowercase>`, misalnya `auth:demo@example.com`; bukan satu key literal auth:email untuk semua akun. Value adalah JSON user pada field data response, tanpa password_hash atau JWT. Envelope HTTP tidak berubah.

Request pertama mengisi cache setelah middleware memverifikasi token dan memuat akun aktif dari PostgreSQL. Request berikutnya membaca response dari Redis bila JSON cache sama dengan akun terkini. Cache miss, payload rusak/berbeda, atau cache yang terlambat terisi akan diisi ulang dari data otoritatif. Tidak ada cache yang dibuat saat login/register saja.

Autentikasi setiap request tetap membaca PostgreSQL, termasuk auth/me, sehingga role/active/deleted tidak bergantung cache. Snapshot aman dibandingkan utuh dengan akun hasil autentikasi sebelum dipakai. Cache ini tidak menghilangkan query autentikasi atau menjanjikan pengurangan query database; tujuannya menyimpan response profil sesuai permintaan tanpa mengurangi konsistensi/security yang sudah ada. Data di Redis tidak digunakan untuk memeriksa password atau memberikan role.

## Expiry dan beberapa token

Session pada fitur ini berarti masa berlaku JWT exp; belum ada logout/refresh/revocation. Cache memakai expiry absolut PEXPIREAT sesuai exp, sehingga request berulang tidak memperpanjang session. JWT kedaluwarsa ditolak sebelum membaca/mengisi cache. Menutup browser tidak otomatis mengakhiri JWT.

Key profil dibagi oleh token-token milik email yang sama. Cache hit dan penggantian snapshot tidak memperpanjang expiry key yang sudah ada. Token yang masa berlakunya lebih pendek dapat memperpendek TTL key bersama. Setelah key expired, token lain yang masih valid dapat mengisi ulang sampai expiry token tersebut. Karena key bukan per token, hilangnya satu key tidak berarti semua token user dicabut.

Lua Redis menggabungkan GET/capping TTL atau SET/expiry secara atomik. Redis TIME dan timestamp exp memakai jam server; waktu host/Redis perlu selaras. Redis dapat menghapus memory key expired secara lazy/aktif, tetapi key expired tidak dapat dibaca. Tidak ada worker/cron khusus penghapus cache.

## Invalidasi user

PATCH /api/v1/users/:id, termasuk perubahan nama/password/role/status, menghapus key email lama dan email hasil update setelah commit. Perubahan email menghapus kedua alamat; DELETE user menghapus key profil target. Ini berlaku bagi user mengedit diri sendiri dan ADMIN mengedit managed_user_id. Request terlarang, validasi gagal, atau transaksi gagal tidak menghapus cache yang valid.

Repository user memakai transaksi dan FOR UPDATE dengan predicate owner, membaca email lama setelah lock agar dua perubahan email bersamaan tidak melewatkan alamat antara. Commit SQL dilakukan sebelum DEL; operasi invalidasi tidak menampilkan email/payload pada log dan memakai timeout terpisah dari pembatalan request HTTP.

PostgreSQL dan Redis tidak berada dalam transaksi terdistribusi. DEL bisa gagal atau request lama dapat mengisi snapshot lama setelah DEL; request auth/me berikutnya tetap membandingkan payload dengan akun terkini sehingga tidak mengembalikan profil lama. Key fisik lama pada alamat yang sudah berubah dapat tertinggal sampai TTL jika terjadi late fill; key baru memakai alamat terkini dan pemeriksaan ID/payload mencegah kebocoran antar-user. Perubahan SQL/CLI langsung tidak menjalankan DEL, tetapi pemeriksaan snapshot juga mencegah response usang.

## Koneksi dan kegagalan

Client cache dibuat terpisah dari konfigurasi REDIS_HOST/PORT/USERNAME/PASSWORD/TLS yang sama dengan client Redis umum. DB cache selalu 0, walaupun REDIS_DB client umum berbeda. Keduanya memiliki pool sendiri dan ditutup pada shutdown normal. Tidak menambah key konfigurasi env baru. Opsi client yang sudah aktif tidak disalin karena go-redis memiliki state handler internal.

Operasi cache dibatasi 500 ms dan tanpa retry client. Koneksi TLS memverifikasi sertifikat/hostname mengikuti konfigurasi yang ada. Jika Redis/EVAL/ACL/GET/SET/DEL gagal, endpoint tetap memakai data PostgreSQL; update user yang sudah commit tidak dilaporkan gagal karena invalidasi. Log hanya jenis error, bukan key/email/secret. Redis memerlukan akses GET/SET/DEL/PTTL/PEXPIREAT/TIME dan scripting EVAL/EVALSHA untuk fitur ini. Akun MCP Redis tetap read-only dan bukan client aplikasi.

Routes menerima client cache opsional untuk dependency injection. Binary API memasang client DB 0; setup route tanpa client Redis menjalankan alur tanpa cache (misalnya tes PostgreSQL lama).

## Verifikasi

Unit menguji pemisahan DB 0 dari DB umum dan preservasi autentikasi/TLS. Tes integrasi membutuhkan PostgreSQL disposable bernama meeting_room_api_test dan Redis loopback khusus; tes menulis key unik pada DB 0 tanpa FLUSHDB/FLUSHALL:

```sh
TEST_DATABASE_URL='postgres://postgres:test-password@127.0.0.1:55439/meeting_room_api_test?sslmode=disable' \
TEST_AUTH_CACHE_REDIS_ADDR='127.0.0.1:56389' go test -race ./tests -run TestAuthMe -count=1
```

Coverage: fill/hit (tanpa SET ulang pada hit), expiry absolut, beberapa token, isolasi user, invalidasi nama/password/email/role/status/delete, email edit bersamaan, kegagalan PATCH tanpa invalidasi, late fill/payload asing, dan fallback Redis gagal. Tanpa variabel khusus ini tes Redis write dilewati. Jangan arahkan variabel tes ke Redis proyek/cloud.

Lihat [auth](authentication.md), [data](data.md), [API](api.md), dan [ADR](decisions/0004-auth-me-cache.md).
