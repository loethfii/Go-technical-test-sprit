# API v1

Base URL: `http://localhost:3000/api/v1`. Semua endpoint selain register/login memerlukan `Authorization: Bearer <access_token>`.
Semua request body memakai `Content-Type: application/json`; field yang tidak dikenal ditolak. Ukuran body maksimum 1 MiB.

## Authentication

| Method | Path | Body / perilaku |
| --- | --- | --- |
| POST | /auth/register | full_name, email, password; membuat USER, merespons token dan user (201) |
| POST | /auth/login | email, password; merespons token dan user (200) |
| GET | /auth/me | Akun terkini (200); response cache Redis DB 0 auth:<email>, TTL sampai JWT exp |

Register tidak menerima role, password_hash, atau kolom audit. Email dinormalisasi lowercase dan unik, termasuk untuk akun soft-deleted.
Password sepanjang 8–72 byte disimpan sebagai bcrypt (cost 10). Login gagal memakai pesan generik.
Token memakai JWT HS256 dengan issuer, subject UUID, issued-at dan expiry wajib. JWT_SECRET minimal 32 byte; TTL default 60 menit.
Role tidak dipercaya dari token: middleware mengambil user aktif/non-deleted dari database setiap request.
Akun nonaktif/deleted langsung ditolak; perubahan role langsung berlaku. Response auth/me memakai cache-aside Redis DB 0; autentikasi tetap memuat PostgreSQL. Cache yang tidak cocok dengan akun terkini diperbarui, dan Redis gagal tidak menggagalkan profil. PATCH/DELETE users menghapus cache target setelah commit; perubahan email menghapus email lama dan baru. Detail session bersama dan batas invalidasi ada di [cache auth/me](auth-me-cache.md). Perubahan password belum mencabut token yang telah terbit.
Belum ada refresh token, logout/revocation, email verification atau password reset.
Register/login dibatasi bersama maksimal 10 request/IP/menit per proses, termasuk request sukses. Penyimpanan limiter ada di memori, bukan Redis; jangan mengasumsikan limit lintas replica.

Response register/login:

```json
{
  "success": true,
  "data": {
    "access_token": "<JWT>",
    "token_type": "Bearer",
    "expires_in": 3600,
    "user": { "id": "<uuid>", "full_name": "Example", "email": "user@example.com", "role": "USER" }
  }
}
```

Contoh user disingkat; response aktual juga memuat kolom audit. password_hash ditandai Sensitive pada schema Ent dan tidak diserialisasi.

## CRUD dan authorization

Untuk setiap resource berikut tersedia POST/GET pada path koleksi dan GET/PATCH/DELETE pada `/:id`.
Tidak ada PUT; PATCH adalah update parsial. UUID harus valid dan bukan UUID kosong.

| Resource | List/get USER | Create USER | Update USER | Delete USER | ADMIN |
| --- | --- | --- | --- | --- | --- |
| /users | Get diri sendiri; list ditolak | Gunakan /auth/register | Diri sendiri: full_name/email/password | Ditolak | CRUD semua akun |
| /rooms | Semua ruangan non-deleted | Ditolak | Ditolak | Ditolak | CRUD |
| /booking-series | Milik sendiri | Materialisasi seri sendiri | Metadata template sendiri | Tanpa occurrence non-deleted | Sama untuk semua owner |
| /bookings | Milik sendiri | CONFIRMED milik sendiri | CONFIRMED milik sendiri; cancel lewat aksi | Cancel lalu soft delete | Sama untuk semua owner |
| /booking-histories | History booking milik sendiri yang non-deleted | Ditolak | Ditolak | Ditolak | CRUD manual pada tahap ini |
| /notifications | Penerima adalah diri sendiri | Ditolak | Ditolak | Ditolak | CRUD |

