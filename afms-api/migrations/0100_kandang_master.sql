-- 0100_kandang_master.sql — modul Kandang: kandang (pens), blok, shift, supplier.
-- Master dikelola di web; API mobile hanya membaca. FK hanya ke tabel 0001_core dan tabel migrasi ini.

CREATE TABLE pens (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    code        text NOT NULL,                        -- K1, K2, …
    is_active   boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, code)
);
CREATE INDEX pens_farm_idx ON pens (farm_id, name);

CREATE TABLE blocks (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    pen_id         uuid NOT NULL REFERENCES pens (id),
    name           text NOT NULL,                     -- A1
    code           text NOT NULL,                     -- K2-A1 (isi QR blok); unik per farm
    is_quarantine  boolean NOT NULL DEFAULT false,
    capacity       integer NOT NULL CHECK (capacity >= 0),
    is_active      boolean NOT NULL DEFAULT true,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, code),
    UNIQUE (pen_id, name)
);
CREATE INDEX blocks_farm_pen_idx ON blocks (farm_id, pen_id);

CREATE TABLE shifts (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    start_time  time NOT NULL,
    end_time    time NOT NULL,
    sort_order  integer NOT NULL DEFAULT 0,
    is_active   boolean NOT NULL DEFAULT true,
    UNIQUE (farm_id, name)
);

-- Supplier dimiliki domain Kandang/Stok; domain lain merujuk id-nya tanpa FK (FK lintas domain di 0900).
CREATE TABLE suppliers (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    is_active   boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX suppliers_farm_name_key ON suppliers (farm_id, lower(name));
