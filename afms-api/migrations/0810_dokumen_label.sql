-- 0810_dokumen_label.sql — modul Dokumen: riwayat cetak label (docs/endpoints/07-web-admin.md §6.12).
-- Dokumen PDF (invoice dsb.) dibuat dari tabel domain penjualan/tim saat diminta; tidak ada tabel untuknya.
-- Konvensi: id uuid (UUID v7), FK hanya ke tabel inti dan tabel migrasi ini. target_id merujuk baris domain lain
-- (blocks / carcasses / livestock / product_stocks) menurut kind, jadi tanpa FK (satu kolom untuk empat tabel tujuan).

CREATE TABLE label_prints (
    id           uuid PRIMARY KEY,
    farm_id      uuid NOT NULL REFERENCES farms (id),
    kind         text NOT NULL CHECK (kind IN ('block_qr', 'carcass', 'livestock', 'product_lot')),
    copies       integer NOT NULL CHECK (copies BETWEEN 1 AND 5),
    item_count   integer NOT NULL CHECK (item_count BETWEEN 1 AND 300),
    label_count  integer NOT NULL CHECK (label_count >= 1),          -- item_count × copies
    reason       text,                                                -- alasan cetak ulang (bila ada item cetak ulang)
    printed_by   uuid NOT NULL REFERENCES users (id),
    printed_at   timestamptz NOT NULL,
    file_name    text NOT NULL
);
CREATE INDEX label_prints_farm_idx ON label_prints (farm_id, printed_at DESC);

-- Satu baris per item per permintaan. Isi label dibekukan (qr_payload, lines, barcode) agar PDF yang sama
-- dapat dibuat ulang walau sumbernya berubah. Isi label tidak memuat rupiah.
CREATE TABLE label_print_items (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    print_id      uuid NOT NULL REFERENCES label_prints (id),
    seq           integer NOT NULL,
    kind          text NOT NULL CHECK (kind IN ('block_qr', 'carcass', 'livestock', 'product_lot')),
    target_id     uuid NOT NULL,
    target_label  text NOT NULL,
    qr_payload    text NOT NULL,
    barcode       text,                                               -- teks Code 39 (karkas) atau null
    lines         jsonb NOT NULL DEFAULT '[]',                        -- baris teks label (array string)
    copies        integer NOT NULL CHECK (copies BETWEEN 1 AND 5),
    printed_at    timestamptz NOT NULL,
    printed_by    uuid NOT NULL REFERENCES users (id),
    reason        text,
    is_reprint    boolean NOT NULL DEFAULT false
);
CREATE INDEX label_print_items_print_idx ON label_print_items (print_id, seq);
CREATE INDEX label_print_items_target_idx ON label_print_items (farm_id, kind, target_id, printed_at DESC);
CREATE INDEX label_print_items_time_idx ON label_print_items (farm_id, printed_at DESC, id DESC);
