# Panduan lintas AI

## Satu sumber utama

[AGENTS.md](../AGENTS.md) adalah aturan utama proyek. Baca indeks docs dan dokumen topik sebelum mengedit.
AI memakai berkas ini sebagai konteks sesi, bukan mempelajari proyek secara permanen di bobot model.

| Asisten | Pintu masuk |
| --- | --- |
| Codex / agen yang mendukung AGENTS.md | AGENTS.md di root |
| Claude Code | CLAUDE.md dengan import @AGENTS.md |
| GitHub Copilot | .github/copilot-instructions.md yang mengarahkan ke aturan utama |
| Antigravity | AGENTS.md di root; .agent/rules/project.md sebagai adapter always_on kompatibilitas |

Claude memakai import agar isi aturan dimuat, bukan hanya tautan yang perlu diputuskan untuk dibaca.
Antigravity saat ini mendukung AGENTS.md serta direktori rules .agents; direktori legacy .agent juga didukung.
Rule always_on tetap memakai adapter legacy .agent/rules untuk kompatibilitas; profil koneksi MCP Antigravity disediakan terpisah di .agents/mcp_config.json. AGENTS.md di root tetap sumber utama.
Jika memindahkan adapter ke .agents/rules nanti, hapus adapter legacy supaya tidak memuat dua salinan.

## Memastikan konteks terbaca

Buka root proyek di tool yang dipakai. Pada sesi baru, minta AI menyebut stack, keadaan endpoint,
dan kewajiban dokumentasi dari AGENTS.md, lalu periksa jawabannya.
Di Claude Code, periksa daftar context/memory untuk memastikan import tersedia.
Di Copilot, periksa references dan pengaturan custom instructions pada fitur/editor yang dipakai.
Di Antigravity, periksa rule proyek aktif dengan trigger always_on.
Dukungan berbeda menurut versi/fitur dan pengaturan organisasi; konfigurasi di repository belum diuji pada ketiga aplikasi secara langsung.

## Menjaga pengetahuan tetap berguna

Aturan bersama kini mencatat model data, CRUD v1, JWT/authorization, BaseMixin, serta availability, recurring terbatas dan aksi booking transaksional dengan urutan lock PostgreSQL. AGENTS.md dan adapter mengarahkan perubahan booking melalui workflow transaksi; worker masih tertunda. API/MCP mengikuti key utama APP_PORT/DB_*/REDIS_* tanpa LOCAL_*; make up menjalankan migrasi/seed pada database Compose lokal menggunakan kredensial/port DB_* utama hanya jika DB_HOST=postgres; target lain melewati bootstrap, dan MCP tidak bergantung pada seed/migrate; fixture memakai UUID tetap dan insert-only, tanpa memakai DB_HOST remote. Adapter Copilot/Antigravity diselaraskan; Claude tetap mengimpor AGENTS.md.

Perintah startup pada AGENTS.md dan adapter Copilot/Antigravity memakai `make up`, sesuai target Makefile. Claude mengikuti perubahan melalui import AGENTS.md. Catatan verifikasi terdahulu tetap menyebut nama perintah yang dijalankan saat itu.

Setiap perubahan wajib menyelaraskan dokumen topik dan changelog. AI juga perlu mengoreksi dokumentasi usang yang ditemukan.
Simpan keputusan penting sebagai ADR dan catat keterbatasan yang nyata, bukan tebakan atau seluruh percakapan.
Pemeriksaan diff menuntut keberadaan pembaruan docs; review tetap menentukan apakah isinya benar.
Lihat [workflow](workflow.md) untuk cara mengaktifkan enforcement pada pull request.

## Rujukan resmi

- [Claude Code memory dan import](https://code.claude.com/docs/en/memory)
- [GitHub Copilot repository instructions](https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/add-custom-instructions/add-repository-instructions)
- [Antigravity rules](https://antigravity.google/docs/rules/)

## Koneksi MCP dan prompt ping

make up menyalakan MCP lokal serta membuat profil client dan mendaftarkan Codex bila CLI tersedia. Lihat [panduan MCP](mcp.md) untuk batas konfigurasi dan reload sesi.
AGENTS.md menetapkan prompt persis ping/ping! dijawab hanya dengan dua baris status PostgreSQL dan Redis, berdasarkan tools local_postgres/local_redis yang tersedia di sesi. Backend mengikuti DB_*/REDIS_* service MCP; nama local_* hanya nama endpoint client dan bukan bukti database lokal. AGENTS.md serta adapter Copilot/Antigravity diselaraskan untuk koneksi env/cloud ini. Tools belum dimuat berarti gagal; jangan menyimpulkan berhasil dari terminal atau server MCP lain sebagai pengganti kedua tool proyek.
Konfigurasi server aktif tidak sama dengan knowledge model permanen. Pakai MCP untuk inspeksi schema/data, serta kode/docs untuk aturan bisnis.
