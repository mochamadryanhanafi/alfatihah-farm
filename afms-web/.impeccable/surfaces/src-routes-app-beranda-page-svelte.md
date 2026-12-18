---
version: 1
slug: "src-routes-app-beranda-page-svelte"
primary_target: "src/routes/(app)/beranda/+page.svelte"
related_targets: []
---

# Beranda Denah — Farm Manager (`/beranda`)

Mode: Operate. Audiens: Farm Manager (varian beranda `manager` tanpa `finance.view`), pagi hari, di HP di kandang atau di laptop kantor. Tugas: tahu kandang mana yang perlu ditindak (sakit, karantina, penuh/kosong), lalu tugas & serah terima. Peran lain tetap mendarat di `/dashboard`; Dashboard tetap ada di menu.

Data: `GET /v1/home` (perhatian, ringkasan farm termasuk belum ditimbang, aksi cepat, tugas hari ini, serah terima terakhir), `GET /v1/pens` (tab), `GET /v1/pens/{id}` (angka & blok kandang terpilih). Belum ditimbang hanya per farm (tidak ada per kandang/blok di API). Copy dari AFMS-004 (docs/spec/rinci/02-beranda-menu.md).

## Direction contract

THESIS: Beranda = satu kandang dalam satu layar. Tab kandang di atas; angka dan denah kandang itu saja. Menolak dashboard serba-statistik seluruh farm sebagai halaman pendaratan Farm Manager.

OWN-WORLD: Dunia web AFMS yang ada (DESIGN.md: aksen #b84a62, Inter, kartu putih garis 1px radius 14, judul seksi huruf besar renggang, warna status hijau/amber/merah/biru). Petak blok ringkas berwarna menurut isian dengan titik merah jumlah sakit dan penanda karantina — bahasa yang sama dengan Denah Blok di halaman Kandang, versi padat.

STORY: Farm Manager membuka web, langsung melihat yang perlu perhatian farm, memilih kandang, melihat blok mana yang ada ternak sakit/karantina, penuh, atau kosong, mengetuk blok untuk detail, lalu mengecek tugas hari ini dan serah terima terakhir.

FIRST VIEWPORT: Desktop: header (salam + nama), baris tab kandang; kolom kiri 2fr: strip angka kandang (Populasi x/y + bar, Sakit, Dikarantina, Blok Kosong) lalu denah petak ringkas; kolom kanan 1fr: Perlu Perhatian, Aksi Cepat, Tugas Hari Ini, Serah Terima Terakhir, lalu Ringkasan seluruh farm (AFMS-004, di bawah lipatan; Belum Ditimbang hanya ada per farm). HP: Perlu Perhatian ringkas → tab kandang (geser) → angka 2×2 → denah → Aksi Cepat → tugas → serah terima → Ringkasan farm. Aksi utama = mengetuk petak blok.

FORM: Per kandang (tab), posisi 4 dari daftar terurut; seed:56937fe66167d0ba

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
