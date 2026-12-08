# Ent, PostgreSQL, Redis, dan migrasi

## PostgreSQL dan Ent

Sumber koneksi: database/db.go. Driver pgx memakai default_query_exec_mode=cache_describe dan DB_SSLMODE (default require).
Global database.Client saat ini bertipe *entgo.io/ent/dialect/sql.Driver, bukan client Ent hasil generator.
Belum ada schema entity, tabel bisnis, seed, atau migrasi. Aplikasi tidak menjalankan migrasi otomatis.

Folder ent saat ini hanya berisi generate.go. Semua subfolder, schema, dan BaseMixin telah dihapus atas permintaan pengguna.

## Menambahkan entity pertama

1. Buat folder ent/schema dan tambahkan schema Ent nyata sesuai kebutuhan fitur. Belum ada BaseMixin bawaan.
2. Jalankan `make ent-gen` (butuh akses dependensi generator). Generator membutuhkan minimal satu entity.
3. Sesuaikan wiring menjadi client entity, misalnya `ent.NewClient(ent.Driver(database.Client))`, lalu inject ke repository. Impor runtime hasil generate jika schema memakai hook/interceptor yang memerlukannya.
4. Tentukan satu pemilik penutupan koneksi agar driver/client tidak ditutup dua kali.
5. Buat dan tinjau migrasi sebelum menerapkannya; perbarui dokumen ini dengan entity, relasi, constraint, dan aturan transaksi yang nyata.

## Atlas migrations

```sh
make init-atlas
make migration-generate name=initial_schema
make migration-run
```

Folder ent/migrate/migrations belum ada; buat kembali saat menyiapkan migrasi pertama.
init-atlas mengunduh CLI Linux amd64 ke bin/. migration-generate memakai dev database Docker PostgreSQL 15.
migration-create dapat membuat berkas migrasi kosong: `make migration-create name=nama_perubahan`.
migration-run memakai DB_URL dari Makefile atau override yang diberikan. .env dimuat oleh Makefile jika tersedia.
Gunakan database baru untuk proyek baru. Menghapus berkas migrasi lama tidak menghapus tabel pada database yang sudah ada.

## Redis

Sumber koneksi: database/redis.go. Mendukung username/password, indeks database, dan TLS.
Client global dibuat saat startup; kegagalan ping hanya memberi peringatan.
Belum ada key, TTL, cache invalidation, session, queue, atau logika bisnis yang memakai Redis.
Saat menambah pemakaian, dokumentasikan format key, pemilik data, TTL, invalidasi, serta perilaku ketika Redis gagal.
