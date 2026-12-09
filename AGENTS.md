# Panduan kerja AI

Berlaku untuk seluruh repository. Baca berkas ini sebelum mengubah proyek.
Instruksi ini merupakan konteks proyek, bukan pelatihan model permanen.

## Prompt khusus ping / ping!

Jika pesan pengguna setelah trim dan lowercase persis ping atau ping!, tes dua koneksi melalui tools MCP yang tersedia pada sesi AI:

- local_postgres: panggil postgres_ping dan pastikan status ok pada database yang dikonfigurasi melalui DB_*.
- local_redis: panggil redis_ping dan pastikan status PONG pada backend REDIS_* yang dikonfigurasi.

Balas hanya dua bullet, urutan dan teks wajib:

- mcp postgres berhasil / gagal
- mcp redis berhasil / gagal

Pilih satu kata status untuk setiap baris, jangan cetak literal pilihan berhasil / gagal.
Tools tidak tersedia, koneksi gagal, hasil error, atau backend tidak cocok berarti gagal untuk koneksi itu. Tetap cek koneksi satunya.
Nama local_postgres/local_redis menunjuk endpoint MCP lokal, bukan jaminan backend database lokal; backend mengikuti DB_*/REDIS_* pada environment service MCP. Jangan mengklaim lokal/cloud hanya berdasarkan nama tool atau nama database.
Jangan memakai psql, redis-cli, docker exec, terminal HTTP, make mcp-ping, status container, hasil lama, atau MCP database remote (misalnya kartini) sebagai pengganti bukti bahwa tools MCP lokal tersedia dan berhasil pada sesi AI ini.
make mcp-ping adalah diagnostik protokol dari client terpisah; lulusnya perintah itu tidak membuktikan tools sudah dimuat di sesi AI.

## Mulai di sini

1. Baca [indeks dokumentasi](docs/README.md), [arsitektur](docs/architecture.md), dan [alur kerja](docs/workflow.md).
2. Baca dokumen fitur yang akan diubah serta [catatan perubahan](docs/CHANGELOG.md).
3. Periksa kode aktual. Jika dokumentasi berbeda dengan kode, laporkan dan perbaiki dokumentasi berdasarkan bukti.
4. Kerjakan permintaan pengguna tanpa mengembalikan fitur aplikasi lama yang sudah dihapus.

## Kondisi dan batas proyek

- Stack: Go 1.26.2, Fiber v2, Ent, PostgreSQL melalui pgx, Redis v9, Docker, Atlas.
- Modul saat ini bernama `user-management-go`; nama ini bukan bukti bahwa fitur user management tersedia.
- Model data dan CRUD enam tabel meeting room booking, register/login JWT, authorization USER/ADMIN dan Postman sudah ada. Availability, recurring terbatas dan aksi booking/history/notifikasi transaksional sudah tersedia; worker auto-release/complete/pengiriman belum diimplementasikan. Mutasi booking wajib memakai workflow transaksi dan urutan lock PostgreSQL di docs/booking-workflow.md.
- make setup menyiapkan Compose PostgreSQL/Redis lokal, Atlas migration, seed demo, lalu API. Jangan meneruskan DB_HOST remote ke service bootstrap lokal; seed harus insert-only dan tidak menimpa akun/data yang ada.
- Pertahankan struktur folder dan stack, kecuali pengguna meminta perubahan.
- Folder bernama domain lama hanya placeholder; jangan menyimpulkan fitur tersedia dari nama folder.
- Sumber schema adalah `ent/schema`. Jangan mengedit kode hasil generate Ent secara manual.
- database.Client memakai client Ent hasil generate. Entity baru wajib memakai BaseMixin; ikuti docs/data.md. Jangan hapus exclusion constraint jadwal saat mengubah migrasi.
- Jangan menjalankan migrasi ke database bersama/produksi atau menghapus data tanpa instruksi pengguna.
- Jangan memasukkan secret, isi `.env`, token, atau data pribadi ke dokumentasi/log/repository.

## Setiap perubahan wajib memperbarui dokumentasi

Satu pekerjaan selesai hanya setelah kode dan dokumentasinya sesuai:

1. Perbarui dokumen topik di `docs/` dalam perubahan yang sama. Dokumentasikan perilaku akhir, alasan, dan batasannya.
2. Tambahkan entri ke bagian `Unreleased` di `docs/CHANGELOG.md`: apa yang berubah, alasan, verifikasi, dan keterbatasan.
3. Perubahan endpoint: perbarui docs/api.md. Schema/migrasi/Redis: docs/data.md. Environment/Docker: docs/setup.md.
4. Perubahan alur lintas komponen: docs/architecture.md. Cara kerja/check: docs/workflow.md. Keputusan arsitektur penting: tambahkan ADR di docs/decisions/.
5. Perubahan aturan AI: perbarui AGENTS.md dan adapter yang relevan; catat di docs/ai-guide.md.
6. Jika tidak ada perilaku yang berubah, tulis alasan dampak dokumentasi nihil di entri changelog. Jangan mengarang perubahan atau mengubah tanggal saja.
7. Tambahkan tautan dokumen baru ke docs/README.md. Hapus informasi usang, jangan hanya menumpuk catatan.

## Pola implementasi

- Alur yang dituju: routes → middleware → handler → service → repository → Ent/PostgreSQL.
- Handler menangani HTTP/validasi input, service menangani aturan bisnis, repository menangani akses data.
- Prefix endpoint adalah /api/v1. Pertahankan scope owner pada SQL SELECT/UPDATE/DELETE, register publik selalu USER, dan password_hash Sensitive.
- DTO memuat kontrak request/response. Jangan memasukkan logika bisnis ke routes atau DTO.
- Baca pola yang sudah ada sebelum menambah abstraksi/dependensi. Jangan menambah fitur yang belum diminta.
- Beri komentar pada alasan yang tidak jelas dari kode. Untuk fitur baru, dokumentasikan input, output, aturan, efek samping, kasus gagal, dan cara verifikasinya.

## Verifikasi dan serah terima

- Jalankan gofmt pada kode Go yang berubah dan pengujian yang relevan; default `go test ./...`.
- Jalankan `make docs-check` untuk memeriksa tautan lokal dokumentasi.
- Jika ada repository Git, sebelum commit jalankan `make docs-check-changes BASE=<commit-dasar>`; commit-dasar harus menunjuk keadaan sebelum pekerjaan.
- Jangan mengklaim tes/integrasi berhasil tanpa menjalankannya. Bedakan kompilasi, tes, dan koneksi layanan nyata.
- Laporkan hasil, dokumentasi yang diperbarui, dan keterbatasan verifikasi dalam Bahasa Indonesia kecuali diminta lain.
- Jika ada pekerjaan belum selesai, catat keadaan konkret dan langkah lanjut di dokumen terkait; jangan menyimpan asumsi sebagai fakta.

Konfigurasi Compose memakai key utama APP_PORT/DB_*/REDIS_* dengan fallback bawaan; jangan menambah LOCAL_* kembali. API dan MCP mengikuti target utama, tetapi migration/seed selalu menuju host postgres lokal dengan port/kredensial/nama DB_* utama.

make setup memilih bootstrap hanya jika DB_HOST efektif adalah postgres. Untuk host eksternal/cloud, lewati bootstrap lokal dan jalankan API/MCP dengan --no-deps. MCP tidak boleh bergantung pada seed/migrate lokal. Jangan menjalankan migrasi ke cloud sebagai perbaikan koneksi MCP.
