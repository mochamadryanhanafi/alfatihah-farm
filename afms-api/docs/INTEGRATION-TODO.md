# INTEGRATION-TODO — status integrasi lintas domain (dikelola koordinator)

Diperbarui 26 Nov 2026 setelah seluruh 300 endpoint ada di satu pohon kode dan **uji penuh lulus** (`go test ./... -timeout 60m`, `internal/app` ±16 menit di mesin tanpa beban). Versi sebelumnya adalah daftar kerja gelombang 1; yang sudah selesai kini dipisahkan dari yang masih terbuka.

Status: ☑ selesai dan teruji · ◐ sebagian · ☐ terbuka.

## 1. Ringkasan
- 300/300 endpoint punya handler nyata di PostgreSQL. Smoke ke biner nyata (DB kosong → migrasi + seed dev → login 4 peran → 102 GET): tanpa respons 5xx.
- Web (SvelteKit) dijalankan terhadap API ini: 96 halaman × 4 peran tanpa 5xx, tanpa data contoh, ABK tanpa rupiah.
- Belum terbukti: beban/performa, `-race`, surel/notifikasi dorong nyata, penyimpanan berkas selain disk lokal, pekerja latar di produksi, Docker compose, deploy Cloudflare + VPS nyata, migrasi data dari aplikasi Laravel lama (W-18).

## 2. Selesai
### Adaptor lintas domain (`internal/app/adapters_*.go`, `wire_*.go`)
- ☑ **Ternak → keuangan/gudang/penjualan/kandang** (`adapters_ternak.go`): `keuangan.Livestock`, `gudang.Livestock`, `penjualan.Livestock`, `kandang.Livestock`, `ternak.Commitments`. Aktif hanya bila FK lintas domain terpasang (produksi / `testdb.NewIntegration`); uji modul terisolasi memakai fake.
- ☑ **Kandang/tim/biaya** (`adapters_places.go`): `ternak.{Places,Transfers.CreateAuto,Parties,Medicines}`, `tim.Places`, `keuangan.Pens`, `kandang.{Variance,Placements}`; modul `selisih` + migrasi 0830 (dokumen `SELISIH-…` handover & pengiriman); `expense.Refs` Postgres.
- ☑ **Penjualan/gudang/notifikasi** (`adapters_misc.go`): `penjualan.{Products,Carcasses,Revenue→keuangan.PostRevenue/VoidRevenue,Notifier,Files}`, `keuangan.Products`, notifier ternak/tim, `admincore.{EmployeeDirectory,DomainStats,NumberRegistry,URLSigner}`, penomoran dokumen lewat `admincore.NextNumber` (hook `docseq.SetFormatter`), autentikator token API `afms_pat_…` (WA-7).
- ☑ **Eksportir/peringatan/koreksi** (`adapters_exporters.go`): 13 resource ekspor, `WarningSource`, `RevenueCorrection` (`keuangan.PostCorrection`, migrasi 0790).
- ☑ Pemasangan: `App.Handler()` melayani `/files/`, `/files/uploads/`, `/dokumen-files/`; `StartAdminToolsWorker` dijalankan di `cmd/api`; adaptor tim/kandang dipasang di `wire_tim.go`/`wire_kandang.go`.
- ☑ **FK lintas domain** migrasi 0900 (constraint `*_xfk`, dilepas hanya oleh `testdb.New`); `handovers.variance_id` kini ber-FK ke `variance_documents`.

### Gelombang 2 (agregat baca) dan operasi tulis lintas domain
- ☑ home, dashboard, dokumen (PDF stdlib + label QR), master data generik (21 dataset, migrasi 0820), laporan (44 laporan, CSV/XLSX/PDF stdlib).
- ☑ impor (migrasi 0860), operasi penjualan void/batal/revisi (0870), mitra tulis + settlement (0880), gaji + mutasi terima/selesai (0890).
- ☑ Lookup generik dataset master data baru (`lookups_masterdata.go`).

