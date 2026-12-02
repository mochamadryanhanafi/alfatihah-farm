-- 0830_selisih.sql — dokumen selisih `SELISIH-YYYY-MM-NNNN` (kontrak 03 serah terima, 05 pengiriman).
-- Dibuat otomatis oleh: (a) serah terima shift dengan selisih (modul Kandang via adaptor), (b) penerimaan
-- pengiriman dengan selisih (trigger di bawah, karena Penjualan sudah menerbitkan nomornya sendiri).
-- Tindak lanjut dilakukan di web (tidak ada endpoint mobile): kolom status disiapkan untuknya.

CREATE TABLE variance_documents (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    number         text NOT NULL,                      -- SELISIH-YYYY-MM-NNNN
    source         text NOT NULL CHECK (source IN ('handover', 'shipment')),
    source_id      uuid NOT NULL,                      -- handovers.id | shipments.id (polimorfik, tanpa FK)
    source_number  text,                               -- SERAH-TERIMA-… | KIRIM-…
    date           date NOT NULL,
    pen_id         uuid,                               -- hanya handover; FK→pens(id) (xfk)
    block_id       uuid,                               -- hanya handover; NULL = seluruh kandang; FK→blocks(id) (xfk)
    system_count   integer,                            -- handover: hitungan sistem (ekor)
    physical_count integer,                            -- handover: hitungan fisik (ekor)
    difference     integer,                            -- handover: fisik − sistem (ekor)
    qty_diff       numeric(14, 3),                     -- shipment: diterima − dikirim
    weight_diff_g  bigint,                             -- shipment: gram, diterima − dikirim
    summary        text,
    status         text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved')),
    resolved_at    timestamptz,
    resolved_note  text,
    created_by     uuid REFERENCES users (id),         -- NULL bila dibuat oleh trigger (aktor tak diketahui DB)
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number),
    UNIQUE (source, source_id),
    CHECK ((source = 'handover') = (difference IS NOT NULL))
);
CREATE INDEX variance_documents_farm_date_idx ON variance_documents (farm_id, date DESC, created_at DESC);
CREATE INDEX variance_documents_farm_status_idx ON variance_documents (farm_id, status);

ALTER TABLE variance_documents ADD CONSTRAINT variance_documents_pen_id_xfk   FOREIGN KEY (pen_id)   REFERENCES pens (id);
ALTER TABLE variance_documents ADD CONSTRAINT variance_documents_block_id_xfk FOREIGN KEY (block_id) REFERENCES blocks (id);

-- Selisih per baris (per blok pada serah terima; per butir pada pengiriman). Satuan = ekor / kg / unit barang.
CREATE TABLE variance_lines (
    id           uuid PRIMARY KEY,
    variance_id  uuid NOT NULL REFERENCES variance_documents (id),
    seq          integer NOT NULL,
    label        text NOT NULL,
    unit         text NOT NULL,
    expected     numeric(14, 3) NOT NULL,
    actual       numeric(14, 3) NOT NULL,
    difference   numeric(14, 3) NOT NULL,
    UNIQUE (variance_id, seq)
);

-- handovers.variance_id kini punya tabel tujuan (tadinya tanpa pemilik; lihat 0900).
ALTER TABLE handovers ADD CONSTRAINT handovers_variance_id_xfk FOREIGN KEY (variance_id) REFERENCES variance_documents (id);

-- Pengiriman: modul Penjualan menerbitkan nomor SELISIH-… sendiri saat penerimaan dengan selisih dan menyimpannya
-- di shipments.variance_number. Trigger ini membuat dokumennya dalam transaksi yang sama (idempoten per pengiriman;
-- konflik apa pun diabaikan agar penerimaan tidak pernah gagal karena dokumen pendamping).
CREATE FUNCTION variance_from_shipment() RETURNS trigger AS $$
BEGIN
    INSERT INTO variance_documents (id, farm_id, number, source, source_id, source_number, date, qty_diff, weight_diff_g, summary)
    VALUES (gen_random_uuid(), NEW.farm_id, NEW.variance_number, 'shipment', NEW.id, NEW.number,
            (coalesce(NEW.received_at, now()) AT TIME ZONE 'Asia/Jakarta')::date,
            NEW.qty_diff, NEW.weight_diff_g, 'Selisih penerimaan pengiriman')
    ON CONFLICT DO NOTHING;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER variance_from_shipment_trg AFTER INSERT OR UPDATE OF has_variance, variance_number ON shipments
    FOR EACH ROW WHEN (NEW.has_variance AND NEW.variance_number IS NOT NULL)
    EXECUTE FUNCTION variance_from_shipment();
