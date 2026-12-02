# prototype-src

Salinan **sumber komponen prototipe** (`*.dc.html`, 127 berkas = semua layar unik) + `canvas.json` (indeks 446 artboard: posisi, judul "AFMS-xxx · …", halaman).

Cara membaca satu berkas:
- Markup HTML dengan **style inline** = sumber token (warna, ukuran, radius, padding).
- `{{nama}}` = nilai dinamis; `<sc-for list="{{ x }}" as="c">` = daftar; `display: {{dX}}` = elemen kondisional.
- Blok `<script type="text/x-dc">` → `renderVals()` berisi logika keadaan (`keadaan`, `lapisan`, `peran`), data contoh, dan aturan validasi. `data-props` menyebut parameter dan opsinya.
- Artboard `…-Layar`/`…-Kosong` dll. di `canvas.json` hanyalah pemanggilan komponen yang sama dengan parameter berbeda (`<dc-import name="…" keadaan="…">`).

Berkas ini **referensi**, bukan kode untuk dikompilasi. Fonta: Inter.

Catatan nama (penting):
- `Main.dc.html` = layar **Pendapatan** (AFMS-603); `Desain-Awal-Main.dc.html` = **Login** (AFMS-002).
- `Tugas-Daftar`, `Tugas-Detail`, `Tugas-Selesai`, `Tugas-Verifikasi` = draf statis yang **tidak diimplementasikan**; kanoniknya `Tugas` + `Detail-Tugas`.
- `Mitra-Kontrak`, `Mitra-Ledger`, `ABK-Detail-Perpindahan`, `ABK-Detail-Gaji` = tab dari Detail Mitra / Detail ABK; `Performa-ABK` = varian `Performa-Layar`; `Login-*` = state Login.
- Padanan komponen → Composable → rute: `../NAVIGATION.md` §7.
