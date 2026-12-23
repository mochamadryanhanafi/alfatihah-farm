# CHANGES-MOBILE-DOCS.md — perubahan pada folder dokumen mobile

Aturan: **hal baru tidak dicampur ke `docs/spec/` (spesifikasi aplikasi Android)**. Folder baru berdiri sendiri di root repo:

| Folder | Isi |
|---|---|
| `afms-api/` | backend Go (kontrak 300 endpoint: 199 untuk Android + 101 untuk web/admin) |
| `afms-web/` | frontend web SvelteKit + `DESIGN.md` web |
| `dummy-data/` | data contoh respons API untuk `FakeRepository` Android |

Perubahan yang **terpaksa** dilakukan pada dokumen mobile (semuanya hanya penunjuk, tidak mengubah desain atau aturan layar):

| Berkas | Perubahan |
|---|---|
| `AGENTS.md` (root) §2 aturan 2 | Kalimat: data contoh ada di `dummy-data/` dan DTO mengikuti `afms-api/docs/endpoints/` |
| `docs/spec/README.md` | Satu baris peta `../dummy-data/`; kalimat "Kontrak API masih draf" menyebut `afms-api/` |
| `docs/spec/ARCHITECTURE.md` §9 | Satu kalimat penunjuk ke `../../dummy-data/` |

Catatan web (peran yang bisa dibuat, tautan "Kelola di Web", ketidakpastian path URL) **tidak** ditulis di dokumen mobile; ada di `afms-web/docs/`.

Sebelum perubahan ini, salinan asli paket desain ada di `_arsip/`.

**2 Des 2026:** dokumen mobile (`docs/spec/`, `dummy-data/`) **tidak diubah**. Hasil pemeriksaan kecocokan API nyata ↔ data contoh mobile, selisih, dan keputusan terbuka ada di `afms-api/docs/MOBILE-ALIGNMENT.md`.

**2 Des 2026 (peta layar ↔ endpoint):** `afms-api/docs/MOBILE-API-MAP.md` dibuat otomatis dari `routes_gen.go` + tabel §7 `NAVIGATION.md` untuk agen di Android Studio. `docs/spec/` tidak diubah.

**23 Des 2026 (perubahan API diteruskan ke Android):** folder baru `afms-api/docs/perubahan-android/` berisi satu catatan per perubahan API. `./afms.sh android` menyalin kontrak dan catatan itu ke `paket-android/` dan ke proyek Android. `AGENTS.md` (root dan proyek Android) bertambah §1 butir 7 dan §2 aturan 18. `docs/spec/` tidak diubah.
