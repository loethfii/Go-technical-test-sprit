# Alur booking, recurring, dan locking

## Kontrak dan aturan

Semua endpoint berada di /api/v1 dan memerlukan Bearer JWT. USER hanya mengelola booking/seri miliknya, ADMIN dapat mengelola seluruhnya; scope owner juga ada pada SELECT/UPDATE/DELETE SQL. Ruangan tersedia dapat dicari oleh kedua role tanpa membuka detail booking pemilik lain.

| Method/path | Input | Output/aturan |
| --- | --- | --- |
| GET /rooms/availability | starts_at dan ends_at RFC3339 wajib; capacity opsional default 1, rentang 1–1000000; page/limit | List ruangan aktif, non-deleted, kapasitas mencukupi dan tidak bertabrakan dengan booking CONFIRMED/CHECKED_IN |
| POST /bookings/:id/check-in | Body kosong atau object kosong | Booking CHECKED_IN; jendela [starts_at, check_in_deadline_at), memakai jam server |
| POST /bookings/:id/cancel | JSON reason 1–1000 byte | Booking CANCELLED; cancelled_at dari server; pengulangan tidak menulis history/notifikasi baru |
| POST /booking-series/:id/cancel | JSON reason 1–1000 byte | series_id dan cancelled_count; hanya occurrence CONFIRMED dengan starts_at >= jam server saat lock selesai yang dibatalkan |
| GET /bookings/:id/history | page/limit | History booking non-deleted, urut created_at ASC lalu id ASC |
| GET /bookings | starts_at/ends_at RFC3339 opsional, room_id UUID opsional, status enum tunggal opsional, page/limit | Booking milik sendiri (ADMIN semua), urut starts_at ASC lalu id ASC |

Interval memakai [starts_at, ends_at). Filter kalender memakai overlap (booking.ends_at > starts_at dan booking.starts_at < ends_at), bukan hanya tanggal mulai. Batas waktu boleh satu sisi. Jika keduanya ada, ends_at harus lebih besar. Capacity, UUID, timestamp, enum dan pagination tidak valid menghasilkan 400. Parent/booking di luar scope menghasilkan 404. Konflik slot, transisi terminal, check-in di luar jendela, atau perubahan bersamaan yang perlu diulang menghasilkan 409.

Availability adalah snapshot baca dan tidak menahan slot. Exclusion constraint tetap memutuskan saat booking disimpan. Booking aktif yang di-soft-delete secara langsung tetap memblokir slot sesuai constraint; jalur DELETE API membatalkan status sebelum soft delete.

## Create, edit dan cancel

POST /bookings hanya membuat CONFIRMED. checked_in_at/cancelled_at/released_at dikelola aksi server dan ditolak jika dikirim client. Cancellation reason tidak diterima pada create. Aturan deadline dan relasi DTO tetap berlaku. Booking masa lalu belum dilarang agar fixture dan pencatatan historis tetap dapat dibuat; check-in tetap memakai jendela server.

PATCH /bookings/:id hanya mengedit booking CONFIRMED. Timestamp lifecycle tidak dapat ditulis langsung; series_id dan original_starts_at immutable. Jadwal baru tetap divalidasi terhadap deadline dan exclusion constraint; original_starts_at tetap slot asal. PATCH status=CANCELLED didukung sebagai alias cancel (cancellation_reason opsional) dan tidak boleh dicampur perubahan isi/jadwal. Transisi CHECKED_IN memakai endpoint check-in; COMPLETED/RELEASED belum memiliki aksi/worker. Booking terminal tidak dapat diaktifkan kembali lewat PATCH.

Cancel dapat mengubah CONFIRMED/CHECKED_IN menjadi CANCELLED. Pengulangan cancel pada CANCELLED mengembalikan keadaan yang sama. Check-in berulang pada CHECKED_IN juga tidak menggandakan event. DELETE booking memakai transaksi cancellation/history/notifikasi lalu soft delete; DELETE setelah cancel tetap mencatat aksi penghapusan.

Pembatalan seri menonaktifkan template dan membatalkan occurrence mendatang beserta pekerjaan notifikasi yang belum selesai dalam satu transaksi. Booking yang sudah mulai, CHECKED_IN, atau terminal dipertahankan. Mengulang pembatalan menghasilkan cancelled_count=0 jika tidak ada occurrence mendatang yang tersisa. Seri inactive tidak menerima occurrence baru maupun edit occurrence CONFIRMED. Check-in/cancel occurrence berjalan yang sudah ada tetap dapat dilakukan.

## Recurring

POST /booking-series mematerialisasi seluruh occurrence pada satu transaksi. Satu konflik, kegagalan history, atau kegagalan enqueue notifikasi menggagalkan seri dan semua occurrence. User/room harus aktif dan non-deleted. Tidak ada background expansion.

