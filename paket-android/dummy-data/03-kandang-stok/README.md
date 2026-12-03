# Data dummy 03 — Kandang & Stok

Kontrak: `afms-api/docs/endpoints/03-kandang-stok.md` + `API-CONVENTIONS.md`. Layar AFMS-201–209 dan 301–310. Data fiktif. Sumber ID bersama: `../_shared.json`. Dibuat oleh generator (bukan disunting tangan); 188 berkas JSON.

Tiap berkas = badan respons HTTP persis (`{"data":…}`, `{"data":[…],"page":…,"summary":…}`, atau `{"error":…}`). Penamaan: `<resource>.<op>[.<varian>].json`. Respons sukses `204` (`POST /v1/stock-purchases/{id}/delete`) tidak punya badan, jadi tidak ada berkas sukses; hanya berkas galatnya.

## Konvensi & peran

- **Hari ini = `2026-11-13`** (mengikuti prototipe), zona +07:00. "Bulan ini" = 1–13 Nov 2026; "minggu ini" = 9–13 Nov.
- Varian ABK memakai akhiran **`.role-abk`** (bukan `.abk`): `validate.js` bersama menandai kunci seperti `page.total`, `total_qty`, `remaining`, `paid_date` sebagai "uang" pada berkas `.abk.`, padahal bukan. Isi varian `.role-abk` dijamin tanpa field uang (dicek skrip validasi domain ini).
- Peran uang: berkas tanpa akhiran = Farm Manager/Super Admin (punya `master.view`/`master.manage`, uang ada). **Finance** punya `master.view` tetapi bukan `master.manage` dan tidak punya `feed.*` → `stock-purchases.list.finance` (baca-saja) dan `403` untuk endpoint stok/pakan (`stock-items.list.error-forbidden`). ABK: tanpa `master.view` → `403` di Pembelian; stok/pakan tanpa rupiah.
- Field 💰 untuk ABK **dihilangkan** (bukan null/0), termasuk `summary.usage_value_amount`, `summary.stock_value_amount`, `summary.total_value_amount`, `meta.last_price` di lookup, dan `value_amount`/`supplier_name`/`invoice_no` pada baris Pembelian di Kartu Stok.
- Setiap contoh POST sukses adalah **respons atas aksi baru** dan tidak ikut dihitung di daftar/populasi/stok berkas GET (kecuali dinyatakan: `handovers.create` = butir terakhir `handovers.list`).

## Berkas ↔ endpoint ↔ layar ↔ varian