### Platform
- ☑ Batas body 1 MiB tidak lagi memotong unggahan multipart (kini 12 MiB; kontrak 5 MB gambar / 10 MB PDF). **Dulu unggahan foto/PDF > 1 MiB gagal 400 di produksi.**
- ☑ Tujuan unggahan `import_file`, `company_logo`, `signature`.
- ☑ `config.Load` kini menghormati `AFMS_AUTO_MIGRATE` (bawaan aktif di dev). **Dulu API dev gagal start di basis data kosong.**
- ☑ `apperr.Internal` memetakan pelanggaran pemicu "terkunci Sales Order" ke 409 (bukan 500).
- ☑ Login PBKDF2 cepat untuk uji (`auth.UseFastHashingForTests`).
- ☑ Fix zona waktu batas tanggal settlement/kontrak mitra (tanggal kalender, bukan jam).
- ☑ Respons detail dilengkapi sesuai kontrak (gaji, mutasi, mitra, kontrak, dokumen penjualan, biaya/pendapatan/pembayaran `allowed_actions`).

## 3. Masih terbuka (teknis)
- ☐ **`tim_place_refs`**: tabel + `CachePlaces` + seed-nya tidak dipakai di produksi (adaptor nyata membaca `pens`/`blocks`), tetapi uji modul tim terisolasi masih memakainya dan migrasi lama tidak boleh diubah. Buang lewat migrasi baru + ubah uji tim bila ingin bersih.
- ☐ **Hash idempotensi multipart**: boundary acak membuat replay dengan form baru gagal (`idempotency_key_reused`); kontrak minta hash dari `purpose` + checksum berkas.
- ☐ **Penjadwal latar**: panggil berkala `umum.Service.PurgeUnattachedUploads`, `idem.Postgres.PurgeExpired`, `impor.Service.PurgeExpired`, retensi notifikasi 90 hari, pekerja outbox (`umum.TopicNotify`). Yang berjalan baru pekerja admintools.
- ☐ **`audit.Entry`**: tambah `ip`, `user_agent`, `reason`, `record_label` (kini di `changes` kunci `_label`/`_reason`; ip/user_agent null). Entri tanpa `farm_id` (login) tak muncul di Audit Trail.
- ☐ **`period.IsClosed` — celah penutupan pertama**: bila baris periode belum ada, `FOR SHARE` tak mengunci apa pun. Perbaikan: `INSERT … ON CONFLICT DO NOTHING` baris periode terbuka sebelum `FOR SHARE`.
- ◐ **`expense.PostSystem` nominal bertanda**: sisi pendapatan selesai (`PostCorrection`); sisi biaya belum — `PostExpense` (adjustment) tidak menyalin `pen_id`, sehingga Profitabilitas per kandang tidak ikut terkoreksi di sisi biaya.
- ☐ **`POST /v1/exports` `resource=profitability format=pdf`** → 501 (xlsx/csv jalan). Replay ekspor sinkron mengembalikan URL lama (kedaluwarsa ≤ 5 menit, tidak ditandatangani ulang).
- ◐ **Ternak terkunci SO vs batch potong**: pemicu DB menolak dan kini dijawab 409; `gudang.CreateBatch` belum memeriksanya lebih dulu (galat datang dari pemicu, bukan validasi ramah).
- ☐ Respons `GET` yang belum seragam: `GET /v1/revenues/{id}` tidak ada di desain (aksi pendapatan hanya di daftar); ledger mitra belum memuat `source {type,id,number}` (data ada di `partner_ledger_entries.source_ref`).
- ☐ Kontrak ↔ kode: `lookups/stock-items` mengabaikan `category` (yang jalan `kind`), `lookups/blocks` mengabaikan `type`, `lookups/employees` mengirim `placement` di level item (kontrak: `extra.placement`), `item-sources/livestock?exclude_sales_order_id` tidak memuat ternak milik draft itu, tidak ada lookup pengguna per farm untuk penerima serah terima (kontrak 03 A26), pesan 409 mutasi ternak terkunci SO tidak menyebut Sales Order.
- ☐ Kontrak `docs/endpoints/06` §4.9 mendaftar `allowed_actions` Payroll hanya approve/pay/view_slip; `edit`/`cancel` berasal dari 07 §6.17.3. Kontrak 05 §4.6 menyatakan `InvoiceDetail` tanpa `version`/`items[].id` (kini ditambahkan).
- ☐ Master `animal-types` belum terhubung ke ternak (tak ada `livestock.animal_type`), sehingga harga bawaan ternak di SO selalu kosong; `kpi_definitions` belum dibaca modul tim (bobot 40/30/30 konstanta di kode).
- ☐ Seed: tidak ada blok karantina, invoice, surat jalan, atau pengiriman; peran `cold_storage`/`management`/`auditor` belum di `devRoles`.
- ☐ Selaraskan: `PostRevenue` pada pendapatan void mengembalikan `ErrRevenueVoided` (beda dari `expense.PostSystem` yang menghidupkan ulang); stok produk tanpa lokasi tidak masuk `summary.stock_weight_g` gudang.
- ☐ Teknis kecil: kursor berbasis offset di beberapa daftar (bisa bergeser saat data baru masuk); potensi deadlock langka `delete-movement` vs hapus pembelian dan pembatalan SO vs keberangkatan pengiriman (urutan kunci berbeda, belum terbukti).

