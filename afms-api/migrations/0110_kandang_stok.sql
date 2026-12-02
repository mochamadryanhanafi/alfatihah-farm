-- 0110_kandang_stok.sql — stok & persediaan, pembelian, pemberian pakan.
-- Kuantitas numeric(14,3) + satuan; uang bigint rupiah. Saldo stok tidak boleh minus (CHECK + FOR UPDATE di aplikasi).

CREATE TABLE stock_categories (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    kind        text NOT NULL CHECK (kind IN ('feed', 'medicine', 'vitamin', 'supplement', 'other')),
    sort_order  integer NOT NULL DEFAULT 0,
    is_active   boolean NOT NULL DEFAULT true,
    UNIQUE (farm_id, name)
);

CREATE TABLE stock_items (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    code                text NOT NULL,                  -- PKN-001, dibuat server
    name                text NOT NULL,
    category_id         uuid NOT NULL REFERENCES stock_categories (id),
    unit                text NOT NULL,
    package_unit        text,
    package_size_qty    numeric(14,3),
    default_supplier_id uuid REFERENCES suppliers (id),
    min_qty             numeric(14,3) NOT NULL DEFAULT 0 CHECK (min_qty >= 0),
    on_hand_qty         numeric(14,3) NOT NULL DEFAULT 0 CHECK (on_hand_qty >= 0),
    avg_price           bigint NOT NULL DEFAULT 0 CHECK (avg_price >= 0),   -- 💰 rata-rata bergerak tertimbang / satuan dasar
    last_price          bigint CHECK (last_price >= 0),                      -- 💰 harga pembelian terbaru
    initial_last_price  bigint CHECK (initial_last_price >= 0),              -- 💰 isian awal saat item dibuat
    status              text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    version             integer NOT NULL DEFAULT 1,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CHECK ((package_unit IS NULL) = (package_size_qty IS NULL)),
    UNIQUE (farm_id, code)
);
CREATE UNIQUE INDEX stock_items_farm_name_key ON stock_items (farm_id, lower(name));
CREATE INDEX stock_items_farm_category_idx ON stock_items (farm_id, category_id);

-- Buku besar stok. qty bertanda (+ masuk, − keluar). Hapus = soft delete (deleted_*).
-- Pemakaian non-pakan dan penyesuaian disimpan langsung di baris ini (source_id = id baris).
CREATE TABLE stock_movements (
    id              uuid PRIMARY KEY,
    farm_id         uuid NOT NULL REFERENCES farms (id),
    item_id         uuid NOT NULL REFERENCES stock_items (id),
    type            text NOT NULL CHECK (type IN ('purchase', 'usage', 'adjustment')),
    source_type     text NOT NULL CHECK (source_type IN ('purchase', 'feeding', 'usage', 'adjustment')),
    source_id       uuid NOT NULL,
    date            date NOT NULL,
    qty             numeric(14,3) NOT NULL CHECK (qty <> 0),
    unit_price      bigint,                              -- 💰 hanya pembelian
    value_amount    bigint NOT NULL DEFAULT 0 CHECK (value_amount >= 0),   -- 💰 dibekukan saat transaksi
    pen_id          uuid REFERENCES pens (id),
    time_slot       text CHECK (time_slot IN ('morning', 'midday', 'evening', 'night')),
    package_qty     numeric(14,3),
    package_unit    text,
    supplier_id     uuid REFERENCES suppliers (id),
    invoice_no      text,
    before_qty      numeric(14,3),
    after_qty       numeric(14,3),
    note            text,
    actor_id        uuid REFERENCES users (id),
    created_at      timestamptz NOT NULL DEFAULT now(),
    deleted_at      timestamptz,
    deleted_by      uuid REFERENCES users (id),
    deleted_reason  text
);
CREATE INDEX stock_movements_item_date_idx ON stock_movements (farm_id, item_id, date DESC) WHERE deleted_at IS NULL;
CREATE INDEX stock_movements_source_idx ON stock_movements (source_type, source_id);
CREATE INDEX stock_movements_date_idx ON stock_movements (farm_id, date) WHERE deleted_at IS NULL;

