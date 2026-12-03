# Data dummy — Domain 04 · Pemotongan & Gudang

Data contoh (fiktif) untuk `FakeRepository` aplikasi AFMS Mobile, modul **Pemotongan & Gudang** (AFMS-401 s.d. AFMS-413). Kontrak sumber: `afms-api/docs/endpoints/04-pemotongan-gudang.md` dan `afms-api/docs/API-CONVENTIONS.md`. Berkas ini dibuat otomatis oleh skrip pembangkit; jangan menyunting JSON tangan tanpa memeriksa konsistensi (total, ringkasan, FEFO).

## Cara membaca

- Satu berkas = **satu badan respons HTTP** persis (`{"data":...}`, `{"data":[...],"page":{...},"summary":{...}}`, atau galat `{"error":{...}}`). Kode HTTP ada di kolom **HTTP** (tidak ikut di berkas).
- Nama berkas: `<resource>.<op>[.<varian>].json`; `error-NNN-...` = respons galat.
- **Hari ini dummy = `2026-11-13`**, jam `10:42 +07:00` (selaras contoh di dokumen kontrak). Semua `days_to_expiry`, `age_days`, status kedaluwarsa dihitung terhadap tanggal ini.
- Uang = integer rupiah; bobot = integer gram; tanggal ISO 8601 (`+07:00` pada datetime).
- Field uang 💰 **dihilangkan** (bukan null/0) untuk peran tanpa izin: HPP & nilai stok hanya untuk `finance.view` atau `inventory.manage` (cold-storage, finance, super-admin; **tidak** untuk farm-manager); `service_fee_*`/`cost` batch hanya untuk `finance.view` (praktisnya super-admin, karena finance tidak punya `slaughter.view`). ABK tidak menerima apa pun dari modul ini (semua 403).
- Peran di berkas: `farm-manager` (slaughter.\*, carcass.view, inventory.view), `cold-storage` (slaughter.view, carcass.view, inventory.view, inventory.manage), `finance` (inventory.view + finance.view), `super-admin` (\*).

## Ringkasan data (konsisten di semua berkas)

- Gudang: Chiller Cadangan (CS-2, chiller); Cold Storage Utama (CS-1, cold_storage); Freezer 1 (FRZ-1, freezer). Total kapasitas 1075000 g, stok berlokasi 233400 g, 11 stok berlokasi, 1 stok tanpa lokasi.
- Stok produk: 13 stok (12 berberat > 0, 1 habis), urutan FEFO bawaan dimulai dari stok kedaluwarsa (No. 00010, 7 Nov) lalu No. 00014 (12 Nov), lalu hampir kedaluwarsa No. 00021/00022 (14 Nov).
- Karkas: 14 (6 fresh, 3 tersimpan, 1 diproses, 3 terkirim, 1 reject); batch: 8 (terjadwal, dipotong, karkas tercatat, 4 selesai, 1 dibatalkan; satu batch Okt-2026).
- Ringkasan daftar batch: batch aktif 3, jadwal hari ini 2, dipotong bulan ini 12 ekor.

## Tabel berkas