## 4. Keputusan produk terbuka
1. **Izin peran `management` / `cold-storage` / `auditor`** (W-3) dan **matriks izin seed**: manager di seed memegang `payroll.view` sehingga melihat gaji dan rupiah (bertentangan dengan aturan "manager tanpa rupiah"); Finance memegang `period.adjust`; `period.approve` hanya super admin; `export.run` belum di matriks.
2. **Laporan Farm Manager**: 36 dari 43 (keputusan konservatif §6 no. 2 kontrak 06); butuh daftar `required_permissions` resmi.
3. **Rumus settlement mitra (WA-22)**: bagi hasil `share_ratio.second`% × penjualan ternak kontrak, potongan biaya per kategori, klaim disetujui; `first`=farm, `second`=mitra (WA-14); klaim **tidak dihitung ganda** (deviasi sadar dari 07 §6.14.4); settlement net ≤ 0 langsung `paid`.
4. **Keterkaitan ternak ↔ kontrak mitra**: tabel `partner_contract_livestock` + kontrak lama memakai jendela tanggal; alternatif `livestock.contract_id`.
5. **Timbang massal**: web mengirim satu `POST /v1/weighings` per ternak (tidak atomik); butuh `POST /v1/weighings/bulk` atau terima perilaku ini.
6. **Bobot KPI** 40/30/30 (kontrak 40/25/25 tak berjumlah 100); `score_tone` ≥85/≥70; `bonus_score` belum memengaruhi skor.
7. **Dashboard/beranda**: `attention.pending_approvals` (kematian `reported` + gaji `draft`, hanya super admin); `animal_type_id` dipetakan ke `breed_id`; kode ternak diturunkan dari eartag; scan hanya mencocokkan eartag (tak ada kolom RFID).
8. **Hapus fisik** draft SO/nota timbang dan customer (tabel tanpa soft-delete; jejak di audit).
9. Pembatalan pembayaran tidak membalik pendapatan (pendapatan diakui saat invoice terbit); batal pengiriman in-transit menghapus catatan KELUAR dan tidak membuka kembali karantina.
10. Kerugian kematian tidak diposting ke Keuangan (Q-04); pemberian pakan tidak memposting Biaya (A6); selang jadwal timbang 14 hari (Q-06); status bayar pembelian belum diteruskan ke Pengeluaran.
11. `user.manage` tak boleh mengelola user dengan izin di atasnya; batas eskalasi PATCH role; `require_task_proof` dan `operations.slaughter_ready_weight_g` ada di kontrak tetapi tidak di DESIGN §12.1.

## 5. Konfigurasi & operasional
- ☑ Env berkas: `AFMS_FILE_SIGNING_KEY` (**wajib tetap di produksi**; kosong = acak per proses), `AFMS_PUBLIC_BASE_URL`, `AFMS_UPLOAD_DIR`, `AFMS_WEB_URL`/`AFMS_WEB_BASE_URL` (salah satu cukup) → `.env.example`, `docker-compose.yml`, `afms.sh init`.
- ☑ `afms.sh migrate` kompatibel dengan migrator Go (tabel `schema_migrations` yang sama); API dev menerapkan migrasi sendiri saat start.
- ☐ Adapter Node membatasi body 512 KB (`BODY_SIZE_LIMIT`): atur (≥ 12M) saat deploy Node; Cloudflare punya batas sendiri.
- ☐ Docker compose belum pernah dijalankan (Docker tidak ada di mesin pengembangan); hanya diperiksa isinya.
- ☐ Uji penuh ±16–40 menit: pertimbangkan membagi paket `internal/app` atau berbagi basis data templat agar CI tidak lambat.

