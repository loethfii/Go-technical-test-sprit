# Catatan perubahan

## Unreleased

### 2026-12-08 — Membersihkan folder Ent

- Menghapus seluruh isi dan subfolder ent selain generate.go sesuai permintaan pengguna; generate.go dipertahankan tanpa perubahan.
- Memperbarui dokumentasi data dan arsitektur: folder schema dan migrasi dibuat kembali saat diperlukan, tanpa BaseMixin bawaan.
- Verifikasi: isi folder ent hanya generate.go; make docs-check dan go test ./... lulus. Generator tidak dijalankan karena belum ada schema entity.

### 2026-12-08 — Panduan AI dan dokumentasi kerangka

- Menambahkan AGENTS.md sebagai panduan utama, adapter Claude/Copilot/Antigravity, serta indeks dan dokumentasi arsitektur, setup, data, API, workflow, dan ADR.
- Mewajibkan pembaruan dokumentasi topik dan changelog pada setiap perubahan supaya sesi AI berikutnya memperoleh konteks yang sesuai kode.
- Menambahkan pemeriksaan tautan lokal, pemeriksaan cakupan dokumentasi terhadap diff Git, target Makefile, dan workflow pull request GitHub.
- Dokumentasi ditulis berdasarkan kode kerangka saat ini; tidak menambah fitur bisnis atau mengubah koneksi layanan.
- Verifikasi: `make docs-check` dan `go test ./...` lulus (paket Go belum memiliki test). Pemeriksaan diff lulus 7 skenario pada repository Git sementara: tanpa perubahan, kode tanpa docs, changelog tanpa dokumen topik, kode dengan dokumentasi lengkap, tautan rusak, changelog dihapus, dan source untracked tanpa docs.
- Batasan: pemuatan instruksi pada aplikasi Claude/Copilot/Antigravity dan workflow GitHub belum diuji langsung. Workspace belum memiliki Git valid; pemeriksaan diff diuji memakai repository sementara. Required status check perlu diaktifkan maintainer di GitHub.