Data di luar scope USER menghasilkan 404, sehingga keberadaan record orang lain tidak dibocorkan.
Aksi yang hanya boleh dilakukan ADMIN menghasilkan 403. USER tidak boleh mengganti owner, role, atau is_active.
Filter ownership juga diterapkan pada SQL UPDATE/DELETE, bukan hanya pengecekan sebelum mutasi.
Audit id/created_at/updated_at/deleted_at/created_by/updated_by tidak boleh diisi dari API; created_by/updated_by pada CRUD terautentikasi diisi UUID actor. Register publik dan CLI bootstrap memakai default SYSTEM.
Hanya ADMIN boleh mengisi is_active. is_active=false tidak menyembunyikan resource biasa dari GET; deleted_at yang menentukan soft deletion.

## Request setiap tabel

POST membutuhkan semua field bertanda wajib. Field dengan default dapat dihilangkan. PATCH hanya mengirim field yang berubah.
Timestamps memakai RFC3339, UUID berupa string, JSONB berupa object. `null` hanya boleh untuk kolom nullable dan pada PATCH berarti mengosongkan kolom.

| Resource | Wajib pada POST | Opsional / default |
| --- | --- | --- |
| users | full_name, email, password | role=USER; is_active=true (admin) |
| rooms | code, name, location, capacity | description nullable; is_active=true |
| booking-series | room_id, user_id, title, starts_at, duration_minutes, recurrence_rule | description nullable; timezone=Asia/Jakarta; is_active=true |
| bookings | room_id, user_id, title, starts_at, ends_at, check_in_deadline_at | description, series_id/original_starts_at nullable; status harus CONFIRMED saat create; is_active=true. Timestamp lifecycle dikelola server |
| booking-histories | booking_id, event_type, after_data | actor_user_id, before_data, reason nullable; is_active=true |
| notifications | booking_id, booking_history_id, recipient_user_id, type, recipient_address, payload, scheduled_at, deduplication_key | channel=EMAIL, status=PENDING, attempts=0; sent_at, locked_until, last_error nullable; is_active=true |

Panjang string, nilai enum dan check constraint mengikuti [model data](meeting-room-booking.md) dan [DBML](booking-schema.dbml).
capacity/duration_minutes > 0 dan attempts >= 0. Zona waktu harus dikenali sebagai IANA.
Validasi booking memakai keadaan akhir setelah PATCH: ends_at > starts_at, deadline di [starts_at, ends_at), pasangan series_id/original_starts_at konsisten.
Relasi ke user/room wajib aktif dan non-deleted. Series/booking/history referensi wajib non-deleted.
Seri yang ditautkan harus milik owner booking. booking_history_id notifikasi harus berasal dari booking_id yang sama.
Constraint PostgreSQL tetap menjadi proteksi final untuk konflik jadwal, termasuk request bersamaan.

Contoh POST /bookings oleh USER:

```json
{
  "room_id": "<room_uuid>",
  "user_id": "<UUID pengguna yang login>",
  "title": "Planning",
  "starts_at": "2026-12-10T09:00:00+07:00",
  "ends_at": "2026-12-10T10:00:00+07:00",
  "check_in_deadline_at": "2026-12-10T09:10:00+07:00"
}
```

## Response dan pagination

POST sukses: 201; GET/PATCH: 200; DELETE: 204 tanpa body.
Response tunggal: `{"success":true,"data":{...}}`.
List mendukung `?page=1&limit=20`, page 1–1000000, limit 1–100, urut created_at DESC lalu id ASC:

```json
{"success":true,"data":[],"meta":{"page":1,"limit":20,"total":0}}
```

Error: `{"success":false,"error":{"code":"not_found","message":"Record not found"}}`.

| HTTP | Keadaan |
| --- | --- |
| 400 | Body/UUID/enum/field/pagination/validasi relasi tidak valid |
| 401 | Token hilang/tidak valid/expired, login gagal, akun nonaktif/deleted |
| 403 | Aksi dilarang berdasarkan role/owner pada payload |
| 404 | Record tidak ditemukan, dihapus, atau di luar scope; endpoint tidak tersedia |
| 409 | Nilai unik sudah ada, konflik slot, atau seri masih memiliki occurrence saat dihapus |
| 413 | Body melewati batas ukuran |
| 422 | Pelanggaran foreign key/check/not-null pada database |
| 429 | Pembatasan percobaan auth |
| 500 | Error internal; detail SQL/secret tidak dikirim ke client |

