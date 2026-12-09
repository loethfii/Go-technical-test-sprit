# Model data meeting room booking

Sumber desain pengguna disimpan di [booking-schema.dbml](booking-schema.dbml).
Implementasi saat ini mencakup schema Ent, entity/client Go, migrasi PostgreSQL, CRUD keenam tabel, register/login dan authorization. Availability, check-in/cancel, recurring terbatas, filter kalender dan history/notifikasi transaksional sudah tersedia; worker pengiriman/auto-release belum tersedia; lihat [API](api.md).

## Entity dan relasi

| Entity Go / tabel | Tujuan dan aturan penyimpanan |
| --- | --- |
| User / users | Nama, email unik global, password_hash, role USER/ADMIN (default USER) |
| Room / rooms | Code unik, nama, lokasi, kapasitas > 0, deskripsi opsional |
| BookingSeries / booking_series | Template recurring dengan room/user, zona IANA (default Asia/Jakarta), DTSTART, durasi > 0, RRULE |
| Booking / bookings | Jadwal aktual: room/user, seri opsional, slot asal, title, interval, status, deadline dan timestamp aksi |
| BookingHistory / booking_histories | Event booking, actor opsional, JSONB before_data opsional dan after_data wajib, alasan |
| Notification / notifications | Booking/history/recipient, snapshot alamat dan payload JSONB, jadwal, status, retry/lease dan deduplication_key unik |

Semua memakai tujuh kolom audit BaseMixin; lihat [kontrak data](data.md).
Sepuluh relasi dari DBML diwujudkan sebagai FK ON DELETE RESTRICT dan edges Ent.
series_id dan actor_user_id boleh NULL. before_data boleh NULL untuk event CREATED.
Email tetap unik setelah soft delete. Register dan CRUD user menormalisasi email lowercase dan menyimpan password sebagai bcrypt.

## Constraint yang sudah disiapkan di database

- capacity dan duration_minutes harus > 0; attempts >= 0.
- ends_at > starts_at; deadline check-in berada pada [starts_at, ends_at).
- series_id dan original_starts_at harus sama-sama NULL atau sama-sama terisi.
- Kombinasi series_id/original_starts_at unik untuk occurrence recurring.
- Ruangan tidak boleh memiliki dua interval bertumpang tindih dengan status CONFIRMED/CHECKED_IN.
  Constraint bookings_no_room_overlap menggunakan GiST room_id + tstzrange(starts_at, ends_at, '[)').
  Interval bersambung boleh. is_active/deleted_at tidak mengecualikan booking dari pemeriksaan konflik.
- deduplication_key unik mencegah duplikasi enqueue, bukan menjamin email dikirim exactly once.

Lima enum PostgreSQL membatasi role, status booking, event history, jenis notifikasi, dan status notifikasi sesuai DBML.
Booking status: CONFIRMED, CHECKED_IN, COMPLETED, CANCELLED, RELEASED.
Notification status: PENDING, PROCESSING, SENT, FAILED, CANCELLED.

## Alur aplikasi

RRULE divalidasi/dibatasi oleh service, lalu occurrence dimaterialisasi bersama history/jobs notifikasi dalam satu transaksi. Satu konflik menggagalkan seluruh seri. Edit occurrence mempertahankan original_starts_at; cancel seri membatalkan occurrence CONFIRMED mendatang beserta pekerjaan notifikasinya, lalu menonaktifkan template. Check-in/cancel/edit/delete memakai lock PostgreSQL dengan scope owner dan validasi ulang setelah lock.

Aturan lengkap input, status, waktu, urutan lock, availability dan batas recurring ada di [workflow booking](booking-workflow.md). Constraint database tetap perlindungan final. Relasi notification/history divalidasi pada service; tidak ada composite FK baru.

Worker auto-release/complete/email/retry belum diimplementasikan. History otomatis ada tetapi CRUD manual ADMIN dipertahankan sehingga audit belum immutable. Booking status COMPLETED/RELEASED belum memiliki transisi HTTP otomatis; jangan menulis timestamp/status worker lewat PATCH.

## Verifikasi

Entity dihasilkan melalui generator Ent dan proyek diperiksa dengan go test ./....
Tes kontrak memeriksa tujuh kolom bersama beserta default/nullability, serta kesepuluh FK RESTRICT pada metadata hasil generate.
Checksum Atlas dan pemisahan 25 statement SQL diperiksa tanpa koneksi database.
Migrasi tidak dijalankan oleh AI. Pemeriksaan baca-saja setelah pengguna menjalankan migrasi mengonfirmasi satu revisi selesai dan keenam tabel tersedia di schema public pada target pengguna. Perilaku constraint dan workflow diuji pada PostgreSQL disposable, bukan database cloud pengguna.

Tes integrasi fase CRUD sudah dijalankan pada PostgreSQL 16 sementara, terpisah dari database proyek pengguna: registrasi/login, CRUD, pembatasan owner/role, soft delete, validasi relasi, interval bersambung, serta dua booking konflik bersamaan (satu 201 dan satu 409).
