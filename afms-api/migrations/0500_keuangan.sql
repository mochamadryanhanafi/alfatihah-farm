-- Modul Keuangan: Pendapatan, Mitra (hanya baca di mobile). Kontrak: docs/endpoints/06-keuangan-tim-laporan.md §4.2–4.4.
-- Biaya (expenses, expense_categories) ada di 0001_core.sql dan tidak diulang di sini.

-- Pendapatan: terposting otomatis dari invoice (keuangan.PostRevenue), idempoten per source_ref.
CREATE TABLE revenues (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    number         text NOT NULL,                       -- REV-YYYY-MM-NNNN
    date           date NOT NULL,
    status         text NOT NULL DEFAULT 'posted' CHECK (status IN ('posted', 'void')),
    source         text NOT NULL CHECK (source IN ('invoice', 'manual')),
    source_ref     text,                                -- mis. 'invoice-<uuid>'; unik per farm
    party_name     text NOT NULL,
    category_name  text NOT NULL,
    description    text,
    total_amount   bigint NOT NULL CHECK (total_amount > 0),
    invoice_id     uuid,                                -- FK→invoices(id) di 0900
    invoice_number text,
    void_reason    text,
    voided_at      timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number),
    CHECK (source <> 'invoice' OR (invoice_id IS NOT NULL AND invoice_number IS NOT NULL))
);
CREATE INDEX revenues_farm_date_idx ON revenues (farm_id, date DESC, number DESC);
CREATE UNIQUE INDEX revenues_source_ref_key ON revenues (farm_id, source_ref) WHERE source_ref IS NOT NULL;

-- Alokasi pendapatan per kandang & kelompok produk: bahan Profitabilitas (jumlah baris = total_amount).
CREATE TABLE revenue_lines (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    revenue_id    uuid NOT NULL REFERENCES revenues (id),
    pen_id        uuid,                                 -- FK→pens(id) di 0900; NULL = tanpa kandang (umum)
    product_group text NOT NULL CHECK (product_group IN ('live_animal', 'carcass', 'meat_cut', 'service')),
    amount        bigint NOT NULL CHECK (amount > 0)
);
CREATE INDEX revenue_lines_revenue_idx ON revenue_lines (farm_id, revenue_id);
CREATE INDEX revenue_lines_pen_idx ON revenue_lines (farm_id, pen_id);

-- Mitra. status dihitung/diubah di web (07 §6.14); mobile hanya membaca.
CREATE TABLE partners (
    id         uuid PRIMARY KEY,
    farm_id    uuid NOT NULL REFERENCES farms (id),
    code       text,                                    -- MTR-001 (07 §6.14.1)
    name       text NOT NULL,
    status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'settled')),
    scheme     text NOT NULL CHECK (scheme IN ('profit_sharing', 'custody')),
    pic_name   text,
    phone      text,
    email      text,
    address    text,
    notes      text,
    version    integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX partners_farm_name_key ON partners (farm_id, lower(name));
CREATE INDEX partners_farm_status_idx ON partners (farm_id, status);

CREATE TABLE partner_contracts (
    id           uuid PRIMARY KEY,
    farm_id      uuid NOT NULL REFERENCES farms (id),
    partner_id   uuid NOT NULL REFERENCES partners (id),
    number       text NOT NULL,                         -- KTR-YYYY-NNNN (tanpa bulan)
    status       text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed')),
    scheme       text NOT NULL CHECK (scheme IN ('profit_sharing', 'custody')),
    share_first  integer,                               -- rasio bagi hasil; NULL untuk skema tanpa rasio
    share_second integer,
    start_date   date NOT NULL,
    end_date     date NOT NULL,
    note         text,
    version      integer NOT NULL DEFAULT 1,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number),
    CHECK (end_date >= start_date),
    CHECK ((share_first IS NULL) = (share_second IS NULL)),
    CHECK (share_first IS NULL OR (share_first >= 0 AND share_second >= 0 AND share_first + share_second = 100))
);
CREATE INDEX partner_contracts_partner_idx ON partner_contracts (farm_id, partner_id, start_date DESC);

-- Buku besar kewajiban ke mitra: saldo = jumlah increase − jumlah decrease.
CREATE TABLE partner_ledger_entries (
    id                   uuid PRIMARY KEY,
    farm_id              uuid NOT NULL REFERENCES farms (id),
    partner_id           uuid NOT NULL REFERENCES partners (id),
    seq                  bigint GENERATED ALWAYS AS IDENTITY, -- urutan pencatatan (penentu urutan sama-tanggal)
    date                 date NOT NULL,
    description          text NOT NULL,
    direction            text NOT NULL CHECK (direction IN ('increase', 'decrease')),
    amount               bigint NOT NULL CHECK (amount > 0),
    balance_after_amount bigint NOT NULL,               -- saldo berjalan menurut urutan pencatatan (seq)
    source_ref           text,                          -- opsional; unik per farm bila diisi (posting idempoten)
    created_at           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX partner_ledger_partner_idx ON partner_ledger_entries (farm_id, partner_id, date DESC, seq DESC);
CREATE UNIQUE INDEX partner_ledger_source_ref_key ON partner_ledger_entries (farm_id, source_ref) WHERE source_ref IS NOT NULL;
