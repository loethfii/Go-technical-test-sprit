# Dokumentasi proyek

Dokumentasi menggambarkan kode saat ini. Aturan di [AGENTS.md](../AGENTS.md) mewajibkan pembaruan dokumentasi dalam setiap perubahan.

| Dokumen | Isi |
| --- | --- |
| [Architecture](architecture.md) | Struktur folder, startup, tanggung jawab layer |
| [MCP PostgreSQL/Redis](mcp.md) | Backend env lokal/cloud, TLS, profil client, kontrak prompt ping |
| [Docker lokal](local-docker.md) | make setup, auto-migration, seed demo dan koneksi lokal |
| [Setup](setup.md) | Environment, menjalankan aplikasi, Docker, verifikasi |
| [Data](data.md) | Ent, PostgreSQL, Redis, migrasi |
| [Meeting room booking](meeting-room-booking.md) | Model data, constraint, dan batas implementasi |
| [DBML](booking-schema.dbml) | Desain tabel asli dari pengguna |
| [Workflow booking](booking-workflow.md) | Availability, recurring, state transitions, transaksi dan lock PostgreSQL |
| [API](api.md) | CRUD v1, request/response, pagination, dan matrix akses |
| [Cache auth/me](auth-me-cache.md) | Redis DB 0, key auth:email, TTL JWT dan invalidasi profil |
| [Authentication](authentication.md) | JWT, password, scope owner, bootstrap admin |
| [Postman](postman.md) | Import collection/environment dan urutan percobaan |
| [Workflow](workflow.md) | Alur pengerjaan dan pemeriksaan dokumentasi |
| [AI guide](ai-guide.md) | Instruksi lintas asisten dan batas penerapannya |
| [Changelog](CHANGELOG.md) | Riwayat perubahan dan bukti verifikasi |
| [Startup cloud](decisions/0002-cloud-startup.md) | ADR pemilihan bootstrap lokal dan independensi MCP |
| [Transaksi booking](decisions/0003-booking-transactions.md) | ADR transaksi, materialisasi recurring dan urutan locking |
| [Keputusan](decisions/README.md) | ADR dan template keputusan teknis |

Model data, CRUD keenam tabel, register/login, authorization, availability, recurring terbatas dan aksi booking transaksional sudah tersedia. Worker auto-release/complete/pengiriman belum diimplementasikan.
