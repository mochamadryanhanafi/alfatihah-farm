-- Tujuan Google Drive untuk backup, diisi lewat web (07 §6.1.7). Satu baris untuk seluruh sistem.
-- Kunci disandikan dengan turunan AFMS_FILE_SIGNING_KEY, sehingga tidak terbaca dari dump basis data.
CREATE TABLE backup_drive (
    only_row      boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    url           text NOT NULL,
    sealed_secret bytea NOT NULL,
    updated_by    uuid REFERENCES users(id),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
