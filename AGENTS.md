# AGENTS.md — Instruksi untuk agent coding (Android Studio)

> Berkas ini berada di **root repo Android**; paket spesifikasinya di **`docs/spec/`**. Banyak agen (Gemini di Android Studio, Junie, Claude Code, dll.) membaca aturan proyek dari berkas ini; jika agen Anda memakai nama lain (`GEMINI.md`, `CLAUDE.md`, aturan IDE), salin isinya ke sana.
> **Mengubah API di repo ini (`afms-api/`)?** Ikuti `afms-api/AGENTS.md` §4: tulis catatan di `afms-api/docs/perubahan-android/`, lalu jalankan `./afms.sh android`.
> Paket ini adalah **gabungan tunggal** dari dua ekspor desain AFMS Mobile — tidak ada lagi dua versi DESIGN/AGENTS. Bila menemukan dua pernyataan yang bertentangan, pakai urutan prioritas di §3.

## 0. Misi
Bangun **AFMS Mobile** (Alfatihah Farm Management System — Sistem Manajemen Farm, Alfatihah Farm Boyolali) sebagai aplikasi Android native **Kotlin + Jetpack Compose + Material 3**, **persis mengikuti prototipe** (446 artboard · 127 komponen prototipe · 113 ID layar · 7 peran).
Bahasa antarmuka: **Indonesia**. Nilai produk: amanah, jelas, cepat dipakai di kandang.

## 1. Urutan baca (WAJIB sebelum menulis kode)
1. `docs/spec/README.md` — peta dokumen, keputusan konsistensi, pertanyaan terbuka.
2. `docs/spec/DESIGN.md` — token, tipografi, komponen, format data, aksesibilitas.
3. `docs/spec/ARCHITECTURE.md` — stack, struktur modul, pola UDF, aturan domain, pertanyaan ke backend.
4. `docs/spec/RBAC.md` — peran & izin. `docs/spec/NAVIGATION.md` — jenis layar, bottom nav, **tabel layar & rute kanonik (§7)**. `docs/spec/COMPONENTS.md` — komponen bersama. `docs/spec/SCOPE-MOBILE-VS-WEB.md` — yang sengaja tidak ada di HP.
5. Untuk modul yang sedang dikerjakan — **baca ketiganya**:
   - `docs/spec/screens/NN-*.md` → daftar **varian/state** (= daftar `@Preview` & test wajib), struktur UI, copy hasil ekstraksi;
   - `docs/spec/rinci/NN-*.md` → rincian **visual (ukuran, warna), field + validasi, aksi & navigasi** per ID layar `AFMS-NNN`, termasuk daftar *Belum digambar* per layar;
   - `docs/spec/prototype-src/<Komponen>.dc.html` → sumber asli (nilai style inline = token sumber);
   - `docs/spec/rinci/15-desain-pelengkap.md` → desain untuk hal yang **tidak digambar** di prototipe (kode `P-NN`).
6. `docs/spec/TASK-PLAN.md` — urutan fase & Definition of Done.
7. `docs/paket-android/afms-api/docs/perubahan-android/` — **perubahan API yang harus diikuti aplikasi**. Baca `README.md`-nya, lalu periksa catatan yang belum tercantum di `docs/perubahan-api-selesai.md`.