## 6. Audit keamanan & kecocokan mobile (2 Des 2026)
Dijalankan terhadap **biner API nyata** di PostgreSQL kosong + seed dev. Rincian kecocokan mobile: `MOBILE-ALIGNMENT.md`.

**Terbukti aman (diuji):**
- ☑ Tanpa token → 401 pada **semua** 294 rute non-publik; farm asing → 403; tanpa `X-Farm-Id` → 400 (matriks 300 rute × 4 peran).
- ☑ **Nol kebocoran RBAC**: peran tanpa izin rute selalu 403 (termasuk wildcard `domain.*`).
- ☑ IDOR antar-farm (pengguna anggota dua farm meminta ID farm A dari konteks farm B): 53 dari 53 ID data nyata → 404. Yang terbaca hanya katalog global (definisi laporan) dan **peran** (tabel `roles` global tanpa `farm_id` — lihat catatan di bawah).
- ☑ Injeksi SQL buta berbasis waktu: 279.620 permintaan (164 rute GET × 341 nama parameter × 5 payload `pg_sleep`) → 0 respons 5xx, 0 respons tertunda yang dapat direproduksi.
- ☑ `govulncheck ./...`: tidak ada kerentanan (kode, dependensi, stdlib; Go 1.27.4).
- ☑ Kredensial tersimpan sebagai hash: sandi PBKDF2-SHA256 600.000 iterasi, token sesi/API/undangan hash. Token akses 15 menit.
- ☑ Penyaji berkas: percobaan traversal dan tanda tangan palsu → 403/404 tanpa isi berkas.

**Diperbaiki:**
- ☑ **Tanpa header keamanan sama sekali** → kini `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Cache-Control: no-store` + `X-Frame-Options`/CSP `frame-ancestors` untuk `/v1`, HSTS bila HTTPS (`internal/app/secheaders.go`, uji `TestSech*`).
- ☑ `GET /v1/expenses/{id}` dengan ID bukan UUID → 500; kini 404.
- ☑ **`AFMS_ENV` bawaan `dev`** (lupa mengatur di produksi = migrasi otomatis + seed/akun contoh di basis data produksi) → bawaan kini **`prod`**; dev harus eksplisit.
- ☑ Peringatan awal untuk pengaturan produksi berisiko (`cmd/api/warnings.go`): `AFMS_FILE_SIGNING_KEY`/`AFMS_PUBLIC_BASE_URL` kosong, `AFMS_DEV_PASSWORD` terisi, `sslmode=disable`, tanpa `AFMS_EDGE_SECRET`/`AFMS_TRUSTED_PROXIES`.

**Masih terbuka:**
- ☐ **Peran global antar-farm**: `roles` tidak punya `farm_id`; admin dengan `role.manage` di farm B mengubah peran yang juga dipakai farm A. Aman untuk satu farm; putuskan sebelum multi-farm sungguhan.
- ☐ IDOR 13 rute detail yang daftarnya kosong di seed (kesehatan, kematian, keluar, pakan, serah terima, mutasi, biaya, performa, adjustment, impor, job, master-data, template) belum diuji dengan data nyata; kini bisa karena data pembanding sudah dibuat agen (lihat `MOBILE-ALIGNMENT.md`).
- ☐ **`Accept-Language` didokumentasikan tetapi tidak diimplementasikan**: pesan galat selalu Indonesia (terjemahan EN harus di klien).
- ☐ `home_variant` peran diabaikan untuk peran kustom (varian dari kode peran tetap).
- ☐ Pembatas laju hanya terverifikasi pada login; endpoint sensitif lain (ganti sandi, terima undangan) belum diuji.
- ☐ Tidak diuji: serangan beban/DoS, enumerasi akun lewat waktu respons, kebijakan CORS (tidak dipasang; tidak dibutuhkan klien native, web memakai BFF).
