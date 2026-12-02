-- 0870_opspenjualan.sql — aksi batal/void/hapus draft/revisi penjualan (docs/endpoints/07-web-admin.md §6.13, §6.15).
-- Semua perubahan ADITIF atas tabel penjualan (0400): kolom blok pembatalan, nomor revisi invoice, lampiran chiller,
-- dan tabel catatan jasa lama (hanya-baca). Tanpa mengubah perilaku kolom yang ada.

-- Blok pembatalan (siapa, kapan, alasan). `reason` tidak memuat data pribadi/nominal.
ALTER TABLE sales_orders
    ADD COLUMN cancelled_by  uuid REFERENCES users (id),
    ADD COLUMN cancel_reason text;

ALTER TABLE weigh_notes
    ADD COLUMN cancelled_at  timestamptz,
    ADD COLUMN cancelled_by  uuid REFERENCES users (id),
    ADD COLUMN cancel_reason text;

ALTER TABLE delivery_notes
    ADD COLUMN voided_at timestamptz,
    ADD COLUMN voided_by uuid REFERENCES users (id);

ALTER TABLE shipments
    ADD COLUMN cancelled_at  timestamptz,
    ADD COLUMN cancelled_by  uuid REFERENCES users (id),
    ADD COLUMN cancel_reason text;

ALTER TABLE receipts
    ADD COLUMN void_reason text;

-- Nomor revisi invoice (revisi terbatas §6.13.3): naik 1 tiap PATCH/PUT chiller yang mengubah invoice.
ALTER TABLE invoices
    ADD COLUMN revision integer NOT NULL DEFAULT 0;

-- Lampiran biaya mobil chiller: satu per Sales Order (§6.13.4). Nominal & jam lembur dihitung server dan
-- disimpan sebagai salinan (tarif yang dipakai ikut disalin agar perubahan Template Dokumen tak mengubahnya).
CREATE TABLE sales_order_chiller_details (
    sales_order_id                       uuid PRIMARY KEY REFERENCES sales_orders (id),
    farm_id                              uuid NOT NULL REFERENCES farms (id),
    route                                text NOT NULL,
    distance_km                          numeric(8, 2) NOT NULL CHECK (distance_km >= 0 AND distance_km <= 2000),
    depart_at                            timestamptz NOT NULL,
    return_at                            timestamptz NOT NULL,
    overtime_hours                       numeric(8, 2) NOT NULL CHECK (overtime_hours >= 0),
    chiller_amount                       bigint NOT NULL CHECK (chiller_amount >= 0),
    overtime_amount                      bigint NOT NULL CHECK (overtime_amount >= 0),
    rate_per_km_amount                   bigint NOT NULL CHECK (rate_per_km_amount >= 0),
    driver_overtime_rate_per_hour_amount bigint NOT NULL CHECK (driver_overtime_rate_per_hour_amount >= 0),
    work_start_time                      text NOT NULL,
    work_end_time                        text NOT NULL,
    updated_by                           uuid REFERENCES users (id),
    updated_at                           timestamptz NOT NULL DEFAULT now(),
    CHECK (return_at >= depart_at)
);
CREATE INDEX sales_order_chiller_details_farm_idx ON sales_order_chiller_details (farm_id);

-- Catatan Jasa Aqiqah & Pupuk dari SEBELUM digabung ke Sales Order (§6.13.8). Hanya-baca di API (hasil migrasi
-- data lama; tidak ada endpoint tulis). `customer_id` boleh null (customer lama tak dimigrasikan) — nama selalu ada.
CREATE TABLE legacy_service_notes (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    number         text NOT NULL,                       -- nomor lama, apa adanya
    date           date NOT NULL,
    customer_id    uuid REFERENCES customers (id),
    customer_name  text NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('aqiqah', 'fertilizer')),
    total_amount   bigint NOT NULL CHECK (total_amount >= 0),
    note           text,
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX legacy_service_notes_farm_date_idx ON legacy_service_notes (farm_id, date DESC, number DESC);

CREATE TABLE legacy_service_note_items (
    id               uuid PRIMARY KEY,
    farm_id          uuid NOT NULL REFERENCES farms (id),
    note_id          uuid NOT NULL REFERENCES legacy_service_notes (id),
    seq              integer NOT NULL,
    name             text NOT NULL,
    qty              numeric(14, 3) NOT NULL,
    unit             text NOT NULL,
    unit_price       bigint NOT NULL CHECK (unit_price >= 0),
    subtotal_amount  bigint NOT NULL CHECK (subtotal_amount >= 0)
);
CREATE INDEX legacy_service_note_items_note_idx ON legacy_service_note_items (note_id, seq);

-- Ternak terkunci Sales Order aktif (draft/proposed/processing; barisnya is_active) TIDAK boleh dibatch potong dan
-- TIDAK boleh berpindah kandang/blok (mutasi). Penjaga terakhir di basis data (siapa pun pelakunya, termasuk jalur yang
-- memakai id eksplisit tanpa lewat daftar kandidat): melanggar → check_violation. Pemeriksaan bisnis yang ramah
-- (409 state_conflict) tetap tugas port Ternak di lapisan aplikasi; lihat laporan opspenjualan.
CREATE FUNCTION livestock_sales_locked(p_farm uuid, p_livestock uuid) RETURNS boolean AS $$
    SELECT EXISTS (
        SELECT 1 FROM sales_order_items i JOIN sales_orders s ON s.id = i.sales_order_id
        WHERE i.farm_id = p_farm AND i.livestock_id = p_livestock AND i.is_active AND s.status IN ('draft', 'proposed', 'processing'));
$$ LANGUAGE sql STABLE;

CREATE FUNCTION slaughter_items_guard_sales_lock() RETURNS trigger AS $$
BEGIN
    IF NEW.active AND livestock_sales_locked(NEW.farm_id, NEW.livestock_id) THEN
        RAISE EXCEPTION 'Ternak terkunci Sales Order aktif; tidak dapat dijadwalkan potong.'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'slaughter_item_locked_by_sales_order';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER slaughter_items_guard_sales_lock_trg BEFORE INSERT ON slaughter_batch_items
    FOR EACH ROW EXECUTE FUNCTION slaughter_items_guard_sales_lock();

CREATE FUNCTION livestock_guard_sales_lock() RETURNS trigger AS $$
BEGIN
    IF (NEW.pen_id IS DISTINCT FROM OLD.pen_id OR NEW.block_id IS DISTINCT FROM OLD.block_id)
       AND livestock_sales_locked(NEW.farm_id, NEW.id) THEN
        RAISE EXCEPTION 'Ternak terkunci Sales Order aktif; tidak dapat dimutasi.'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'livestock_locked_by_sales_order';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER livestock_guard_sales_lock_trg BEFORE UPDATE OF pen_id, block_id ON livestock
    FOR EACH ROW EXECUTE FUNCTION livestock_guard_sales_lock();
