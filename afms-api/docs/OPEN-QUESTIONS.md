# OPEN-QUESTIONS.md — Keputusan yang masih terbuka

Desain endpoint diturunkan dari spesifikasi layar; spesifikasi itu tidak menjawab semua hal yang dibutuhkan sebuah API. Setiap dokumen `endpoints/NN-*.md` menutup dengan bagian **Asumsi & pertanyaan** (bertanda ⚠) — sekitar 100 butir secara keseluruhan. Berkas ini merangkum yang **paling menentukan**; sisanya baca di dokumen modulnya. Kolom *Default* adalah yang sudah dipakai di desain sampai ada jawaban.

## A. Izin dan siapa melihat rupiah — putuskan dulu, berdampak ke semua modul

| # | Pertanyaan | Default di desain | Dokumen |
|---|---|---|---|
| A1 | Daftar izin resmi peran `management`, `cold_storage`, `auditor` | diandaikan per modul; **bukan** daftar resmi | semua, `PERMISSIONS.md` |
| A2 | Izin `domain.manage` / `domain.approve` yang di data contoh hanya ada lewat wildcard, plus izin baru `inventory.manage` dan `audit.view` | dipakai apa adanya | `PERMISSIONS.md` |
| A3 | **Farm Manager dan rupiah.** Beberapa artboard menampilkan rupiah ke Farm Manager (piutang customer, nilai stok, HPP produk, kerugian kematian, harga beli ternak), padahal ia tidak punya `finance.view` | **konservatif: tidak dikirim**, kecuali tiga pengecualian yang dibuat dokumen modul: rupiah stok/pembelian juga dibuka `master.view`, kerugian kematian juga dibuka `mortality.approve`, HPP/nilai stok produk juga dibuka `inventory.manage` — sahkan atau cabut agar aturannya satu | 02, 03, 04, 05 |
| A4 | Laporan untuk Farm Manager: spesifikasi menyebut 43 laporan termasuk yang serba-rupiah | kolom uang dihilangkan dan laporan serba-rupiah disembunyikan → ia melihat kurang dari 43 | 06 |
| A5 | Tugas: ABK punya `task.manage` di data contoh, padahal verifikasi/tolak hanya untuk bukan-ABK | verifikasi/tolak/buat/ubah/batal/buka-lagi mensyaratkan `task.manage` **dan** `employee.manage` | 06 |
| A6 | ABK dan Pembelian persediaan: `RBAC.md` memberi aksi cepat *Pembelian*, rincian layar melarang | mengikuti rincian layar: ABK → `403` | 03 |
| A7 | Bolehkah ABK membuka slip gajinya sendiri | tidak (tanpa `payroll.view`) | 01, 06 |
| A8 | Nilai kewajiban mitra & tab Ledger | hanya `finance.view` | 06 |

## B. Aturan bisnis lintas modul

| # | Pertanyaan | Default di desain | Dokumen |
|---|---|---|---|
| B1 | Kapan ternak berstatus *keluar* pada penjualan: saat submit SO, saat invoice terbit, atau saat pengiriman berangkat | saat **berangkat**; ternak & karkas terkunci sejak draft, stok produk *dipesan* saat submit | 05 |
| B2 | Sales Order berstatus *Diajukan*: disubmit dari HP atau menunggu persetujuan di web | API mengizinkan submit dari `proposed`; tombolnya hanya digambar untuk Draft | 05 |
| B3 | Pengiriman vs surat jalan: kapan pengiriman dan nomor `KIRIM-…` lahir | pengiriman dibuat saat surat jalan terbit; nomor diberi saat berangkat; satu surat jalan per invoice (tanpa pengiriman parsial) | 05 |
| B4 | Biaya pakan: diposting saat pembelian atau saat pemberian pakan (dua bagian spesifikasi bertentangan) | biaya dibuat saat **pembelian**; pemberian pakan hanya alokasi nilai ke kandang | 03 |
| B5 | Biaya obat saat Catat Kesehatan (dosis berupa teks bebas) | belum mengurangi stok maupun memposting biaya | 02 |
| B6 | Kerugian kematian: kapan diakui; apakah `period_closed` berlaku untuk timbang/kesehatan | **belum ditetapkan** — desain tidak memposting apa pun ke Keuangan dari kematian, timbang, maupun kesehatan | 02 |
| B7 | Mutasi: alur *Dikirim → Diterima* (izin `transfer.receive` ada, layarnya web-only) | mutasi dari mobile langsung tercatat; tidak ada endpoint terima | 03 |
| B8 | Pemotongan: ternak tercatat keluar saat bobotnya diisi atau saat batch selesai; makna status *Karkas Tercatat* | saat bobot diisi; *Karkas Tercatat* = semua ekor terisi, batch belum diselesaikan | 04 |
| B9 | HPP stok dari karkas dan hasil Proses Produk | hasil proses dialokasikan proporsional berat; rumus HPP karkas belum ada | 04 |
| B10 | Status produk *Dipesan*: kapan mulai/berakhir, prioritas terhadap *Hampir Kedaluwarsa* | mulai saat submit SO; stok *dipesan* tidak boleh diproses | 04, 05 |
| B11 | Gaji: siapa menyetujui (artboard menulis Farm Manager, izin hanya Finance); kapan biaya gaji diposting | `payroll.manage`; biaya diposting saat **bayar** sehingga bayar bisa gagal `period_closed` | 06 |
| B12 | Performa: rumus pengaruh *nilai tambahan* 0–100 terhadap skor; lingkup tim vs diri | lingkup dihitung server; rumus belum ada | 06 |
| B13 | Hak hapus transaksi stok/pakan (ABK punya `feed.manage`) | boleh, tanpa batas waktu; hapus pembelian yang stoknya terpakai ditolak | 03 |
| B14 | Akun aktif tanpa farm; multi-farm di rilis 1 | `403 account_inactive`; multi-farm didukung lewat `X-Farm-Id` | 01 |

## C. Hal yang tidak digambar spesifikasi sehingga tidak didesain

- Ubah catatan kesehatan (tombol ada, form tidak) dan unggah dokumen ternak — `02`.
- Dialog batalkan batch potong (endpoint `cancel` disediakan, perlu konfirmasi) — `04`.
- Isi sheet Filter di luar Master Data Ternak (parameter saringan berupa usulan) — `02`, `03`.
- Teks beberapa butir *Perlu Perhatian* dan notifikasi (gaji, pembayaran, stok gudang); pesan validasi login kosong, telepon, dan unggah — `01`.
- URL dan izin kartu *Kelola di Web* (User & Hak Akses, Import Excel, Template Dokumen, Pengaturan Sistem) — `01`.
- Seluruh fitur web-only (void, adjustment, tutup periode, master data, settlement, pembuatan gaji bulanan).

## D. Penyimpangan kecil dari konvensi yang sudah disahkan di `API-CONVENTIONS.md` §11

Pengecualian 🔁 untuk `auth/*`, `sort` bernama, `meta` pada lookup, satuan `pack`, `{id}` berupa slug untuk laporan, dan `GET /v1/livestock/resolve` yang memakai `404` sebagai galat field (masih perlu diputuskan: pertahankan atau ganti `422 reference_not_found`).
