# Kontrak API

## Keadaan saat ini

Tidak ada endpoint yang terdaftar. routes.SetupRoutes masih kosong.
Tidak tersedia health check, autentikasi, authorization, atau kontrak response/error bisnis.
Fiber memakai CORS default dari middleware cors.New(). Jangan mengasumsikan kebijakan akses produksi telah ditentukan.

## Isi dokumentasi setiap endpoint baru

Catat method dan path, tujuan, autentikasi/otorisasi, request (path/query/body), validasi,
response sukses, status dan bentuk error, efek samping database/Redis, serta contoh tanpa secret.
Dokumentasikan pagination/idempotensi/rate limit hanya jika diimplementasikan.
Tautkan ke dokumen fitur untuk aturan bisnis yang lebih panjang.