| Berkas | Method + path | Layar | HTTP | Varian / keterangan |
|---|---|---|---|---|
| `slaughter-batches.list.json` | GET `/v1/slaughter-batches` | AFMS-401 | 200 | Terisi, tanpa saringan (8 batch, urut -slaughter_date,-number). Peran: farm-manager/cold-storage/super-admin |
| `slaughter-batches.list.page1-limit5.json` | GET `/v1/slaughter-batches?limit=5` | AFMS-401 | 200 | Paging halaman 1 (limit=5, has_more=true) |
| `slaughter-batches.list.page2-limit5.json` | GET `/v1/slaughter-batches?limit=5&cursor={next_cursor}` | AFMS-401 | 200 | Paging halaman 2 (sisa 3 butir) |
| `slaughter-batches.list.filter-scheduled.json` | GET `/v1/slaughter-batches?status=scheduled` | AFMS-401 | 200 | Saringan chip Terjadwal (summary tetap keadaan farm) |
| `slaughter-batches.list.filter-completed.json` | GET `/v1/slaughter-batches?status=completed` | AFMS-401 | 200 | Saringan chip Selesai (4 batch) |
| `slaughter-batches.list.filter-cancelled.json` | GET `/v1/slaughter-batches?status=cancelled` | AFMS-401 | 200 | Saringan chip Dibatalkan |
| `slaughter-batches.list.empty-filtered.json` | GET `/v1/slaughter-batches?status=carcass_recorded&period=last_month` | AFMS-401 | 200 | Kosong karena saringan (data ada di farm; summary tetap terisi) |
| `slaughter-batches.list.empty-no-data.json` | GET `/v1/slaughter-batches` | AFMS-401 | 200 | Kosong: belum ada data sama sekali (farm baru) |
| `slaughter-batches.list.error-403.json` | GET `/v1/slaughter-batches` | AFMS-401 | 403 | Peran tanpa slaughter.view (abk, finance) |
| `slaughter-batches.create.json` | POST `/v1/slaughter-batches` | AFMS-402 | 201 | Berhasil dijadwalkan (4 ekor). Banner disusun aplikasi. Body permintaan: slaughter_date, reason, note, livestock_ids |
| `slaughter-batches.create.error-422-validation.json` | POST `/v1/slaughter-batches` | AFMS-402 | 422 | Galat validasi: tanggal & ternak kosong |
| `slaughter-batches.create.error-422-note-too-long.json` | POST `/v1/slaughter-batches` | AFMS-402 | 422 | Galat validasi: catatan > 500 karakter |
| `slaughter-batches.create.error-422-not-allowed.json` | POST `/v1/slaughter-batches` | AFMS-402 | 422 | Ternak sudah ada di batch aktif lain (DMB-0090 di POTONG-2026-11-0004) |
| `slaughter-batches.create.error-422-reference-not-found.json` | POST `/v1/slaughter-batches` | AFMS-402 | 422 | livestock_ids.N tidak ada di farm ini |
| `slaughter-batches.create.error-422-period-closed.json` | POST `/v1/slaughter-batches` | AFMS-402 | 422 | Tanggal potong di periode tertutup |
| `slaughter-batches.create.error-403.json` | POST `/v1/slaughter-batches` | AFMS-402 | 403 | Peran tanpa slaughter.manage (cold-storage, finance) |
| `slaughter-batches.get.scheduled.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status scheduled (32001), peran farm-manager (aksi: record_weight, cancel) |
| `slaughter-batches.get.slaughtering.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status slaughtering (32002; 2 dari 6 sudah diisi), farm-manager |
| `slaughter-batches.get.slaughtering.view-only.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status slaughtering, peran lihat-saja (cold-storage): allowed_actions kosong, tombol Isi/Edit tidak ada |
| `slaughter-batches.get.carcass-recorded.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status carcass_recorded (32004), farm-manager (record_weight/edit, complete) |
| `slaughter-batches.get.completed.farm-manager.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status completed (32003), farm-manager: tanpa field uang, tanpa tombol Terima ke Cold Storage |
| `slaughter-batches.get.completed.cold-storage.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status completed, cold-storage: allowed_actions = receive_to_cold_storage; tanpa uang |
| `slaughter-batches.get.completed.super-admin.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status completed, super-admin (finance.view): memuat service_fee_*, cost (uang) |
| `slaughter-batches.get.completed-sick.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Selesai, alasan sick (32006), 1 ekor |
| `slaughter-batches.get.cancelled.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 200 | Status cancelled (32005) |
| `slaughter-batches.get.error-404.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 404 | Batch tidak ada / farm lain |
| `slaughter-batches.get.error-403.json` | GET `/v1/slaughter-batches/{id}` | AFMS-403 | 403 | Peran tanpa slaughter.view |
| `slaughter-batches.record-weight.isi.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 200 | Isi pertama kali DMB-0090 (live 26,0 kg / karkas 13,2 kg); next_item_id = butir scheduled berikutnya. Body: item_id, live_weight_g, carcass_weight_g |
| `slaughter-batches.record-weight.warning-unusual.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 200 | Tersimpan dengan warnings[] weight_unusual (DMB-0091: 24,5 kg vs bobot terakhir 31,0 kg) |
| `slaughter-batches.record-weight.last-item.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 200 | Butir terakhir diisi (skenario hipotetis: 3 butir lain sudah diisi): pending_count 0, status carcass_recorded, next_item_id null -> sheet tertutup |
| `slaughter-batches.record-weight.edit.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 200 | Edit koreksi bobot DMB-0122 (karkas 16,2 -> 16,5 kg), memakai item_version=2 |
| `slaughter-batches.record-weight.error-422-validation.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 422 | Kedua bobot kosong/0 |
| `slaughter-batches.record-weight.error-422-carcass-gt-live.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 422 | Bobot karkas > bobot hidup |
| `slaughter-batches.record-weight.error-422-out-of-range.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 422 | Bobot di luar batas bisnis (batas sama dgn Penimbangan) |
| `slaughter-batches.record-weight.error-422-item-not-found.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 422 | item_id bukan milik batch |
| `slaughter-batches.record-weight.error-409-batch-closed.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 409 | Batch sudah completed/cancelled |
| `slaughter-batches.record-weight.error-409-carcass-received.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 409 | Edit pada karkas bukan fresh |
| `slaughter-batches.record-weight.error-409-stale-version.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 409 | item_version tidak cocok |
| `slaughter-batches.record-weight.error-422-period-closed.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 422 | Tanggal potong batch di periode tertutup |
| `slaughter-batches.record-weight.error-403.json` | POST `/v1/slaughter-batches/{id}/record-weight` | AFMS-404 | 403 | Peran tanpa slaughter.manage |
| `slaughter-batches.complete.releases-pending.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 200 | Selesai dengan butir scheduled dilepas dari batch (head_count 6 -> 2); farm-manager tanpa uang. Body: service_fee_per_head_amount, note, version |
| `slaughter-batches.complete.releases-pending.super-admin.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 200 | Sama, super-admin dengan jasa potong Rp 50.000/ekor: service_fee_total_amount 100000 dan cost terbentuk |
| `slaughter-batches.complete.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 200 | Selesaikan batch carcass_recorded 32004 tanpa butir tertunda |
| `slaughter-batches.complete.error-409-not-ready.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 409 | Belum ada ternak dipotong atau batch sudah selesai/batal |
| `slaughter-batches.complete.error-409-stale-version.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 409 | version tidak cocok |
| `slaughter-batches.complete.error-422-validation.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 422 | Jasa potong negatif & catatan terlalu panjang |
| `slaughter-batches.complete.error-422-period-closed.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 422 | Periode tertutup dan ada biaya yang diposting |
| `slaughter-batches.complete.error-403.json` | POST `/v1/slaughter-batches/{id}/complete` | AFMS-403 (sheet Selesaikan) | 403 | Peran tanpa slaughter.manage |
| `slaughter-batches.cancel.json` | POST `/v1/slaughter-batches/{id}/cancel` | AFMS-403 (menu batalkan) | 200 | Batal berhasil (batch 32005). Body: reason (opsional), version |
| `slaughter-batches.cancel.error-409-has-slaughtered.json` | POST `/v1/slaughter-batches/{id}/cancel` | AFMS-403 (menu batalkan) | 409 | Sudah ada ternak dipotong / status bukan scheduled |
| `slaughter-batches.cancel.error-409-stale-version.json` | POST `/v1/slaughter-batches/{id}/cancel` | AFMS-403 (menu batalkan) | 409 | version tidak cocok |
| `slaughter-batches.cancel.error-422-reason-too-long.json` | POST `/v1/slaughter-batches/{id}/cancel` | AFMS-403 (menu batalkan) | 422 | reason > 500 karakter |
| `slaughter-batches.cancel.error-403.json` | POST `/v1/slaughter-batches/{id}/cancel` | AFMS-403 (menu batalkan) | 403 | Peran tanpa slaughter.manage |
| `slaughter-batches.receivable-carcasses.json` | GET `/v1/slaughter-batches/{id}/receivable-carcasses` | AFMS-409 | 200 | Batch completed 32003, 2 karkas fresh; peran inventory.manage: allowed_actions [receive] |
| `slaughter-batches.receivable-carcasses.view-only.json` | GET `/v1/slaughter-batches/{id}/receivable-carcasses` | AFMS-409 | 200 | Peran inventory.view saja (farm-manager/finance): allowed_actions kosong |
| `slaughter-batches.receivable-carcasses.not-completed.json` | GET `/v1/slaughter-batches/{id}/receivable-carcasses` | AFMS-409 | 200 | Batch belum completed (32002): karkas fresh tampil, tetapi allowed_actions kosong (lihat Asumsi #10) |
| `slaughter-batches.receivable-carcasses.empty.json` | GET `/v1/slaughter-batches/{id}/receivable-carcasses` | AFMS-409 | 200 | Semua karkas batch sudah diterima/diproses (32007): carcasses [], allowed_actions [] |
| `slaughter-batches.receivable-carcasses.error-404.json` | GET `/v1/slaughter-batches/{id}/receivable-carcasses` | AFMS-409 | 404 | Batch tidak ada / farm lain |
| `carcasses.list.json` | GET `/v1/carcasses` | AFMS-405 | 200 | Terisi, tanpa saringan (14 karkas; semua status) |
| `carcasses.list.page1-limit8.json` | GET `/v1/carcasses?limit=8` | AFMS-405 | 200 | Paging halaman 1 |
| `carcasses.list.page2-limit8.json` | GET `/v1/carcasses?limit=8&cursor={next_cursor}` | AFMS-405 | 200 | Paging halaman 2 |
| `carcasses.list.filter-fresh.json` | GET `/v1/carcasses?status=fresh` | AFMS-405 | 200 | Chip Fresh: lokasi null -> teks Belum masuk cold storage |
| `carcasses.list.filter-stored.json` | GET `/v1/carcasses?status=stored` | AFMS-405 | 200 | Chip Tersimpan |
| `carcasses.list.filter-rejected.json` | GET `/v1/carcasses?status=rejected` | AFMS-405 | 200 | Chip Reject (lokasi null -> Tidak di cold storage) |
| `carcasses.list.search.json` | GET `/v1/carcasses?q=dmb-011` | AFMS-405 | 200 | Pencarian eartag (awalan, tidak peka huruf besar) |
| `carcasses.list.empty-filtered.json` | GET `/v1/carcasses?status=processed&q=DMB-0200` | AFMS-405 | 200 | Kosong karena saringan/pencarian (summary tetap terisi) |
| `carcasses.list.empty-no-data.json` | GET `/v1/carcasses` | AFMS-405 | 200 | Kosong: belum ada karkas sama sekali |
| `carcasses.list.error-403.json` | GET `/v1/carcasses` | AFMS-405 | 403 | Peran tanpa carcass.view (abk) |
| `carcasses.get.stored.json` | GET `/v1/carcasses/{id}` | AFMS-406 | 200 | Tersimpan (31001): lokasi + baris penyimpanan |
| `carcasses.get.fresh.json` | GET `/v1/carcasses/{id}` | AFMS-406 | 200 | Fresh (31003): location & storage null -> Belum masuk cold storage |
| `carcasses.get.processed.json` | GET `/v1/carcasses/{id}` | AFMS-406 | 200 | Diproses (31005): location null; storage menunjuk stok bahan 00017 (habis) |
| `carcasses.get.shipped.json` | GET `/v1/carcasses/{id}` | AFMS-406 | 200 | Terkirim (31007): Tidak di cold storage |
| `carcasses.get.rejected.json` | GET `/v1/carcasses/{id}` | AFMS-406 | 200 | Reject (31008) |
| `carcasses.get.error-404.json` | GET `/v1/carcasses/{id}` | AFMS-406 | 404 | Karkas tidak ada / farm lain |
| `carcasses.get.error-403.json` | GET `/v1/carcasses/{id}` | AFMS-406 | 403 | Peran tanpa carcass.view |
| `product-stocks.list.json` | GET `/v1/product-stocks` | AFMS-411 | 200 | Bawaan: condition=in_stock, sort=fefo (kedaluwarsa terdekat di atas; 12 stok, summary + aging). Peran: inventory.view |
| `product-stocks.list.page1-limit8.json` | GET `/v1/product-stocks?limit=8` | AFMS-411 | 200 | Paging halaman 1 (FEFO) |
| `product-stocks.list.page2-limit8.json` | GET `/v1/product-stocks?limit=8&cursor={next_cursor}` | AFMS-411 | 200 | Paging halaman 2 |
| `product-stocks.list.sort-fifo.json` | GET `/v1/product-stocks?sort=fifo` | AFMS-411 | 200 | Urutan FIFO |
| `product-stocks.list.sort-newest.json` | GET `/v1/product-stocks?sort=newest` | AFMS-411 | 200 | Urutan Terbaru (number turun) |
| `product-stocks.list.condition-near-expiry.json` | GET `/v1/product-stocks?condition=near_expiry` | AFMS-411 | 200 | Chip Hampir kedaluwarsa (<= 7 hari; tanpa aging) |
| `product-stocks.list.condition-expired.json` | GET `/v1/product-stocks?condition=expired` | AFMS-411 | 200 | Chip Kedaluwarsa (days_to_expiry negatif) |
| `product-stocks.list.condition-out-of-stock.json` | GET `/v1/product-stocks?condition=out_of_stock` | AFMS-411 | 200 | Chip Habis |
| `product-stocks.list.condition-all.json` | GET `/v1/product-stocks?condition=all` | AFMS-411 | 200 | Chip Semua (13 stok termasuk habis) |
| `product-stocks.list.search-number.json` | GET `/v1/product-stocks?q=No.%2000021` | AFMS-411 | 200 | Pencarian nomor stok (No. 00021 / 00021 / 21 cocok) |
| `product-stocks.list.search-name.json` | GET `/v1/product-stocks?q=kaki` | AFMS-411 | 200 | Pencarian nama produk |
| `product-stocks.list.empty-filtered.json` | GET `/v1/product-stocks?q=ikan` | AFMS-411 | 200 | Kosong karena saringan/pencarian (summary tidak ikut q) |
| `product-stocks.list.empty-no-data.json` | GET `/v1/product-stocks?condition=all` | AFMS-411 | 200 | Kosong: belum ada stok sama sekali (condition=all tanpa q, total 0) |
| `product-stocks.list.error-403.json` | GET `/v1/product-stocks` | AFMS-411 | 403 | Peran tanpa inventory.view (abk) |
| `product-stocks.get.near-expiry.cold-storage.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Hampir kedaluwarsa (30002, No. 00021), cold-storage: HPP & nilai stok ada; aksi move/adjust/process |
| `product-stocks.get.near-expiry.farm-manager.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Stok sama, farm-manager: field uang DIHILANGKAN, allowed_actions [] |
| `product-stocks.get.near-expiry.finance.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Stok sama, finance: uang ada (finance.view), allowed_actions [] |
| `product-stocks.get.fefo-first.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Kedaluwarsa (30012), fefo_rank 1 pada Karkas Domba (banner FEFO kalimat kedua) |
| `product-stocks.get.unplaced.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Tanpa lokasi (30007): aksi place, HPP null (stock_value_amount 0), penerimaan manual tanpa sumber karkas |
| `product-stocks.get.reserved.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Dipesan (30009): aksi process tidak ada |
| `product-stocks.get.out-of-stock.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Habis (30011): fefo_rank null, aksi hanya adjust, ada mutasi process_out |
| `product-stocks.get.from-process.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Hasil proses (30010): mewarisi karkas & batch sumber, mutasi process_in |
| `product-stocks.get.many-movements.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 200 | Stok dengan 6 mutasi (30008): recent_movements hanya 5; sisanya lewat /movements |
| `product-stocks.get.error-404.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 404 | Stok tidak ada / farm lain |
| `product-stocks.get.error-403.json` | GET `/v1/product-stocks/{id}` | AFMS-412 | 403 | Peran tanpa inventory.view |
| `product-stocks.movements.json` | GET `/v1/product-stocks/{id}/movements` | AFMS-412 | 200 | Kartu stok lengkap 30008 (6 mutasi, terbaru dulu) |
| `product-stocks.movements.page1-limit3.json` | GET `/v1/product-stocks/{id}/movements?limit=3` | AFMS-412 | 200 | Halaman 1 |
| `product-stocks.movements.page2-limit3.json` | GET `/v1/product-stocks/{id}/movements?limit=3&cursor={next_cursor}` | AFMS-412 | 200 | Halaman 2 |
| `product-stocks.movements.single.json` | GET `/v1/product-stocks/{id}/movements` | AFMS-412 | 200 | Satu mutasi (30002) |
| `product-stocks.movements.error-404.json` | GET `/v1/product-stocks/{id}/movements` | AFMS-412 | 404 | Stok tidak ada |
| `product-stocks.move.json` | POST `/v1/product-stocks/{id}/move` | AFMS-412 (sheet Pindah Lokasi) | 200 | Pindah 30003 dari R1-A ke R2-B; mutasi transfer teratas. Body: to_location_id, note |
| `product-stocks.move.place.json` | POST `/v1/product-stocks/{id}/move` | AFMS-412 (sheet Tempatkan) | 200 | Tempatkan 30007 (from_location null) ke R2-B |
| `product-stocks.move.error-422-validation.json` | POST `/v1/product-stocks/{id}/move` | AFMS-412 (sheet Pindah Lokasi) | 422 | Lokasi tujuan kosong |
| `product-stocks.move.error-422-same-location.json` | POST `/v1/product-stocks/{id}/move` | AFMS-412 (sheet Pindah Lokasi) | 422 | Tujuan = lokasi sekarang |
| `product-stocks.move.error-422-location-not-found.json` | POST `/v1/product-stocks/{id}/move` | AFMS-412 (sheet Pindah Lokasi) | 422 | Lokasi tidak ada |
| `product-stocks.move.error-409-out-of-stock.json` | POST `/v1/product-stocks/{id}/move` | AFMS-412 (sheet Pindah Lokasi) | 409 | Stok habis (30011) |
| `product-stocks.move.error-403.json` | POST `/v1/product-stocks/{id}/move` | AFMS-412 (sheet Pindah Lokasi) | 403 | Peran tanpa inventory.manage (farm-manager, finance) |
| `product-stocks.adjust.decrease.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 200 | Kurangi 0,5 kg pada 30002 (alasan Susut penyimpanan); nilai stok dihitung ulang. Body: direction, qty_delta, weight_delta_g, date, reason |
| `product-stocks.adjust.increase.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 200 | Tambah 0,3 kg pada 30006 |
| `product-stocks.adjust.to-zero.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 200 | Kurangi seluruh stok 30003 -> status out_of_stock, fefo_rank null |
| `product-stocks.adjust.error-422-validation.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 422 | Selisih & alasan kosong |
| `product-stocks.adjust.error-422-insufficient-stock.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 422 | Pengurangan melebihi saldo |
| `product-stocks.adjust.error-422-period-closed.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 422 | Tanggal di periode tertutup |
| `product-stocks.adjust.error-422-date.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 422 | Tanggal melewati hari ini |
| `product-stocks.adjust.error-403.json` | POST `/v1/product-stocks/{id}/adjust` | AFMS-412 (sheet Penyesuaian Stok) | 403 | Peran tanpa inventory.manage |
| `product-stocks.process.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 201 | Proses seluruh stok 30003 menjadi 1 produk hasil (lokasi Sama dengan sumber); susut & rendemen. Body: processed_on, input_weight_g, note, outputs[] |
| `product-stocks.process.partial.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 201 | Proses sebagian 30002 (10,0 kg) menjadi 2 baris hasil di lokasi berbeda; qty bahan tidak berubah |
| `product-stocks.process.error-422-outputs-too-large.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 422 | Total hasil > berat bahan |
| `product-stocks.process.error-422-input-too-large.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 422 | Berat diproses > stok (validasi form) |
| `product-stocks.process.error-422-validation.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 422 | Form kosong: tanggal, berat bahan, hasil |
| `product-stocks.process.error-422-output-product.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 422 | Baris hasil terisi sebagian |
| `product-stocks.process.error-422-insufficient-stock.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 422 | Stok berubah sejak form dibuka |
| `product-stocks.process.error-409-reserved.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 409 | Stok bahan habis/dipesan (30009) |
| `product-stocks.process.error-422-period-closed.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 422 | processed_on di periode tertutup |
| `product-stocks.process.error-422-reference-not-found.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 422 | Lokasi hasil tidak ada |
| `product-stocks.process.error-403.json` | POST `/v1/product-stocks/{id}/process` | AFMS-413 | 403 | Peran tanpa inventory.manage |
| `warehouses.list.json` | GET `/v1/warehouses` | AFMS-407 | 200 | Terisi: 3 gudang, banner stok tanpa lokasi, kartu karkas segar menunggu (allowed_actions [receive]). Peran cold-storage/super-admin |
| `warehouses.list.view-only.json` | GET `/v1/warehouses` | AFMS-407 | 200 | Peran lihat-saja (farm-manager, finance): pending_batches[].allowed_actions kosong, tombol Terima & FAB hilang |
| `warehouses.list.filter-chiller.json` | GET `/v1/warehouses?type=chiller` | AFMS-407 | 200 | Chip Chiller (summary tidak ikut saringan tipe) |
| `warehouses.list.filter-freezer.json` | GET `/v1/warehouses?type=freezer` | AFMS-407 | 200 | Chip Freezer |
| `warehouses.list.no-pending.json` | GET `/v1/warehouses` | AFMS-407 | 200 | Tidak ada batch menunggu (kartu disembunyikan) |
| `warehouses.list.empty-no-data.json` | GET `/v1/warehouses` | AFMS-407 | 200 | Kosong: belum ada gudang |
| `warehouses.list.error-403.json` | GET `/v1/warehouses` | AFMS-407 | 403 | Peran tanpa inventory.view (abk) |
| `warehouses.get.cold-storage-utama.json` | GET `/v1/warehouses/{id}` | AFMS-408 | 200 | Cold Storage Utama (6001), semua lokasi, kartu stok per rak (FEFO), rak kosong = Kosong |
| `warehouses.get.cold-storage-utama.occupied.json` | GET `/v1/warehouses/{id}?occupancy=occupied` | AFMS-408 | 200 | Chip Lokasi terisi (angka kepala tidak berubah) |
| `warehouses.get.cold-storage-utama.empty.json` | GET `/v1/warehouses/{id}?occupancy=empty` | AFMS-408 | 200 | Chip Lokasi kosong (hanya R2-B) |
| `warehouses.get.chiller-cadangan.json` | GET `/v1/warehouses/{id}` | AFMS-408 | 200 | Chiller Cadangan (6002): berisi karkas kedaluwarsa & kepala domba |
| `warehouses.get.chiller-cadangan.empty-filtered.json` | GET `/v1/warehouses/{id}?occupancy=empty` | AFMS-408 | 200 | zones [] -> teks Tidak ada lokasi yang cocok. |
| `warehouses.get.freezer-1.json` | GET `/v1/warehouses/{id}` | AFMS-408 | 200 | Freezer 1 (33001) |
| `warehouses.get.error-404.json` | GET `/v1/warehouses/{id}` | AFMS-408 | 404 | Gudang tidak ada / farm lain |
| `warehouses.get.error-403.json` | GET `/v1/warehouses/{id}` | AFMS-408 | 403 | Peran tanpa inventory.view |
| `cold-storage-receipts.create.per-carcass.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 201 | Terima 2 karkas batch 32003 mode per_carcass -> 2 stok. Body: slaughter_batch_id, product_type_id, location_id, received_on, recording_mode, note, carcass_ids |
| `cold-storage-receipts.create.combined.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 201 | Mode combined -> 1 stok (qty 2). Skenario alternatif dari per-carcass (ID 30014 sama) |
| `cold-storage-receipts.create.no-location.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 201 | Tanpa lokasi (location null = Belum ditempatkan) |
| `cold-storage-receipts.create.warning-over-capacity.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 201 | Tersimpan dengan warnings[] location_over_capacity (skenario hipotetis) |
| `cold-storage-receipts.create.error-422-validation.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 422 | Form kosong |
| `cold-storage-receipts.create.error-422-date.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 422 | Tanggal terima di luar rentang |
| `cold-storage-receipts.create.error-422-note-too-long.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 422 | Catatan > 500 karakter |
| `cold-storage-receipts.create.error-422-reference-not-found.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 422 | Lokasi/produk/karkas tidak ditemukan |
| `cold-storage-receipts.create.error-409-batch-not-completed.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 409 | Batch belum completed |
| `cold-storage-receipts.create.error-409-already-received.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 409 | Karkas bukan fresh |
| `cold-storage-receipts.create.error-422-period-closed.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 422 | received_on di periode tertutup |
| `cold-storage-receipts.create.error-404-batch.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 404 | slaughter_batch_id tidak ada |
| `cold-storage-receipts.create.error-403.json` | POST `/v1/cold-storage-receipts` | AFMS-409 | 403 | Peran tanpa inventory.manage (farm-manager, finance) |
| `cold-storage-receipts.manual.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 201 | Penerimaan manual 6 set Kaki Domba 9,6 kg ke F1-B; production_date null, tanpa karkas. Body: product_type_id, qty, weight_g, received_on, expires_on, location_id, cost_per_kg_price, note |
| `cold-storage-receipts.manual.no-location.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 201 | Tanpa lokasi & tanpa HPP (cost_per_kg_price null, stock_value_amount 0) |
| `cold-storage-receipts.manual.warning-over-capacity.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 201 | Tersimpan + warnings[] location_over_capacity (95 kg ke rak 100 kg yang sudah berisi 8,6 kg) |
| `cold-storage-receipts.manual.error-422-validation.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 422 | Form kosong |
| `cold-storage-receipts.manual.error-422-too-small.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 422 | Nilai nol/negatif |
| `cold-storage-receipts.manual.error-422-dates.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 422 | Tanggal salah |
| `cold-storage-receipts.manual.error-422-reference-not-found.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 422 | Produk/lokasi tidak ditemukan |
| `cold-storage-receipts.manual.error-422-period-closed.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 422 | received_on di periode tertutup |
| `cold-storage-receipts.manual.error-403.json` | POST `/v1/cold-storage-receipts/manual` | AFMS-410 | 403 | Peran tanpa inventory.manage |
| `common.error-401-unauthenticated.json` | * `(semua endpoint)` | AFMS-014 | 401 | Token tidak ada/kedaluwarsa |
| `common.error-400-idempotency-key-missing.json` | POST `(semua endpoint 🔁)` | - | 400 | Idempotency-Key tidak dikirim |
| `common.error-409-idempotency-in-progress.json` | POST `(semua endpoint 🔁)` | - | 409 | Kunci sama masih diproses (Retry-After) |
| `common.error-422-idempotency-key-reused.json` | POST `(semua endpoint 🔁)` | - | 422 | Kunci sama, body beda (idempotency_key_reused) |
| `common.error-429-rate-limited.json` | * `(semua endpoint)` | AFMS-014 | 429 | Batas laju (Retry-After: 60) |
| `common.error-500-internal.json` | * `(semua endpoint)` | AFMS-014 | 500 | Galat tak terduga |
| `common.error-503-maintenance.json` | * `(semua endpoint)` | AFMS-014 | 503 | Pemeliharaan (Retry-After) |
| `common.error-403-farm-forbidden.json` | * `(semua endpoint)` | AFMS-014 | 403 | Bukan anggota farm di X-Farm-Id |
| `lookups.slaughter-candidates.json` | GET `/v1/lookups/slaughter-candidates` | AFMS-402 | 200 | Ternak siap potong (21 total; halaman 1 limit 20 bawaan) |
| `lookups.slaughter-candidates.page2.json` | GET `/v1/lookups/slaughter-candidates?cursor={next_cursor}` | AFMS-402 | 200 | Halaman 2 |
| `lookups.slaughter-candidates.filter-pen-k1.json` | GET `/v1/lookups/slaughter-candidates?pen_id=Kandang%201` | AFMS-402 | 200 | Chip kandang Kandang 1: page.total mengikuti saringan, available_total tetap |
| `lookups.slaughter-candidates.search.json` | GET `/v1/lookups/slaughter-candidates?q=0110` | AFMS-402 | 200 | Pencarian eartag |
| `lookups.slaughter-candidates.empty-filtered.json` | GET `/v1/lookups/slaughter-candidates?q=DMB-9999` | AFMS-402 | 200 | Kosong karena pencarian |
| `lookups.slaughter-candidates.empty-no-data.json` | GET `/v1/lookups/slaughter-candidates` | AFMS-402 | 200 | Kosong: tidak ada ternak yang bisa dipotong |
| `lookups.slaughter-candidates.error-403.json` | GET `/v1/lookups/slaughter-candidates` | AFMS-402 | 403 | Peran tanpa slaughter.manage |
| `lookups.receivable-slaughter-batches.json` | GET `/v1/lookups/receivable-slaughter-batches` | AFMS-407 | 200 | Batch completed yang masih punya karkas fresh |
| `lookups.receivable-slaughter-batches.empty.json` | GET `/v1/lookups/receivable-slaughter-batches` | AFMS-407 | 200 | Tidak ada batch menunggu |
| `lookups.warehouses.json` | GET `/v1/lookups/warehouses` | AFMS-409, 410 | 200 | Semua gudang |
| `lookups.warehouses.filter-freezer.json` | GET `/v1/lookups/warehouses?type=freezer` | AFMS-409, 410 | 200 | type=freezer |
| `lookups.storage-locations.json` | GET `/v1/lookups/storage-locations` | AFMS-409, 410, 412, 413 | 200 | Semua lokasi lintas gudang (urut gudang, kode) |
| `lookups.storage-locations.filter-warehouse.json` | GET `/v1/lookups/storage-locations?warehouse_id=6001` | AFMS-409, 410, 412, 413 | 200 | Per gudang (Cold Storage Utama) |
| `lookups.storage-locations.exclude-current.json` | GET `/v1/lookups/storage-locations?exclude_location_id=33101` | AFMS-412 (sheet Pindah) | 200 | Lokasi saat ini (R1-A) tidak ditampilkan |
| `lookups.storage-locations.search.json` | GET `/v1/lookups/storage-locations?q=R2` | AFMS-409, 410, 412, 413 | 200 | Pencarian kode lokasi |
| `lookups.storage-locations.empty-filtered.json` | GET `/v1/lookups/storage-locations?q=ZZ` | AFMS-409, 410, 412, 413 | 200 | Kosong karena pencarian |
| `lookups.product-types.json` | GET `/v1/lookups/product-types` | AFMS-409, 410, 413 | 200 | Semua jenis produk |
| `lookups.product-types.filter-category-karkas.json` | GET `/v1/lookups/product-types?category=Karkas` | AFMS-409 | 200 | category=Karkas (bawaan AFMS-409) |
| `lookups.product-types.search.json` | GET `/v1/lookups/product-types?q=kaki` | AFMS-410 | 200 | Pencarian nama |
| `lookups.product-types.empty-filtered.json` | GET `/v1/lookups/product-types?q=ikan` | AFMS-410 | 200 | Kosong karena pencarian |