## 2. Aturan keras (jangan dilanggar)
1. **Jangan mengarang copy.** Semua teks UI diambil dari `screens/*.md` / `rinci/*.md` / `prototype-src`, persis termasuk tanda baca, huruf besar, dan elipsis `…`. `{{nama}}`, `{…}`, dan angka contoh adalah nilai dinamis. Jangan menerjemahkan/menyunting kata (mis. “Posting Biaya”, “Tandai sembuh”).
2. **Jangan mengarang data/endpoint/field/kode galat.** Prototipe hanya menunjukkan *apa yang tampil*. Buat `interface Repository` + `FakeRepository` dan tandai `// TODO(api): konfirmasi kontrak`. **Data contoh ada di `dummy-data/` (folder terpisah di root repo)** (berkas JSON = badan respons API persis; baca `dummy-data/README.md` — termasuk daftar ketidakselarasan yang diketahui); bentuk DTO mengikuti `afms-api/docs/endpoints/`. Jangan membuat data contoh sendiri. Tanyakan hal di `ARCHITECTURE.md` §9 — jangan menebak.
3. **Server adalah sumber kebenaran**: nomor dokumen, status & transisinya, total/sisa/terbilang, harga bawaan, masa simpan/kedaluwarsa, izin, daftar master (kategori, kandang, produk, laporan), berkas PDF/Excel/CSV. Klien hanya menghitung pratinjau lokal yang disebut eksplisit di dokumen (mis. susut/rendemen, sisa setelah bayar, subtotal baris).
4. **Token saja.** Warna, ukuran, radius, tipografi hanya dari `AfmsTheme`/`AfmsPalette`/`Dimens`/`AfmsShapes`/`AfmsText`. Dilarang hex/`dp`/`sp` literal di luar `:core:designsystem`.
5. **Datar, tema terang saja.** Pisahkan dengan garis 1 dp, tanpa `elevation`/`shadow()` — **kecuali** dua bayangan yang memang ada di prototipe: FAB melebar dan butir aktif kontrol segmen (`DESIGN.md` §5.4). Tanpa tema gelap, tanpa dynamic color.
6. **Satu composable per layar ber-ID** (`NAVIGATION.md` §7). Artboard berakhiran `-Layar`/`-Penuh`/`-Kosong` dll. hanya state/tinggi berbeda. Variasi `keadaan` = state, `lapisan` = sheet/dialog (dikendalikan state layar induk, **bukan rute**), `peran` = izin. Bagian `screens/*.md` bertanda **DIGANTIKAN** tidak diimplementasikan.
7. **RBAC lewat izin, bukan nama peran.** Pakai `Session.can("domain.aksi")`; izin datang dari server. Elemen terlarang **dihilangkan** (bukan dinonaktifkan). **ABK tidak pernah menerima/menampilkan nilai rupiah** — harga, HPP, nilai stok, biaya, gaji, laba — di layar mana pun termasuk pencarian, notifikasi, dan laporan (hilangkan juga dari DTO UI).
8. **Empat state wajib**: memuat (skeleton) · kosong · galat · terisi; form: + galat validasi & galat server. Setiap **daftar** juga wajib tarik-untuk-segarkan dan paging; “kosong karena saringan” dibedakan dari “belum ada data” (teksnya berbeda).
9. **Validasi saat simpan.** Tombol simpan tetap aktif; saat ditekan tampilkan semua galat (pola `dicoba`) di bawah field terkait dengan pesan persis dari dokumen, fokus ke galat pertama. Galat server (periode ditutup, eartag tidak ditemukan, stok tidak cukup) = banner merah di atas form dan/atau di field terkait.
10. **Aksi berdampak** (submit SO, simpan pembayaran, berangkat, terima, posting biaya, proses produk, potong, mutasi): kunci tombol selama proses, aman terhadap ketukan ganda/kirim ulang (kirim `Idempotency-Key`), muat ulang data dari server setelah berhasil.
11. **Uang = `Long` rupiah**, format `Rp 3.850.000`; bobot `38,5 kg`; tanggal `13 Nov 2026` (Agustus = `Agt`); tanggal+jam `13 Nov 2026 10.42`; zona `Asia/Jakarta` — semuanya lewat `util/Format.kt` (`DESIGN.md` §4).
12. **Insets & orientasi**: edge-to-edge; `WindowInsets` untuk status bar, navigasi, dan keyboard (`imePadding`). Potret terkunci di semua layar **kecuali AFMS-802 Tampilan Laporan** (lanskap).
13. **Aksesibilitas bukan opsional**: `contentDescription` untuk semua tombol ikon (teksnya ada di dokumen), peran semantik, target ≥ 44 dp, `liveRegion` untuk pesan, galat bukan hanya warna, skala fonta 130 % tanpa teks terpotong dan 200 % tanpa kehilangan aksi utama.
14. **Jangan menambah dependensi besar** di luar `ARCHITECTURE.md` §1 tanpa alasan tertulis di PR.
15. **Keamanan & privasi**: token di Keystore/EncryptedSharedPreferences; tidak ada rahasia di repo; `network_security_config` hanya HTTPS; jangan log PII (data customer, nomor telepon) atau nominal di release; bukti bayar/foto diunggah lewat HTTPS dan tidak disimpan di galeri publik; berkas unduhan dibagikan lewat `FileProvider`.
16. **Konfirmasi dulu** sebelum mengubah desain (warna/jarak/komponen). Bila prototipe ambigu/bertentangan, tulis di PR bagian “Ambiguitas” dan pilih opsi paling konservatif.
17. **Logo = aset jadi.** Pakai berkas di `docs/spec/assets/logo/` lewat `AfmsLogo`; jangan menggambar ulang, memberi tint, atau menaruhnya di luar Splash, Login, dan Tentang (`DESIGN.md` §13). Merah logo bukan token UI.
18. **Kontrak API datang dari repo API.** Isi `docs/paket-android/afms-api/docs/` adalah salinan: jangan disunting, laporkan bila tampak salah. Untuk perilaku API dan istilah, catatan di `perubahan-android/` menang atas prototipe; teks barunya ditandai `TODO(design)`. Catatan yang selesai ditulis di `docs/perubahan-api-selesai.md`.

