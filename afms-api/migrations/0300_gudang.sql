-- 0300_gudang.sql — modul Pemotongan & Gudang (docs/endpoints/04-pemotongan-gudang.md). Tanpa BEGIN/COMMIT (runner membungkus).
-- Konvensi: uang bigint rupiah, bobot bigint gram, qty numeric(14,2), enum = text + CHECK bernilai persis enum API.
-- FK hanya ke tabel 0001_core dan tabel di berkas ini. Rujukan ke domain lain = uuid biasa (FK→… di 0900).

-- ---------------------------------------------------------------------------------------------
-- Master gudang (dikelola di web; aplikasi hanya membaca)
-- ---------------------------------------------------------------------------------------------
CREATE TABLE warehouses (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    code        text NOT NULL,                              -- CHL-1
    name        text NOT NULL,                              -- Chiller 1
    type        text NOT NULL CHECK (type IN ('cold_storage', 'chiller', 'freezer')),
    is_active   boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, code)
);
CREATE INDEX warehouses_farm_name_idx ON warehouses (farm_id, name);

CREATE TABLE storage_locations (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    warehouse_id      uuid NOT NULL REFERENCES warehouses (id),
    code              text NOT NULL,                        -- R1-A
    zone_name         text NOT NULL,                        -- Rak 1
    capacity_weight_g bigint NOT NULL DEFAULT 0 CHECK (capacity_weight_g >= 0),
    is_active         boolean NOT NULL DEFAULT true,
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (warehouse_id, code)
);
CREATE INDEX storage_locations_farm_idx ON storage_locations (farm_id, warehouse_id, code);

CREATE TABLE product_types (
    id                          uuid PRIMARY KEY,
    farm_id                     uuid NOT NULL REFERENCES farms (id),
    code                        text NOT NULL,              -- PRD-KRK
    name                        text NOT NULL,              -- Karkas Domba
    category_name               text NOT NULL,              -- Karkas
    unit                        text NOT NULL,              -- ekor, pcs, set, pack
    shelf_life_days             integer NOT NULL DEFAULT 0 CHECK (shelf_life_days >= 0),
    is_default_carcass_product  boolean NOT NULL DEFAULT false,
    is_active                   boolean NOT NULL DEFAULT true,
    created_at                  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, code)
);
CREATE INDEX product_types_farm_name_idx ON product_types (farm_id, name);

-- ---------------------------------------------------------------------------------------------
-- Pemotongan
-- ---------------------------------------------------------------------------------------------
CREATE TABLE slaughter_batches (
    id                           uuid PRIMARY KEY,
    farm_id                      uuid NOT NULL REFERENCES farms (id),
    number                       text NOT NULL,             -- POTONG-YYYY-MM-NNNN
    status                       text NOT NULL CHECK (status IN ('scheduled', 'slaughtering', 'carcass_recorded', 'completed', 'cancelled')),
    slaughter_date               date NOT NULL,
    reason                       text NOT NULL CHECK (reason IN ('sale', 'sick')),
    note                         text,
    created_by                   uuid NOT NULL REFERENCES users (id),
    created_at                   timestamptz NOT NULL DEFAULT now(),
    completed_at                 timestamptz,
    completion_note              text,
    service_fee_per_head_amount  bigint CHECK (service_fee_per_head_amount IS NULL OR service_fee_per_head_amount >= 0),   -- 💰
    service_fee_total_amount     bigint CHECK (service_fee_total_amount IS NULL OR service_fee_total_amount >= 0),         -- 💰
    expense_id                   uuid,                       -- biaya sistem (expenses.id); tanpa FK agar modul terisolasi
    expense_number               text,
    cancelled_at                 timestamptz,
    cancel_reason                text,
    version                      integer NOT NULL DEFAULT 1,
    updated_at                   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX slaughter_batches_farm_date_idx ON slaughter_batches (farm_id, slaughter_date DESC, number DESC);
CREATE INDEX slaughter_batches_farm_status_idx ON slaughter_batches (farm_id, status);

CREATE TABLE slaughter_batch_items (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    batch_id          uuid NOT NULL REFERENCES slaughter_batches (id),
    livestock_id      uuid NOT NULL,                         -- FK→livestock(id) di 0900
    eartag            text NOT NULL,
    pen_name          text NOT NULL DEFAULT '',
    block_name        text NOT NULL DEFAULT '',
    last_weight_g     bigint,
    status            text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'slaughtered')),
    live_weight_g     bigint,
    carcass_weight_g  bigint,
    carcass_id        uuid,                                  -- FK ke carcasses ditambahkan di bawah
    -- active = butir masih mengunci ternak (batch scheduled/slaughtering/carcass_recorded). Indeks unik parsial di bawah
    -- menjamin "satu ternak satu batch potong aktif" walau dua permintaan berjalan bersamaan.
    active            boolean NOT NULL DEFAULT true,
    version           integer NOT NULL DEFAULT 1,
    created_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX slaughter_batch_items_batch_idx ON slaughter_batch_items (batch_id, status, eartag);
