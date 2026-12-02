-- 0820_masterdata.sql — modul Master Data generik (docs/endpoints/07-web-admin.md §6.2). Tanpa BEGIN/COMMIT.
-- Perubahan ADITIF pada tabel master milik domain lain (semua agen gelombang 1 sudah selesai): kolom baru bernilai
-- bawaan/NULL sehingga INSERT lama tetap berlaku. Tabel baru untuk dataset yang belum punya tabel.
-- Semua baris tabel master kini punya: code (boleh NULL pada data lama), version, created_at, updated_at.

-- ---------------------------------------------------------------------------------------------
-- farms (lingkup organisasi)
-- ---------------------------------------------------------------------------------------------
ALTER TABLE farms
    ADD COLUMN code       text,
    ADD COLUMN phone      text,
    ADD COLUMN address    text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX farms_code_key ON farms (code) WHERE code IS NOT NULL;

-- ---------------------------------------------------------------------------------------------
-- Kandang: pens, blocks, shifts, suppliers
-- ---------------------------------------------------------------------------------------------
ALTER TABLE pens
    ADD COLUMN type_label text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1;

ALTER TABLE blocks
    ADD COLUMN line_no integer NOT NULL DEFAULT 1 CHECK (line_no >= 1),
    ADD COLUMN row_no  integer NOT NULL DEFAULT 1 CHECK (row_no >= 1),
    ADD COLUMN side    text NOT NULL DEFAULT 'left' CHECK (side IN ('left', 'right')),
    ADD COLUMN version integer NOT NULL DEFAULT 1;

ALTER TABLE shifts
    ADD COLUMN code       text,
    ADD COLUMN shift_key  text CHECK (shift_key IS NULL OR shift_key IN ('morning', 'afternoon', 'night')),
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX shifts_farm_code_key ON shifts (farm_id, code) WHERE code IS NOT NULL;

ALTER TABLE suppliers
    ADD COLUMN code         text,
    ADD COLUMN contact_name text,
    ADD COLUMN phone        text,
    ADD COLUMN address      text,
    ADD COLUMN notes        text,
    ADD COLUMN version      integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at   timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX suppliers_farm_code_key ON suppliers (farm_id, code) WHERE code IS NOT NULL;

-- ---------------------------------------------------------------------------------------------
-- Stok & Tim: stock_categories, task_categories, task_templates, positions
-- ---------------------------------------------------------------------------------------------
ALTER TABLE stock_categories
    ADD COLUMN code       text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX stock_categories_farm_code_key ON stock_categories (farm_id, code) WHERE code IS NOT NULL;

ALTER TABLE task_categories
    ADD COLUMN code       text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX task_categories_farm_code_key ON task_categories (farm_id, code) WHERE code IS NOT NULL;

ALTER TABLE task_templates
    ADD COLUMN code        text,
    ADD COLUMN description text,
    ADD COLUMN version     integer NOT NULL DEFAULT 1,
    ADD COLUMN created_at  timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at  timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX task_templates_farm_code_key ON task_templates (farm_id, code) WHERE code IS NOT NULL;

ALTER TABLE positions
    ADD COLUMN code       text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX positions_farm_code_key ON positions (farm_id, code) WHERE code IS NOT NULL;

-- ---------------------------------------------------------------------------------------------
-- Ternak: breeds, health_complaints (= dataset "diseases")
-- ---------------------------------------------------------------------------------------------
ALTER TABLE breeds
    ADD COLUMN code       text,
    ADD COLUMN notes      text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX breeds_farm_code_key ON breeds (farm_id, code) WHERE code IS NOT NULL;

-- Dataset `diseases` memakai tabel health_complaints (pilihan penyakit/keluhan AFMS-110) agar lookup ternak ikut berubah.
ALTER TABLE health_complaints
    ADD COLUMN code       text,
    ADD COLUMN is_active  boolean NOT NULL DEFAULT true,
    ADD COLUMN notes      text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX health_complaints_farm_code_key ON health_complaints (farm_id, code) WHERE code IS NOT NULL;

-- ---------------------------------------------------------------------------------------------
-- Gudang: warehouses, storage_locations, product_types (= dataset "products")
-- ---------------------------------------------------------------------------------------------
ALTER TABLE warehouses
    ADD COLUMN capacity_weight_g bigint NOT NULL DEFAULT 0 CHECK (capacity_weight_g >= 0),
    ADD COLUMN location_note     text,
    ADD COLUMN version           integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at        timestamptz NOT NULL DEFAULT now();

ALTER TABLE storage_locations
    ADD COLUMN name       text,
    ADD COLUMN zone       text,
    ADD COLUMN rack       text,
    ADD COLUMN bin        text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

ALTER TABLE product_types
    ADD COLUMN default_price_amount bigint CHECK (default_price_amount IS NULL OR default_price_amount >= 0),   -- 💰
    ADD COLUMN version              integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at           timestamptz NOT NULL DEFAULT now();

-- ---------------------------------------------------------------------------------------------
-- Keuangan: expense_categories
-- ---------------------------------------------------------------------------------------------
ALTER TABLE expense_categories
    ADD COLUMN code       text,
    ADD COLUMN is_system  boolean NOT NULL DEFAULT false,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX expense_categories_farm_code_key ON expense_categories (farm_id, code) WHERE code IS NOT NULL;