## Alur booking

| Method | Path | Perilaku |
| --- | --- | --- |
| GET | /rooms/availability?starts_at=...&ends_at=...&capacity=... | Ruangan aktif yang tidak konflik pada interval [start,end); capacity default 1; page/limit |
| POST | /bookings/:id/check-in | Body kosong/{}; CONFIRMED → CHECKED_IN pada [starts_at, deadline); idempotent |
| POST | /bookings/:id/cancel | JSON reason wajib 1–1000 byte; CONFIRMED/CHECKED_IN → CANCELLED; idempotent |
| POST | /booking-series/:id/cancel | JSON reason wajib; menonaktifkan seri, cancel occurrence CONFIRMED mendatang; output series_id/cancelled_count |
| GET | /bookings/:id/history | History booking dalam scope owner; page/limit, urut waktu naik |

GET /bookings mendukung starts_at/ends_at RFC3339 sebagai filter overlap, room_id UUID dan status enum tunggal. Batas waktu boleh satu sisi; bila keduanya ada ends_at > starts_at. Urutan kalender adalah starts_at ASC lalu id ASC. Semua list/availability/history memakai envelope pagination yang sama.

POST /booking-series membuat semua occurrence secara atomik. FREQ DAILY/WEEKLY/MONTHLY, tepat satu COUNT 1–100 atau UNTIL, horizon maksimum satu tahun, duration_minutes 1–1440, zona IANA, starts_at presisi detik dan termasuk occurrence pertama. Satu konflik membatalkan seluruh seri, history dan jobs notification. PATCH seri hanya mengedit title/description template, tanpa memodifikasi occurrence yang sudah dibuat; perubahan jadwal/owner/RRULE/zona/durasi/is_active ditolak 409. Gunakan edit occurrence atau cancel lalu create seri baru.

PATCH booking hanya mengedit CONFIRMED; series_id dan original_starts_at immutable. checked_in_at/cancelled_at/released_at tidak menerima nilai client. PATCH status=CANCELLED adalah alias cancel, dengan cancellation_reason opsional; tidak dapat dicampur perubahan jadwal/isi. Transisi lainnya memakai endpoint aksi; status terminal tidak dapat dibuka kembali. POST booking hanya CONFIRMED dan tidak menerima cancellation_reason. Pembuatan booking masa lalu belum dilarang; check-in tetap mematuhi waktu server.

Create/edit/check-in/cancel/delete booking menulis history dan jobs notifikasi dalam transaksi yang sama. Reminder lama yang belum selesai dibatalkan saat revisi; reminder baru 15 menit sebelum mulai (atau segera bila sudah dekat dan meeting belum mulai). Worker email/reminder/retry/auto-release/complete belum tersedia. Check-in memakai event notification BOOKING_UPDATED.

## Delete dan batas implementasi

DELETE melakukan soft delete; booking dicancel secara transaksional terlebih dahulu. Soft delete room tidak membatalkan booking yang ada. DELETE seri tetap 409 selama ada occurrence non-deleted, termasuk CANCELLED; endpoint cancel seri mempertahankan data/history.

Mutasi memakai lock PostgreSQL dan validasi ulang setelah lock; exclusion constraint tetap penjaga final konflik jadwal. Deadlock/serialization failure menghasilkan 409 concurrent_update untuk retry. Availability tidak menahan slot. ADMIN masih dapat melakukan CRUD history/notifikasi manual untuk kompatibilitas; audit belum immutable.

Lihat [aturan lengkap dan locking](booking-workflow.md), [Postman](postman.md), dan [model data](meeting-room-booking.md).