## 3. Urutan prioritas sumber (bila berbeda)
1. `docs/spec/prototype-src/*.dc.html` — sumber asli, selalu menang.
2. `docs/spec/README.md` §Keputusan konsistensi — keputusan eksplisit penggabungan.
3. `docs/spec/rinci/NN` — ukuran, warna, validasi, navigasi per layar (menang atas `DESIGN.md` untuk layar itu).
4. `docs/spec/DESIGN.md`, `NAVIGATION.md`, `RBAC.md`, `COMPONENTS.md`, `ARCHITECTURE.md`.
5. `docs/spec/screens/NN` — daftar varian & struktur hasil ekstraksi otomatis (lengkap untuk state & copy, tetapi tanpa ukuran).

`docs/spec/rinci/15-desain-pelengkap.md` berada **di luar urutan ini**: ia hanya berlaku untuk hal yang tidak ada di sumber 1–5, dan selalu kalah bila prototipe menggambar hal yang sama.

Laporkan setiap perbedaan yang ditemukan agar dokumen diperbaiki — jangan diam-diam memilih.

## 4. Cara kerja per modul (loop)
1. Cari layarnya di `NAVIGATION.md` §7 (ID → Composable → rute → dokumen).
2. Buka `screens/NN-<modul>.md` → **Ringkasan**, lalu tiap komponen: *Varian layar*, *Struktur UI*, *Aturan & pesan*, *Padanan Compose*.
3. Buka `rinci/NN-*.md` bagian `AFMS-NNN` yang sama → susunan atas-ke-bawah, field + validasi, keadaan, aksi & navigasi, teks persis.
4. Buka `prototype-src/<Komponen>.dc.html` untuk memastikan detail visual.
5. Buat `UiState`/`Event`/`Effect` dari tabel varian (satu baris = satu state yang harus bisa dicapai).
6. Tulis `Screen` stateless (`Screen(state, onEvent)`) + `Route` yang menghubungkan VM.
7. Tulis `@Preview` untuk **setiap baris** tabel varian (`@PreviewParameter` + peran).
8. Tulis test VM (validasi, galat server, izin) dan satu UI test per peran penting.
9. Jalankan `./gradlew ktlintCheck detekt lintDebug testDebugUnitTest` sebelum menyatakan selesai.

### Cara memakai `docs/spec/prototype-src/`
- **Referensi, bukan kode.** Jangan disalin ke `app/`, jangan dikompilasi, jangan dijadikan WebView. Berkas bergantung pada `support.js` yang tidak ada di paket, jadi baca sebagai teks.
- **Buka hanya berkas komponen yang sedang dikerjakan** (nama komponen ada di `NAVIGATION.md` §7) — jangan membaca seluruh folder sekaligus.
- Cara membaca: style inline = ukuran/warna sumber; `{{nama}}` = nilai dinamis; `<sc-for>` = daftar; `display: {{dX}}` = elemen kondisional; blok `<script type="text/x-dc">` = logika `keadaan` / `lapisan` / `peran`, data contoh, dan aturan validasi. Rincinya di `docs/spec/prototype-src/README.md`.
- `canvas.json` = indeks 446 artboard (judul, halaman, ukuran); dipakai untuk mencari artboard, bukan untuk tata letak.
- Tidak semua berkas adalah layar: sebagian adalah state, tab, sheet, atau draf yang tidak dipakai (`Tugas-Daftar`, `Tugas-Detail`, `Tugas-Selesai`, `Tugas-Verifikasi`). Selalu cocokkan dengan `NAVIGATION.md` §7 sebelum membuat Composable baru.
- Kondisi `peran === '…'` di skrip prototipe diterjemahkan menjadi `can("izin")` (`RBAC.md`), bukan perbandingan nama peran.