-- Kategori posting otomatis yang sudah ada (expense.PostSystem membuat "<kelompok> (Sistem)"; gaji ABK).
UPDATE expense_categories SET is_system = true WHERE name LIKE '% (Sistem)' OR name = 'Gaji ABK / Karyawan';

-- ---------------------------------------------------------------------------------------------
-- Tabel baru milik master data
-- ---------------------------------------------------------------------------------------------
CREATE TABLE revenue_categories (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    code        text,
    name        text NOT NULL,
    is_system   boolean NOT NULL DEFAULT false,
    is_active   boolean NOT NULL DEFAULT true,
    version     integer NOT NULL DEFAULT 1,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX revenue_categories_farm_name_key ON revenue_categories (farm_id, lower(name));
CREATE UNIQUE INDEX revenue_categories_farm_code_key ON revenue_categories (farm_id, code) WHERE code IS NOT NULL;

CREATE TABLE medicines (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    code          text,
    name          text NOT NULL,
    unit          text,
    stock_item_id uuid REFERENCES stock_items (id),
    notes         text,
    is_active     boolean NOT NULL DEFAULT true,
    version       integer NOT NULL DEFAULT 1,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX medicines_farm_name_key ON medicines (farm_id, lower(name));
CREATE UNIQUE INDEX medicines_farm_code_key ON medicines (farm_id, code) WHERE code IS NOT NULL;

CREATE TABLE vaccines (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    code          text,
    name          text NOT NULL,
    stock_item_id uuid REFERENCES stock_items (id),
    notes         text,
    is_active     boolean NOT NULL DEFAULT true,
    version       integer NOT NULL DEFAULT 1,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX vaccines_farm_name_key ON vaccines (farm_id, lower(name));
CREATE UNIQUE INDEX vaccines_farm_code_key ON vaccines (farm_id, code) WHERE code IS NOT NULL;

CREATE TABLE weight_grades (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    code          text,
    name          text NOT NULL,
    min_weight_g  bigint NOT NULL CHECK (min_weight_g >= 0),
    max_weight_g  bigint CHECK (max_weight_g IS NULL OR max_weight_g > min_weight_g),
    sort_order    integer NOT NULL DEFAULT 0,
    is_active     boolean NOT NULL DEFAULT true,
    version       integer NOT NULL DEFAULT 1,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX weight_grades_farm_name_key ON weight_grades (farm_id, lower(name));
CREATE UNIQUE INDEX weight_grades_farm_code_key ON weight_grades (farm_id, code) WHERE code IS NOT NULL;

CREATE TABLE animal_types (
    id                    uuid PRIMARY KEY,
    farm_id               uuid NOT NULL REFERENCES farms (id),
    code                  text,
    name                  text NOT NULL,
    default_price_basis   text NOT NULL CHECK (default_price_basis IN ('per_kg', 'per_head')),
    default_price_amount  bigint NOT NULL CHECK (default_price_amount >= 0),    -- 💰
    is_active             boolean NOT NULL DEFAULT true,
    version               integer NOT NULL DEFAULT 1,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX animal_types_farm_name_key ON animal_types (farm_id, lower(name));
CREATE UNIQUE INDEX animal_types_farm_code_key ON animal_types (farm_id, code) WHERE code IS NOT NULL;

-- KPI Tim Kandang: baris tetap (tidak dapat dibuat/dihapus lewat API). Bobot bawaan 40/30/30 (keputusan produk tim).
CREATE TABLE kpi_definitions (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    code        text,
    name        text NOT NULL,
    kpi_key     text NOT NULL CHECK (kpi_key IN ('task_completion', 'punctuality', 'shift_attendance')),
    weight      integer NOT NULL CHECK (weight BETWEEN 0 AND 100),
    is_active   boolean NOT NULL DEFAULT true,
    version     integer NOT NULL DEFAULT 1,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, kpi_key)
);
CREATE UNIQUE INDEX kpi_definitions_farm_name_key ON kpi_definitions (farm_id, lower(name));
CREATE UNIQUE INDEX kpi_definitions_farm_code_key ON kpi_definitions (farm_id, code) WHERE code IS NOT NULL;

-- Baris KPI tetap selalu ada untuk tiap farm (sekarang dan farm baru). id memakai gen_random_uuid() (bawaan PG 13+).
CREATE FUNCTION md_seed_kpi_definitions(p_farm uuid) RETURNS void LANGUAGE sql AS $$
    INSERT INTO kpi_definitions (id, farm_id, code, name, kpi_key, weight)
    VALUES (gen_random_uuid(), p_farm, 'KPI-001', 'Penyelesaian tugas', 'task_completion', 40),
           (gen_random_uuid(), p_farm, 'KPI-002', 'Ketepatan waktu', 'punctuality', 30),
           (gen_random_uuid(), p_farm, 'KPI-003', 'Kehadiran shift', 'shift_attendance', 30)
    ON CONFLICT DO NOTHING
$$;
SELECT md_seed_kpi_definitions(id) FROM farms;

CREATE FUNCTION md_farms_seed_kpi() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM md_seed_kpi_definitions(NEW.id);
    RETURN NEW;
END $$;
CREATE TRIGGER md_farms_seed_kpi AFTER INSERT ON farms FOR EACH ROW EXECUTE FUNCTION md_farms_seed_kpi();
