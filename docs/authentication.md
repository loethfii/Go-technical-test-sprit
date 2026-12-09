# Authentication dan authorization

Pengguna publik hanya dapat register USER dan login. Semua CRUD memakai Bearer JWT.
Aturan role mengikuti PDF Technical Test - Backend Developer: USER mengelola booking sendiri; ADMIN mengelola seluruh data dan mutasi ruangan.
Pada tahap ini hak tersebut juga diterapkan pada seri, profil, history, dan notifikasi; rincian ada di [API](api.md).

## Alur

Register → validasi nama/email/password → normalisasi email → bcrypt → repository membuat USER → JWT.
Login → pencarian email non-deleted → bcrypt compare → penolakan akun nonaktif → JWT.
Request CRUD → validasi signature/algoritma/issuer/expiry/subject → ambil akun aktif dari PostgreSQL → service memeriksa role → repository memfilter owner di SQL.
Kesalahan kredensial/token memakai pesan generik; hash tidak pernah dikirim pada JSON entity User.

Secret dikelola lewat JWT_SECRET, minimal 32 byte. JWT_TTL_MINUTES default 60 (1–10080).
Jangan menyimpan nilai secret di dokumentasi, collection, atau Git. Rotasi secret membatalkan seluruh token sebelumnya.
Akun yang dihapus/dinonaktifkan ditolak pada request berikutnya. Role selalu dibaca dari database, sehingga JWT tidak menyimpan otoritas yang bisa menjadi usang.
Token lama belum dicabut ketika password berubah; masa berlaku token tetap berlaku.

## Admin pertama

Stack make setup otomatis menyediakan admin@example.com / Admin123! dan user@example.com / User123! hanya pada database lokal Compose.
Untuk workflow host/database eksternal, set ADMIN_NAME (opsional), ADMIN_EMAIL, ADMIN_PASSWORD di .env, lalu jalankan make create-admin.
CLI tidak berjalan saat startup aplikasi dan tidak ada jalur HTTP untuk menjadikan register publik ADMIN.
CLI tidak mengganti role/password akun yang sudah ada. Untuk pengguna lain setelah admin tersedia, gunakan CRUD users oleh ADMIN.

## Batasan

Belum ada logout/revocation, refresh token, email verification, reset password, ataupun session registry Redis. Redis kini menyimpan cache response auth/me, bukan otoritas login/role. TTL mengikuti exp JWT dan tidak diperpanjang oleh hit; beberapa token berbagi key email yang dapat diisi ulang oleh token yang masih valid. PATCH/DELETE user menghapus cache lama/baru setelah commit. Lihat [cache auth/me](auth-me-cache.md).
Pembatasan login/register per IP memakai memori proses; perlu strategi bersama jika nanti memakai beberapa replica.
Aplikasi memakai CORS default Fiber. HTTPS dan kebijakan origin produksi belum dikonfigurasi oleh tahap CRUD ini.