CREATE UNIQUE INDEX slaughter_batch_items_active_livestock_key ON slaughter_batch_items (livestock_id) WHERE active;

CREATE TABLE carcasses (
    id                 uuid PRIMARY KEY,
    farm_id            uuid NOT NULL REFERENCES farms (id),
    number             text NOT NULL,                        -- KARKAS-YYYY-MM-NNNN
    status             text NOT NULL CHECK (status IN ('fresh', 'stored', 'processed', 'shipped', 'rejected')),
    slaughter_batch_id uuid NOT NULL REFERENCES slaughter_batches (id),
    slaughter_item_id  uuid NOT NULL REFERENCES slaughter_batch_items (id),
    livestock_id       uuid NOT NULL,                        -- FK→livestock(id) di 0900
    eartag             text NOT NULL,
    slaughter_date     date NOT NULL,
    live_weight_g      bigint NOT NULL CHECK (live_weight_g > 0),
    carcass_weight_g   bigint NOT NULL CHECK (carcass_weight_g > 0),
    location_id        uuid REFERENCES storage_locations (id),   -- hanya saat stored
    product_stock_id   uuid,                                 -- stok hasil penerimaan (FK di bawah)
    received_on        date,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX carcasses_farm_date_idx ON carcasses (farm_id, slaughter_date DESC, number DESC);
CREATE INDEX carcasses_farm_status_idx ON carcasses (farm_id, status);
CREATE INDEX carcasses_batch_idx ON carcasses (slaughter_batch_id);
ALTER TABLE slaughter_batch_items ADD CONSTRAINT slaughter_batch_items_carcass_fk FOREIGN KEY (carcass_id) REFERENCES carcasses (id);

-- ---------------------------------------------------------------------------------------------
-- Gudang: penerimaan, stok produk, kartu stok
-- ---------------------------------------------------------------------------------------------
CREATE TABLE cold_storage_receipts (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    source              text NOT NULL CHECK (source IN ('batch', 'manual')),
    slaughter_batch_id  uuid REFERENCES slaughter_batches (id),
    product_type_id     uuid NOT NULL REFERENCES product_types (id),
    location_id         uuid REFERENCES storage_locations (id),
    received_on         date NOT NULL,
    recording_mode      text CHECK (recording_mode IN ('per_carcass', 'combined')),
    carcass_count       integer NOT NULL DEFAULT 0,
    total_weight_g      bigint NOT NULL DEFAULT 0,
    note                text,
    created_by          uuid NOT NULL REFERENCES users (id),
    created_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX cold_storage_receipts_farm_idx ON cold_storage_receipts (farm_id, received_on DESC);

-- Nomor stok produk per farm ("No. 00021"): penghitung atomik (upsert mengunci baris sampai commit).
CREATE TABLE product_stock_counters (
    farm_id  uuid PRIMARY KEY REFERENCES farms (id),
    last     integer NOT NULL DEFAULT 0
);

CREATE TABLE product_stocks (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    number              text NOT NULL,                       -- 00021 (5 digit)
    product_type_id     uuid NOT NULL REFERENCES product_types (id),
    qty                 numeric(14, 2) NOT NULL CHECK (qty >= 0),
    weight_g            bigint NOT NULL CHECK (weight_g >= 0),   -- saldo TIDAK boleh minus
    initial_weight_g    bigint NOT NULL CHECK (initial_weight_g >= 0),
    location_id         uuid REFERENCES storage_locations (id),
    received_on         date NOT NULL,
    production_date     date,
    expires_on          date NOT NULL,
    cost_per_kg_price   bigint CHECK (cost_per_kg_price IS NULL OR cost_per_kg_price >= 0),  -- 💰 HPP per kg
    note                text,
    slaughter_batch_id  uuid REFERENCES slaughter_batches (id),
    receipt_id          uuid REFERENCES cold_storage_receipts (id),
    created_by          uuid REFERENCES users (id),
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    version             integer NOT NULL DEFAULT 1,
    UNIQUE (farm_id, number)
);
-- Urutan FEFO: kedaluwarsa terdekat dulu (stok berbobot saja).
CREATE INDEX product_stocks_fefo_idx ON product_stocks (farm_id, product_type_id, expires_on, received_on, number) WHERE weight_g > 0;
CREATE INDEX product_stocks_location_idx ON product_stocks (farm_id, location_id);
ALTER TABLE carcasses ADD CONSTRAINT carcasses_product_stock_fk FOREIGN KEY (product_stock_id) REFERENCES product_stocks (id);

-- Karkas sumber sebuah stok (mode digabung = banyak; hasil proses mewarisi karkas bahannya).
CREATE TABLE product_stock_carcasses (
    product_stock_id  uuid NOT NULL REFERENCES product_stocks (id),
    carcass_id        uuid NOT NULL REFERENCES carcasses (id),
    PRIMARY KEY (product_stock_id, carcass_id)
);
CREATE INDEX product_stock_carcasses_carcass_idx ON product_stock_carcasses (carcass_id);

CREATE TABLE product_movements (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    product_stock_id  uuid NOT NULL REFERENCES product_stocks (id),
    type              text NOT NULL CHECK (type IN ('receipt', 'transfer', 'adjustment', 'process_out', 'process_in', 'shipment')),
    occurred_at       timestamptz NOT NULL,
    qty_delta         numeric(14, 2) NOT NULL,
    weight_delta_g    bigint NOT NULL,
    balance_qty       numeric(14, 2) NOT NULL,
    balance_weight_g  bigint NOT NULL,
    from_location_id  uuid REFERENCES storage_locations (id),
    to_location_id    uuid REFERENCES storage_locations (id),
    actor_id          uuid REFERENCES users (id),
    actor_name        text NOT NULL DEFAULT '',
    note              text,
    ref_type          text,                                  -- 'sales_order', 'shipment', … (pemanggil modul lain)
    ref_id            text,
    ref_number        text,
    seq               bigint GENERATED ALWAYS AS IDENTITY
);
CREATE INDEX product_movements_stock_idx ON product_movements (product_stock_id, occurred_at DESC, seq DESC);

-- Reservasi stok oleh modul Penjualan (status stok "Dipesan" = ada reservasi aktif).
CREATE TABLE product_reservations (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    product_stock_id  uuid NOT NULL REFERENCES product_stocks (id),
    ref_type          text NOT NULL,
    ref_id            text NOT NULL,
    qty               numeric(14, 2) NOT NULL CHECK (qty >= 0),
    weight_g          bigint NOT NULL CHECK (weight_g >= 0),
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (product_stock_id, ref_type, ref_id)
);
CREATE INDEX product_reservations_ref_idx ON product_reservations (farm_id, ref_type, ref_id);
