-- Riwayat backup seluruh sistem (07 §6.1.7). Sengaja tanpa farm_id: satu backup mencakup semua farm.
CREATE TABLE backups (
    id              uuid PRIMARY KEY,
    trigger         text NOT NULL CHECK (trigger IN ('scheduled', 'manual')),
    scheduled_for   date UNIQUE,                       -- hanya 'scheduled': satu per hari kalender WIB
    status          text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'succeeded', 'partial', 'failed')),
    requested_by    uuid REFERENCES users(id),
    created_at      timestamptz NOT NULL DEFAULT now(),
    finished_at     timestamptz,
    database_file   text,
    database_size   bigint,
    photo_count     integer,
    photo_size      bigint,
    new_photo_count integer,
    drive_status    text CHECK (drive_status IN ('sent', 'failed', 'off')),
    message         text,
    CHECK ((trigger = 'scheduled') = (scheduled_for IS NOT NULL))
);
-- Paling banyak satu backup antre/berjalan.
CREATE UNIQUE INDEX backups_one_active ON backups ((true)) WHERE status IN ('queued', 'running');
CREATE INDEX backups_created ON backups (created_at DESC);

-- Foto yang sudah terkirim ke satu tujuan Drive (destination = sidik URL penerima), agar tidak dikirim ulang tiap hari.
CREATE TABLE backup_sent_files (
    destination text NOT NULL,
    storage_key text NOT NULL,
    archive     text NOT NULL,
    sent_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (destination, storage_key)
);
