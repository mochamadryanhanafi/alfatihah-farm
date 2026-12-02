-- 0750_admintools.sql — Tutup Periode, Adjustment, Ekspor & pekerjaan latar belakang (docs/endpoints/07-web-admin.md §6.6, §6.9).
-- Rentang migrasi admintools: 0750–0799. Tidak mengubah 0001_core.sql; hanya menambah kolom/constraint lewat ALTER.

-- 1) accounting_periods (0001): tambahan kolom untuk kontrak AccountingPeriod (id, catatan, buka kembali, version).
--    Baris dengan closed_at IS NULL adalah baris "terbuka" yang dimaterialisasi (agar period.IsClosed bisa FOR SHARE
--    dan penutupan bisa FOR UPDATE); baris itu TIDAK tampil di daftar periode.
ALTER TABLE accounting_periods
    ADD COLUMN id             uuid NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN note           text,
    ADD COLUMN reopened_at    timestamptz,
    ADD COLUMN reopened_by    uuid REFERENCES users (id),
    ADD COLUMN reopen_reason  text,
    ADD COLUMN version        integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at     timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX accounting_periods_id_key ON accounting_periods (id);

-- 2) expenses (0001): entri koreksi Adjustment bernominal NEGATIF (WA-15, negatif = kredit) harus bisa disimpan.
--    Layanan Biaya tetap menolak nominal <= 0 pada input manual; hanya baris source = 'system' yang boleh negatif.
ALTER TABLE expenses DROP CONSTRAINT expenses_amount_check;
ALTER TABLE expenses ADD CONSTRAINT expenses_amount_check CHECK (amount > 0 OR (amount <> 0 AND source = 'system'));

-- 3) Adjustment (koreksi entri di periode tertutup). Satu baris = satu pengajuan.
CREATE TABLE adjustments (
    id               uuid PRIMARY KEY,
    farm_id          uuid NOT NULL REFERENCES farms (id),
    number           text NOT NULL,                       -- ADJ-YYYY-MM-NNNN (docseq 'ADJ', bulan = effective_date)
    kind             text NOT NULL CHECK (kind IN ('expense_correction', 'revenue_correction')),
    status           text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    source_type      text NOT NULL CHECK (source_type IN ('expense', 'revenue')),
    source_id        uuid NOT NULL,                       -- expenses(id) bila 'expense'; pendapatan = tabel domain Keuangan (FK→revenues(id) di 0900)
    source_number    text NOT NULL,
    source_date      date NOT NULL,
    source_period    text NOT NULL,                       -- YYYY-MM dari source_date
    effective_date   date NOT NULL,
    amount_delta     bigint NOT NULL CHECK (amount_delta <> 0),   -- rupiah bertanda
    category_id      uuid,                                -- expense_categories(id) / kategori pendapatan (FK→revenue_categories(id) di 0900)
    category_name    text,
    description      text,
    reason           text NOT NULL,
    requested_by     uuid NOT NULL REFERENCES users (id),
    requested_at     timestamptz NOT NULL DEFAULT now(),
    decided_by       uuid REFERENCES users (id),
    decided_at       timestamptz,
    decision_note    text,
    result_type      text,
    result_id        uuid,
    result_number    text,
    version          integer NOT NULL DEFAULT 1,
    UNIQUE (farm_id, number)
);
CREATE INDEX adjustments_farm_requested_idx ON adjustments (farm_id, requested_at DESC, id DESC);
CREATE INDEX adjustments_farm_status_idx ON adjustments (farm_id, status);
CREATE INDEX adjustments_farm_period_idx ON adjustments (farm_id, source_period);

-- 4) Pekerjaan latar belakang (Job, §5.2) — dipakai ekspor daftar dan ekspor laporan besar.
--    Antrean memakai tabel inti outbox (topic 'admintools.job'); baris ini menyimpan status & hasil.
CREATE TABLE background_jobs (
    id                uuid PRIMARY KEY,
    farm_id           uuid NOT NULL REFERENCES farms (id),
    user_id           uuid NOT NULL REFERENCES users (id),   -- pemilik; pengguna lain → 404
    kind              text NOT NULL CHECK (kind IN ('export', 'report_export')),
    status            text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'expired')),
    progress_percent  integer CHECK (progress_percent BETWEEN 0 AND 100),
    request           jsonb NOT NULL,                        -- permintaan + snapshot izin pemilik (tanpa rahasia)
    result_file_key   text,
    result_filename   text,
    result_type       text,
    result_size       bigint,
    result_rows       integer,
    error_code        text,
    error_message     text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    started_at        timestamptz,
    finished_at       timestamptz,
    expires_at        timestamptz                            -- akhir masa simpan berkas (24 jam setelah selesai)
);
CREATE INDEX background_jobs_owner_idx ON background_jobs (farm_id, user_id, created_at DESC);
CREATE INDEX background_jobs_active_idx ON background_jobs (status) WHERE status IN ('queued', 'running');

-- 5) Berkas hasil ekspor (penyimpanan sederhana di basis data; antarmuka FileStore dapat diganti objek-storage).
CREATE TABLE job_files (
    key           text PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    user_id       uuid NOT NULL REFERENCES users (id),
    filename      text NOT NULL,
    content_type  text NOT NULL,
    size          bigint NOT NULL,
    data          bytea NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL
);
CREATE INDEX job_files_expiry_idx ON job_files (expires_at);