### Template prompt (untuk Anda ke agen)
```
Kerjakan modul "<nama modul>" (Fase <n> di docs/spec/TASK-PLAN.md).
Baca: AGENTS.md, docs/spec/README.md, DESIGN.md, ARCHITECTURE.md, RBAC.md, NAVIGATION.md, COMPONENTS.md,
      docs/spec/screens/<NN>-<modul>.md, docs/spec/rinci/<NN>-<...>.md,
      dan docs/spec/prototype-src/<Komponen>.dc.html.
Hasilkan: Screen+ViewModel+UiState+Route+Preview+Test untuk semua layar ber-ID di dokumen itu, memakai FakeRepository.
Patuhi AGENTS.md §2–§3. Laporkan: file yang dibuat, state yang belum tercakup, ambiguitas, pertanyaan API.
```
Prompt per layar juga boleh: *“Implementasikan AFMS-517 Catat Pembayaran sesuai docs/spec/screens/35 dan docs/spec/rinci/10.”*

## 5. Batas desain — jangan mengarang
Prototipe tidak menggambar semuanya. Yang kurang sudah dilengkapi di **`docs/spec/rinci/15-desain-pelengkap.md`** (kode `P-01`…`P-12`): keadaan memuat/galat/kosong/sukses, sheet pemilih generik, dialog *Buang perubahan*, menu ⋮ Detail Tugas, mode *Tulis sendiri* form Tugas, penempatan & tombol Ubah ABK, galat form Perpindahan, isian Detail Performa, Detail Gaji status Draft/Disetujui, titik masuk AFMS-115, sheet *Karkas* dan *Paket / Lainnya* di Sales Order, dan Beranda Tim Cold Storage.

Aturannya:
- Untuk hal yang tidak ada di prototipe, **pakai desain pelengkap itu apa adanya** — jangan membuat versi sendiri. Sebutkan kode `P-NN` di commit/PR.
- Desain pelengkap **bukan hasil prototipe** dan teksnya teks baru; bila prototipe menggambar hal yang sama, prototipe yang menang.
- Bila menemukan kekurangan yang **belum** ada di prototipe maupun di desain pelengkap: pilih pola terdekat dari `DESIGN.md`, tandai `// TODO(design)`, dan laporkan — jangan diam-diam mengisi.
- Yang tetap **keputusan produk/backend** (bukan soal tampilan): izin `management` / `cold-storage` / `auditor`, kewajiban foto bukti tugas, siapa boleh membuat tugas, visibilitas nilai kewajiban mitra, URL & izin kartu Kelola di Web, kontrak API — lihat `docs/spec/README.md` §Pertanyaan terbuka dan tanyakan.
- Semua yang ditandai *“dilakukan lewat web”* (void, hapus draft, adjustment periode, lampiran biaya chiller, settlement mitra, tambah mitra/kontrak, pembuatan gaji bulanan): **sengaja tidak ada di aplikasi** — cukup tampilkan catatan teksnya (`SCOPE-MOBILE-VS-WEB.md`).

## 6. Konvensi kode
- Kotlin resmi; `explicit API` di modul `core:*`; `@Immutable`/`@Stable` untuk state; `collectAsStateWithLifecycle()`.
- Composable: PascalCase, parameter `modifier` di posisi pertama opsional; lambda event di akhir; **tanpa** logika bisnis.
- Penamaan: `<Komponen>Screen`, `<Komponen>ViewModel`, `<Komponen>UiState`, sheet `<Komponen>Sheet`; rute `snake_case` + argumen, diimplementasikan type-safe — **pakai persis nama di `NAVIGATION.md` §7**.
- Satu `ViewModel` per layar (wizard: satu per nested graph).
- Flow: `stateIn(viewModelScope, WhileSubscribed(5_000), initial)`; efek sekali pakai via `Channel`/`SharedFlow`.
- String di `strings.xml` (`values` = id). Hindari `stringResource` di dalam `remember` tanpa key.
- Commit: `feat(<modul>): …`, `fix(<modul>): …`, `chore: …`; sebutkan ID layar bila relevan (mis. `feat(pembayaran): AFMS-517 catat pembayaran`). PR ≤ 600 baris diff bila memungkinkan.

## 7. Peran uji (selalu uji minimal)
`abk` · `farm-manager` · `finance` · `management` · `cold-storage` · `super-admin`. Matriks perilaku: `RBAC.md` §5.

