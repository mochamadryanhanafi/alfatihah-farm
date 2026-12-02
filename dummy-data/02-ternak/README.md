# Dummy data 02 — Ternak

Berkas JSON ini adalah **badan respons HTTP persis** (amplop `{"data":…}`, `{"data":[…],"page":{…},"summary":{…}}`, atau galat `{"error":{…}}`) untuk setiap endpoint di `afms-api/docs/endpoints/02-ternak.md`. Dipakai `FakeRepository` Android sebelum API sungguhan. Semua data **fiktif**. Nama berkas = `<resource>.<op>[.<varian>].json`; kode HTTP ada di kolom *HTTP* (tidak ada di badan).

- Jumlah berkas JSON: **187**.
- "Hari ini" dalam data = **13 Nov 2026** (mengikuti copy prototipe `Hari ini, 13 Nov 2026`); zona `+07:00`. Periode `this_month` = November 2026.
- Uang = int64 rupiah; bobot = int64 gram; field uang **dihilangkan** (bukan null/0) untuk peran tanpa izin.
- `next_cursor` berisi base64 `{"o":offset}` (opak bagi klien); `page.total` mengikuti seluruh saringan.
- Varian peran: tanpa akhiran = `farm-manager` (atau semua peran bila bentuk sama); `.super-admin`, `.abk`, `.finance` hanya bila bentuk responsnya berbeda.

## Berkas ↔ endpoint ↔ layar ↔ varian

