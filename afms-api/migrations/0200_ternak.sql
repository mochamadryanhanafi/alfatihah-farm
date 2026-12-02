-- Modul Ternak (docs/endpoints/02-ternak.md): master data ternak, ternak masuk, penimbangan, kesehatan,
-- karantina, ternak keluar, kematian. Tanpa BEGIN/COMMIT (runner membungkus).
-- FK hanya ke tabel 0001_core dan tabel di berkas ini; rujukan ke domain lain = uuid biasa (FK di 0900).

-- Master ras.
CREATE TABLE breeds (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    is_active   boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX breeds_farm_name_key ON breeds (farm_id, lower(name));

-- Master jenis penanganan dan pilihan penyakit/keluhan (lookup AFMS-110).
CREATE TABLE treatment_types (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    sort_order  integer NOT NULL DEFAULT 0,
    is_active   boolean NOT NULL DEFAULT true
);
CREATE UNIQUE INDEX treatment_types_farm_name_key ON treatment_types (farm_id, lower(name));

CREATE TABLE health_complaints (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX health_complaints_farm_name_key ON health_complaints (farm_id, lower(name));

-- Ternak. eartag unik per farm (termasuk yang sudah keluar; Q-13). pen_id/block_id = lokasi sekarang,
-- untuk ternak keluar = lokasi terakhir. last_weight_g/last_weighed_on/initial_weight_g didenormalisasi dari weighings.
CREATE TABLE livestock (
    id                    uuid PRIMARY KEY,
    farm_id               uuid NOT NULL REFERENCES farms (id),
    eartag                text NOT NULL,
    sex                   text NOT NULL CHECK (sex IN ('male', 'female')),
    breed_id              uuid REFERENCES breeds (id),
    status                text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'dead', 'sold_alive', 'slaughtered', 'exited')),
    condition             text NOT NULL DEFAULT 'healthy' CHECK (condition IN ('healthy', 'sick', 'weak', 'nursing', 'weaned', 'adapting')),
    birth_date            date,
    eartag_color          text,
    origin                text NOT NULL CHECK (origin IN ('purchase', 'born_on_farm', 'partner_consignment')),
    supplier_id           uuid,                                   -- FK→suppliers(id) di 0900
    partner_id            uuid,                                   -- FK→partners(id) di 0900
    dam_id                uuid REFERENCES livestock (id),
    photo_upload_id       uuid REFERENCES uploads (id),
    entry_date            date NOT NULL,
    initial_weight_g      bigint NOT NULL CHECK (initial_weight_g > 0),
    last_weight_g         bigint CHECK (last_weight_g > 0),
    last_weighed_on       date,
    pen_id                uuid NOT NULL,                          -- FK→pens(id) di 0900
    block_id              uuid,                                   -- FK→blocks(id) di 0900
    located_since         date,
    is_quarantined        boolean NOT NULL DEFAULT false,
    active_quarantine_id  uuid,                                   -- FK ke quarantines ditambahkan di bawah
    purchase_price_amount bigint CHECK (purchase_price_amount >= 0),
    notes                 text,
    version               integer NOT NULL DEFAULT 1,
    created_by            uuid REFERENCES users (id),
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, eartag)
);
CREATE INDEX livestock_farm_status_idx ON livestock (farm_id, status);
CREATE INDEX livestock_farm_place_idx ON livestock (farm_id, pen_id, block_id);
CREATE INDEX livestock_farm_supplier_idx ON livestock (farm_id, supplier_id);
CREATE INDEX livestock_dam_idx ON livestock (dam_id) WHERE dam_id IS NOT NULL;