| Berkas | Method + path | Layar | Varian |
|---|---|---|---|
| `pens.list.json` | GET `/v1/pens` | AFMS-201 | Terisi (semua peran; tanpa rupiah) |
| `pens.list.search.json` | GET `/v1/pens?q=Kandang 2` | AFMS-201 | Pencarian cocok 1 (summary tetap seluruh farm) |
| `pens.list.empty-search.json` | GET `/v1/pens?q=zzz` | AFMS-201 | Kosong karena saringan/pencarian |
| `pens.list.empty.json` | GET `/v1/pens` | AFMS-201 | Kosong: belum ada kandang |
| `pens.get.K1.json` | GET `/v1/pens/{id}` | AFMS-202 | Terisi — Kandang 1 |
| `pens.get.K2.json` | GET `/v1/pens/{id}` | AFMS-202 | Terisi — Kandang 2 |
| `pens.get.K3.json` | GET `/v1/pens/{id}` | AFMS-202 | Terisi — Kandang 3 |
| `pens.get.error-404.json` | GET `/v1/pens/{id}` | AFMS-202 | Galat 404 not_found |
| `blocks.list.json` | GET `/v1/blocks` | AFMS-201 (tampilan Blok kosong) | Semua blok (12) |
| `blocks.list.pen-k2.json` | GET `/v1/blocks?pen_id={K2}` | AFMS-201 | Saringan kandang |
| `blocks.list.empty-filter.json` | GET `/v1/blocks?is_empty=true` | AFMS-201 (Blok kosong) | Kosong karena saringan — tidak ada blok kosong ("Tidak ada blok kosong di kandang ini.") |
| `blocks.list.by-code.json` | GET `/v1/blocks?code=K2-A1` | Hasil Scan QR | Cocok persis kode blok |
| `blocks.list.by-code-notfound.json` | GET `/v1/blocks?code=K9-Z9` | Hasil Scan QR | Kode tidak dikenal |
| `blocks.get.K1-A1.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K1-A1 |
| `blocks.get.K1-A2.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K1-A2 |
| `blocks.get.K1-B1.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K1-B1 |
| `blocks.get.K1-B2.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K1-B2 |
| `blocks.get.K2-A1.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K2-A1 |
| `blocks.get.K2-A2.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K2-A2 |
| `blocks.get.K2-B1.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K2-B1 |
| `blocks.get.K2-B2.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K2-B2 |
| `blocks.get.K3-A1.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K3-A1 |
| `blocks.get.K3-A2.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K3-A2 |
| `blocks.get.K3-B1.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K3-B1 |
| `blocks.get.K3-B2.json` | GET `/v1/blocks/{id}` | AFMS-203 | Terisi — K3-B2 |
| `blocks.get.error-404.json` | GET `/v1/blocks/{id}` | AFMS-203 | Galat 404 not_found |
| `transfers.list.json` | GET `/v1/transfers` | AFMS-204 | Terisi — bulan ini (10 mutasi) |
| `transfers.list.type-pen.json` | GET `/v1/transfers?type=pen` | AFMS-204 | Saringan jenis Kandang (summary tetap) |
| `transfers.list.type-animal.json` | GET `/v1/transfers?type=animal` | AFMS-204 | Saringan jenis Hewan |
| `transfers.list.empty-filter.json` | GET `/v1/transfers?type=block&block_id={K3-A1}` | AFMS-204 | Kosong karena saringan |
| `transfers.list.empty.json` | GET `/v1/transfers` | AFMS-204 | Kosong: belum ada mutasi |
| `transfers.list.sent-last-month.json` | GET `/v1/transfers?period=last_month&status=sent` | AFMS-204 | Mutasi lama berstatus Dikirim |
| `transfers.get.block.json` | GET `/v1/transfers/{id}` | AFMS-206 | Mutasi Blok (3 ekor) |
| `transfers.get.pen.json` | GET `/v1/transfers/{id}` | AFMS-206 | Mutasi Kandang |
| `transfers.get.animal.json` | GET `/v1/transfers/{id}` | AFMS-206 | Mutasi Hewan, alasan Lainnya + keterangan |
| `transfers.get.sent.json` | GET `/v1/transfers/{id}` | AFMS-206 | Status Dikirim (banner mutasi lama; butir in_transit) |
| `transfers.get.error-404.json` | GET `/v1/transfers/{id}` | AFMS-206 | Galat 404 |
| `transfers.candidates.block.json` | GET `/v1/transfers/candidates?type=block&source_pen_id={K2}&source_block_id={K2-A2}` | AFMS-205 (langkah 2) | Terisi — Dari Kandang 2 · A2 |
| `transfers.candidates.pen.json` | GET `/v1/transfers/candidates?type=pen&source_pen_id={K1}` | AFMS-205 | Mutasi Kandang — seluruh kandang asal |
| `transfers.candidates.animal-all.json` | GET `/v1/transfers/candidates?type=animal&scope=all` | AFMS-205 | Mutasi Hewan scope=all, halaman 1 dari 3 |
| `transfers.candidates.animal-all.page3.json` | GET `/v1/transfers/candidates?type=animal&scope=all&cursor=…` | AFMS-205 | Halaman terakhir (4 butir) |
| `transfers.candidates.animal-quarantined-empty.json` | GET `/v1/transfers/candidates?type=animal` | AFMS-205 | Kosong: tidak ada ternak dikarantina (scope bawaan) |
| `transfers.candidates.error-validation.json` | GET `/v1/transfers/candidates` | AFMS-205 | Galat 422: parameter wajib kosong |
| `transfers.create.json` | POST `/v1/transfers` | AFMS-205 (Simpan Mutasi) | Berhasil 201 (contoh baru; tidak ada di daftar/populasi) |
| `transfers.create.error-validation.json` | POST `/v1/transfers` | AFMS-205 | Galat validasi (semua galat sekaligus) |
| `transfers.create.error-same-pen.json` | POST `/v1/transfers` | AFMS-205 | Galat validasi: tujuan = kandang asal (jenis pen) |
| `transfers.create.error-quarantine-block.json` | POST `/v1/transfers` | AFMS-205 | Galat 422 (ILUSTRATIF: _shared belum punya blok karantina) |
| `transfers.create.error-quarantine-reason.json` | POST `/v1/transfers` | AFMS-205 | Galat 422 alasan karantina ke blok biasa |
| `transfers.create.error-capacity.json` | POST `/v1/transfers` | AFMS-205 | Galat 422 kapasitas blok tujuan (K2-A1 isi 4/12, sisa 8) |
| `transfers.create.error-not-found.json` | POST `/v1/transfers` | AFMS-205 | Galat 422 ternak tidak ditemukan |
| `transfers.create.error-conflict.json` | POST `/v1/transfers` | AFMS-205 | Galat 409 ternak sudah berpindah |
| `handovers.list.json` | GET `/v1/handovers` | AFMS-207 | Terisi (semua, period=all) |
| `handovers.list.has-difference.json` | GET `/v1/handovers?has_difference=true` | AFMS-207 | Chip "Hanya yang berselisih" (summary tetap) |
| `handovers.list.pen-k3.json` | GET `/v1/handovers?pen_id={K3}` | AFMS-207 | Saringan kandang |
| `handovers.list.empty-filter.json` | GET `/v1/handovers?shift_id={Malam}&has_difference=true` | AFMS-207 | Kosong karena saringan ("Tidak ada selisih") |
| `handovers.list.empty.json` | GET `/v1/handovers` | AFMS-207 | Kosong: belum ada serah terima |
| `handovers.get.json` | GET `/v1/handovers/{id}` | AFMS-209 | Berselisih −1 (ada dokumen SELISIH) |
| `handovers.get.match.json` | GET `/v1/handovers/{id}` | AFMS-209 | Sesuai (variance null) |
| `handovers.get.positive.json` | GET `/v1/handovers/{id}` | AFMS-209 | Selisih +1 |
| `handovers.get.block.json` | GET `/v1/handovers/{id}` | AFMS-209 | Per blok (bukan seluruh kandang) |
| `handovers.get.error-404.json` | GET `/v1/handovers/{id}` | AFMS-209 | Galat 404 |
| `handovers.create.json` | POST `/v1/handovers` | AFMS-208 | Berhasil 201 dengan selisih −1 (= butir terakhir daftar) |
| `handovers.create.match.json` | POST `/v1/handovers` | AFMS-208 | Berhasil 201 hitung sesuai (variance null) |
| `handovers.create.error-validation.json` | POST `/v1/handovers` | AFMS-208 | Galat validasi |
| `handovers.create.error-reference.json` | POST `/v1/handovers` | AFMS-208 | Galat 422 rujukan tidak ada |
| `feedings.list.today.json` | GET `/v1/feedings` | AFMS-308 | Terisi, hari ini (Farm Manager / Super Admin; uang ada di summary) |
| `feedings.list.today.role-abk.json` | GET `/v1/feedings` | AFMS-308 | Terisi, hari ini (ABK: tanpa field uang) |
| `feedings.list.this-month.json` | GET `/v1/feedings?period=this_month` | AFMS-308 | Bulan ini, halaman 1 (20 dari 39) |
| `feedings.list.this-month.page2.json` | GET `/v1/feedings?period=this_month&cursor=…` | AFMS-308 | Bulan ini, halaman 2 (19 terakhir) |
| `feedings.list.today.pen-k2.json` | GET `/v1/feedings?pen_id={K2}` | AFMS-308 | Saringan kandang (summary ikut saringan) |
| `feedings.list.empty-filter.json` | GET `/v1/feedings?time_slot=night` | AFMS-308 | Kosong karena saringan |
| `feedings.list.empty.json` | GET `/v1/feedings` | AFMS-308 | Kosong: belum ada catatan pakan |
| `feedings.get.json` | GET `/v1/feedings/{id}` | AFMS-310 | Terisi (Farm Manager; 3 jenis pakan) |
| `feedings.get.role-abk.json` | GET `/v1/feedings/{id}` | AFMS-310 | ABK: tanpa avg_price/value_amount/total_value_amount |
| `feedings.get.evening.json` | GET `/v1/feedings/{id}` | AFMS-310 | Pakan sore (12 Nov) |
| `feedings.get.deleted.json` | GET `/v1/feedings/{id}` | AFMS-310 | Seluruh baris dihapus (is_deleted=true; hipotetis) |
| `feedings.get.error-404.json` | GET `/v1/feedings/{id}` | AFMS-310 | Galat 404 |
| `feedings.form.json` | GET `/v1/feedings/form` | AFMS-309 | Data awal (ABK Dimas, kandang penempatan K1) |
| `feedings.form.no-placement.json` | GET `/v1/feedings/form` | AFMS-309 | Pengguna tanpa penempatan kandang (default_pen null) |
| `feedings.create.json` | POST `/v1/feedings` | AFMS-309 | Berhasil 201 (Farm Manager; nilai Rp 96.250; contoh baru, tidak ada di daftar) |
| `feedings.create.role-abk.json` | POST `/v1/feedings` | AFMS-309 | Berhasil 201 (ABK; tanpa nilai) |
| `feedings.create.error-insufficient-stock.json` | POST `/v1/feedings` | AFMS-309 | Galat 422 stok tidak cukup (seluruh permintaan ditolak) |
| `feedings.create.error-validation.json` | POST `/v1/feedings` | AFMS-309 | Galat validasi |
| `feedings.create.error-not-feed.json` | POST `/v1/feedings` | AFMS-309 | Galat 422 item bukan pakan |
| `feedings.create.error-period-closed.json` | POST `/v1/feedings` | AFMS-309 | Galat 422 periode ditutup (teks pesan = ASUMSI) |
| `feedings.create.error-inactive-item.json` | POST `/v1/feedings` | AFMS-309 | Galat 409 item nonaktif |
| `feedings.remove-item.json` | POST `/v1/feedings/{id}/remove-item` | AFMS-310 (Hapus catatan) | Berhasil 200 — baris Silase dihapus; total dihitung ulang |
| `feedings.remove-item.error-validation.json` | POST `/v1/feedings/{id}/remove-item` | AFMS-310 | Galat validasi alasan kosong |
| `feedings.remove-item.error-conflict.json` | POST `/v1/feedings/{id}/remove-item` | AFMS-310 | Galat 409 baris sudah dihapus |
| `feedings.remove-item.error-line-not-found.json` | POST `/v1/feedings/{id}/remove-item` | AFMS-310 | Galat 422 baris tidak ditemukan |
| `feedings.remove-item.error-period-closed.json` | POST `/v1/feedings/{id}/remove-item` | AFMS-310 | Galat 422 periode ditutup |
| `feedings.remove-item.error-404.json` | POST `/v1/feedings/{id}/remove-item` | AFMS-310 | Galat 404 |
| `stock-items.list.json` | GET `/v1/stock-items` | AFMS-301 | Terisi, hari ini (Farm Manager/Super Admin; uang ada) |
| `stock-items.list.role-abk.json` | GET `/v1/stock-items` | AFMS-301 | Terisi, hari ini (ABK; tanpa rupiah) |
| `stock-items.list.this-month.json` | GET `/v1/stock-items?period=this_month` | AFMS-301 | Bulan ini (Farm Manager) |
| `stock-items.list.this-month.role-abk.json` | GET `/v1/stock-items?period=this_month` | AFMS-301 | Bulan ini (ABK; tanpa rupiah) |
| `stock-items.list.below-minimum.json` | GET `/v1/stock-items?below_minimum=true` | AFMS-301 | Chip "Stok rendah" (Menipis + Habis); summary tetap |
| `stock-items.list.category-obat.json` | GET `/v1/stock-items?category_id={Obat}` | AFMS-301 | Chip kategori Obat |
| `stock-items.list.inactive.json` | GET `/v1/stock-items?status=inactive` | AFMS-301 | Item nonaktif |
| `stock-items.list.search.json` | GET `/v1/stock-items?q=vitamin` | AFMS-301 | Pencarian cocok |
| `stock-items.list.empty-filter.json` | GET `/v1/stock-items?q=zzz` | AFMS-301 | Kosong karena saringan/pencarian |
| `stock-items.list.empty.json` | GET `/v1/stock-items` | AFMS-301 | Kosong: belum ada item |
| `stock-items.list.error-forbidden.json` | GET `/v1/stock-items` | AFMS-301 | Galat 403 (peran tanpa feed.view, mis. finance/cold-storage) |
| `stock-items.get.kons.json` | GET `/v1/stock-items/{id}` | AFMS-302 / 305 / 306 / 307 | Detail Konsentrat (Farm Manager) |
| `stock-items.get.vitamin.json` | GET `/v1/stock-items/{id}` | AFMS-302 / 305 / 306 / 307 | Detail Vitamin B-Kompleks (Farm Manager) |
| `stock-items.get.ampas-menipis.json` | GET `/v1/stock-items/{id}` | AFMS-302 / 305 / 306 / 307 | Detail Ampas Tahu (Farm Manager) |
| `stock-items.get.povidone-habis.json` | GET `/v1/stock-items/{id}` | AFMS-302 / 305 / 306 / 307 | Detail Povidone Iodine (Farm Manager) |
| `stock-items.get.jerami-nonaktif.json` | GET `/v1/stock-items/{id}` | AFMS-302 / 305 / 306 / 307 | Detail Jerami Fermentasi (Farm Manager) |
| `stock-items.get.kons.role-abk.json` | GET `/v1/stock-items/{id}` | AFMS-302 / 306 | ABK: tanpa avg_price/last_price/stock_value_amount (pakan) |
| `stock-items.get.vitamin.role-abk.json` | GET `/v1/stock-items/{id}` | AFMS-302 / 306 / 307 | ABK: non-pakan, ada aksi record_usage |
| `stock-items.get.error-404.json` | GET `/v1/stock-items/{id}` | AFMS-302 | Galat 404 |
| `stock-items.create.json` | POST `/v1/stock-items` | AFMS-305 (Item Baru) | Berhasil 201 (stok 0, status Habis) |
| `stock-items.create.error-validation.json` | POST `/v1/stock-items` | AFMS-305 | Galat validasi |
| `stock-items.create.error-package.json` | POST `/v1/stock-items` | AFMS-305 | Galat validasi kemasan |
| `stock-items.create.error-duplicate.json` | POST `/v1/stock-items` | AFMS-305 | Galat 409 duplikat nama |
| `stock-items.create.error-forbidden.json` | POST `/v1/stock-items` | AFMS-305 | Galat 403 (ABK tanpa master.manage) |
| `stock-items.update.json` | PATCH `/v1/stock-items/{id}` | AFMS-305 (Ubah Item) | Berhasil 200 — min_qty Ampas Tahu 50→30 (status jadi Aman) |
| `stock-items.update.error-stale.json` | PATCH `/v1/stock-items/{id}` | AFMS-305 | Galat 409 stale_version |
| `stock-items.update.error-unit-locked.json` | PATCH `/v1/stock-items/{id}` | AFMS-305 | Galat 422 satuan terkunci |
| `stock-items.update.error-last-price.json` | PATCH `/v1/stock-items/{id}` | AFMS-305 | Galat 400: last_price tidak diterima |
| `stock-items.update.error-duplicate.json` | PATCH `/v1/stock-items/{id}` | AFMS-305 | Galat 409 duplikat nama |
| `stock-items.daily.json` | GET `/v1/stock-items/{id}/daily` | AFMS-302 (Per Hari) | Konsentrat, minggu ini (5 hari) |
| `stock-items.daily.this-month.json` | GET `/v1/stock-items/{id}/daily?period=this_month` | AFMS-302 | Konsentrat, bulan ini (13 hari) |
| `stock-items.daily.vitamin.json` | GET `/v1/stock-items/{id}/daily` | AFMS-302 | Vitamin B-Kompleks, minggu ini |
| `stock-items.daily.error-404.json` | GET `/v1/stock-items/{id}/daily` | AFMS-302 | Galat 404 |
| `stock-items.movements.json` | GET `/v1/stock-items/{id}/movements` | AFMS-302 (Transaksi) | Konsentrat, minggu ini (Farm Manager) |
| `stock-items.movements.role-abk.json` | GET `/v1/stock-items/{id}/movements` | AFMS-302 | ABK: baris Pembelian tanpa nilai/supplier/nota; tanpa aksi hapus pembelian |
| `stock-items.movements.purchase-adjustment.json` | GET `/v1/stock-items/{id}/movements?period=this_month&type=purchase,adjustment` | AFMS-302 | Saringan Pembelian+Penyesuaian bulan ini |
| `stock-items.movements.vitamin.json` | GET `/v1/stock-items/{id}/movements?period=this_month` | AFMS-302 | Vitamin B-Kompleks, bulan ini (6 pemakaian) |
| `stock-items.movements.empty-filter.json` | GET `/v1/stock-items/{id}/movements?type=adjustment` | AFMS-302 | Kosong karena saringan (tak ada penyesuaian minggu ini) |
| `stock-items.movements.empty.json` | GET `/v1/stock-items/{id}/movements?period=this_month` | AFMS-302 | Kosong: Dedak Padi belum punya transaksi pakan (belum ada data) |
| `stock-items.adjustments.create.json` | POST `/v1/stock-items/{id}/adjustments` | AFMS-306 | Berhasil 201 (Farm Manager; nilai Rp 15.000) |
| `stock-items.adjustments.create.role-abk.json` | POST `/v1/stock-items/{id}/adjustments` | AFMS-306 | Berhasil 201 (ABK; tanpa value_amount) |
| `stock-items.adjustments.create.error-validation.json` | POST `/v1/stock-items/{id}/adjustments` | AFMS-306 | Galat validasi |
| `stock-items.adjustments.create.error-same-qty.json` | POST `/v1/stock-items/{id}/adjustments` | AFMS-306 | Galat 422 fisik = sistem |
| `stock-items.adjustments.create.error-stale.json` | POST `/v1/stock-items/{id}/adjustments` | AFMS-306 | Galat 409 stok sistem berubah |
| `stock-items.adjustments.create.error-period-closed.json` | POST `/v1/stock-items/{id}/adjustments` | AFMS-306 | Galat 422 periode ditutup |
| `stock-items.usages.create.json` | POST `/v1/stock-items/{id}/usages` | AFMS-307 | Berhasil 201 (Farm Manager; Rp 700) |
| `stock-items.usages.create.role-abk.json` | POST `/v1/stock-items/{id}/usages` | AFMS-307 | Berhasil 201 (ABK; tanpa value_amount) |
| `stock-items.usages.create.error-validation.json` | POST `/v1/stock-items/{id}/usages` | AFMS-307 | Galat validasi |
| `stock-items.usages.create.error-insufficient-stock.json` | POST `/v1/stock-items/{id}/usages` | AFMS-307 | Galat 422 stok tidak cukup |
| `stock-items.usages.create.error-feed-item.json` | POST `/v1/stock-items/{id}/usages` | AFMS-307 | Galat 422 item kategori Pakan |
| `stock-items.usages.create.error-inactive.json` | POST `/v1/stock-items/{id}/usages` | AFMS-307 | Galat 409 item nonaktif |
| `stock-items.usages.create.error-period-closed.json` | POST `/v1/stock-items/{id}/usages` | AFMS-307 | Galat 422 periode ditutup |
| `stock-items.delete-movement.json` | POST `/v1/stock-items/{id}/delete-movement` | AFMS-302 (Hapus transaksi) | Berhasil 200 — hapus pemberian pakan 12 kg (420 → 432) |
| `stock-items.delete-movement.error-validation.json` | POST `/v1/stock-items/{id}/delete-movement` | AFMS-302 | Galat validasi alasan kosong |
| `stock-items.delete-movement.error-insufficient-stock.json` | POST `/v1/stock-items/{id}/delete-movement` | AFMS-302 | Galat 422: hapus pembelian 500 kg padahal sisa 420 |
| `stock-items.delete-movement.error-conflict.json` | POST `/v1/stock-items/{id}/delete-movement` | AFMS-302 | Galat 409 sudah dihapus |
| `stock-items.delete-movement.error-not-found.json` | POST `/v1/stock-items/{id}/delete-movement` | AFMS-302 | Galat 422 transaksi tidak ditemukan |
| `stock-items.delete-movement.error-forbidden.json` | POST `/v1/stock-items/{id}/delete-movement` | AFMS-302 | Galat 403 ABK menghapus baris Pembelian |
| `stock-items.delete-movement.error-period-closed.json` | POST `/v1/stock-items/{id}/delete-movement` | AFMS-302 | Galat 422 periode ditutup |
| `stock-purchases.list.json` | GET `/v1/stock-purchases` | AFMS-304 | Terisi, bulan ini (Farm Manager) |
| `stock-purchases.list.unpaid.json` | GET `/v1/stock-purchases?status=unpaid` | AFMS-304 | Chip Belum Dibayar (summary tetap) |
| `stock-purchases.list.paid.json` | GET `/v1/stock-purchases?status=paid` | AFMS-304 | Chip Sudah Dibayar (summary tetap) |
| `stock-purchases.list.finance.json` | GET `/v1/stock-purchases` | AFMS-304 | Finance (master.view tanpa master.manage): baca-saja, allowed_actions kosong |
| `stock-purchases.list.supplier-sejahtera.json` | GET `/v1/stock-purchases?supplier_id={CV Pakan Sejahtera}` | AFMS-304 | Saringan supplier (summary ikut saringan ini) |
| `stock-purchases.list.empty-filter.json` | GET `/v1/stock-purchases?period=last_month` | AFMS-304 | Kosong karena saringan periode |
| `stock-purchases.list.empty.json` | GET `/v1/stock-purchases` | AFMS-304 | Kosong: belum ada pembelian |
| `stock-purchases.list.error-forbidden.json` | GET `/v1/stock-purchases` | AFMS-304 | Galat 403 ABK (tanpa master.view) |
| `stock-purchases.create.json` | POST `/v1/stock-purchases` | AFMS-303 | Berhasil 201 — Dedak Padi 4 karung (200 kg); contoh baru, tidak ada di daftar |
| `stock-purchases.create.error-validation.json` | POST `/v1/stock-purchases` | AFMS-303 | Galat validasi |
| `stock-purchases.create.error-paid-date.json` | POST `/v1/stock-purchases` | AFMS-303 | Galat validasi: status Sudah Dibayar tanpa tanggal bayar |
| `stock-purchases.create.error-package.json` | POST `/v1/stock-purchases` | AFMS-303 | Galat 422 satuan kemasan tidak ada |
| `stock-purchases.create.error-period-closed.json` | POST `/v1/stock-purchases` | AFMS-303 | Galat 422 periode ditutup |
| `stock-purchases.create.error-inactive-item.json` | POST `/v1/stock-purchases` | AFMS-303 | Galat 409 item nonaktif |
| `stock-purchases.create.error-forbidden.json` | POST `/v1/stock-purchases` | AFMS-303 | Galat 403 ABK/Finance (tanpa master.manage) |
| `stock-purchases.mark-paid.json` | POST `/v1/stock-purchases/{id}/mark-paid` | AFMS-304 (dialog) | Berhasil 200 — Konsentrat 11 Nov ditandai dibayar |
| `stock-purchases.mark-paid.error-conflict.json` | POST `/v1/stock-purchases/{id}/mark-paid` | AFMS-304 | Galat 409 sudah dibayar |
| `stock-purchases.mark-paid.error-future-date.json` | POST `/v1/stock-purchases/{id}/mark-paid` | AFMS-304 | Galat validasi tanggal bayar masa depan |
| `stock-purchases.mark-paid.error-404.json` | POST `/v1/stock-purchases/{id}/mark-paid` | AFMS-304 | Galat 404 |
| `stock-purchases.delete.error-validation.json` | POST `/v1/stock-purchases/{id}/delete` | AFMS-304 (hapus) | Galat validasi alasan kosong (berhasil = 204 tanpa badan) |
| `stock-purchases.delete.error-insufficient-stock.json` | POST `/v1/stock-purchases/{id}/delete` | AFMS-304 | Galat 422 stok sudah terpakai |
| `stock-purchases.delete.error-conflict.json` | POST `/v1/stock-purchases/{id}/delete` | AFMS-304 | Galat 409 sudah dihapus |
| `stock-purchases.delete.error-period-closed.json` | POST `/v1/stock-purchases/{id}/delete` | AFMS-304 | Galat 422 periode ditutup |
| `stock-purchases.delete.error-forbidden.json` | POST `/v1/stock-purchases/{id}/delete` | AFMS-304 | Galat 403 tanpa master.manage |
| `lookups.pens.json` | GET `/v1/lookups/pens` | AFMS-205, 208, 303, 307, 309, filter | Terisi |
| `lookups.blocks.k2.json` | GET `/v1/lookups/blocks?pen_id={K2}` | AFMS-208 (hitung buta), 309, filter | Tanpa with_occupancy (form Serah Terima) |
| `lookups.blocks.k2.occupancy.json` | GET `/v1/lookups/blocks?pen_id={K2}&with_occupancy=true` | AFMS-205 | Dengan with_occupancy (Buat Mutasi) |
| `lookups.blocks.k1.occupancy.json` | GET `/v1/lookups/blocks?pen_id={K1}&with_occupancy=true` | AFMS-205 | Dengan with_occupancy, Kandang 1 |
| `lookups.blocks.k3.occupancy.json` | GET `/v1/lookups/blocks?pen_id={K3}&with_occupancy=true` | AFMS-205 | Dengan with_occupancy, Kandang 3 |
| `lookups.blocks.error-validation.json` | GET `/v1/lookups/blocks` | AFMS-205, 208, 309 | Galat 422 pen_id kosong |
| `lookups.stock-items.json` | GET `/v1/lookups/stock-items` | AFMS-303, filter 304/308, menu Penyesuaian | Item aktif (Farm Manager; meta.last_price ada) |
| `lookups.stock-items.role-abk.json` | GET `/v1/lookups/stock-items` | Filter 308, menu Penyesuaian | ABK: tanpa meta.last_price |
| `lookups.stock-items.is-feed.json` | GET `/v1/lookups/stock-items?is_feed=true` | AFMS-308/309 (pilih pakan) | Hanya kategori Pakan |
| `lookups.stock-categories.json` | GET `/v1/lookups/stock-categories` | AFMS-301 (chip), 305 | Terisi |
| `lookups.suppliers.json` | GET `/v1/lookups/suppliers` | AFMS-303, 305, filter 304 | Terisi (supplier aktif) |
| `lookups.suppliers.error-forbidden.json` | GET `/v1/lookups/suppliers` | AFMS-303 | Galat 403 ABK (tanpa master.view) |
| `lookups.shifts.json` | GET `/v1/lookups/shifts` | AFMS-208, filter 207 | Terisi |

## Ringkasan hitung (hasil validasi)

- Populasi: K1=16, K2=16, K3=12 → total 44 ekor (= jumlah di `_shared.json`); per blok K1/K2: 4 ekor, K3: 3 ekor; tidak ada blok kosong (`empty_block_count: 0`). Cocok dengan `blocks.get.*`, `pens.get.*`, `pens.list`, `blocks.list`.
- Mutasi bulan ini: 10 (pen 3, block 5, animal 2), 22 ekor dipindahkan; lokasi ternak tiap mutasi cocok dengan blok di `_shared.json` (divalidasi di generator).
- Serah terima: 14 (hari ini 2, selisih bulan ini 3). `system_count` dihitung dari populasi historis (membalik mutasi sesudah tanggal serah terima).
- Pembelian: 10 baris, total Rp 6.900.000 (belum dibayar 4.010.000, sudah dibayar 2.890.000), 6 supplier.
- Pemberian pakan: 39 catatan bulan ini (1.222,5 kg); hari ini 3 catatan = 93 kg, Rp 250.200 (Rumput Odot 54, Konsentrat 33, Silase 6 — sama dengan prototipe).
- Stok: 10 item aktif + 1 nonaktif; nilai stok Rp 5.517.000; 2 item di bawah minimum (Ampas Tahu = Menipis, Povidone Iodine = Habis).
- Buku besar stok (Kartu Stok) dibangun dari pembelian, pemberian pakan, pemakaian, dan penyesuaian 1–13 Nov: tidak pernah minus, stok akhir tiap item = `on_hand_qty`, penyesuaian Konsentrat = 87,5 → 85 (seperti prototipe).
- `page.total`/`summary` dihitung dari isi; `feedings.list.this-month` dan `transfers.candidates.animal-all` dipecah per halaman (`has_more`/`next_cursor`); `total` = seluruh butir, bukan isi halaman.
- Verifikasi: `node validate.js` (bersama) → 0 galat untuk folder ini; skrip cek domain (ID, populasi, ringkasan, tanpa uang di `.role-abk`) → OK.

## Asumsi

1. **Pengguna**: nama prototipe (Agus, Slamet, Dian Prasetyo) diganti pengguna `_shared.json`: ABK = Dimas Aryanto; Farm Manager Hadi Prasetyo (juga PIC pembelian). Petugas pakan K1/K3 = Dimas, K2 = Hadi. `employees` di `_shared` tak punya akun dan tidak dipakai.
2. **Kesehatan & karantina**: `_shared` tidak punya status kesehatan/blok karantina → semua ternak `healthy`, `sick_count=0`, `is_quarantine=false`, `quarantine_effect=none` di semua mutasi, kandidat `scope=quarantined` kosong. Galat "blok karantina" (`transfers.create.error-quarantine-block`) bersifat **ilustratif** (menyebut blok K1). Domain Kesehatan perlu menetapkan blok karantina bila ingin varian ini nyata.
3. **Breed** semua `Garut` (breed tidak ada di `_shared`); `last_weighing_date` = 2026-11-10; `weighed_count` = populasi; `avg/max/min_weight_g` dari `latest_weight_g` shared.
4. Karena tak ada blok kosong, tampilan "Blok kosong" memakai `blocks.list.empty-filter` (daftar kosong); tidak ada detail blok kosong.
5. **Mutasi lama "Dikirim"** (`MUTASI-2026-10-0014`, 30 Okt, K2→K3): dua ternak (DMB-0094, DMB-0096) masih di blok asal (sesuai `_shared`), `result=in_transit`, `allowed_actions:["receive"]` (diabaikan mobile).
6. **Mutasi** hanya memindahkan ternak ke blok tempat ternak itu berada di `_shared`; tiap ternak dipindah paling banyak sekali. `created_at` mutasi = pagi hari tanggal mutasi.
7. **Serah terima**: tiga shift (Pagi 06–14, Siang 14–22, Malam 22–06); daftar bawaan `period=all`. Catatan Sakit/Karantina/Mati hanya pengamatan. Butir daftar memuat `sick_count/quarantine_count/dead_count/created_at` (ada di tabel skema, tidak di contoh daftar) dan tanpa `issue/follow_up/notes/variance`.
8. **Candidates `type=animal`**: `summary.source_population` = total ternak aktif seluruh farm (kontrak tidak mendefinisikannya untuk jenis ini).
9. **Stok**: stok awal tiap item dihitung mundur dari stok akhir (sisa prototipe: Konsentrat 420, Rumput 180, Silase 640, Ampas 35, Obat Cacing 12, Povidone 0, Vitamin 180, Mineral 6). Item tambahan: Dedak Padi (250 kg), Probiotik Ternak (8 botol), Jerami Fermentasi (nonaktif). Harga rata-rata tetap per item. Nilai keluar = `qty × avg_price`.
10. Jadwal pakan: tiap hari tiga catatan (K1/K2/K3); 12 Nov berslot Sore ("Pakan sore") seperti prototipe; Ampas Tahu dipakai 7 Nov (K3, 8 kg) dan 10 Nov (K1, 7 kg). Total bulanan 1.222,5 kg berbeda dari angka prototipe (1.284) karena dibuat konsisten dari buku besar.
11. Pembelian: pemasok baru (Kelompok Tani Subur, Pabrik Tahu Barokah, Toko Tani Jaya, Apotek Ternak Sehat) memakai ID domain ini; tanggal/jumlah sebagian digeser dari prototipe agar stok tidak minus. Satu baris per pembelian; `cost.number` `BIAYA-2026-11-0012…0021` (Konsentrat 11 Nov = 0021 seperti prototipe); contoh pembelian baru = `BIAYA-2026-11-0022`.
12. Teks galat yang tidak tertulis di kontrak ditebak: `forbidden` "Anda tidak memiliki akses ke halaman ini.", `not_found` "Data tidak ditemukan.", `period_closed` "Periode akuntansi untuk tanggal ini sudah ditutup.", `stale_version` (item) "Data sudah diubah pengguna lain. Muat ulang untuk melihat versi terbaru." Aplikasi memetakan dari kode, bukan teks (KONV §6).
13. `code` field untuk pesan ⚠ yang tidak menyebutnya dipilih: `too_large` (stok kurang), `not_allowed`, `invalid`, `duplicate`, `not_found`.
14. `request_id` galat memakai UUID urut 29001+.

## ID yang dipakai domain lain

Semua ID baru di rentang 20000–29999 dengan pola `01930000-0000-7000-8000-0000000NNNNN`.

| Entitas | ID | Catatan |
|---|---|---|
| Item stok | Konsentrat=20101, Rumput Odot=20102, Silase Jagung=20103, Ampas Tahu=20104, Obat Cacing=20105, Povidone Iodine=20106, Vitamin B-Kompleks=20107, Mineral Blok=20108, Dedak Padi=20109, Probiotik Ternak=20110, Jerami Fermentasi=20111 | kode PKN-001…011 |
| Kategori stok | Pakan 20001, Obat 20002, Vitamin 20003, Suplemen/Mineral 20004, Lainnya 20005 | |
| Pembelian | 20601–20610 | |
| Biaya hasil posting pembelian (domain Keuangan) | 22001–22010, nomor BIAYA-2026-11-0012…0021 (22011 = 0022 contoh baru) | Domain Keuangan sebaiknya memuat baris ini (sumber Sistem) |
| Pergerakan stok | 20501–… | |
| Pemberian pakan | 20301–20339 (PAKAN-2026-11-0001…0039); contoh baru 20340 (0040) | |
| Baris pakan | 20401–… | |
| Pemakaian non-pakan | 20801–20815 | |
| Penyesuaian | 20701 (8 Nov, Konsentrat) | |
| Mutasi | 20901–20910 (MUTASI-2026-11-0001…0010); contoh baru 20911 (0011); mutasi lama Dikirim 20990 (MUTASI-2026-10-0014) | Domain Ternak: riwayat lokasi tiap ternak harus selaras |
| Serah terima | 21001–21014 (SERAH-TERIMA-2026-11-0001…0014) | |
| Dokumen selisih (domain Variance) | SELISIH-2026-11-0001=21101 (dari 0005), SELISIH-2026-11-0002=21102 (dari 0009), SELISIH-2026-11-0003=21103 (dari 0014) | Domain Variance sebaiknya memuat ketiganya |
| Shift | Pagi 21201, Siang 21202, Malam 21203 | |
| Supplier baru | Kelompok Tani Subur 20201, Pabrik Tahu Barokah 20202, Toko Tani Jaya 20203, Apotek Ternak Sehat 20204 | Supplier `_shared` yang dipakai: CV Pakan Sejahtera, CV Pakan Nusantara |

Jumlah ID milik domain ini yang muncul di berkas: 318.

## Catatan untuk lead

- `validate.js` bersama: pola `MONEY_KEYS` terlalu luas (`total`, `remaining`, `paid`) sehingga berkas `.abk.` yang memuat `page.total` gagal; varian ABK di sini dinamai `.role-abk`. Disarankan mempersempit pola atau mengecualikan `page.total`, `*_count`, `*_qty`, `paid_date`.
- Blok karantina belum ada di `_shared` (asumsi 2).
