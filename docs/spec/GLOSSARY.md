# GLOSSARY.md — Istilah domain AFMS

Definisi menurut **pemakaian di prototipe**. Tanda ⚠ = tafsiran; konfirmasi ke tim produk sebelum dipakai di logika.

| Istilah | Arti / konteks |
|---|---|
| **AFMS** | Sistem Manajemen Farm (aplikasi ini). Kode fitur `AFMS-xxx` = nomor requirement di judul artboard. |
| **Farm** | Unit peternakan (mis. *Alfatihah Farm Boyolali*); data difilter per farm aktif. |
| **Kandang** | Bangunan/area ternak (mis. Kandang 1, Kandang 2). |
| **Blok** | Bagian dalam kandang, punya kode & QR (mis. `BLOK A1 · K2-A1`); status terisi / penuh / kosong. |
| **Eartag** | Penanda telinga unik ternak, format `DMB-####` (mis. `DMB-0142`). Kunci pencarian utama. |
| **Ternak** | Hewan (livestock) yang dikelola; status aktif, sakit, karantina, keluar, mati. |
| **ABK** | “Anak Kandang” / tenaga kandang (peran `abk`); punya akun login terhubung ke Data ABK. |
| **Farm Manager** | Manajer farm (peran `farm-manager`); menugaskan & memverifikasi tugas. |
| **Management / CEO** | Peran lihat-saja untuk penjualan & keuangan (`management`). |
| **Tim Cold Storage** | Peran gudang pendingin (`cold-storage`). |
| **Mutasi** | Perpindahan ternak antar blok/kandang; *Mutasi Hewan* terkait masuk/keluar karantina. |
| **Serah Terima (Shift)** | Hand-over antar shift; status sesuai atau **selisih** (mis. “selisih 1 ekor”). |
| **Karantina** | Isolasi ternak sakit; diakhiri “kembali ke blok asal” atau “pindah kandang lain”. |
| **Penimbangan / Koreksi** | Pencatatan bobot (kg); koreksi wajib alasan; di luar batas ditolak server; janggal = peringatan. |
| **Ternak Keluar** | Ternak meninggalkan farm; sumber: penjualan, pemotongan, kematian. |
| **Kematian** | Laporan mati (`MATI-…`): dilaporkan → disetujui. |
| **Pemberian Pakan** | Pencatatan pakan ke kandang (`PAKAN-…`); mengurangi stok; boleh dihapus dengan alasan. |
| **Stok / Kartu Stok** | Persediaan pakan/obat; kartu = riwayat transaksi per item (per hari/periode). |
| **Penyesuaian Stok** | Koreksi stok fisik vs sistem (selisih dihitung langsung; alasan wajib). |
| **Batch Potong** | Satu sesi pemotongan (`POTONG-…`): dijadwalkan → sedang dipotong → selesai. |
| **Karkas** | Hasil potong (`KARKAS-…`): *Fresh* (belum masuk cold storage) atau tersimpan. |
| **Cold Storage / Chiller** | Gudang pendingin dengan lokasi (mis. *Chiller 1 · R2-B*); karkas “diterima” ke lokasi. |
| **Produk Daging (Potong)** | Stok produk turunan karkas; urut **FEFO**; status hampir kedaluwarsa / kedaluwarsa. |
| **Proses Produk** | Mengubah bahan (karkas) jadi produk; total hasil ≤ berat bahan. |
| **Customer** | Pelanggan; ada jenis (mis. aqiqah, hewan, pupuk); punya **piutang**. |
| **Sales Order (SO)** | Pesanan jual (`SO-…`): draft → diajukan → diproses → dikirim → selesai / batal. Submit membuat Nota Timbang + Invoice + Kwitansi. |
| **Nota Timbang (NT)** | Dokumen bobot transaksi per ternak (`NT-…`); bobot transaksi bisa berbeda dari bobot kandang. |
| **Invoice (INV)** | Tagihan (`INV-…`): belum lunas, jatuh tempo, lunas, dibatalkan; **Sisa piutang**. |
| **Kwitansi (KW)** | Bukti bayar (`KW-…`): DP / Lunas / Void. |
| **Surat Jalan (SJ)** | Dokumen kirim (`SJ-…`) dari invoice atau mandiri; berangkat → diterima. |
| **Pengiriman** | Pelacakan surat jalan (`KIRIM-…`): belum berangkat, dalam perjalanan, diterima / diterima dengan selisih bobot. |
| **Pembayaran (BAYAR)** | Catatan bayar ke invoice (`BAYAR-…`): sebagian, pelunasan, kelebihan bayar; metode (transfer bank, dll.); bukti. |
| **Jasa Aqiqah & Pupuk** | Penjualan non-hewan hidup; dihitung per satuan; kini bagian Sales Order. |
| **Mitra** | Pihak kerja sama ternak; punya kontrak, klaim, **ledger**, **settlement** (⚠ penyelesaian kewajiban/bagi hasil; dikelola di web). |
| **Biaya (BIAYA)** | Pengeluaran (`BIAYA-…`): manual atau **Sistem** (otomatis dari modul lain); status Posted/Void; dapat dialokasikan ke kandang/ternak/mitra/produk. |
| **Posting** | Memfinalkan biaya ke pembukuan (“Posting Biaya”). |
| **Periode ditutup (CLOSED)** | Periode akuntansi terkunci; koreksi hanya lewat *Adjustment* di web. |
| **Adjustment** | Koreksi pada periode tertutup (web). |
| **Void** | Pembatalan dokumen yang tetap tercatat (web). |
| **Pendapatan / Profitabilitas** | Ringkasan pendapatan dan laba per kandang/mitra/produk (⚠ dasar hitung dari backend). |
| **Performa ABK / Skor** | Skor KPI per ABK (mis. 86; tepat waktu 13 dari 15 tugas). |
| **Gaji Tim Kandang (Payroll)** | Gaji per periode per ABK dengan rincian & persetujuan; izin `payroll.*`. |
| **Variance / Selisih** | Perbedaan (stok, serah terima); izin `variance.*` (⚠). |
| **Audit Trail** | Laporan jejak perubahan; hanya `management` & `super-admin`. |
| **FEFO** | First-Expired-First-Out. |
| **Tab / Chip / Lembar (sheet)** | Istilah UI di prototipe: *lembar* = bottom sheet. |
