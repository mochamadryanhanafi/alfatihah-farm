-- gajimutasi (0890–0899): gaji (buat/ubah/batal) dan penerimaan/penyelesaian mutasi lama.
-- Perubahan ADITIF/melonggarkan pada tabel tim & kandang (kedua agen domain sudah selesai).

-- ---- Gaji (docs/endpoints/07-web-admin.md §6.17, §7) -------------------------------------------------------
-- Status baru 'cancelled'; nomor slip GAJI-YYYY-MM-NNNN; periode bebas (period_from/to); catatan; data pembatalan.
ALTER TABLE payrolls DROP CONSTRAINT IF EXISTS payrolls_status_check;
ALTER TABLE payrolls ADD CONSTRAINT payrolls_status_check CHECK (status IN ('draft', 'approved', 'paid', 'cancelled'));

-- Slip pengganti untuk periode yang sama boleh dibuat setelah pembatalan, dan "Satu ABK, Periode Bebas" boleh
-- beberapa slip per bulan selama periodenya tidak beririsan → UNIQUE (farm, employee, month) dilepas.
-- Penjagaan duplikat/irisan dilakukan service (baris ABK dikunci FOR UPDATE).
ALTER TABLE payrolls DROP CONSTRAINT IF EXISTS payrolls_farm_id_employee_id_month_key;
CREATE INDEX payrolls_employee_month_idx ON payrolls (farm_id, employee_id, month);

ALTER TABLE payrolls
    ADD COLUMN number            text,
    ADD COLUMN period_from       date,
    ADD COLUMN period_to         date,
    ADD COLUMN note              text,
    ADD COLUMN cancelled_at      timestamptz,
    ADD COLUMN cancelled_by      uuid REFERENCES users (id),
    ADD COLUMN cancelled_by_name text,
    ADD COLUMN cancel_reason     text,
    ADD CONSTRAINT payrolls_period_order_check CHECK (period_from IS NULL OR period_to IS NULL OR period_from <= period_to);
-- Slip lama (seed) belum bernomor.
CREATE UNIQUE INDEX payrolls_farm_number_key ON payrolls (farm_id, number) WHERE number IS NOT NULL;

-- ---- Mutasi lama: penerimaan & penyelesaian (07 §6.16) ----------------------------------------------------
ALTER TABLE transfers DROP CONSTRAINT IF EXISTS transfers_status_check;
ALTER TABLE transfers ADD CONSTRAINT transfers_status_check CHECK (status IN ('recorded', 'sent', 'received', 'completed'));
ALTER TABLE transfers
    ADD COLUMN received_at   timestamptz,          -- terisi saat SEMUA ternak diterima
    ADD COLUMN received_note text,
    ADD COLUMN completed_at  timestamptz,
    ADD COLUMN completed_by  uuid REFERENCES users (id),
    ADD COLUMN complete_note text;

ALTER TABLE transfer_items DROP CONSTRAINT IF EXISTS transfer_items_result_check;
ALTER TABLE transfer_items ADD CONSTRAINT transfer_items_result_check CHECK (result IN ('moved', 'in_transit', 'received', 'missing'));
ALTER TABLE transfer_items ADD COLUMN received_date date;
