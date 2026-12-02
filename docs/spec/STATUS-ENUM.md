# STATUS-ENUM — Badge status & pemetaan warna

Diekstrak otomatis dari konstanta `STATUS` di prototipe. Lencana status: **h24 r12, titik 6 + teks 12/16 600, latar tint + teks warna kuat** (`StatusBadge`); pil kecil h22 r11 11/14 (`SmallPill`) — lihat `DESIGN.md` §7 dan `COMPONENTS.md` §4.3. Aturan umum status → nada untuk layar yang tidak ada di tabel ini: `DESIGN.md` §2.5; tabel per modul yang lebih lengkap ada di tiap `rinci/NN`.

## Peta semantik warna

| Semantik | Latar (container) | Teks/ikon (content) | Dipakai untuk |
|---|---|---|---|
| Success | `#ECFDF5` | `#047857` | Lunas, Selesai, Diterima, Disetujui, Aktif, Sehat |
| Neutral | `#F3F4F6` | `#374151` | Draft, Dibatalkan, Void, Habis, Closed, Nonaktif |
| Warning | `#FFFBEB` | `#B45309` | Belum Dikerjakan, Proses, Belum Lunas, Diajukan, Menunggu, Karantina, Hampir Kedaluwarsa, Belum Berangkat |
| Info | `#F0F9FF` | `#0369A1` | Terjadwal, Diproses, Dikirim, Dalam Perjalanan, DP, Dibayar Sebagian, Dipesan, Diverifikasi, sumber Sistem |
| Danger | `#FEF2F2` | `#B91C1C` | Sakit, Terlambat, Jatuh Tempo, Ditolak / Perlu Perbaikan, Mati, Kedaluwarsa, selisih |

## Pemetaan per layar (kunci enum → label → semantik)

| Layar | Kunci | Label UI | Semantik |
|---|---|---|---|
| `Detail-Invoice` | `telat` | Jatuh Tempo | Danger |
| `Detail-Invoice` | `lunas` | Lunas | Success |
| `Detail-Invoice` | `belum` | Belum Lunas | Warning |
| `Detail-Invoice` | `batal` | Dibatalkan | Neutral |
| `Detail-Nota-Timbang` | `status` | Selesai | Success |
| `Detail-Nota-Timbang` | `status` | Draft | Neutral |
| `Detail-Nota-Timbang` | `status` | Dibatalkan | Neutral |
| `Detail-Produk` | `status` | Tersedia | Success |
| `Detail-Produk` | `status` | Hampir Kedaluwarsa | Warning |
| `Detail-Tugas` | `belum` | Belum Dikerjakan | Warning |
| `Detail-Tugas` | `proses` | Proses | Warning |
| `Detail-Tugas` | `selesai` | Selesai | Success |
| `Detail-Tugas` | `diverifikasi` | Diverifikasi | Info |
| `Detail-Tugas` | `ditolak` | Ditolak / Perlu Perbaikan | Danger |
| `Invoice` | `belum` | Belum Lunas | Warning |
| `Invoice` | `sebagian` | Dibayar Sebagian | Info |
| `Invoice` | `telat` | Jatuh Tempo | Danger |
| `Invoice` | `lunas` | Lunas | Success |
| `Invoice` | `batal` | Dibatalkan | Neutral |
| `Jasa-Pupuk` | `draft` | Draft | Neutral |
| `Jasa-Pupuk` | `diajukan` | Diajukan | Warning |
| `Jasa-Pupuk` | `diproses` | Diproses | Info |
| `Jasa-Pupuk` | `selesai` | Selesai | Success |
| `Karantina` | `aktif` | Karantina | Warning |
| `Karantina` | `clearance` | Clearance | Success |
| `Karantina` | `mati` | Mati | Danger |
| `Kwitansi` | `belum` | Belum Lunas | Warning |
| `Kwitansi` | `dp` | DP | Info |
| `Kwitansi` | `lunas` | Lunas | Success |
| `Kwitansi` | `batal` | Dibatalkan | Neutral |
| `Main` (Pendapatan) | `posted` | Terposting | Success |
| `Main` (Pendapatan) | `void` | Dibatalkan | Neutral |
| `Nota-Timbang` | `draft` | Draft | Neutral |
| `Nota-Timbang` | `selesai` | Selesai | Success |
| `Nota-Timbang` | `batal` | Dibatalkan | Neutral |
| `Pengiriman` | `belum` | Belum Berangkat | Warning |
| `Pengiriman` | `jalan` | Dalam Perjalanan | Info |
| `Pengiriman` | `diterima` | Diterima Customer | Success |
| `Pengiriman` | `selesai` | Selesai | Neutral |
| `Produk-Daging` | `tersedia` | Tersedia | Success |
| `Produk-Daging` | `dipesan` | Dipesan | Info |
| `Produk-Daging` | `hampir` | Hampir Kedaluwarsa | Warning |
| `Produk-Daging` | `kedaluwarsa` | Kedaluwarsa | Danger |
| `Produk-Daging` | `habis` | Habis | Neutral |
| `Sales-Order` | `draft` | Draft | Neutral |
| `Sales-Order` | `diajukan` | Diajukan | Warning |
| `Sales-Order` | `diproses` | Diproses | Info |
| `Sales-Order` | `dikirim` | Dikirim | Info |
| `Sales-Order` | `selesai` | Selesai | Success |
| `Sales-Order` | `batal` | Dibatalkan | Neutral |

> Catatan: kunci di atas adalah kunci *prototipe*. Samakan dengan nilai enum dari API/backend; jika berbeda, buat mapper `ApiStatus → UiStatus` di layer data, jangan di composable.