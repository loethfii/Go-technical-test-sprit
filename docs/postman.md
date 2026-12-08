# Menggunakan Postman

Import kedua file berikut melalui menu Import Postman:

- [Collection API v1](../postman/meeting-room-booking.postman_collection.json)
- [Environment lokal](../postman/local.postman_environment.json)

Pilih environment Meeting Room Booking - Local. base_url default http://localhost:3000; prefix /api/v1 sudah ada pada request, jadi jangan tambahkan ke base_url.
Tidak ada password database, JWT nyata, atau kredensial pengguna proyek di file import.
Password contoh USER hanya untuk akun uji baru. Isi admin_email/admin_password sendiri pada environment lokal setelah membuat admin.

## Persiapan

1. Pastikan migrasi sudah diterapkan (`make migration-status`).
2. Isi JWT_SECRET pada .env dengan nilai acak minimal 32 byte. Saat implementasi ini, secret acak sudah ditambahkan ke .env lokal jika key tersebut belum ada; nilai lama tidak ditimpa.
3. Isi ADMIN_NAME/ADMIN_EMAIL/ADMIN_PASSWORD di .env (password 8–72 byte), lalu jalankan `make create-admin` satu kali.
   Perintah ini membuat akun baru ber-role ADMIN; tidak mempromosikan email yang sudah terdaftar dan tidak mencetak password/token.
4. Jalankan `make run`.
5. Isi admin_email/admin_password Postman sesuai akun yang baru dibuat. .env tidak perlu dikirim atau diimpor ke Postman.

## Urutan request

1. Folder Authentication: Register USER menghasilkan email uji unik dan menyimpan user_token/user_id; Login USER dan Login ADMIN menyimpan token masing-masing; Current user menguji token USER.
2. Users menggunakan ADMIN untuk mencoba CRUD akun tambahan.
3. Rooms menggunakan ADMIN untuk mutasi; USER juga boleh membaca daftar/detail.
4. Booking Series dan Bookings menggunakan USER, dengan room_id/user_id dari request sebelumnya.
5. Booking Histories dan Notifications menggunakan ADMIN untuk mutasi. Pengujian get/list milik USER juga dapat dicoba dengan mengganti auth menjadi user_token.
6. Folder Cleanup opsional, dijalankan terakhir dalam urutan dependensi terbalik. Ini melakukan soft delete pada data uji; tidak menghapus akun register utama atau admin.

Collection memiliki 34 request termasuk 6 DELETE pada folder Cleanup, tes status/envelope, dan pemeriksaan tidak adanya password_hash.
Script prerequest membuat waktu contoh RFC3339 dan nilai unik untuk email, room code, serta notification deduplication key.
Request create menyimpan UUID agar request berikutnya tidak perlu diisi manual. PATCH contoh description=null menunjukkan pengosongan field nullable.
Untuk occurrence yang ditautkan ke seri, isi series_id dan original_starts_at bersamaan; membuat seri belum otomatis membuat booking.

Import JSON dan sintaks script diverifikasi secara lokal; collection belum dijalankan menggunakan aplikasi Postman/Newman.
Perilaku API diuji terpisah melalui integration test Fiber + PostgreSQL sementara.
