# 0001 — Fondasi CRUD dengan JWT dan scope owner

Status: accepted untuk fase CRUD sesuai permintaan pengguna.

## Konteks

PDF meminta USER hanya mengelola booking sendiri dan ADMIN mengelola semuanya. Pengguna meminta CRUD enam tabel serta register/login dahulu, sementara logika kompleks ditunda.

## Keputusan

- Repository tetap dipakai. Implementasi memakai callback Ent bertipe konkret per entity, service/handler CRUD bersama untuk pagination/response/policy, dan DTO bertipe yang menolak field asing.
- JWT memakai HS256 dan role/status akun dibaca ulang dari PostgreSQL pada setiap request; tanpa ketergantungan Redis untuk login.
- Filter ownership ada pada SELECT dan UPDATE/DELETE SQL. USER tidak bisa mengubah role/is_active/owner.
- Delete adalah soft delete; booking sekaligus CANCELLED supaya constraint jadwal tidak mempertahankan reservasi tersembunyi.
- Hash password diberi anotasi Sensitive pada schema Ent; perubahan ini hanya mengubah serialisasi/codegen, tanpa DDL baru.
- History CRUD mutasi hanya ADMIN sebagai pengecualian sementara terhadap desain append-only, demi memenuhi CRUD seluruh tabel yang diminta. Dokumen tidak mengklaim audit immutable sudah tersedia.
- Bootstrap admin adalah CLI eksplisit, bukan first-user-becomes-admin atau role pada public register.

## Alternatif dan trade-off

Service langsung memakai Ent mengurangi lapisan, tetapi repository dipertahankan mengikuti keputusan pengguna dan untuk memusatkan query owner.
Role dalam token mengurangi query DB, tetapi dapat mempertahankan akses setelah role dicabut. Pembacaan DB dipilih untuk konsistensi akses.
Hard delete menyederhanakan jumlah data tersimpan, tetapi mengganggu relasi audit; soft delete dipilih dan nilai unik tetap dicadangkan.
Generic service mengurangi pengulangan, sedangkan repository tetap statis/typed agar query Ent dapat diperiksa compiler. Bukan ORM kedua dan tidak memakai reflection untuk membangun query.

## Pekerjaan berikutnya

Transaksi booking/history/notifikasi, ekspansi RRULE terbatas, aksi check-in/cancel dan availability kini tersedia; lihat [ADR 0003](0003-booking-transactions.md). History append-only dan worker auto-release/complete/pengiriman/retry masih tertunda.
API CRUD dan collection adalah fondasi, bukan seluruh deliverable technical test.

Lihat [API](../api.md), [auth](../authentication.md), dan [model booking](../meeting-room-booking.md).