- Library github.com/teambition/rrule-go v1.8.2 digunakan untuk aturan kalender.
- FREQ yang diterima: DAILY, WEEKLY, MONTHLY. Property yang diterima: FREQ, INTERVAL, COUNT, UNTIL, BYDAY, BYMONTHDAY, BYMONTH, BYSETPOS, WKST; property duplikat/asing ditolak.
- Tepat satu dari COUNT (1–100) atau UNTIL diperlukan. INTERVAL bila diisi harus positif. Maksimum 100 occurrence dalam satu tahun dari starts_at; aturan kosong/tidak mencapai COUNT dalam horizon ditolak.
- Timezone IANA default Asia/Jakarta; starts_at harus memakai presisi detik dan merupakan occurrence pertama menurut rule. Perhitungan dilakukan dalam zona seri, termasuk pergeseran UTC saat DST. Durasi adalah waktu berlalu, 1–1440 menit.
- Deadline tiap occurrence adalah start + min(10 menit, durasi − 1 detik). Description/title/owner/room disalin dari template; original_starts_at menyimpan slot asal.
- PATCH seri hanya mengubah title/description template, tanpa mengubah occurrence yang sudah dimaterialisasi. Room, owner, jadwal, zona, durasi, RRULE dan is_active tidak dapat diedit; edit occurrence satu per satu atau cancel dan buat seri baru. DELETE seri tetap ditolak selama ada occurrence non-deleted, termasuk yang sudah CANCELLED.

## Transaksi dan lock

Repository membuka Ent transaction. Service menjalankan aturan bisnis memakai repository transaksi dan referensi yang sama. Feature sql/lock ditambahkan pada generator Ent; file hasil generate tidak diedit manual. Tidak ada DDL/migrasi baru; exclusion constraint GiST tetap dipertahankan.

Urutan lock untuk mutasi occurrence: parent series FOR UPDATE bila ada → seluruh room lama/baru FOR UPDATE dalam urutan UUID → booking FOR UPDATE → prospective owner FOR SHARE untuk create/edit. Owner/soft-delete scope dibaca ulang sesudah lock. Jika ruangan berubah antara pembacaan awal dan lock, transaksi ditolak 409 untuk retry. Create recurring mengunci ruangan sebelum membuat seri/occurrence baru. Cancel seri mengunci seri, semua ruangannya dalam urutan UUID, lalu booking dalam urutan UUID.

Lock seri mencegah occurrence ditambahkan/diubah saat cancellation berlangsung; lock booking menyerialkan check-in/cancel/edit/delete dan menjaga rantai snapshot before/after. Room lock menyerialkan penulis jadwal pada ruangan yang sama, termasuk slot yang belum memiliki booking. Ini membatasi throughput per ruangan, dipilih untuk konsistensi dan urutan lock yang jelas. Semua lock dilepas saat commit/rollback. Transaksi yang gagal serialization/deadlock/lock-not-available dipetakan ke 409 concurrent_update; client boleh retry seluruh request. Lock ini berada di PostgreSQL sehingga berlaku lintas replica API, tanpa bergantung Redis.

## History dan antrean notifikasi

Create/edit/check-in/cancel/delete booking menulis snapshot history dan jobs notification dalam transaksi booking yang sama. Semua pekerjaan PENDING/PROCESSING/FAILED booking tersebut dibatalkan dan lease dibersihkan sebelum revision baru dijadwalkan; SENT dipertahankan. Event create/update/cancel memakai BOOKING_CREATED/BOOKING_UPDATED/BOOKING_CANCELLED. Check-in menggunakan BOOKING_UPDATED karena enum notifikasi belum memiliki CHECKED_IN.

Untuk booking CONFIRMED, reminder dijadwalkan 15 menit sebelum mulai; bila sudah lewat tetapi meeting belum mulai, jadwalkan segera. Booking yang sudah mulai tidak mendapat reminder baru. Snapshot alamat penerima diambil dari owner; akun penerima nonaktif/deleted tidak mendapat job baru. Deduplication key memakai history_id + recipient + jenis. Tidak ada pengiriman email atau publish Redis pada request HTTP.

Worker pengirim/retry/auto-release/complete belum diimplementasikan dalam pekerjaan ini. History otomatis sudah tersedia, tetapi CRUD history/notifikasi manual oleh ADMIN tetap dipertahankan untuk kompatibilitas fase sebelumnya; audit belum immutable. Worker mendatang wajib memeriksa status/relevansi booking dan lease lagi sebelum mengirim; cancel job saja tidak menjamin menghentikan pengiriman yang sudah berlangsung. Jangan mengklaim pengiriman exactly-once.

## Verifikasi

Unit recurrence menguji batas input dan DST. Tes integrasi memakai PostgreSQL disposable meeting_room_api_test, bukan cloud: ownership, route availability, pagination/filter, interval bersambung, history otomatis, pembatalan idempotent, batas check-in, rollback seluruh seri saat konflik, rollback booking/history saat notifikasi gagal, dan check-in/cancel serta edit/cancel seri bersamaan. Rantai snapshot dua edit bersamaan harus serial. Lihat [workflow](workflow.md) dan [setup](setup.md) untuk cara menjalankan tes.