### Master Data Ternak (AFMS-101–103)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `livestock.list.json` | 200 | `GET /v1/livestock` | AFMS-101 | Chip Aktif (status=active), halaman 1 dari 3; tanpa field uang untuk semua peran |
| `livestock.list.page2.json` | 200 | `GET /v1/livestock?cursor=…` | AFMS-101 | Halaman 2 (paging) |
| `livestock.list.page3.json` | 200 | `GET /v1/livestock?cursor=…` | AFMS-101 | Halaman terakhir (has_more=false) |
| `livestock.list.semua.json` | 200 | `GET /v1/livestock` | AFMS-101 | Chip Semua (tanpa status); summary tetap populasi aktif |
| `livestock.list.semua.page4.json` | 200 | `GET /v1/livestock?cursor=…` | AFMS-101 | Chip Semua, halaman terakhir (memuat ternak mati/terjual/dipotong/keluar) |
| `livestock.list.filter-kondisi.json` | 200 | `GET /v1/livestock?condition=sick&status=active` | AFMS-101 (sheet Filter) | Terisi dengan saringan Kondisi = Sakit |
| `livestock.list.filter-karantina.json` | 200 | `GET /v1/livestock?is_quarantined=true&status=active` | AFMS-101 (sheet Filter) | Saringan Dikarantina = Ya |
| `livestock.list.kosong-saringan.json` | 200 | `GET /v1/livestock?q=ZZZ` | AFMS-101 | Kosong karena saringan/pencarian (“Ternak tidak ditemukan”); summary tetap populasi farm |
| `livestock.list.kosong.json` | 200 | `GET /v1/livestock` | AFMS-101 | Kosong karena belum ada data (farm baru, tanpa saringan) |
| `livestock.list.error-bad-request.json` | 400 | `GET /v1/livestock?pen_id=…&block_id=…` | AFMS-101 | block_id bukan milik pen_id |
| `livestock.list.error-forbidden.json` | 403 | `GET /v1/livestock` | AFMS-101 | 403 forbidden (tanpa livestock.view) |
| `livestock.resolve.json` | 200 | `GET /v1/livestock/resolve?eartag=DMB-0142` | AFMS-107, 110, 118 | Kartu ternak ditemukan (aktif) |
| `livestock.resolve.karantina.json` | 200 | `GET /v1/livestock/resolve?eartag=DMB-0113` | AFMS-110 | Ternak berada di blok karantina |
| `livestock.resolve.sudah-keluar.json` | 200 | `GET /v1/livestock/resolve?eartag=DMB-0157` | AFMS-107, 110, 118 | Ternak sudah keluar tetap dikembalikan; aplikasi membaca status (→ “Ternak sudah keluar dari farm.”) |
| `livestock.resolve.tidak-ditemukan.json` | 404 | `GET /v1/livestock/resolve?eartag=DMB-9999` | AFMS-107, 110, 118 | 404 dipetakan ke galat field eartag (Q-15), bukan layar Data tidak ditemukan |
| `livestock.resolve.error-bad-request.json` | 400 | `GET /v1/livestock/resolve?eartag=` | AFMS-107, 110, 118 | Parameter eartag kosong |
| `livestock.get.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | Peran super-admin: field uang + 5 aksi |
| `livestock.get.farm-manager.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | farm-manager: tanpa field uang (dihilangkan), 5 aksi |
| `livestock.get.abk.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | abk: tanpa field uang; tanpa aksi edit |
| `livestock.get.finance.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | finance: field uang ada; allowed_actions kosong (hanya livestock.view) |
| `livestock.get.karantina.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | Ternak sakit & dikarantina (active_quarantine_id terisi) |
| `livestock.get.baru-masuk.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | Ternak baru masuk di blok karantina, belum ditimbang rutin (adg null) |
| `livestock.get.keluar.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | Ternak sudah keluar (mati): objek exit terisi, allowed_actions kosong |
| `livestock.get.keluar-terjual.json` | 200 | `GET /v1/livestock/{id}` | AFMS-102 | Ternak sudah keluar (terjual) untuk super-admin: field uang tetap ada, aksi kosong |
| `livestock.get.error-not-found.json` | 404 | `GET /v1/livestock/{id}` | AFMS-102, 103 | 404 → layar Data tidak ditemukan |
| `livestock.update.json` | 200 | `PATCH /v1/livestock/{id}` | AFMS-103 | Berhasil (version naik; farm-manager boleh menulis harga beli tetapi nilainya tidak dikembalikan — Q-03). Toast “Data ternak diperbarui.” |
| `livestock.update.super-admin.json` | 200 | `PATCH /v1/livestock/{id}` | AFMS-103 | Berhasil untuk super-admin (harga beli diubah → nilai ikut dikembalikan) |
| `livestock.update.error-validation.json` | 422 | `PATCH /v1/livestock/{id}` | AFMS-103 | Galat validasi per field |
| `livestock.update.error-duplicate.json` | 409 | `PATCH /v1/livestock/{id}` | AFMS-103 | Eartag dipakai ternak lain (Ubah-Ternak-Salah) |
| `livestock.update.error-stale-version.json` | 409 | `PATCH /v1/livestock/{id}` | AFMS-103 | version tidak cocok → banner + muat ulang |
| `livestock.update.error-state-conflict.json` | 409 | `PATCH /v1/livestock/{id}` | AFMS-103 | Ternak status ≠ active |
| `livestock.update.error-bad-request.json` | 400 | `PATCH /v1/livestock/{id}` | AFMS-103 | Field pen_id/block_id/status/condition/initial_weight_g dikirim |
| `livestock.update.error-period-closed.json` | 422 | `PATCH /v1/livestock/{id}` | AFMS-103 | Perubahan harga beli/tanggal masuk menyentuh periode tertutup |
| `livestock.update.error-forbidden.json` | 403 | `PATCH /v1/livestock/{id}` | AFMS-103 | 403 (abk/finance tanpa livestock.manage) |
| `livestock.weighings.json` | 200 | `GET /v1/livestock/{id}/weighings` | AFMS-102 (tab Bobot) | Riwayat bobot (superseded disembunyikan; pengganti berlencana Dikoreksi); allowed_actions=[correct] |
| `livestock.weighings.include-superseded.json` | 200 | `GET /v1/livestock/{id}/weighings?include_superseded=true` | AFMS-102 (tab Bobot) | Menyertakan catatan lama yang sudah dikoreksi (superseded, tanpa aksi) |
| `livestock.weighings.finance.json` | 200 | `GET /v1/livestock/{id}/weighings` | AFMS-102 (tab Bobot) | Peran finance (hanya livestock.view): allowed_actions kosong |
| `livestock.weighings.hanya-awal.json` | 200 | `GET /v1/livestock/{id}/weighings` | AFMS-102 (tab Bobot) | Ternak baru: hanya bobot awal (previous/delta null, adg null) |
| `livestock.health-records.json` | 200 | `GET /v1/livestock/{id}/health-records` | AFMS-102 (tab Kesehatan) | Riwayat penanganan; belum pernah dikarantina → quarantine_episode_count 0 |
| `livestock.health-records.pernah-karantina.json` | 200 | `GET /v1/livestock/{id}/health-records` | AFMS-102 (tab Kesehatan) | Pernah dikarantina (episode ≥ 1 → app memuat GET /v1/quarantines?livestock_id=) |
| `livestock.health-records.kosong.json` | 200 | `GET /v1/livestock/{id}/health-records` | AFMS-102 (tab Kesehatan) | Belum ada catatan kesehatan |
| `livestock.movements.json` | 200 | `GET /v1/livestock/{id}/movements` | AFMS-102 (tab Mutasi) | Riwayat mutasi (terbaru di atas): masuk + mutasi masuk |
| `livestock.movements.karantina.json` | 200 | `GET /v1/livestock/{id}/movements` | AFMS-102 (tab Mutasi) | Ternak yang pernah masuk & keluar blok karantina (transfer_in / transfer_out) |
| `livestock.documents.json` | 200 | `GET /v1/livestock/{id}/documents` | AFMS-102 (tab Dokumen) | Dokumen ternak (hanya-baca di mobile) |
| `livestock.documents.kosong.json` | 200 | `GET /v1/livestock/{id}/documents` | AFMS-102 (tab Dokumen) | Kosong → “Belum ada dokumen” |

### Ternak Masuk (AFMS-104–105)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `livestock-intakes.list.json` | 200 | `GET /v1/livestock-intakes` | AFMS-104 | Chip Bulan Ini (bawaan); daftar dikelompokkan per tanggal oleh app dari entry_date; tanpa field uang |
| `livestock-intakes.list.filter-asal.json` | 200 | `GET /v1/livestock-intakes?origin=purchase` | AFMS-104 (sheet Filter ⚠) | Saringan Asal = Pembelian; summary mengikuti saringan Filter |
| `livestock-intakes.list.kosong.json` | 200 | `GET /v1/livestock-intakes?period=today` | AFMS-104 | Kosong karena belum ada data pada periode (Hari Ini): “Belum ada ternak masuk pada periode ini” |
| `livestock-intakes.list.kosong-saringan.json` | 200 | `GET /v1/livestock-intakes?q=ZZZ` | AFMS-104 | Kosong karena pencarian eartag; summary tidak mengikuti q |
| `livestock-intakes.list.error-bad-request.json` | 400 | `GET /v1/livestock-intakes?period=custom` | AFMS-104 | period=custom tanpa from/to |
| `livestock-intakes.create.json` | 201 | `POST /v1/livestock-intakes` | AFMS-105 | Berhasil → dialog “Ternak DMB-0174 tersimpan”; blok biasa (quarantine_id null). Tanpa field uang walau harga beli dikirim |
| `livestock-intakes.create.karantina.json` | 201 | `POST /v1/livestock-intakes` | AFMS-105 | Berhasil ke blok karantina K3-B2 → episode karantina otomatis (quarantine_id terisi) |
| `livestock-intakes.create.lahir-di-farm.json` | 201 | `POST /v1/livestock-intakes` | AFMS-105 | Asal Lahir di Farm (source_name = eartag induk) |
| `livestock-intakes.create.error-validation.json` | 422 | `POST /v1/livestock-intakes` | AFMS-105 | Catat-Ternak-Masuk-Salah: eartag kembar + wajib kosong (semua galat sekaligus) |
| `livestock-intakes.create.error-duplicate.json` | 409 | `POST /v1/livestock-intakes` | AFMS-105 | Hanya eartag kembar |
| `livestock-intakes.create.error-out-of-range.json` | 422 | `POST /v1/livestock-intakes` | AFMS-105 | Bobot awal > 250 kg |
| `livestock-intakes.create.error-blok-penuh.json` | 422 | `POST /v1/livestock-intakes` | AFMS-105 | Blok penuh |
| `livestock-intakes.create.error-period-closed.json` | 422 | `POST /v1/livestock-intakes` | AFMS-105 | Tanggal masuk di periode tertutup dan ada harga beli |
| `livestock-intakes.create.error-forbidden.json` | 403 | `POST /v1/livestock-intakes` | AFMS-105 | abk/finance tanpa livestock.manage |

### Penimbangan (AFMS-106–108)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `weighings.list.json` | 200 | `GET /v1/weighings?date=2026-11-13` | AFMS-106 (tab Hasil Timbang) | Hari ini (13 Nov 2026): 12 hasil timbang, 1 berlencana “Tidak wajar” (DMB-0098); allowed_actions=[correct] |
| `weighings.list.kosong.json` | 200 | `GET /v1/weighings?date=2026-11-12` | AFMS-106 | Kosong karena belum ada data pada tanggal itu: “Belum ada penimbangan hari ini” |
| `weighings.list.kosong-saringan.json` | 200 | `GET /v1/weighings?date=2026-11-13&q=ZZZ` | AFMS-106 | Kosong karena pencarian eartag; summary tidak mengikuti q |
| `weighings.list.error-bad-request.json` | 400 | `GET /v1/weighings?date=2026-11-14` | AFMS-106 | date > hari ini |
| `weighings.overdue.json` | 200 | `GET /v1/weighings/overdue` | AFMS-106 (tab Belum Ditimbang) | 15 ternak: 3 belum pernah ditimbang (urut pertama) + 12 melewati jadwal (selang 14 hari, Q-06); tanpa summary |
| `weighings.overdue.kosong.json` | 200 | `GET /v1/weighings/overdue` | AFMS-106 (tab Belum Ditimbang) | Semua ternak sudah ditimbang (kosong) |
| `weighings.overdue.kosong-saringan.json` | 200 | `GET /v1/weighings/overdue?q=ZZZ` | AFMS-106 (tab Belum Ditimbang) | Kosong karena pencarian |
| `weighings.create.json` | 201 | `POST /v1/weighings` | AFMS-107 | Berhasil (toast “Bobot tersimpan.” + “DMB-0100 · 33,1 kg”) |
| `weighings.create.peringatan.json` | 201 | `POST /v1/weighings` | AFMS-107 | Tersimpan dengan peringatan weight_unusual (\|Δ\| > 30%) → toast kuning, hasil berlencana Tidak wajar |
| `weighings.create.error-not-found.json` | 422 | `POST /v1/weighings` | AFMS-107 | Input-Timbang-Tidak-Ditemukan |
| `weighings.create.error-validation.json` | 422 | `POST /v1/weighings` | AFMS-107 | Bobot kosong / ≤ 0 |
| `weighings.create.error-sudah-keluar.json` | 422 | `POST /v1/weighings` | AFMS-107 | Ternak sudah keluar |
| `weighings.create.error-tanggal.json` | 422 | `POST /v1/weighings` | AFMS-107 | Tanggal sebelum tanggal masuk |
| `weighings.create.error-out-of-range.json` | 422 | `POST /v1/weighings` | AFMS-107 | Input-Timbang-Ditolak: bobot > 250 kg, TIDAK tersimpan |
| `weighings.create.error-forbidden.json` | 403 | `POST /v1/weighings` | AFMS-107 | 403 (tanpa weighing.manage) |
| `weighings.correct.json` | 201 | `POST /v1/weighings/{id}/correct` | AFMS-108 | Berhasil: catatan pengganti (replaces_id = catatan timbang DMB-0142 13 Nov di weighings.list) |
| `weighings.correct.error-validation.json` | 422 | `POST /v1/weighings/{id}/correct` | AFMS-108 | Koreksi-Timbang-Salah |
| `weighings.correct.error-sama.json` | 422 | `POST /v1/weighings/{id}/correct` | AFMS-108 | Bobot baru = bobot tercatat |
| `weighings.correct.error-out-of-range.json` | 422 | `POST /v1/weighings/{id}/correct` | AFMS-108 | Bobot baru > 250 kg |
| `weighings.correct.error-conflict.json` | 409 | `POST /v1/weighings/{id}/correct` | AFMS-108 | Catatan sudah superseded / ternak sudah keluar |
| `weighings.correct.error-not-found.json` | 404 | `POST /v1/weighings/{id}/correct` | AFMS-108 | 404 |

### Kesehatan & Treatment (AFMS-109–111)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `health-records.list.json` | 200 | `GET /v1/health-records` | AFMS-109 | Bulan Ini, halaman 1 dari 2 (Menampilkan 20 dari 31) |
| `health-records.list.page2.json` | 200 | `GET /v1/health-records?cursor=…` | AFMS-109 | Halaman terakhir |
| `health-records.list.semua.json` | 200 | `GET /v1/health-records?period=all` | AFMS-109 | Chip Semua (termasuk Oktober) |
| `health-records.list.kosong.json` | 200 | `GET /v1/health-records?period=custom&from=2026-08-01&to=2026-08-31` | AFMS-109 | Kosong karena belum ada data pada periode: “Belum ada penanganan pada periode ini” |
| `health-records.list.kosong-saringan.json` | 200 | `GET /v1/health-records?q=ZZZ` | AFMS-109 | Kosong karena pencarian eartag |
| `health-records.list.error-forbidden.json` | 403 | `GET /v1/health-records` | AFMS-109 | finance (tanpa health.view) |
| `health-records.get.json` | 200 | `GET /v1/health-records/{id}` | AFMS-111 | Detail (karantina berjalan): Tandai Sembuh tersedia (allowed_actions=[mark_recovered]) |
| `health-records.get.sembuh.json` | 200 | `GET /v1/health-records/{id}` | AFMS-111 | Sudah ditandai sembuh (banner hijau); tanpa aksi |
| `health-records.get.clearance.json` | 200 | `GET /v1/health-records/{id}` | AFMS-111 | Health Clearance (tanpa keluhan, status_after=active) → tanpa Tandai Sembuh |
| `health-records.get.ternak-keluar.json` | 200 | `GET /v1/health-records/{id}` | AFMS-111 | Ternak sudah keluar (mati) → allowed_actions kosong |
| `health-records.get.error-not-found.json` | 404 | `GET /v1/health-records/{id}` | AFMS-111 | 404 |
| `health-records.create.json` | 201 | `POST /v1/health-records` | AFMS-110 | Dua ternak → karantina: mutasi otomatis dibuat (transfer terisi); toast “Catatan kesehatan tersimpan.” |
| `health-records.create.aktif.json` | 201 | `POST /v1/health-records` | AFMS-110 | Status Aktif, satu ternak: tanpa karantina & tanpa mutasi (transfer null) |
| `health-records.create.error-validation.json` | 422 | `POST /v1/health-records` | AFMS-110 | Catat-Kesehatan-Salah |
| `health-records.create.error-reference-not-found.json` | 422 | `POST /v1/health-records` | AFMS-110 | Eartag ke-2 tidak dikenal |
| `health-records.create.error-sudah-keluar.json` | 422 | `POST /v1/health-records` | AFMS-110 | Ternak sudah keluar |
| `health-records.create.error-bukan-karantina.json` | 422 | `POST /v1/health-records` | AFMS-110 | Blok terpilih bukan blok karantina |
| `health-records.create.error-blok-tidak-cukup.json` | 422 | `POST /v1/health-records` | AFMS-110 | Kapasitas blok karantina tidak cukup |
| `health-records.create.error-status-mati.json` | 422 | `POST /v1/health-records` | AFMS-110 | status_after=dead tidak boleh dikirim (app mengalihkan ke AFMS-118) |
| `health-records.mark-recovered.json` | 200 | `POST /v1/health-records/{id}/mark-recovered` | AFMS-111 | Berhasil: is_recovered=true, kondisi ternak kembali Sehat, allowed_actions=[] |
| `health-records.mark-recovered.error-conflict.json` | 409 | `POST /v1/health-records/{id}/mark-recovered` | AFMS-111 | Sudah sembuh / tidak memenuhi syarat |

### Karantina (AFMS-112–113)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `quarantines.list.json` | 200 | `GET /v1/quarantines?status=active` | AFMS-112 | Chip Karantina (bawaan): 6 episode berjalan (Hari ke-N) |
| `quarantines.list.clearance.json` | 200 | `GET /v1/quarantines?status=cleared` | AFMS-112 | Chip Clearance |
| `quarantines.list.mati.json` | 200 | `GET /v1/quarantines?status=dead` | AFMS-112 | Chip Mati (mati saat karantina) |
| `quarantines.list.semua.json` | 200 | `GET /v1/quarantines` | AFMS-112 | Chip Semua (14 episode) |
| `quarantines.list.riwayat-ternak.json` | 200 | `GET /v1/quarantines?livestock_id={id}` | AFMS-102 (tab Kesehatan → riwayat karantina) | Riwayat karantina satu ternak |
| `quarantines.list.kosong-saringan.json` | 200 | `GET /v1/quarantines?q=ZZZ` | AFMS-112 | Kosong karena pencarian eartag |
| `quarantines.list.kosong.json` | 200 | `GET /v1/quarantines?status=active` | AFMS-112 | Kosong karena belum ada data (belum pernah ada karantina) |
| `quarantines.get.json` | 200 | `GET /v1/quarantines/{id}` | AFMS-113 | Berjalan (Hari ke-5): allowed_actions=[end]; Penanganan Selama Karantina terbaru di atas |
| `quarantines.get.intake.json` | 200 | `GET /v1/quarantines/{id}` | AFMS-113 | Berasal dari Ternak Masuk (source=intake, origin_location null, tanpa penanganan) |
| `quarantines.get.selesai.json` | 200 | `GET /v1/quarantines/{id}` | AFMS-113 | Selesai/Clearance: kembali ke blok asal, ada end_transfer; tanpa aksi |
| `quarantines.get.selesai-pindah.json` | 200 | `GET /v1/quarantines/{id}` | AFMS-113 | Selesai: pindah ke kandang lain (destination=other_pen) |
| `quarantines.get.mati.json` | 200 | `GET /v1/quarantines/{id}` | AFMS-113 | Berakhir mati saat karantina (status=dead) |
| `quarantines.get.error-not-found.json` | 404 | `GET /v1/quarantines/{id}` | AFMS-113 | 404 |
| `quarantines.end.json` | 200 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Kembali ke blok asal: status cleared, mutasi otomatis (end_transfer terisi) |
| `quarantines.end.pindah-kandang.json` | 200 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Pindah ke kandang lain (Detail-Karantina-Akhiri-Lain) |
| `quarantines.end.tetap.json` | 200 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Tetap di blok ini, health clearance = Tidak (Q-09): tanpa mutasi (end_transfer null) |
| `quarantines.end.error-validation.json` | 422 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Isian wajib kosong |
| `quarantines.end.error-tanggal.json` | 422 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Tanggal selesai < tanggal mulai |
| `quarantines.end.error-asal-tidak-tersedia.json` | 422 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | origin_block tidak tersedia (episode dari Ternak Masuk / blok asal nonaktif) |
| `quarantines.end.error-blok-asal-penuh.json` | 422 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Kapasitas blok asal penuh |
| `quarantines.end.error-blok-tujuan-penuh.json` | 422 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Blok tujuan penuh |
| `quarantines.end.error-conflict.json` | 409 | `POST /v1/quarantines/{id}/end` | AFMS-113 (sheet Akhiri) | Episode sudah cleared/dead |

### Ternak Keluar (AFMS-114–116)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `livestock-exits.list.json` | 200 | `GET /v1/livestock-exits` | AFMS-114 | Bulan Ini: Terjual/Mati/Dipotong + keluar manual (Total Keluar lebih besar dari jumlah tiga kolom); tanpa field uang |
| `livestock-exits.list.filter-kategori.json` | 200 | `GET /v1/livestock-exits?category=dead` | AFMS-114 (sheet Filter ⚠) | Saringan kategori = Mati; summary tidak mengikuti Filter |
| `livestock-exits.list.semua-periode.json` | 200 | `GET /v1/livestock-exits?period=all` | AFMS-114 | Semua periode (termasuk Oktober) |
| `livestock-exits.list.kosong.json` | 200 | `GET /v1/livestock-exits?period=today` | AFMS-114 | Kosong karena belum ada data pada periode (Hari Ini) |
| `livestock-exits.list.kosong-saringan.json` | 200 | `GET /v1/livestock-exits?q=ZZZ` | AFMS-114 | Kosong karena pencarian eartag/nomor |
| `livestock-exits.list.error-forbidden.json` | 403 | `GET /v1/livestock-exits` | AFMS-114 | 403 (finance tanpa exit.view) |
| `livestock-exits.get.terjual.json` | 200 | `GET /v1/livestock-exits/{id}` | AFMS-116 | Dari penjualan (invoice), farm-manager: source.can_open=false (tanpa invoice.view) |
| `livestock-exits.get.terjual.super-admin.json` | 200 | `GET /v1/livestock-exits/{id}` | AFMS-116 | Dari penjualan, super-admin: source.can_open=true → tautan ke AFMS-510 |
| `livestock-exits.get.dipotong.json` | 200 | `GET /v1/livestock-exits/{id}` | AFMS-116 | Dari pemotongan (can_open=true → AFMS-403) |
| `livestock-exits.get.mati.json` | 200 | `GET /v1/livestock-exits/{id}` | AFMS-116 | Dari laporan kematian (cause terisi, can_open=true → AFMS-119) |
| `livestock-exits.get.manual-hibah.json` | 200 | `GET /v1/livestock-exits/{id}` | AFMS-116 (P-10) | Catatan manual Hibah: tanpa Referensi Transaksi; Tujuan, Dicatat oleh, Catatan |
| `livestock-exits.get.manual-pindah-farm.json` | 200 | `GET /v1/livestock-exits/{id}` | AFMS-116 (P-10) | Manual Pindah Farm tanpa bobot keluar (exit_weight_g null → “—”) |
| `livestock-exits.get.error-not-found.json` | 404 | `GET /v1/livestock-exits/{id}` | AFMS-116 | 404 |
| `livestock-exits.create.json` | 201 | `POST /v1/livestock-exits` | AFMS-115 (P-10) | Berhasil (hibah): status ternak → exited; aplikasi membuka AFMS-116 + toast “Ternak keluar berhasil dicatat.” |
| `livestock-exits.create.error-validation.json` | 422 | `POST /v1/livestock-exits` | AFMS-115 (P-10) | Isian wajib kosong (banner di bawah form) |
| `livestock-exits.create.error-karantina.json` | 422 | `POST /v1/livestock-exits` | AFMS-115 (P-10) | Ternak sedang dikarantina (Q-11) |
| `livestock-exits.create.error-tanggal.json` | 422 | `POST /v1/livestock-exits` | AFMS-115 (P-10) | Tanggal keluar sebelum tanggal masuk |
| `livestock-exits.create.error-conflict.json` | 409 | `POST /v1/livestock-exits` | AFMS-115 (P-10) | Ternak terikat Sales Order aktif / jadwal potong |
| `livestock-exits.create.error-out-of-range.json` | 422 | `POST /v1/livestock-exits` | AFMS-115 (P-10) | Bobot keluar > 250 kg |

### Kematian (AFMS-117–119)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `mortalities.list.json` | 200 | `GET /v1/mortalities` | AFMS-117 | Bulan Ini untuk farm-manager/super-admin (loss_amount ada di butir & summary) |
| `mortalities.list.abk.json` | 200 | `GET /v1/mortalities` | AFMS-117 (Kematian-ABK) | abk: loss_amount DIHILANGKAN dari butir & summary; kolom kedua = Menunggu Persetujuan |
| `mortalities.list.semua.json` | 200 | `GET /v1/mortalities?period=all` | AFMS-117 | Chip Semua (5 catatan termasuk Oktober) |
| `mortalities.list.filter-status.json` | 200 | `GET /v1/mortalities?status=reported` | AFMS-117 (sheet Filter ⚠) | Saringan status = Dilaporkan; summary tidak mengikuti Filter |
| `mortalities.list.kosong.json` | 200 | `GET /v1/mortalities?period=today` | AFMS-117 | Kosong karena belum ada data pada periode: “Tidak ada kematian pada periode ini” |
| `mortalities.list.kosong.abk.json` | 200 | `GET /v1/mortalities?period=today` | AFMS-117 | Kosong untuk abk (tanpa loss_amount) |
| `mortalities.list.kosong-saringan.json` | 200 | `GET /v1/mortalities?q=ZZZ` | AFMS-117 | Kosong karena pencarian eartag/nomor |
| `mortalities.list.error-forbidden.json` | 403 | `GET /v1/mortalities` | AFMS-117 | 403 (finance tanpa mortality.view) |
| `mortalities.defaults.json` | 200 | `GET /v1/mortalities/defaults` | AFMS-118 | Pemilik mortality.approve/finance.view: harga per kg dari pengaturan (“Terisi dari pengaturan.”) |
| `mortalities.defaults.abk.json` | 200 | `GET /v1/mortalities/defaults` | AFMS-118 | abk: field uang dihilangkan → app menyembunyikan “Harga per kg” |
| `mortalities.get.json` | 200 | `GET /v1/mortalities/{id}` | AFMS-119 | Dilaporkan, farm-manager: harga/kerugian ada, allowed_actions=[approve] |
| `mortalities.get.disetujui.json` | 200 | `GET /v1/mortalities/{id}` | AFMS-119 | Disetujui (banner “Disetujui oleh …”), foto bukti ada, tanpa aksi |
| `mortalities.get.abk.json` | 200 | `GET /v1/mortalities/{id}` | AFMS-119 (Detail-Kematian-ABK) | abk: tanpa price_per_kg_amount & loss_amount, tanpa aksi |
| `mortalities.get.error-not-found.json` | 404 | `GET /v1/mortalities/{id}` | AFMS-119 | 404 |
| `mortalities.create.abk.json` | 201 | `POST /v1/mortalities` | AFMS-118 (Catat-Kematian-ABK) | abk: tanpa field uang, tanpa aksi; ternak langsung dead, catatan Ternak Keluar otomatis (exit_id) |
| `mortalities.create.json` | 201 | `POST /v1/mortalities` | AFMS-118 | farm-manager: loss_amount = round(38.200 g × Rp 90.000 / 1000) = Rp 3.438.000; allowed_actions=[approve] |
| `mortalities.create.error-validation.json` | 422 | `POST /v1/mortalities` | AFMS-118 | Catat-Kematian-Salah |
| `mortalities.create.error-reference-not-found.json` | 422 | `POST /v1/mortalities` | AFMS-118 | Eartag tidak dikenal |
| `mortalities.create.error-sudah-keluar.json` | 422 | `POST /v1/mortalities` | AFMS-118 | Ternak sudah keluar |
| `mortalities.create.error-out-of-range.json` | 422 | `POST /v1/mortalities` | AFMS-118 | Bobot > 250 kg |
| `mortalities.create.error-harga-tidak-boleh.json` | 422 | `POST /v1/mortalities` | AFMS-118 | abk mengirim price_per_kg_amount |
| `mortalities.create.error-conflict.json` | 409 | `POST /v1/mortalities` | AFMS-118 | Ternak terikat Sales Order aktif / jadwal potong |
| `mortalities.approve.json` | 200 | `POST /v1/mortalities/{id}/approve` | AFMS-119 | Berhasil: status approved, allowed_actions kosong |
| `mortalities.approve.error-conflict.json` | 409 | `POST /v1/mortalities/{id}/approve` | AFMS-119 | Sudah disetujui |
| `mortalities.approve.error-period-closed.json` | 422 | `POST /v1/mortalities/{id}/approve` | AFMS-119 | Tanggal laporan di periode tertutup |
| `mortalities.approve.error-forbidden.json` | 403 | `POST /v1/mortalities/{id}/approve` | AFMS-119 | abk (tanpa mortality.approve) |

### Lookup (P-02)

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `lookups.livestock.json` | 200 | `GET /v1/lookups/livestock` | AFMS-115 (Pilih Ternak), 103, 105 | Ternak aktif (bawaan status=active), halaman 1 |
| `lookups.livestock.page3.json` | 200 | `GET /v1/lookups/livestock?cursor=…` | AFMS-115 | Halaman terakhir |
| `lookups.livestock.induk.json` | 200 | `GET /v1/lookups/livestock?sex=female&exclude_id=…` | AFMS-103, 105 (ID induk) | Hanya ternak betina; tanpa diri sendiri |
| `lookups.livestock.kosong-saringan.json` | 200 | `GET /v1/lookups/livestock?q=ZZZ` | AFMS-115 | Kosong karena pencarian eartag |
| `lookups.breeds.json` | 200 | `GET /v1/lookups/breeds` | AFMS-101 (Filter), 103, 105 | Master ras |
| `lookups.breeds.kosong-saringan.json` | 200 | `GET /v1/lookups/breeds?q=ZZZ` | AFMS-101 (Filter) | Kosong karena pencarian |
| `lookups.treatment-types.json` | 200 | `GET /v1/lookups/treatment-types` | AFMS-110 | Master jenis penanganan |
| `lookups.health-complaints.json` | 200 | `GET /v1/lookups/health-complaints` | AFMS-110 | Pilihan penyakit/keluhan |
| `lookups.health-complaints.kosong-saringan.json` | 200 | `GET /v1/lookups/health-complaints?q=Radang` | AFMS-110 | q tanpa hasil → app menawarkan nilai ketikan sebagai teks baru |

### Galat umum

| Berkas | HTTP | Method + path | Layar | Varian / state |
|---|---|---|---|---|
| `common.error-unauthenticated.json` | 401 | `semua endpoint modul ini` | semua layar | Token tidak ada/kedaluwarsa → refresh sekali → layar Sesi berakhir |
| `common.error-forbidden.json` | 403 | `semua endpoint modul ini` | semua layar | Layar Tidak memiliki akses |
| `common.error-farm-forbidden.json` | 403 | `semua endpoint modul ini` | semua layar | X-Farm-Id bukan farm pengguna |
| `common.error-not-found.json` | 404 | `semua endpoint modul ini` | semua layar | Layar Data tidak ditemukan (juga untuk data farm lain) |
| `common.error-upgrade-required.json` | 426 | `semua endpoint modul ini` | semua layar | Layar Aplikasi perlu diperbarui |
| `common.error-rate-limited.json` | 429 | `semua endpoint modul ini` | semua layar | Retry-After: 60 |
| `common.error-internal.json` | 500 | `semua endpoint modul ini` | semua layar | Layar Server tidak dapat dihubungi |
| `common.error-maintenance.json` | 503 | `semua endpoint modul ini` | semua layar | Layar Sedang pemeliharaan; Retry-After |
| `common.error-idempotency-in-progress.json` | 409 | `semua POST 🔁` | AFMS-105, 107, 108, 110, 113, 115, 118, 119 | Idempotency-Key yang sama masih diproses; coba lagi setelah Retry-After |
| `common.error-idempotency-key-reused.json` | 422 | `semua POST 🔁` | AFMS-105, 107, 108, 110, 113, 115, 118, 119 | Idempotency-Key sama dengan body berbeda |


## Asumsi

1. **Tanggal "hari ini" = 2026-11-13** (bukan tanggal kalender sebenarnya) agar cocok dengan copy prototipe.
2. **Blok karantina = K3-B2** (`01930000-0000-7000-8000-000000000224`, `is_quarantine_block=true`). `_shared.json` tidak menandai blok karantina; `rinci/05-kandang.md` menyebut blok berawalan K bertipe karantina tetapi kode di `_shared` berbeda (`K1-A1` dst), sehingga dipilih satu blok. Domain Kandang harus memakai tipe yang sama. `Location.block_code` memakai **nama blok** (`A1`, `B2`): `Kandang 3 · B2`.
3. **Enum Inggris, label di aplikasi**: `sex` `jantan→male`, `betina→female` (nilai `_shared` dipetakan); `status` `aktif→active`.
4. **Penghuni K3-B2 sekarang 6 ekor**: DMB-0101, 0113, 0125 (ternak _shared, masuk lewat Catat Kesehatan) dan DMB-0143, 0144, 0145 (ternak masuk baru). Ketiga ternak _shared itu tetap `status=active` tetapi `is_quarantined=true`; domain penjualan/pemotongan sebaiknya tidak memakainya sebagai ternak siap jual.
5. **Kondisi**: sakit = DMB-0101, 0113, 0094, 0119 (4); lemah = DMB-0125; menyusui = DMB-0114; sapih = DMB-0170; Adaptasi Ternak Baru = 6 ternak masuk terbaru; sisanya sehat.
6. **Bobot & tanggal masuk**: `entry_weight_g` (= `initial_weight_g`) dan `latest_weight_g` (= `last_weight_g`) dari _shared **tidak diubah**; tanggal masuk, tanggal lahir, ras, warna eartag, asal, supplier/mitra/induk, dan tanggal timbang terakhir dibuat konsisten dengannya (ADG ≈ 120–190 g/hari). Riwayat timbang dibangkitkan mundur dari bobot terakhir.
7. **Penimbangan hari ini (13 Nov)**: 12 ternak ditimbang (DMB-0142, 0090–0099, 0103); satu `Tidak wajar` (DMB-0098: 33,0 → 44,0 kg, +33,3 %). **Belum ditimbang = 15**: 3 belum pernah ditimbang (DMB-0143/0144/0145) + 12 melewati jadwal (selang 14 hari, Q-06; mis. DMB-0121 terakhir 5 Okt = 39 hari lalu). Ternak masuk yang hanya punya bobot awal dihitung "belum pernah ditimbang" (`last_weighed_on=null` di overdue, sedangkan Detail Ternak memakai tanggal masuk).
8. **Koreksi**: DMB-0142 punya satu catatan lama `superseded` (24 Okt) + pengganti `corrected`; lencana Dikoreksi ada di catatan pengganti (Q-06). `weighings.correct.json` mengoreksi catatan 13 Nov DMB-0142.
9. **Karantina**: 14 episode: 6 berjalan, 7 selesai (5 selesai Nov, 2 Okt), 1 mati. `avg_duration_days` = rata-rata 8 episode selesai (5,6). Durasi berjalan = hari ke-N (mulai = hari ke-1); selesai = akhir − mulai. Episode yang diakhiri lewat "Akhiri Karantina" menghasilkan mutasi otomatis (`end_transfer`). `Tandai Sembuh` dicontohkan pada catatan tanpa episode.
10. **Ternak keluar Nov**: 14 (3 terjual, 5 dipotong, 3 mati, 1 hibah, 1 pindah farm, 1 lainnya); `total_count` = 14 termasuk 3 manual. Nomor `KELUAR-2026-11-0001…0014` urut tanggal; contoh create = 0015. `source.can_open`: farm-manager true untuk pemotongan/kematian, false untuk invoice; super-admin true untuk invoice.
11. **Kematian**: 5 (3 Nov, 2 Okt); nomor `MATI-2026-11-0001…0003`, contoh create = 0004. Bobot saat mati = bobot terakhir ditimbang + 600 g; kerugian = bobot × Rp 90.000/kg (dibulatkan). `price_per_kg_amount`/`loss_amount` hanya untuk pemilik `mortality.approve`/`finance.view`; ABK tidak menerimanya.
12. **Rujukan ke domain lain** (nomor `INV-2026-11-0002/0004/0006`, `POTONG-2026-11-0001…0005`, nomor `MUTASI-…`, daftar obat/stock-item) memakai ID rentang 10000–19999 milik domain ini hanya sebagai **rujukan sementara**; domain pemilik (penjualan, pemotongan, kandang, stok) boleh menimpa — cukup ubah nilai rujukannya di berkas ini.
13. **Pegawai vs pengguna**: `officer` = pegawai (`employees` _shared); `recorded_by`, `reported_by`, `approved_by`, `corrected_by`, `pic` = pengguna (`users` _shared). Penyetuju kematian = Hadi Prasetyo; PIC invoice = Sarah Wulandari; PIC potong = Yusuf Maulana.
14. Daftar utama memakai `limit=20` agar ada contoh paging (ternak aktif 53 → 3 halaman; kesehatan Nov 31 → 2 halaman).
15. Pesan galat 403/401/5xx memakai teks umum (belum ada di spesifikasi); pesan ⚠ di dokumen kontrak dipakai apa adanya.
16. Respons POST `create` = **keadaan hipotetis** (DMB-0174/0176 baru, KELUAR-…-0015, MATI-…-0004); tidak dimasukkan ke daftar GET.
17. Endpoint **di luar cakupan** (hapus ternak, void, ubah catatan kesehatan Q-07, unggah dokumen Q-10) tidak punya berkas.

## ID / atribut yang dipakai domain lain

**Rentang ID domain ini**: `01930000-0000-7000-8000-0000000NNNNN`, NNNNN 10000–19999: ras 10101–10103 · jenis penanganan 10111–10117 · obat/stock-item 10121–10128 · keluhan 10131+ · ternak baru 10201–10225 · ternak masuk 10301–10312 · catatan kesehatan 10401–10437 · episode karantina 10501–10514 (+ contoh 10521/10531/10532) · ternak keluar 10601–10616 · kematian 10701–10705 · mutasi 10801+ · dokumen 10901+ · invoice 11001+ · pemotongan 11011+ · butir mutasi per ternak 11101+ · catatan timbang 12001+ · contoh create 13xxx.

**Ras**: Garut `…010101`, Ekor Gemuk `…010102`, Dorper `…010103`.

**Ternak (69 ekor: 53 aktif, 16 sudah tidak aktif)** — id = `01930000-0000-7000-8000-` + 12 digit di tabel. J/B = jantan/betina. Lokasi = kandang-blok **sekarang/terakhir**; `K3-B2` = blok karantina.

| Eartag | id (12 digit akhir) | Kel. | Ras | Status | Kondisi | Lokasi | Tgl masuk | Bobot awal (g) | Bobot terakhir (g) |
|---|---|---|---|---|---|---|---|---|---|
| DMB-0090 | `000000001001` | B | Garut | aktif | healthy | K1-A1 | 2026-09-07 | 18000 | 26000 |
| DMB-0091 | `000000001002` | J | Garut | aktif | healthy | K1-A2 | 2026-09-27 | 25000 | 31000 |
| DMB-0092 | `000000001003` | J | Ekor Gemuk | aktif | healthy | K1-B1 | 2026-07-02 | 18000 | 36000 |
| DMB-0093 | `000000001004` | B | Dorper | aktif | healthy | K1-B2 | 2026-07-23 | 25000 | 41000 |
| DMB-0094 | `000000001005` | J | Garut | aktif | sick | K2-A1 | 2026-05-08 | 18000 | 46000 |
| DMB-0095 | `000000001006` | J | Garut | aktif | healthy | K2-A2 | 2026-10-18 | 25000 | 29000 |
| DMB-0096 | `000000001007` | B | Ekor Gemuk | aktif | healthy | K2-B1 | 2026-08-06 | 18000 | 34000 |
| DMB-0097 | `000000001008` | J | Dorper | aktif | healthy | K2-B2 | 2026-08-22 | 25000 | 39000 |
| DMB-0098 | `000000001009` | J | Garut | aktif | healthy | K3-A1 | 2026-06-18 | 18000 | 44000 |
| DMB-0099 | `000000001010` | B | Garut | aktif | healthy | K3-A2 | 2026-10-23 | 25000 | 27000 |
| DMB-0100 | `000000001011` | J | Ekor Gemuk | aktif | healthy | K3-B1 | 2026-07-16 | 18000 | 32000 |
| DMB-0101 | `000000001012` | J | Dorper | aktif | sick · karantina | K3-B2 | 2026-08-04 | 25000 | 37000 |
| DMB-0102 | `000000001013` | B | Garut | aktif | healthy | K1-A1 | 2026-04-06 | 18000 | 42000 |
| DMB-0103 | `000000001014` | J | Garut | aktif | healthy | K1-A2 | 2026-06-10 | 25000 | 47000 |
| DMB-0104 | `000000001015` | J | Ekor Gemuk | aktif | healthy | K1-B1 | 2026-08-19 | 18000 | 30000 |
| DMB-0105 | `000000001016` | B | Dorper | aktif | healthy | K1-B2 | 2026-09-06 | 25000 | 35000 |
| DMB-0106 | `000000001017` | J | Garut | aktif | healthy | K2-A1 | 2026-05-15 | 18000 | 40000 |
| DMB-0107 | `000000001018` | J | Garut | aktif | healthy | K2-A2 | 2026-07-08 | 25000 | 45000 |
| DMB-0108 | `000000001019` | B | Ekor Gemuk | aktif | healthy | K2-B1 | 2026-09-14 | 18000 | 28000 |
| DMB-0109 | `000000001020` | J | Dorper | aktif | healthy | K2-B2 | 2026-08-26 | 25000 | 33000 |
| DMB-0110 | `000000001021` | J | Garut | aktif | healthy | K3-A1 | 2026-05-27 | 18000 | 38000 |
| DMB-0111 | `000000001022` | B | Garut | aktif | healthy | K3-A2 | 2026-06-17 | 25000 | 43000 |
| DMB-0112 | `000000001023` | J | Ekor Gemuk | aktif | healthy | K3-B1 | 2026-08-13 | 18000 | 26000 |
| DMB-0113 | `000000001024` | J | Dorper | aktif | sick · karantina | K3-B2 | 2026-09-28 | 25000 | 31000 |
| DMB-0114 | `000000001025` | B | Garut | aktif | nursing | K1-A1 | 2026-07-09 | 18000 | 36000 |
| DMB-0115 | `000000001026` | J | Garut | aktif | healthy | K1-A2 | 2026-07-04 | 25000 | 41000 |
| DMB-0116 | `000000001027` | J | Ekor Gemuk | aktif | healthy | K1-B1 | 2026-05-17 | 18000 | 46000 |
| DMB-0117 | `000000001028` | B | Dorper | aktif | healthy | K1-B2 | 2026-09-23 | 25000 | 29000 |
| DMB-0118 | `000000001029` | J | Garut | aktif | healthy | K2-A1 | 2026-07-20 | 18000 | 34000 |
| DMB-0119 | `000000001030` | J | Garut | aktif | sick | K2-A2 | 2026-08-23 | 25000 | 39000 |
| DMB-0120 | `000000001031` | B | Ekor Gemuk | aktif | healthy | K2-B1 | 2026-04-07 | 18000 | 44000 |
| DMB-0121 | `000000001032` | J | Dorper | aktif | healthy | K2-B2 | 2026-09-14 | 25000 | 27000 |
| DMB-0122 | `000000001033` | J | Garut | aktif | healthy | K3-A1 | 2026-07-11 | 18000 | 32000 |
| DMB-0123 | `000000001034` | B | Garut | aktif | healthy | K3-A2 | 2026-08-02 | 25000 | 37000 |
| DMB-0124 | `000000001035` | J | Ekor Gemuk | aktif | healthy | K3-B1 | 2026-05-20 | 18000 | 42000 |
| DMB-0125 | `000000001036` | J | Dorper | aktif | weak · karantina | K3-B2 | 2026-06-21 | 25000 | 47000 |
| DMB-0141 | `000000010225` | B | Ekor Gemuk | keluar (other 11-12) | healthy | K2-B1 | 2026-08-01 | 23000 | 31000 |
| DMB-0142 | `000000001037` | B | Garut | aktif | healthy | K1-A1 | 2026-08-31 | 18000 | 30000 |
| DMB-0143 | `000000010201` | B | Garut | aktif | adapting · karantina | K3-B2 | 2026-11-12 | 26500 | 26500 |
| DMB-0144 | `000000010202` | J | Garut | aktif | adapting · karantina | K3-B2 | 2026-11-12 | 28000 | 28000 |
| DMB-0145 | `000000010203` | J | Ekor Gemuk | aktif | adapting · karantina | K3-B2 | 2026-11-11 | 27400 | 27400 |
| DMB-0146 | `000000010204` | J | Garut | aktif | adapting | K1-A1 | 2026-11-08 | 27800 | 28770 |
| DMB-0147 | `000000010205` | B | Garut | aktif | adapting | K1-A2 | 2026-11-08 | 25600 | 26660 |
| DMB-0148 | `000000010210` | B | Garut | mati (dead 11-02) | healthy | K2-B1 | 2026-08-10 | 22000 | 29500 |
| DMB-0149 | `000000010206` | J | Dorper | aktif | adapting | K1-B1 | 2026-11-08 | 30100 | 31250 |
| DMB-0150 | `000000010211` | J | Ekor Gemuk | mati (dead 11-08) | healthy | K3-B2 | 2026-10-28 | 26000 | 26400 |
| DMB-0151 | `000000010207` | B | Ekor Gemuk | aktif | healthy | K2-A1 | 2026-11-05 | 24800 | 26040 |
| DMB-0152 | `000000010212` | B | Garut | mati (dead 11-10) | healthy | K1-B2 | 2026-09-12 | 24000 | 31800 |
| DMB-0153 | `000000010208` | J | Garut | aktif | healthy | K2-A2 | 2026-11-05 | 29300 | 30630 |
| DMB-0154 | `000000010209` | J | Garut | aktif | healthy | K1-A2 | 2026-11-03 | 28700 | 30120 |
| DMB-0155 | `000000010213` | J | Dorper | mati (dead 10-18) | healthy | K2-B2 | 2026-08-20 | 21000 | 28200 |
| DMB-0156 | `000000010214` | B | Garut | mati (dead 10-27) | healthy | K1-A1 | 2026-07-30 | 19000 | 33000 |
| DMB-0157 | `000000010215` | J | Ekor Gemuk | terjual hidup (sold 11-04) | healthy | K2-A1 | 2026-06-10 | 24000 | 41600 |
| DMB-0158 | `000000010216` | J | Garut | terjual hidup (sold 11-07) | healthy | K2-A2 | 2026-06-24 | 23000 | 38800 |
| DMB-0159 | `000000010217` | B | Garut | terjual hidup (sold 11-11) | healthy | K1-B1 | 2026-07-05 | 22500 | 36200 |
| DMB-0160 | `000000010218` | J | Dorper | dipotong (slaughtered 11-03) | healthy | K2-B1 | 2026-05-20 | 25000 | 43500 |
| DMB-0161 | `000000010219` | J | Garut | dipotong (slaughtered 11-05) | healthy | K2-B2 | 2026-05-28 | 24500 | 44800 |
| DMB-0162 | `000000010220` | J | Ekor Gemuk | dipotong (slaughtered 11-06) | healthy | K1-B2 | 2026-06-02 | 25500 | 46100 |
| DMB-0163 | `000000010221` | J | Garut | dipotong (slaughtered 11-09) | healthy | K2-A2 | 2026-06-15 | 23800 | 42300 |
| DMB-0164 | `000000010222` | J | Dorper | dipotong (slaughtered 11-12) | healthy | K1-A2 | 2026-06-18 | 24200 | 45000 |
| DMB-0165 | `000000010223` | B | Garut | keluar (grant 11-08) | healthy | K2-A1 | 2026-04-12 | 20000 | 42000 |
| DMB-0166 | `000000010224` | J | Garut | keluar (farm_transfer 11-10) | healthy | K1-B1 | 2026-04-20 | 21000 | 40500 |
| DMB-0167 | `000000001038` | J | Garut | aktif | healthy | K1-A2 | 2026-09-05 | 25000 | 35000 |
| DMB-0168 | `000000001039` | J | Ekor Gemuk | aktif | healthy | K1-B1 | 2026-07-08 | 18000 | 40000 |
| DMB-0169 | `000000001040` | B | Dorper | aktif | healthy | K1-B2 | 2026-07-22 | 25000 | 45000 |
| DMB-0170 | `000000001041` | J | Garut | aktif | weaned | K2-A1 | 2026-07-30 | 18000 | 28000 |
| DMB-0171 | `000000001042` | J | Garut | aktif | healthy | K2-A2 | 2026-09-04 | 25000 | 33000 |
| DMB-0172 | `000000001043` | B | Ekor Gemuk | aktif | healthy | K2-B1 | 2026-06-07 | 18000 | 38000 |
| DMB-0173 | `000000001044` | J | Dorper | aktif | healthy | K2-B2 | 2026-07-05 | 25000 | 43000 |

Populasi aktif: total bobot **1861370 g**, sakit 4, dikarantina 6. Tidak aktif: mati DMB-0148, 0150, 0152, 0155, 0156 · terjual hidup DMB-0157–0159 · dipotong DMB-0160–0164 · keluar manual DMB-0165 (hibah), 0166 (pindah farm), 0141 (lainnya). Eartag yang dipakai respons create (belum ada di daftar): DMB-0174, DMB-0176.

**Nomor dokumen**: `KELUAR-2026-10-0001..0002`, `KELUAR-2026-11-0001..0014`; `MATI-2026-10-0001..0002`, `MATI-2026-11-0001..0003`; `MUTASI-YYYY-MM-NNNN` dibangkitkan dari tiap perpindahan ternak (2026-04: 2, 2026-06: 1, 2026-07: 1, 2026-08: 4, 2026-09: 4, 2026-10: 5, 2026-11: 15); nomor berikutnya (contoh create): `MUTASI-2026-11-0016`.

**Petugas (employees _shared)**: Dimas Aryanto (K1, tertaut user abk), Eko Saputra (K2), Fajar Nugroho (K3), Galih Ramadhan (K1), Hendra Kusuma (K2).

**Supplier**: CV Sumber Ternak Makmur (utama), CV Maju Berkah. **Mitra titipan**: Pak Yusuf (DMB-0149, DMB-0141, dan ternak _shared DMB-0097, DMB-0108, DMB-0119, DMB-0170). **Customer terjual**: PT Aqiqah Berkah Nusantara (DMB-0157), Bu Tini (DMB-0158), Pak Hadi Wijaya (DMB-0159).
