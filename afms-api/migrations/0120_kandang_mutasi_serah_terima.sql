-- 0120_kandang_mutasi_serah_terima.sql — mutasi ternak dan serah terima shift.
-- Rujukan ke tabel domain lain (ternak, selisih) = kolom uuid biasa; FK ditambah di 0900.

CREATE TABLE transfers (
    id                 uuid PRIMARY KEY,
    farm_id            uuid NOT NULL REFERENCES farms (id),
    number             text NOT NULL,                       -- MUTASI-YYYY-MM-NNNN
    type               text NOT NULL CHECK (type IN ('pen', 'block', 'animal')),
    status             text NOT NULL DEFAULT 'recorded' CHECK (status IN ('recorded', 'sent')),
    date               date NOT NULL,
    source_pen_id      uuid NOT NULL REFERENCES pens (id),
    source_block_id    uuid REFERENCES blocks (id),
    dest_pen_id        uuid NOT NULL REFERENCES pens (id),
    dest_block_id      uuid REFERENCES blocks (id),
    livestock_count    integer NOT NULL CHECK (livestock_count > 0),
    reason             text NOT NULL CHECK (reason IN ('separation', 'capacity', 'quarantine', 'other')),
    quarantine_reason  text CHECK (quarantine_reason IN ('sick', 'birth')),
    reason_note        text,
    notes              text,
    quarantine_effect  text NOT NULL DEFAULT 'none' CHECK (quarantine_effect IN ('none', 'started', 'ended')),
    quarantine_count   integer NOT NULL DEFAULT 0,
    pic_id             uuid NOT NULL REFERENCES users (id),
    created_by         uuid NOT NULL REFERENCES users (id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX transfers_farm_date_idx ON transfers (farm_id, date DESC, created_at DESC);
CREATE INDEX transfers_source_pen_idx ON transfers (farm_id, source_pen_id);
CREATE INDEX transfers_dest_pen_idx ON transfers (farm_id, dest_pen_id);

CREATE TABLE transfer_items (
    id                 uuid PRIMARY KEY,
    transfer_id        uuid NOT NULL REFERENCES transfers (id),
    farm_id            uuid NOT NULL REFERENCES farms (id),
    livestock_id       uuid NOT NULL,                       -- FK→livestock(id) di 0900
    eartag             text NOT NULL,                       -- salinan saat mutasi
    from_pen_id        uuid REFERENCES pens (id),
    from_block_id      uuid REFERENCES blocks (id),
    to_pen_id          uuid NOT NULL REFERENCES pens (id),
    to_block_id        uuid REFERENCES blocks (id),
    weight_g           bigint,
    health_status      text NOT NULL DEFAULT 'healthy',
    result             text NOT NULL DEFAULT 'moved' CHECK (result IN ('moved', 'in_transit')),
    quarantine_changed boolean NOT NULL DEFAULT false,      -- true = ternak ini memulai/mengakhiri karantina
    quarantine_days    integer                              -- hanya efek 'ended'
);
CREATE INDEX transfer_items_transfer_idx ON transfer_items (transfer_id);
CREATE INDEX transfer_items_livestock_idx ON transfer_items (farm_id, livestock_id);
CREATE INDEX transfer_items_to_block_idx ON transfer_items (farm_id, to_block_id);
CREATE INDEX transfer_items_from_block_idx ON transfer_items (farm_id, from_block_id);

CREATE TABLE handovers (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    number            text NOT NULL,                        -- SERAH-TERIMA-YYYY-MM-NNNN
    date              date NOT NULL,
    handover_time     text NOT NULL CHECK (handover_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    from_shift_id     uuid NOT NULL REFERENCES shifts (id),
    to_shift_id       uuid NOT NULL REFERENCES shifts (id),
    pen_id            uuid NOT NULL REFERENCES pens (id),
    block_id          uuid REFERENCES blocks (id),          -- NULL = seluruh kandang
    system_count      integer NOT NULL,                     -- dibekukan saat simpan
    physical_count    integer NOT NULL CHECK (physical_count >= 0),
    difference        integer NOT NULL,
    sick_count        integer NOT NULL DEFAULT 0 CHECK (sick_count >= 0),
    quarantine_count  integer NOT NULL DEFAULT 0 CHECK (quarantine_count >= 0),
    dead_count        integer NOT NULL DEFAULT 0 CHECK (dead_count >= 0),
    feed_status       text NOT NULL CHECK (feed_status IN ('sufficient', 'low', 'empty')),
    water_status      text NOT NULL CHECK (water_status IN ('sufficient', 'low', 'empty')),
    giver_id          uuid NOT NULL REFERENCES users (id),
    receiver_id       uuid NOT NULL REFERENCES users (id),
    issue             text,
    follow_up         text,
    notes             text,
    variance_id       uuid,                                 -- FK→dokumen selisih (modul Variance) di 0900
    variance_number   text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX handovers_farm_date_idx ON handovers (farm_id, date DESC, handover_time DESC);
CREATE INDEX handovers_pen_idx ON handovers (farm_id, pen_id);

-- Hitungan per blok (satu baris bila serah terima untuk satu blok; kosong block_id = seluruh kandang).
CREATE TABLE handover_counts (
    handover_id     uuid NOT NULL REFERENCES handovers (id),
    block_id        uuid REFERENCES blocks (id),
    system_count    integer NOT NULL,
    physical_count  integer NOT NULL
);
CREATE INDEX handover_counts_handover_idx ON handover_counts (handover_id);
