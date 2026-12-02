-- 0400_penjualan.sql — modul Penjualan (docs/endpoints/05-penjualan.md). Dijalankan runner dalam satu transaksi.
-- Konvensi: id uuid (UUID v7 dari aplikasi), uang bigint rupiah, bobot bigint gram, qty numeric(14,3),
-- tanggal kalender farm = date, kejadian = timestamptz. FK hanya ke tabel inti dan tabel migrasi ini;
-- rujukan ke domain lain = kolom uuid biasa (FK ditambah di 0900).

-- Master jasa (Aqiqah, Pupuk): harga bawaan; dikelola di web.
CREATE TABLE sales_services (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    kind           text NOT NULL CHECK (kind IN ('aqiqah', 'fertilizer')),
    name           text NOT NULL,
    unit           text NOT NULL,
    default_price  bigint NOT NULL CHECK (default_price > 0),
    is_active      boolean NOT NULL DEFAULT true
);
CREATE INDEX sales_services_farm_idx ON sales_services (farm_id, kind);

CREATE TABLE customers (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    type        text NOT NULL DEFAULT 'retail' CHECK (type IN ('retail', 'reseller', 'institution', 'partner', 'corporate', 'other')),
    company     text,
    phone       text,
    whatsapp    text,
    email       text,
    tax_id      text,                              -- NPWP
    address     text,
    city        text,                              -- A-9: kota tujuan (diisi web); null bila tak diketahui
    note        text,
    is_active   boolean NOT NULL DEFAULT true,
    term_days   integer NOT NULL DEFAULT 14 CHECK (term_days >= 0),   -- A-7: termin invoice
    version     integer NOT NULL DEFAULT 1,
    created_by  uuid REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX customers_farm_name_idx ON customers (farm_id, lower(name), id);

CREATE TABLE sales_orders (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    number              text NOT NULL,             -- SO-YYYY-MM-NNNN
    status              text NOT NULL CHECK (status IN ('draft', 'proposed', 'processing', 'shipped', 'completed', 'cancelled')),
    customer_id         uuid NOT NULL REFERENCES customers (id),
    order_date          date NOT NULL,
    sale_type           text NOT NULL CHECK (sale_type IN ('live_animal', 'meat_cut', 'carcass', 'aqiqah_service', 'fertilizer', 'mixed')),
    price_basis         text NOT NULL DEFAULT 'per_kg' CHECK (price_basis IN ('per_kg', 'per_head', 'package')),
    base_price          bigint CHECK (base_price IS NULL OR base_price > 0),
    customer_po         text,
    note                text,
    sales_batch_number  text,
    subtotal_amount     bigint NOT NULL DEFAULT 0 CHECK (subtotal_amount >= 0),
    extra_cost_amount   bigint NOT NULL DEFAULT 0 CHECK (extra_cost_amount >= 0),
    total_amount        bigint NOT NULL DEFAULT 0 CHECK (total_amount >= 0),
    total_qty           numeric(14, 3) NOT NULL DEFAULT 0,
    qty_unit            text,                      -- 'ekor' bila semua baris berekor, selain itu null
    total_weight_g      bigint NOT NULL DEFAULT 0,
    has_weight_override boolean NOT NULL DEFAULT false,
    submitted_at        timestamptz,
    cancelled_at        timestamptz,
    completed_at        timestamptz,
    created_by          uuid REFERENCES users (id),
    version             integer NOT NULL DEFAULT 1,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX sales_orders_farm_date_idx ON sales_orders (farm_id, order_date DESC, number DESC);
CREATE INDEX sales_orders_farm_customer_idx ON sales_orders (farm_id, customer_id);
CREATE INDEX sales_orders_farm_status_idx ON sales_orders (farm_id, status);

CREATE TABLE sales_order_items (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    sales_order_id      uuid NOT NULL REFERENCES sales_orders (id),
    seq                 integer NOT NULL,
    item_type           text NOT NULL CHECK (item_type IN ('livestock', 'product_weight', 'product_unit', 'carcass', 'service', 'custom')),
    title               text NOT NULL,
    subtitle            text,
    livestock_id        uuid,                      -- FK→livestock(id) di 0900
    eartag              text,
    category_name       text,
    breed_name          text,
    pen_name            text,
    block_code          text,
    stock_id            uuid,                      -- FK→product_stocks(id) di 0900
    product_id          uuid,                      -- FK→product_types(id) di 0900
    carcass_id          uuid,                      -- FK→carcasses(id) di 0900
    service_id          uuid REFERENCES sales_services (id),
    description         text,                      -- baris custom
    qty                 numeric(14, 3) NOT NULL CHECK (qty > 0),
    unit                text NOT NULL,
    weight_g            bigint,
    last_weight_g       bigint,
    is_weight_overridden boolean NOT NULL DEFAULT false,
    price_unit          text NOT NULL,
    unit_price          bigint NOT NULL CHECK (unit_price > 0),
    price_source        text NOT NULL CHECK (price_source IN ('item', 'header', 'default')),
    subtotal_amount     bigint NOT NULL CHECK (subtotal_amount >= 0),
    expires_on          date,
    -- false bila order dibatalkan (trigger di bawah) — melepas kunci ternak/karkas.
    is_active           boolean NOT NULL DEFAULT true
);
CREATE INDEX sales_order_items_so_idx ON sales_order_items (sales_order_id, seq);
CREATE INDEX sales_order_items_stock_idx ON sales_order_items (farm_id, stock_id) WHERE stock_id IS NOT NULL;
CREATE INDEX sales_order_items_service_idx ON sales_order_items (farm_id, service_id) WHERE service_id IS NOT NULL;
-- Satu ternak / satu karkas hanya di satu sales order aktif (kunci sejak draft).
CREATE UNIQUE INDEX sales_order_items_livestock_active_key ON sales_order_items (farm_id, livestock_id) WHERE livestock_id IS NOT NULL AND is_active;
CREATE UNIQUE INDEX sales_order_items_carcass_active_key ON sales_order_items (farm_id, carcass_id) WHERE carcass_id IS NOT NULL AND is_active;

-- Pembatalan SO (web) otomatis melepas kunci ternak/karkas, siapa pun pelakunya.
CREATE FUNCTION sales_orders_release_items() RETURNS trigger AS $$
BEGIN
    IF NEW.status = 'cancelled' AND OLD.status <> 'cancelled' THEN
        UPDATE sales_order_items SET is_active = false WHERE sales_order_id = NEW.id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER sales_orders_release_items_trg AFTER UPDATE OF status ON sales_orders
    FOR EACH ROW EXECUTE FUNCTION sales_orders_release_items();

CREATE TABLE sales_order_fees (
    id              uuid PRIMARY KEY,
    farm_id         uuid NOT NULL REFERENCES farms (id),
    sales_order_id  uuid NOT NULL REFERENCES sales_orders (id),
    kind            text NOT NULL CHECK (kind IN ('shipping', 'chiller', 'driver', 'driver_overtime', 'other')),
    amount          bigint NOT NULL CHECK (amount > 0),
    note            text,
    UNIQUE (sales_order_id, kind)
);

CREATE TABLE weigh_notes (
    id              uuid PRIMARY KEY,
    farm_id         uuid NOT NULL REFERENCES farms (id),
    number          text NOT NULL,                 -- NT-YYYY-MM-NNNN
    status          text NOT NULL CHECK (status IN ('draft', 'completed', 'cancelled')),
    customer_id     uuid NOT NULL REFERENCES customers (id),
    sales_order_id  uuid REFERENCES sales_orders (id),   -- null = nota lama tanpa SO
    date            date NOT NULL,
    head_count      integer NOT NULL DEFAULT 0,
    total_weight_g  bigint,                        -- null = bobot belum diisi (nota draft lama)
    customer_po     text,
    checker_name    text,
    note            text,
    created_by      uuid REFERENCES users (id),
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX weigh_notes_farm_date_idx ON weigh_notes (farm_id, date DESC, number DESC);
CREATE INDEX weigh_notes_farm_customer_idx ON weigh_notes (farm_id, customer_id);
-- Satu SO aktif hanya punya satu nota (submit idempoten di basis data).
CREATE UNIQUE INDEX weigh_notes_so_key ON weigh_notes (sales_order_id) WHERE sales_order_id IS NOT NULL AND status <> 'cancelled';

CREATE TABLE weigh_note_items (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    weigh_note_id  uuid NOT NULL REFERENCES weigh_notes (id),
    seq            integer NOT NULL,
    eartag         text NOT NULL,
    livestock_id   uuid,                           -- FK→livestock(id) di 0900
    is_registered  boolean NOT NULL DEFAULT true,
    category_name  text,
    weight_g       bigint NOT NULL
);
CREATE INDEX weigh_note_items_note_idx ON weigh_note_items (weigh_note_id, seq);
CREATE INDEX weigh_note_items_eartag_idx ON weigh_note_items (farm_id, eartag);

CREATE TABLE invoices (
    id                 uuid PRIMARY KEY,
    farm_id            uuid NOT NULL REFERENCES farms (id),
    number             text NOT NULL,              -- INV-YYYY-MM-NNNN
    -- Status dasar; 'overdue' TURUNAN (dihitung saat baca dari sisa > 0 dan due_date < hari ini).
    status             text NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid', 'partially_paid', 'paid', 'cancelled')),
    customer_id        uuid NOT NULL REFERENCES customers (id),
    sales_order_id     uuid REFERENCES sales_orders (id),
    weigh_note_id      uuid REFERENCES weigh_notes (id),
    invoice_date       date NOT NULL,
    due_date           date NOT NULL,
    term_days          integer NOT NULL DEFAULT 0,
    customer_po        text,
    subtotal_amount    bigint NOT NULL CHECK (subtotal_amount >= 0),
    extra_cost_amount  bigint NOT NULL DEFAULT 0 CHECK (extra_cost_amount >= 0),
    total_amount       bigint NOT NULL CHECK (total_amount >= 0),
    paid_amount        bigint NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),     -- Σ pembayaran posted, maksimal total
    overpaid_amount    bigint NOT NULL DEFAULT 0 CHECK (overpaid_amount >= 0),
    amount_in_words    text NOT NULL,
    ship_date          date,
    ship_address       text,
    sale_type          text NOT NULL,
    issued_at          timestamptz NOT NULL DEFAULT now(),
    created_by         uuid REFERENCES users (id),
    cancelled_by       uuid REFERENCES users (id),
    cancelled_at       timestamptz,
    cancel_reason      text,
    version            integer NOT NULL DEFAULT 1,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX invoices_farm_date_idx ON invoices (farm_id, invoice_date DESC, number DESC);
CREATE INDEX invoices_farm_customer_idx ON invoices (farm_id, customer_id);
CREATE INDEX invoices_farm_due_idx ON invoices (farm_id, due_date);
CREATE UNIQUE INDEX invoices_so_key ON invoices (sales_order_id) WHERE sales_order_id IS NOT NULL AND status <> 'cancelled';

CREATE TABLE invoice_items (
    id                  uuid PRIMARY KEY,
    farm_id             uuid NOT NULL REFERENCES farms (id),
    invoice_id          uuid NOT NULL REFERENCES invoices (id),
    seq                 integer NOT NULL,
    sales_order_item_id uuid REFERENCES sales_order_items (id),
    item_type           text NOT NULL,
    title               text NOT NULL,
    subtitle            text,
    -- cuplikan rujukan sumber (untuk prefill surat jalan)
    livestock_id        uuid,
    eartag              text,
    category_name       text,
    breed_name          text,
    pen_name            text,
    block_code          text,
    stock_id            uuid,
    product_id          uuid,
    carcass_id          uuid,
    qty                 numeric(14, 3) NOT NULL,
    unit                text NOT NULL,
    weight_g            bigint,
    price_unit          text NOT NULL,
    unit_price          bigint NOT NULL,
    subtotal_amount     bigint NOT NULL
);
CREATE INDEX invoice_items_invoice_idx ON invoice_items (invoice_id, seq);

CREATE TABLE invoice_fees (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    invoice_id  uuid NOT NULL REFERENCES invoices (id),
    kind        text NOT NULL CHECK (kind IN ('shipping', 'chiller', 'driver', 'driver_overtime', 'other')),
    amount      bigint NOT NULL CHECK (amount > 0),
    note        text,
    UNIQUE (invoice_id, kind)
);

CREATE TABLE receipts (
    id           uuid PRIMARY KEY,
    farm_id      uuid NOT NULL REFERENCES farms (id),
    number       text NOT NULL,                    -- KW-YYYY-MM-NNNN
    invoice_id   uuid NOT NULL REFERENCES invoices (id),
    payer_name   text NOT NULL,
    date         date NOT NULL,
    amount       bigint NOT NULL CHECK (amount >= 0),   -- grand total invoice
    purpose      text NOT NULL,
    kind         text NOT NULL DEFAULT 'auto_from_sales_order' CHECK (kind IN ('auto_from_sales_order')),
    -- Status kwitansi TURUNAN dari invoice (unpaid / down_payment / paid / cancelled); is_void = dibatalkan sendiri (web).
    is_void      boolean NOT NULL DEFAULT false,
    print_count  integer NOT NULL DEFAULT 0,
    receiver_id  uuid REFERENCES users (id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX receipts_farm_date_idx ON receipts (farm_id, date DESC, number DESC);
CREATE UNIQUE INDEX receipts_invoice_key ON receipts (invoice_id) WHERE NOT is_void;

CREATE TABLE payments (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    number            text NOT NULL,               -- BAYAR-YYYY-MM-NNNN
    status            text NOT NULL DEFAULT 'posted' CHECK (status IN ('posted', 'void')),
    invoice_id        uuid NOT NULL REFERENCES invoices (id),
    customer_id       uuid NOT NULL REFERENCES customers (id),
    payment_date      date NOT NULL,
    method            text NOT NULL CHECK (method IN ('cash', 'transfer', 'qris', 'giro', 'other')),
    amount            bigint NOT NULL CHECK (amount > 0),
    bank_account      text,
    reference_number  text,
    note              text,
    proof_upload_id   uuid REFERENCES uploads (id),
    outcome           text NOT NULL CHECK (outcome IN ('full', 'partial', 'overpaid')),
    overpaid_amount   bigint NOT NULL DEFAULT 0 CHECK (overpaid_amount >= 0),
    received_by       uuid REFERENCES users (id),
    void_reason       text,
    voided_at         timestamptz,
    voided_by         uuid REFERENCES users (id),
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX payments_farm_date_idx ON payments (farm_id, payment_date DESC, number DESC);
CREATE INDEX payments_farm_invoice_idx ON payments (farm_id, invoice_id);
CREATE INDEX payments_farm_customer_idx ON payments (farm_id, customer_id);

CREATE TABLE delivery_notes (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    number            text NOT NULL,               -- SJ-YYYY-MM-NNNN
    status            text NOT NULL DEFAULT 'issued' CHECK (status IN ('issued', 'void')),
    type              text NOT NULL CHECK (type IN ('live_animal', 'meat_product')),
    invoice_id        uuid REFERENCES invoices (id),   -- null = surat jalan mandiri
    sales_order_id    uuid REFERENCES sales_orders (id),
    customer_id       uuid NOT NULL REFERENCES customers (id),
    date              date NOT NULL,
    destination       text NOT NULL,
    destination_city  text,
    purpose           text,
    origin_unit       text,
    destination_unit  text,
    vehicle           text,
    plate_number      text,
    driver_name       text,
    note              text,
    void_reason       text,
    created_by        uuid REFERENCES users (id),
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX delivery_notes_farm_date_idx ON delivery_notes (farm_id, date DESC, number DESC);
CREATE INDEX delivery_notes_farm_customer_idx ON delivery_notes (farm_id, customer_id);
-- A-8: satu surat jalan aktif per invoice.
CREATE UNIQUE INDEX delivery_notes_invoice_key ON delivery_notes (invoice_id) WHERE invoice_id IS NOT NULL AND status = 'issued';

CREATE TABLE delivery_note_items (
    id               uuid PRIMARY KEY,
    farm_id          uuid NOT NULL REFERENCES farms (id),
    delivery_note_id uuid NOT NULL REFERENCES delivery_notes (id),
    seq              integer NOT NULL,
    invoice_item_id  uuid REFERENCES invoice_items (id),
    source_type      text NOT NULL CHECK (source_type IN ('livestock', 'product', 'carcass', 'manual')),
    title            text NOT NULL,
    subtitle         text,
    livestock_id     uuid,
    stock_id         uuid,
    product_id       uuid,
    carcass_id       uuid,
    qty              numeric(14, 3) NOT NULL,
    unit             text NOT NULL,
    weight_g         bigint NOT NULL DEFAULT 0,
    note             text
);
CREATE INDEX delivery_note_items_note_idx ON delivery_note_items (delivery_note_id, seq);

CREATE TABLE shipments (
    id                 uuid PRIMARY KEY,           -- 1:1 dengan surat jalan
    farm_id            uuid NOT NULL REFERENCES farms (id),
    delivery_note_id   uuid NOT NULL REFERENCES delivery_notes (id),
    number             text,                       -- KIRIM-YYYY-MM-NNNN, diberi saat berangkat
    status             text NOT NULL DEFAULT 'not_departed' CHECK (status IN ('not_departed', 'in_transit', 'received', 'completed', 'cancelled')),
    departed_at        timestamptz,
    received_at        timestamptz,
    completed_at       timestamptz,
    recipient_name     text,
    receive_mode       text CHECK (receive_mode IN ('per_item', 'total_only')),
    receive_note       text,
    received_qty       numeric(14, 3),
    received_weight_g  bigint,
    qty_diff           numeric(14, 3),
    weight_diff_g      bigint,
    has_variance       boolean NOT NULL DEFAULT false,
    variance_number    text,                       -- SELISIH-YYYY-MM-NNNN
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (delivery_note_id)
);
CREATE UNIQUE INDEX shipments_number_key ON shipments (farm_id, number) WHERE number IS NOT NULL;
CREATE INDEX shipments_farm_status_idx ON shipments (farm_id, status);

CREATE TABLE shipment_receipts (
    id                      uuid PRIMARY KEY,
    farm_id                 uuid NOT NULL REFERENCES farms (id),
    shipment_id             uuid NOT NULL REFERENCES shipments (id),
    delivery_note_item_id   uuid NOT NULL REFERENCES delivery_note_items (id),
    received_qty            numeric(14, 3) NOT NULL CHECK (received_qty >= 0),
    received_weight_g       bigint NOT NULL CHECK (received_weight_g >= 0),
    UNIQUE (shipment_id, delivery_note_item_id)
);

-- Nota timbang yang dipakai invoice aktif tidak boleh dibatalkan (siapa pun pelakunya, termasuk web).
CREATE FUNCTION weigh_notes_guard_cancel() RETURNS trigger AS $$
BEGIN
    IF NEW.status = 'cancelled' AND OLD.status <> 'cancelled'
       AND EXISTS (SELECT 1 FROM invoices i WHERE i.weigh_note_id = NEW.id AND i.status <> 'cancelled') THEN
        RAISE EXCEPTION 'Nota timbang dipakai invoice yang masih aktif; batalkan invoice terlebih dahulu.'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'weigh_notes_used_by_invoice';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER weigh_notes_guard_cancel_trg BEFORE UPDATE OF status ON weigh_notes
    FOR EACH ROW EXECUTE FUNCTION weigh_notes_guard_cancel();