## 8. Pola “benar vs salah”
| Salah | Benar |
|---|---|
| `Color(0xFFB84A62)` di layar | `MaterialTheme.colorScheme.primary` |
| `if (role == "abk") hide()` | `if (!session.can("finance.view")) hide()` |
| Tombol simpan abu-abu saat form kosong | Tombol aktif; saat ditekan tampilkan semua galat (pola `dicoba`) |
| `Double` untuk rupiah | `Long` |
| `Card(elevation = 4.dp)` | `AfmsCard` (garis 1 dp) |
| Satu layar raksasa dengan 10 boolean | `UiState` + `sheet: Sheet?` + sealed `Event` |
| Menebak endpoint | `Repository` + Fake + `TODO(api)` + pertanyaan |
| Rute sendiri untuk tiap state login / tiap tab detail | Satu layar + state/tab di `UiState` |
| Menghitung ulang total invoice / terbilang di klien | Tampilkan nilai dari server |
| Panah kembali di form (selain Ubah Profil / Ubah Password) | ✕ `Tutup` + dialog “Buang perubahan” bila ada isian |

## 9. Hal yang sering salah di prototipe ini
- `Detail-*-Penuh`/`*-Layar`/`*-Kosong` dsb. **bukan layar berbeda**; itu state/tinggi artboard berbeda.
- Tinggi artboard (mis. 1400) hanya untuk menampilkan seluruh isi yang digulir; di Android konten **scroll**, jangan hardcode tinggi.
- `tinggiAkar` = tinggi kanvas prototipe, abaikan.
- Padding atas 48/bawah 34 di prototipe = inset sistem; gunakan `WindowInsets`.
- Komponen prototipe bernama **`Main` adalah layar Pendapatan** (AFMS-603), dan **`Desain-Awal-Main` adalah Login** (AFMS-002).
- Halaman `tugas` punya dua set artboard untuk ID 704/705; yang dipakai `Tugas` + `Detail-Tugas`.
- Nilai contoh (nama orang, nominal, eartag, tanggal 2026) adalah **data dummy**.
- Placeholder `[NAMA FARM KEDUA]`, `[LOKASI]`, `[KONTAK ADMIN FARM]` harus datang dari data, bukan di-hardcode.

## 10. Peran agen saat ragu
Berhenti dan tanya jika: (a) perilaku bergantung API yang belum ada; (b) peran `management`/`cold-storage`/`auditor` butuh izin spesifik; (c) alur offline/push/multi-farm; (d) ada konflik antara teks prototipe dan aturan di dokumen ini; (e) menyentuh butir di `docs/spec/README.md` §Pertanyaan terbuka. Tawarkan 2–3 opsi dengan trade-off, lalu lanjut dengan opsi default yang paling aman setelah disetujui.

## 11. Definisi selesai per layar
- [ ] Semua baris *Varian layar* punya `@Preview` dan cocok secara visual dengan artboard.
- [ ] Teks persis; angka/tanggal lewat formatter; tidak ada string tertanam di Composable.
- [ ] Validasi & pesan galat sesuai dokumen; fokus pindah ke galat pertama.
- [ ] Varian peran diuji (elemen terlarang tidak ada di semantics tree; ABK tanpa rupiah).
- [ ] Memuat / kosong / galat / berhasil tertangani; aksi berdampak tahan ketukan ganda.
- [ ] Navigasi masuk-keluar sesuai dokumen (termasuk hasil berhasil → layar tujuan + banner/toast).
- [ ] Tidak ada warna/ukuran di luar token; lolos pemeriksaan target sentuh dan `contentDescription`.

## 12. Checklist rilis internal
- [ ] Semua modul `TASK-PLAN.md` fase 0–11 selesai & teruji.
- [ ] TalkBack: semua alur utama dapat diselesaikan; font scale 200 % tidak memotong aksi utama.
- [ ] Uji peran × layar lulus (tidak ada kebocoran rupiah ke ABK).
- [ ] Tidak ada string/warna hardcode (lint kustom).
- [ ] Galat jaringan/401/403/404/429/503 memunculkan UI sesuai `NAVIGATION.md` §5.
- [ ] Baseline Profile & R8 aktif; ukuran APK/AAB dicek.
- [ ] Privasi: tanpa log PII; izin kamera diminta saat dipakai (Scan QR/foto bukti) dengan fallback “Buka Pengaturan”.
- [ ] Placeholder prototipe (`[...]`) tidak muncul di build.
