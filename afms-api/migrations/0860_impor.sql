-- 0860_impor.sql — Impor Excel/CSV (docs/endpoints/07-web-admin.md §6.11): riwayat impor + baris pratinjau.
-- Tanpa BEGIN/COMMIT (runner membungkus). upload_id sengaja BUKAN FK: berkas unggahan dilepas ke penyapu
-- unggahan setelah diurai (baris `uploads` boleh terhapus).
CREATE TABLE imports (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    resource       text NOT NULL CHECK (resource IN ('livestock_intakes', 'weighings', 'master_data')),
    dataset        text,
    status         text NOT NULL CHECK (status IN ('validating', 'validated', 'failed', 'committing', 'committed', 'cancelled', 'expired')),
    file_name      text NOT NULL,
    upload_id      uuid,
    -- pengimpor boleh memuat kolom uang (finance.view) saat unggah; dipakai ulang saat commit
    with_money     boolean NOT NULL DEFAULT false,
    row_count      integer,
    valid_count    integer,
    warning_count  integer,
    error_count    integer,
    skipped_count  integer,
    created_count  integer,
    error_code     text,
    error_message  text,
    created_by     uuid NOT NULL REFERENCES users (id),
    created_at     timestamptz NOT NULL DEFAULT now(),
    committed_at   timestamptz,
    expires_at     timestamptz
);
CREATE INDEX imports_farm_idx ON imports (farm_id, created_at DESC, id DESC);

-- Satu baris per baris data berkas. raw = sel mentah (kunci kolom → teks) untuk penulisan ulang saat commit;
-- data = nilai ternormalisasi untuk pratinjau (tanpa 💰 bagi yang tak berizin dihilangkan saat dibaca).
CREATE TABLE import_rows (
    import_id   uuid NOT NULL REFERENCES imports (id) ON DELETE CASCADE,
    row_number  integer NOT NULL,
    status      text NOT NULL CHECK (status IN ('valid', 'warning', 'error')),
    raw         jsonb NOT NULL,
    data        jsonb NOT NULL DEFAULT '{}'::jsonb,
    errors      jsonb NOT NULL DEFAULT '[]'::jsonb,
    warnings    jsonb NOT NULL DEFAULT '[]'::jsonb,
    PRIMARY KEY (import_id, row_number)
);
CREATE INDEX import_rows_status_idx ON import_rows (import_id, status, row_number);