-- Dokumen ternak (hanya-baca di mobile; Q-10).
CREATE TABLE livestock_documents (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    livestock_id  uuid NOT NULL REFERENCES livestock (id),
    name          text NOT NULL,
    content_type  text NOT NULL,
    size          bigint NOT NULL,
    storage_key   text NOT NULL,
    uploaded_by   uuid REFERENCES users (id),
    uploaded_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX livestock_documents_idx ON livestock_documents (farm_id, livestock_id, uploaded_at DESC);

-- Riwayat lokasi (tab Mutasi). transfer_* = dokumen MUTASI-… milik modul Kandang (tanpa FK).
CREATE TABLE livestock_movements (
    id               uuid PRIMARY KEY,
    farm_id          uuid NOT NULL REFERENCES farms (id),
    livestock_id     uuid NOT NULL REFERENCES livestock (id),
    type             text NOT NULL CHECK (type IN ('intake', 'transfer_in', 'transfer_out')),
    date             date NOT NULL,
    from_pen_id      uuid,
    from_block_id    uuid,
    to_pen_id        uuid NOT NULL,
    to_block_id      uuid,
    transfer_id      uuid,                                        -- FK→transfers(id) di 0900
    transfer_number  text,
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX livestock_movements_idx ON livestock_movements (farm_id, livestock_id, date DESC, created_at DESC);

-- Catatan ternak masuk: satu baris per ternak.
CREATE TABLE livestock_intakes (
    id                   uuid PRIMARY KEY,
    farm_id              uuid NOT NULL REFERENCES farms (id),
    livestock_id         uuid NOT NULL UNIQUE REFERENCES livestock (id),
    entry_date           date NOT NULL,
    initial_weight_g     bigint NOT NULL CHECK (initial_weight_g > 0),
    origin               text NOT NULL CHECK (origin IN ('purchase', 'born_on_farm', 'partner_consignment')),
    supplier_id          uuid,                                    -- FK→suppliers(id) di 0900
    source_name          text,
    placement_pen_id     uuid NOT NULL,                           -- FK→pens(id) di 0900
    placement_block_id   uuid,                                    -- FK→blocks(id) di 0900
    quarantine_id        uuid,
    created_by           uuid REFERENCES users (id),
    created_at           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX livestock_intakes_idx ON livestock_intakes (farm_id, entry_date DESC, created_at DESC);

-- Penimbangan. Koreksi = baris baru (corrects_id) + baris lama ditandai 'superseded'; tidak ada hapus/ubah bobot.
-- seq_at = kunci urut kronologis (baris pengganti mewarisi seq_at baris lama).
CREATE TABLE weighings (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    livestock_id        uuid NOT NULL REFERENCES livestock (id),
    date                date NOT NULL,
    type                text NOT NULL CHECK (type IN ('initial', 'routine')),
    weight_g            bigint NOT NULL CHECK (weight_g > 0),
    notes               text,
    officer_id          uuid,                                     -- pegawai (employees, domain Tim) atau pengguna bila tak ada pegawai
    officer_name        text NOT NULL,
    is_unusual          boolean NOT NULL DEFAULT false,
    correction_state    text NOT NULL DEFAULT 'none' CHECK (correction_state IN ('none', 'corrected', 'superseded')),
    corrects_id         uuid REFERENCES weighings (id),
    correction_reason   text,
    corrected_by        uuid REFERENCES users (id),
    corrected_by_name   text,
    seq_at              timestamptz NOT NULL DEFAULT now(),
    created_by          uuid REFERENCES users (id),
    created_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX weighings_livestock_idx ON weighings (farm_id, livestock_id, date DESC, seq_at DESC);
CREATE INDEX weighings_day_idx ON weighings (farm_id, date, type);
-- Satu catatan hanya boleh dikoreksi sekali (pengganti tunggal).
CREATE UNIQUE INDEX weighings_one_replacement_key ON weighings (corrects_id) WHERE corrects_id IS NOT NULL;
-- Satu bobot awal berlaku per ternak.
CREATE UNIQUE INDEX weighings_one_initial_key ON weighings (livestock_id) WHERE type = 'initial' AND correction_state <> 'superseded';

-- Episode karantina.
CREATE TABLE quarantines (
    id                    uuid PRIMARY KEY,
    farm_id               uuid NOT NULL REFERENCES farms (id),
    livestock_id          uuid NOT NULL REFERENCES livestock (id),
    status                text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cleared', 'dead')),
    source                text NOT NULL CHECK (source IN ('health_record', 'intake', 'transfer')),
    quarantine_pen_id     uuid NOT NULL,                          -- FK→pens(id) di 0900
    quarantine_block_id   uuid,                                   -- FK→blocks(id) di 0900
    origin_pen_id         uuid,
    origin_block_id       uuid,
    start_date            date NOT NULL,
    end_date              date,
    complaint             text,
    officer_id            uuid,
    officer_name          text,
    is_health_cleared     boolean,
    destination           text CHECK (destination IN ('origin_block', 'other_pen', 'stay')),
    end_transfer_id       uuid,                                   -- FK→transfers(id) di 0900
    end_transfer_number   text,
    end_notes             text,
    created_by            uuid REFERENCES users (id),
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    CHECK (end_date IS NULL OR end_date >= start_date)
);
-- Satu ternak satu episode karantina aktif.
CREATE UNIQUE INDEX quarantines_one_active_key ON quarantines (livestock_id) WHERE status = 'active';
CREATE INDEX quarantines_farm_status_idx ON quarantines (farm_id, status, start_date DESC);
CREATE INDEX quarantines_livestock_idx ON quarantines (livestock_id, start_date DESC);

ALTER TABLE livestock ADD CONSTRAINT livestock_active_quarantine_fk FOREIGN KEY (active_quarantine_id) REFERENCES quarantines (id);
ALTER TABLE livestock_intakes ADD CONSTRAINT livestock_intakes_quarantine_fk FOREIGN KEY (quarantine_id) REFERENCES quarantines (id);

-- Catatan kesehatan: satu baris per ternak.
CREATE TABLE health_records (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    livestock_id        uuid NOT NULL REFERENCES livestock (id),
    date                date NOT NULL,
    treatment_type_id   uuid NOT NULL REFERENCES treatment_types (id),
    complaint           text,
    action              text,
    medicine_item_id    uuid,                                     -- FK→stock_items(id) di 0900
    medicine_name       text,
    dose                text,
    result_notes        text,
    officer_id          uuid,
    officer_name        text NOT NULL,
    status_after        text NOT NULL CHECK (status_after IN ('active', 'quarantine')),
    quarantine_id       uuid REFERENCES quarantines (id),
    is_recovered        boolean NOT NULL DEFAULT false,
    recovered_at        timestamptz,
    recovered_by        uuid REFERENCES users (id),
    recovered_by_name   text,
    recorded_by         uuid REFERENCES users (id),
    recorded_by_name    text NOT NULL,
    created_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX health_records_date_idx ON health_records (farm_id, date DESC, created_at DESC);
CREATE INDEX health_records_livestock_idx ON health_records (farm_id, livestock_id, date DESC, created_at DESC);
CREATE INDEX health_records_quarantine_idx ON health_records (quarantine_id) WHERE quarantine_id IS NOT NULL;

-- Ternak keluar (otomatis dari invoice/pemotongan/kematian, atau manual). Nomor KELUAR-YYYY-MM-NNNN.
CREATE TABLE livestock_exits (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    number              text NOT NULL,
    livestock_id        uuid NOT NULL UNIQUE REFERENCES livestock (id),
    category            text NOT NULL CHECK (category IN ('sold', 'slaughtered', 'dead', 'grant', 'farm_transfer', 'other')),
    source_type         text NOT NULL CHECK (source_type IN ('invoice', 'slaughter', 'mortality', 'manual')),
    source_id           uuid,                                     -- invoice/pemotongan/kematian; tanpa FK
    source_number       text,
    customer_id         uuid,                                     -- FK→customers(id) di 0900
    customer_name       text,
    date                date NOT NULL,
    origin_pen_id       uuid,
    origin_block_id     uuid,
    exit_weight_g       bigint CHECK (exit_weight_g > 0),
    last_weight_g       bigint,
    pic_id              uuid,
    pic_name            text,
    cause               text,
    destination         text,
    notes               text,
    recorded_by         uuid REFERENCES users (id),
    recorded_at         timestamptz NOT NULL DEFAULT now(),
    created_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX livestock_exits_date_idx ON livestock_exits (farm_id, date DESC, created_at DESC);

-- Kematian. Nomor MATI-YYYY-MM-NNNN. loss_amount = round(death_weight_g * price_per_kg_amount / 1000), tersimpan saat dibuat.
CREATE TABLE mortalities (
    id                    uuid PRIMARY KEY,
    farm_id               uuid NOT NULL REFERENCES farms (id),
    number                text NOT NULL,
    livestock_id          uuid NOT NULL UNIQUE REFERENCES livestock (id),
    exit_id               uuid NOT NULL REFERENCES livestock_exits (id),
    date                  date NOT NULL,
    death_weight_g        bigint NOT NULL CHECK (death_weight_g > 0),
    cause                 text NOT NULL,
    officer_id            uuid,
    officer_name          text NOT NULL,
    price_per_kg_amount   bigint NOT NULL CHECK (price_per_kg_amount >= 0),
    loss_amount           bigint NOT NULL CHECK (loss_amount >= 0),
    notes                 text,
    photo_upload_id       uuid REFERENCES uploads (id),
    status                text NOT NULL DEFAULT 'reported' CHECK (status IN ('reported', 'approved')),
    reported_by           uuid REFERENCES users (id),
    reported_by_name      text NOT NULL,
    approved_by           uuid REFERENCES users (id),
    approved_by_name      text,
    approved_at           timestamptz,
    created_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX mortalities_date_idx ON mortalities (farm_id, date DESC, created_at DESC);
