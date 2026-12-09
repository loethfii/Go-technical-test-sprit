# 0003 — Booking transaksional dan urutan lock PostgreSQL

Status: accepted; memperluas fondasi CRUD pada ADR 0001.

## Konteks

Availability dapat berubah setelah dibaca. Check-in, pembatalan seri dan edit occurrence harus konsisten pada request bersamaan, termasuk antar-replica API. Mutasi booking tanpa history/jobs notification yang sesuai tidak cukup untuk alur booking.

## Keputusan

Repository membuka transaksi Ent; service workflow memakai repository/referensi transaksi tersebut. Parent series dikunci FOR UPDATE sebelum ruang lama/baru (UUID naik), kemudian booking. Create/edit mengunci prospective owner FOR SHARE. Cancel seri mengunci seluruh ruang sebelum baris booking. Scope owner tetap berada dalam SQL, dan keadaan akhir divalidasi setelah lock. Exclusion constraint PostgreSQL tetap mencegah double-booking.

Create recurring mematerialisasi maksimum 100 occurrence dalam satu tahun, dengan RRULE DAILY/WEEKLY/MONTHLY dan COUNT/UNTIL terbatas. Library rrule-go menangani aturan kalender/timezone; batas frekuensi/property/horizon mencegah ekspansi tak terkendali. Satu konflik membatalkan seluruh transaksi.

History snapshot, pembatalan jobs lama dan enqueue event/reminder baru commit bersama booking. Aksi check-in/cancel menyetel timestamp server; direct PATCH timestamp lifecycle ditolak. Notifikasi hanya disimpan di PostgreSQL, tanpa SMTP/Redis publish pada request.

## Alternatif dan trade-off

Preflight availability tanpa constraint/locking tidak melindungi request bersamaan. Mutex Go hanya melindungi satu proses; Redis lock menambah koordinasi terpisah dari transaksi PostgreSQL. Row lock ruangan menyederhanakan konsistensi slot kosong dan perpindahan ruang, dengan konsekuensi semua penulis pada ruangan yang sama diserialkan.

Menunda occurrence ke worker akan memperumit jaminan seluruh seri berhasil/gagal. Materialisasi terbatas dipilih agar konflik diketahui saat request. Perubahan jadwal template seri ditolak; edit satu occurrence atau cancel dan buat seri baru, menghindari regenerasi tersembunyi.

## Batasan

Worker email/retry/auto-release/complete belum tersedia. History/notifikasi manual ADMIN tetap dipertahankan, sehingga audit belum immutable. Availability bukan reservasi. Deadlock/serialization failure dipetakan ke 409 agar client dapat mengulang seluruh request; tidak ada janji exactly-once pengiriman.

Lihat [workflow booking](../booking-workflow.md), [API](../api.md), [repository transaksi](../../repositories/booking_workflow.go), dan [service](../../services/booking_workflow.go).
