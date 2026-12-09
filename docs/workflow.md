# Alur pengerjaan

1. Baca AGENTS.md dan dokumentasi topik. Pastikan keadaan aktual kode sebelum mengubahnya.
2. Tentukan perilaku dan acceptance criteria dari permintaan pengguna.
3. Implementasikan perubahan pada layer yang tepat. Tambahkan tes untuk aturan bisnis atau regresi yang berarti.
4. Perbarui dokumen topik dan docs/CHANGELOG.md dalam perubahan yang sama.
5. Jalankan gofmt bila mengubah Go, go test ./..., pemeriksaan yang relevan, dan make docs-check. Untuk perubahan authorization/repository, jalankan integration test opt-in pada PostgreSQL disposable sesuai docs/setup.md; jangan memakai database proyek.
6. Dengan Git tersedia, jalankan `make docs-check-changes BASE=<commit-dasar>` sebelum commit.
7. Laporkan hasil dan keterbatasan verifikasi secara jujur.

## Pemeriksaan otomatis

`make docs-check` memeriksa tautan berkas lokal dalam dokumentasi/instruksi.
`make docs-check-changes BASE=<commit-dasar>` juga memeriksa diff sejak commit dasar, termasuk perubahan lokal dan file untracked:
setiap perubahan harus mencakup docs/CHANGELOG.md; perubahan di luar docs/ juga harus mengubah dokumen topik di docs/ selain changelog.
Tidak cukup mengubah timestamp: isi dokumentasi tetap harus ditinjau manusia/AI.

Workflow GitHub Actions Documentation memeriksa pull request dengan commit dasar PR.
Pemeriksaan ini baru berjalan setelah repository berada di GitHub dan Actions aktif.
Untuk wajib sebelum merge, maintainer perlu menjadikan job Documentation / docs sebagai required status check pada branch protection/ruleset.
Instruksi AI dan CI tidak menjamin setiap tool selalu patuh atau bahwa teks dokumentasi akurat; review tetap diperlukan.
Salinan workspace saat pembuatan dokumentasi ini belum memiliki repository Git valid sehingga diff terhadap riwayat proyek belum dapat diperiksa.

## Format catatan perubahan

Pada Unreleased, tulis perubahan dan alasan, dokumen terkait, verifikasi yang benar-benar dijalankan,
serta pekerjaan/batasan yang tersisa. Jangan menyimpan isi percakapan mentah sebagai riwayat.
Untuk perubahan dokumentasi saja, catat topik yang diperbaiki dan bagaimana kebenarannya diperiksa.

## Template fitur baru

Buat docs/<nama-fitur>.md ketika ada fitur: tujuan, input/output, aturan bisnis, alur antar komponen,
model/relasi data, transaksi, Redis bila dipakai, kegagalan, verifikasi, dan batasan.
Tambahkan ke docs/README.md; perbarui API/data/arsitektur bila terdampak.

Untuk perubahan konfigurasi MCP, jalankan unit test cmd/mcp-server (TLS, kredensial dan konfigurasi tidak valid) serta `python3 scripts/test_compose_mcp.py` untuk default Compose, port utama, kesamaan env API/MCP, dan isolasi host bootstrap lokal. Jalankan `python3 scripts/test_local_migration_status.py` untuk memastikan status memakai URL lokal hasil Compose tanpa interpolasi secret ke shell. Validasi Compose memakai env sintetis tanpa mencetak konfigurasi berkredensial. Jangan menjalankan migration/seed ke cloud untuk memverifikasi MCP.

Untuk perubahan pemilihan startup lokal/cloud, jalankan `python3 scripts/test_setup_stack.py`: bootstrap hanya boleh dijalankan untuk DB_HOST=postgres, target lain tidak boleh menjalankan seed/migrate, dan API/MCP harus memakai --no-deps. Tes Compose memastikan kedua MCP tidak memiliki dependency bootstrap.

Untuk perubahan MCP, jalankan python3 scripts/test_configure_mcp.py dan tes protokol opt-in pada database uji/Redis lokal sesuai docs/mcp.md. make mcp-ping hanya membuktikan client diagnostik, bukan koneksi tools sesi AI.

## Verifikasi workflow booking

`go test ./services` menguji RRULE terbatas dan perpindahan DST. `TEST_DATABASE_URL=<database-disposable-meeting_room_api_test> go test -race ./tests -count=1` menguji ownership, availability, rollback seri/notifikasi, check-in/cancel bersamaan, snapshot history berurutan, dan pembatalan seri yang bersaing dengan edit occurrence. Jangan memakai DB_* cloud sebagai TEST_DATABASE_URL.

Jika mengubah lock Ent, ubah ent/generate.go lalu jalankan go generate ./ent; jangan mengedit file generated. Perubahan feature sql/lock tidak memerlukan DDL/migrasi. Periksa juga Postman: JSON, variabel, serta sintaks script; pengujian file collection bukan bukti collection sudah dijalankan di Postman/Newman.

## Verifikasi cache auth/me

Unit database menguji pemisahan DB 0/TLS. Tes tulis cache hanya aktif jika TEST_AUTH_CACHE_REDIS_ADDR menunjuk Redis loopback disposable dan TEST_DATABASE_URL menunjuk meeting_room_api_test. Jalankan go test -race ./tests -run TestAuthMe -count=1 untuk hit/miss, expiry, multi-token, seluruh invalidasi user, rename bersamaan, late fill, payload asing, dan kegagalan Redis. Tidak menggunakan FLUSHDB/FLUSHALL atau Redis cloud. Lihat [kontrak cache](auth-me-cache.md).