Jumlah berkas JSON: **196**.

Endpoint yang tercakup (indeks dokumen kontrak §2): semua 24 baris — 6 batch (list, create, get, record-weight, complete, cancel), receivable-carcasses, carcasses (list, get), warehouses (list, get), cold-storage-receipts (create, manual), product-stocks (list, get, movements, move, adjust, process), dan 5 lookup (slaughter-candidates, receivable-slaughter-batches, warehouses, storage-locations, product-types).

## Asumsi

1. **Tanggal "hari ini"** = 13 Nov 2026 (bukan tanggal sistem), agar sama dengan contoh kontrak dan prototipe. FakeRepository sebaiknya menganggap hari ini = nilai ini, atau menghitung ulang `days_to_expiry`/status dari tanggal sungguhan (data berbasis tanggal akan bergeser).
2. **Gudang memakai ID `storages` dari `_shared.json`**: CS-1 "Cold Storage Utama" (tipe cold_storage) dan CS-2 "Chiller Cadangan" (chiller). Satu gudang tambahan "Freezer 1" (FRZ-1, freezer) dibuat baru (ID 33001) agar chip tipe Freezer punya isi. Nama "Chiller 1"/"R1-A" di contoh kontrak tidak dipakai sebagai nama gudang; kode rak (R1-A, R1-B, R2-A, R2-B, C1-A, C1-B, F1-A..F1-C) mengikuti prototipe.
3. **Ternak**: eartag/ID/kandang/blok/bobot terakhir dari `_shared.json`. Ternak yang sudah menjadi karkas masih berstatus `aktif` di `_shared.json` (milik domain 02); status "keluar (dipotong)" mereka perlu disamakan oleh domain 02. Bobot hidup saat potong = `latest_weight_g` shared. Ternak yang dijadwalkan potong/sudah dipotong dikeluarkan dari lookup `slaughter-candidates` (tersisa 21 dari 44). Batch dibatalkan 32005 melepas DMB-0099/0100/0101 sehingga mereka tetap tersedia.
4. **Jenis kelamin** memakai nilai shared (`jantan`/`betina`), bukan `male` di contoh kontrak. **Ras** (Garut/Merino/Texel) dan **pemasok** dummy dibuat di domain ini (shared tidak memuatnya); pemasok karkas memakai nama dari `suppliers` shared atau null.
5. **Peran vs izin**: finance hanya `inventory.view` (+`finance.view`) menurut RBAC.md, sehingga mendapat 403 pada `slaughter-batches`/`carcasses`; varian uang batch hanya ada untuk super-admin. Peran `management` dan `auditor` tidak punya izin terdefinisi → tidak dibuatkan varian (kemungkinan sama dengan farm-manager/finance lihat-saja).
6. **Summary gudang**: `stock_weight_g`/`stock_count` hanya menghitung stok **berlokasi** (jumlah baris gudang), mengikuti contoh angka kontrak (312,4 = 148,6 + 163,8). Ini bertentangan dengan kalimat kontrak #12 ("stok tanpa lokasi masuk summary"); stok tanpa lokasi dilaporkan lewat `unplaced_stock_count` saja.
7. **Pemisahan skenario**: berkas `create`/`process`/`manual` untuk ID stok baru (30014–30018) adalah **skenario alternatif** yang tidak saling digabung (mis. per-carcass vs combined memakai ID 30014 yang sama); data daftar/detail tidak mencerminkan hasil POST tersebut.
8. **Penerimaan sebelum selesai** (Asumsi #10 kontrak): hanya batch `completed` yang tampil di `summary.pending_batches` dan lookup `receivable-slaughter-batches` (batch 32003). Berkas `receivable-carcasses.not-completed` untuk batch 32002 menampilkan karkas fresh dengan `allowed_actions` kosong.
9. **Batch dibatalkan** (32005): kontrak tidak punya field alasan pembatalan di `SlaughterBatchDetail`; alasan tidak ditampilkan. Item tetap berstatus `scheduled` tetapi `allowed_actions` kosong.
10. **`cost` batch** (id 38001–38004, nomor `BYA-...`) adalah penanda biaya sistem milik domain Keuangan; ID/nomor di sini placeholder dan perlu diganti jika domain Keuangan punya data biaya Pemotongan sendiri.
11. **Karkas shipped** (31007, 31013, 31014): `shipments` pada detail stok selalu `[]` karena data pengiriman milik domain Penjualan; `storage` karkas terkirim/reject = null.
12. **Pesan galat bertanda ⚠ di kontrak** dipakai apa adanya. Pesan generik yang tidak tertulis di kontrak (forbidden, not_found, stale_version, period_closed, internal, maintenance, rate_limited, idempotensi) adalah **karangan dummy** — ganti dengan copy resmi AFMS-014 bila tersedia.
13. **`next_item_id`** pada record-weight = butir `scheduled` berikutnya setelah butir yang disimpan menurut urutan daftar (eartag), berputar ke awal bila tidak ada.
14. **Lookup `slaughter-candidates`**: tanpa varian `reason=sick` (shared tidak memuat ternak sakit/karantina). Hanya 3 chip tipe gudang yang ada; varian "kosong karena saringan" untuk daftar gudang tidak dibuat karena ketiga tipe berisi.
15. **Kapasitas rak**: Cold Storage Utama 125 kg/rak, Chiller Cadangan 100 kg/rak, Freezer 125 kg/rak.
16. **Request ID** galat memakai UUID `...0000039NNN` (rentang 39000–39999) agar tidak bentrok dengan entitas.

## ID yang dipakai domain lain

Domain 05 (Penjualan) dan lainnya boleh merujuk ID berikut (semuanya `01930000-0000-7000-8000-0000000NNNNN`).

### LOT / stok produk (`product_stock`, ID 30001–30013, rujukan "LOT")
Nomor LOT = field `number` (5 digit); aplikasi menambah awalan "No. ". Diurut FEFO.

| ID | Nomor LOT | Produk | Qty | Berat (g) | Lokasi | Diterima | Kedaluwarsa | Status (13 Nov) | Hari lagi |
|---|---|---|---|---|---|---|---|---|---|
| 30012 | 00010 | Karkas Domba (PRD-KRK) | 1 ekor | 19700 | C1-A · Chiller Cadangan | 2026-11-03 | 2026-11-07 | expired | -6 |
| 30011 | 00017 | Karkas Domba (PRD-KRK) | 0 ekor | 0 | R1-A · Cold Storage Utama | 2026-11-05 | 2026-11-10 | out_of_stock | -3 |
| 30001 | 00014 | Jeroan (PRD-JRN) | 1 pack | 18000 | R1-B · Cold Storage Utama | 2026-11-05 | 2026-11-12 | expired | -1 |
| 30002 | 00021 | Karkas Domba (PRD-KRK) | 1 ekor | 18200 | R1-A · Cold Storage Utama | 2026-11-09 | 2026-11-14 | near_expiry | 1 |
| 30003 | 00022 | Karkas Domba (PRD-KRK) | 1 ekor | 20600 | R1-A · Cold Storage Utama | 2026-11-09 | 2026-11-14 | near_expiry | 1 |
| 30004 | 00023 | Jeroan (PRD-JRN) | 1 pack | 22500 | R1-A · Cold Storage Utama | 2026-11-09 | 2026-11-23 | available | 10 |
| 30005 | 00018 | Kepala Domba (PRD-KPL) | 6 pcs | 13000 | R1-B · Cold Storage Utama | 2026-11-09 | 2026-12-09 | available | 26 |
| 30006 | 00019 | Kaki Domba (PRD-KKI) | 6 set | 12400 | R1-B · Cold Storage Utama | 2026-11-09 | 2026-12-09 | available | 26 |
| 30007 | 00024 | Kulit (PRD-KLT) | 6 pcs | 9000 | Belum ditempatkan | 2026-11-11 | 2026-12-11 | available | 28 |
| 30013 | 00026 | Kepala Domba (PRD-KPL) | 4 pcs | 8600 | C1-B · Chiller Cadangan | 2026-11-12 | 2026-12-12 | available | 29 |
| 30008 | 00012 | Daging Domba Potong (PRD-DGG) | 1 pcs | 48000 | F1-A · Freezer 1 | 2026-10-22 | 2027-01-20 | available | 68 |
| 30010 | 00025 | Daging Domba Potong (PRD-DGG) | 1 pcs | 12400 | F1-C · Freezer 1 | 2026-11-06 | 2027-02-04 | available | 83 |
| 30009 | 00016 | Daging Domba Potong (PRD-DGG) | 1 pcs | 40000 | R2-A · Cold Storage Utama | 2026-11-09 | 2027-02-07 | reserved | 86 |

Catatan penjualan: stok **00010 (30012)** sudah kedaluwarsa (karkas, rak C1-A) dan **00014 (30001)** kedaluwarsa kemarin; **00021 (30002)** dan **00022 (30003)** hampir kedaluwarsa (karkas, 1 hari lagi) — dipakai untuk demonstrasi FEFO (urutan keluar: 00010 → 00021 → 00022 per jenis produk Karkas Domba). **00016 (30009)** berstatus `reserved` (dipesan sales order aktif — domain 05 yang menentukan pesanannya). **00017 (30011)** habis. Stok baru hasil skenario POST (30014–30018) bukan bagian data dasar.

### Karkas (ID 31001–31014)

| ID | Nomor | Eartag | Status | Batch | Berat hidup (g) | Berat karkas (g) | Stok / lokasi |
|---|---|---|---|---|---|---|---|
| 31001 | KARKAS-2026-11-0005 | DMB-0114 | stored | POTONG-2026-11-0003 (32003) | 36000 | 18200 | stok 00021 (30002) · R1-A |
| 31002 | KARKAS-2026-11-0006 | DMB-0115 | stored | POTONG-2026-11-0003 (32003) | 41000 | 20600 | stok 00022 (30003) · R1-A |
| 31003 | KARKAS-2026-11-0007 | DMB-0116 | fresh | POTONG-2026-11-0003 (32003) | 46000 | 23500 | - |
| 31004 | KARKAS-2026-11-0008 | DMB-0117 | fresh | POTONG-2026-11-0003 (32003) | 29000 | 14400 | - |
| 31005 | KARKAS-2026-11-0004 | DMB-0118 | processed | POTONG-2026-11-0002 (32006) | 34000 | 17700 | stok 00017 (30011) |
| 31006 | KARKAS-2026-11-0001 | DMB-0119 | stored | POTONG-2026-11-0001 (32007) | 39000 | 19700 | stok 00010 (30012) · C1-A |
| 31007 | KARKAS-2026-11-0002 | DMB-0120 | shipped | POTONG-2026-11-0001 (32007) | 44000 | 22400 | - |
| 31008 | KARKAS-2026-11-0003 | DMB-0121 | rejected | POTONG-2026-11-0001 (32007) | 27000 | 13900 | - |
| 31009 | KARKAS-2026-11-0009 | DMB-0122 | fresh | POTONG-2026-11-0004 (32002) | 32000 | 16200 | - |
| 31010 | KARKAS-2026-11-0010 | DMB-0123 | fresh | POTONG-2026-11-0004 (32002) | 37000 | 18800 | - |
| 31011 | KARKAS-2026-11-0011 | DMB-0124 | fresh | POTONG-2026-11-0007 (32004) | 42000 | 21400 | - |
| 31012 | KARKAS-2026-11-0012 | DMB-0125 | fresh | POTONG-2026-11-0007 (32004) | 47000 | 23800 | - |
| 31013 | KARKAS-2026-10-0021 | DMB-0102 | shipped | POTONG-2026-10-0008 (32008) | 42000 | 21300 | - |
| 31014 | KARKAS-2026-10-0022 | DMB-0103 | shipped | POTONG-2026-10-0008 (32008) | 47000 | 23700 | - |

### Batch potong (ID 32001–32009)

| ID | Nomor | Status | Tanggal potong | Alasan | Ekor | Dipotong |
|---|---|---|---|---|---|---|
| 32001 | POTONG-2026-11-0005 | scheduled | 2026-11-15 | sale | 5 | 0 |
| 32002 | POTONG-2026-11-0004 | slaughtering | 2026-11-13 | sale | 6 | 2 |
| 32003 | POTONG-2026-11-0003 | completed | 2026-11-09 | sale | 4 | 4 |
| 32004 | POTONG-2026-11-0007 | carcass_recorded | 2026-11-13 | sale | 2 | 2 |
| 32005 | POTONG-2026-11-0006 | cancelled | 2026-11-14 | sale | 3 | 0 |
| 32006 | POTONG-2026-11-0002 | completed | 2026-11-05 | sick | 1 | 1 |
| 32007 | POTONG-2026-11-0001 | completed | 2026-11-02 | sale | 3 | 3 |
| 32008 | POTONG-2026-10-0008 | completed | 2026-10-28 | sale | 2 | 2 |
| 32009 | POTONG-2026-11-0009 | scheduled | 2026-11-16 | sale | 4 | 0 |

32009 (`POTONG-2026-11-0009`) hanya muncul pada respons `slaughter-batches.create.json` (batch baru, bukan bagian daftar). Penjualan yang merujuk karkas: 31003/31004 (fresh, menunggu diterima), 31007/31013/31014 (sudah terkirim).

### Jenis produk (ID 34001–34006)
- 34001 · PRD-KRK · Karkas Domba · kategori Karkas · satuan ekor · masa simpan 5 hari
- 34002 · PRD-DGG · Daging Domba Potong · kategori Daging · satuan pcs · masa simpan 90 hari
- 34003 · PRD-KPL · Kepala Domba · kategori By-product · satuan pcs · masa simpan 30 hari
- 34004 · PRD-KKI · Kaki Domba · kategori By-product · satuan set · masa simpan 30 hari
- 34005 · PRD-JRN · Jeroan · kategori By-product · satuan pack · masa simpan 14 hari
- 34006 · PRD-KLT · Kulit · kategori By-product · satuan pcs · masa simpan 30 hari

### Gudang & lokasi
- Gudang: 6001 (CS-1, Cold Storage Utama; dari `_shared.json`), 6002 (CS-2, Chiller Cadangan; dari `_shared.json`), 33001 (FRZ-1, Freezer 1; baru).
- Lokasi rak: 33101 R1-A, 33102 R1-B, 33103 R2-A, 33104 R2-B, 33111 C1-A, 33112 C1-B, 33121 F1-A, 33122 F1-B, 33123 F1-C.

### Rentang ID milik domain ini
30001–30018 stok produk · 31001–31015(+31021–31026 hipotetis di respons record-weight) karkas · 32001–32009 batch · 33001 gudang baru, 33101–33123 lokasi · 34001–34006 jenis produk · 35001+ butir batch (35100–35103 butir batch baru) · 36001–36999 mutasi stok · 38001–38004 biaya (placeholder) · 39001+ request_id galat.
