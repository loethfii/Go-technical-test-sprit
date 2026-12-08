# Arsitektur dan logika saat ini

## Startup

1. main.go mencoba memuat `.env`; bila tidak ada, memakai environment sistem.
2. InitDB membuka koneksi pgx, membungkusnya dengan driver SQL Ent, lalu melakukan ping dengan timeout 5 detik. Kegagalan menghentikan proses.
3. InitRedis membuat client Redis dan melakukan ping dengan timeout 5 detik. Kegagalan dicatat sebagai peringatan; startup berlanjut.
4. Fiber dibuat dengan middleware CORS default. SetupRoutes dipanggil, tetapi belum mendaftarkan endpoint.
5. Server mendengarkan APP_PORT (default 3000). Jika Listen gagal, error dicatat lalu main selesai.
6. Saat main selesai normal, defer menutup client Redis dan database. Belum ada graceful shutdown berbasis sinyal.

## Struktur dan tanggung jawab

| Lokasi | Tanggung jawab |
| --- | --- |
| main.go | Wiring dan startup |
| database/ | Konfigurasi koneksi PostgreSQL dan Redis |
| routes/ | Registrasi endpoint, saat ini kosong |
| middlewares/ | Middleware aplikasi, placeholder |
| handlers/ | Transport HTTP dan validasi, placeholder |
| dto/ | Request/response, placeholder |
| services/ | Aturan bisnis, placeholder |
| repositories/ | Akses data, placeholder |
| ent/ | Hanya generate.go; schema dan subfolder akan dibuat saat diperlukan |
| docs/ | Dokumentasi dan catatan perubahan |
| scripts/ | Pemeriksaan dokumentasi |

Semua subfolder lama di ent sudah dihapus. Folder services/whatsapp_logic_layer masih berupa placeholder tanpa implementasi.

## Pola fitur mendatang

HTTP → routes → middleware bila perlu → handler → service → repository → Ent/PostgreSQL.
Service dapat memakai Redis bila kebutuhan fitur sudah jelas. Pola ini adalah panduan penempatan kode; belum ada alur bisnis yang diimplementasikan.

Lihat [data](data.md) dan [API](api.md) untuk keadaan aktual penyimpanan dan kontrak.
