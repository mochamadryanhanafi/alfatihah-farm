-- Master Data `sales-services` (Jasa Aqiqah & Pupuk, 07 §6.2.1): tabel sales_services yang sudah dipakai sales order kini
-- dikelola lewat Master Data, supaya nama, satuan (mis. "karung" → "plastik PE"), dan harga bawaan bisa diatur.
-- Hanya menambah kolom generik master; satuan dan harga yang ada tidak diubah.

ALTER TABLE sales_services
    ADD COLUMN code       text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX sales_services_farm_code_key ON sales_services (farm_id, code) WHERE code IS NOT NULL;
-- Baris lama diberi kode JSA-nnn, sama dengan butir baru dari Master Data.
UPDATE sales_services t SET code = 'JSA-' || lpad(r.n::text, 3, '0')
FROM (SELECT id, row_number() OVER (PARTITION BY farm_id ORDER BY kind, lower(name), id) AS n FROM sales_services) r
WHERE r.id = t.id;