CREATE TABLE stock_purchases (
    id              uuid PRIMARY KEY,
    farm_id         uuid NOT NULL REFERENCES farms (id),
    delivery_date   date NOT NULL,
    invoice_no      text,
    supplier_id     uuid REFERENCES suppliers (id),
    pen_id          uuid REFERENCES pens (id),
    payment_status  text NOT NULL CHECK (payment_status IN ('unpaid', 'paid')),
    paid_date       date,
    pic_id          uuid NOT NULL REFERENCES users (id),
    notes           text,
    total_amount    bigint NOT NULL CHECK (total_amount > 0),   -- 💰
    created_by      uuid REFERENCES users (id),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    deleted_at      timestamptz,
    deleted_by      uuid REFERENCES users (id),
    deleted_reason  text
);
CREATE INDEX stock_purchases_farm_date_idx ON stock_purchases (farm_id, delivery_date DESC, created_at DESC) WHERE deleted_at IS NULL;

CREATE TABLE stock_purchase_items (
    id            uuid PRIMARY KEY,
    purchase_id   uuid NOT NULL REFERENCES stock_purchases (id),
    farm_id       uuid NOT NULL REFERENCES farms (id),
    item_id       uuid NOT NULL REFERENCES stock_items (id),
    position      integer NOT NULL,
    qty           numeric(14,3) NOT NULL CHECK (qty > 0),    -- selalu satuan dasar
    input_unit    text NOT NULL CHECK (input_unit IN ('base', 'package')),
    package_qty   numeric(14,3),
    package_unit  text,
    unit_price    bigint NOT NULL CHECK (unit_price > 0),    -- 💰 per satuan dasar
    line_amount   bigint NOT NULL CHECK (line_amount > 0),   -- 💰
    movement_id   uuid REFERENCES stock_movements (id)
);
CREATE INDEX stock_purchase_items_purchase_idx ON stock_purchase_items (purchase_id, position);
CREATE INDEX stock_purchase_items_item_idx ON stock_purchase_items (farm_id, item_id);

-- Dokumen Biaya sistem hasil posting pembelian (satu per kelompok biaya); position 0 = dokumen utama (`cost`).
CREATE TABLE stock_purchase_costs (
    purchase_id  uuid NOT NULL REFERENCES stock_purchases (id),
    position     integer NOT NULL,
    "group"      text NOT NULL,
    source_ref   text NOT NULL,
    expense_id   uuid NOT NULL REFERENCES expenses (id),
    number       text NOT NULL,
    amount       bigint NOT NULL CHECK (amount > 0),
    PRIMARY KEY (purchase_id, position)
);

CREATE TABLE feedings (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    number      text NOT NULL,                              -- PAKAN-YYYY-MM-NNNN
    date        date NOT NULL,
    time_slot   text NOT NULL CHECK (time_slot IN ('morning', 'midday', 'evening', 'night')),
    pen_id      uuid NOT NULL REFERENCES pens (id),
    block_id    uuid REFERENCES blocks (id),
    officer_id  uuid NOT NULL REFERENCES users (id),
    purpose     text NOT NULL,
    notes       text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX feedings_farm_date_idx ON feedings (farm_id, date DESC, time_slot);
CREATE INDEX feedings_pen_idx ON feedings (farm_id, pen_id, date DESC);

CREATE TABLE feeding_items (
    id              uuid PRIMARY KEY,
    feeding_id      uuid NOT NULL REFERENCES feedings (id),
    farm_id         uuid NOT NULL REFERENCES farms (id),
    item_id         uuid NOT NULL REFERENCES stock_items (id),
    position        integer NOT NULL,
    qty             numeric(14,3) NOT NULL CHECK (qty > 0),  -- satuan dasar
    avg_price       bigint NOT NULL DEFAULT 0,               -- 💰 dibekukan
    value_amount    bigint NOT NULL DEFAULT 0,               -- 💰 dibekukan; dasar alokasi biaya pakan per kandang
    movement_id     uuid REFERENCES stock_movements (id),
    deleted_at      timestamptz,
    deleted_by      uuid REFERENCES users (id),
    deleted_reason  text
);
CREATE INDEX feeding_items_feeding_idx ON feeding_items (feeding_id, position);
CREATE INDEX feeding_items_item_idx ON feeding_items (farm_id, item_id) WHERE deleted_at IS NULL;
