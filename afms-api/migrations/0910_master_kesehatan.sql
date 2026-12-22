-- Master data kesehatan tambahan (07 §6.2.1):
--   * `treatment-types` (Jenis Kegiatan Kesehatan) — tabel treatment_types yang sudah dipakai catatan kesehatan (AFMS-110)
--     kini dikelola lewat Master Data: tambah kolom generik master (kode, catatan, versi, waktu).
--   * `mortality-causes` (Penyebab Kematian) — tabel baru; hanya SARAN untuk form Catat Kematian. Catatan kematian tetap
--     menyimpan `cause` sebagai teks (02 §5.27), jadi tidak ada FK dan data lama tidak berubah.

ALTER TABLE treatment_types
    ADD COLUMN code       text,
    ADD COLUMN notes      text,
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX treatment_types_farm_code_key ON treatment_types (farm_id, code) WHERE code IS NOT NULL;
-- Baris lama diberi kode KKS-nnn menurut urutan tampil, agar sama dengan butir baru dari Master Data.
UPDATE treatment_types t SET code = 'KKS-' || lpad(r.n::text, 3, '0')
FROM (SELECT id, row_number() OVER (PARTITION BY farm_id ORDER BY sort_order, lower(name), id) AS n FROM treatment_types) r
WHERE r.id = t.id;

CREATE TABLE mortality_causes (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    code        text,
    name        text NOT NULL,
    notes       text,
    is_active   boolean NOT NULL DEFAULT true,
    version     integer NOT NULL DEFAULT 1,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX mortality_causes_farm_name_key ON mortality_causes (farm_id, lower(name));
CREATE UNIQUE INDEX mortality_causes_farm_code_key ON mortality_causes (farm_id, code) WHERE code IS NOT NULL;
