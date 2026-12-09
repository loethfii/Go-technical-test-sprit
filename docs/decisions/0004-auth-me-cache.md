# 0004 — Cache response auth/me dengan PostgreSQL sebagai otoritas akun

Status: accepted.

## Konteks

User meminta cache auth/me di Redis DB 0 berdasarkan email, expired bersama session dan dihapus saat profil diedit. Middleware sebelumnya selalu memuat akun aktif dari database agar perubahan role/status langsung berlaku. Invalidasi SQL/Redis tidak dapat commit secara atomik.

## Keputusan

Cache hanya menyimpan JSON response user yang aman, memakai auth:<email>, expiry absolut JWT dan client Redis DB 0 terpisah. JWT/status/role tetap divalidasi terhadap PostgreSQL. Cache hit harus cocok dengan snapshot akun terkini; Redis bukan sumber authorization. PATCH/DELETE user melakukan invalidasi setelah commit; perubahan email dikunci FOR UPDATE agar alamat lama/baru akurat saat request bersamaan.

## Alternatif dan trade-off

Mengautentikasi hanya dari cache dapat mengembalikan akun/role lama bila DEL gagal, user diubah lewat SQL, atau request lama mengisi cache setelah invalidasi. Pembacaan PostgreSQL dipertahankan untuk konsistensi, sehingga cache ini tidak mengurangi query autentikasi. Cache per token tidak dipilih karena key yang diminta berbasis email; TTL key bersama tidak diperpanjang oleh hit/token lebih panjang. Memaksa mutasi SQL gagal saat Redis mati juga tidak dipilih: database tetap otoritas dan cache bisa dipulihkan pada request berikutnya.

## Batasan

Belum ada logout/revocation. Satu user dapat memiliki beberapa JWT; key profil bukan session registry. Physical key lama dapat tertinggal sampai TTL jika late fill terjadi sesudah invalidasi, tetapi tidak dipakai untuk mengembalikan profil/role usang. Redis unavailable membuat cache dilewati; tidak ada janji operasi SQL+DEL atomic lintas sistem.

Lihat [kontrak cache](../auth-me-cache.md), [service](../../services/auth_me.go), [repository cache](../../repositories/auth_me_cache.go), dan [invalidasi user](../../repositories/cached_user_repository.go).
