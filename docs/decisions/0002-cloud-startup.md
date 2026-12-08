# 0002 — Startup cloud tidak bergantung bootstrap lokal

Status: accepted.

## Konteks

API/MCP memakai DB_*/REDIS_* utama. Dependency MCP ke seed menahan startup cloud ketika migration lokal gagal dengan kredensial yang berbeda dari volume PostgreSQL yang sudah ada.

## Keputusan

Server MCP tidak bergantung pada seed/migrate atau Redis lokal. make setup membaca konfigurasi efektif Compose; hanya DB_HOST=postgres yang memicu migration/seed lokal. REDIS_HOST=redis menyalakan Redis lokal. API/MCP selanjutnya dijalankan dengan --no-deps. Nama host lain, termasuk localhost, dianggap target yang dikelola terpisah. Tidak menambah key env LOCAL_*.

## Alternatif

Menghapus volume lokal berisiko menghilangkan data. Meneruskan DB_HOST cloud ke bootstrap akan menjalankan migration/seed pada target yang belum diotorisasi. Keduanya tidak dipilih.

## Konsekuensi dan batasan

Database cloud harus disiapkan secara eksplisit; startup tidak mengubah schema/data cloud. Volume dan credential lokal dipertahankan. docker compose up semua service masih mencakup bootstrap lokal; make setup adalah jalur pemilihan otomatis. Tes startup dan Compose memverifikasi pemilihan dependency; diagnostik server dan tool sesi AI tetap dibedakan.

Lihat [arsitektur](../architecture.md), [Docker](../local-docker.md), [MCP](../mcp.md), dan [setup_stack.py](../../scripts/setup_stack.py).
