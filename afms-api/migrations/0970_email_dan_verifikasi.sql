-- Email keluar dan verifikasi akun (07 §6.1.8; 01 §5.22–§5.24).

-- Akun email pengirim, diisi lewat web. Sengaja tanpa farm_id: satu pengirim untuk seluruh sistem, seperti backup_drive.
-- Password disandikan dengan turunan AFMS_FILE_SIGNING_KEY, sehingga tidak terbaca dari dump basis data.
CREATE TABLE email_settings (
    only_row            boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    host                text NOT NULL,
    port                integer NOT NULL CHECK (port IN (465, 587, 2525)),
    username            text NOT NULL,
    sealed_password     bytea NOT NULL,
    sender_email        text NOT NULL,
    sender_name         text NOT NULL,
    require_first_login boolean NOT NULL DEFAULT false,
    require_change_code boolean NOT NULL DEFAULT false,
    revision            uuid NOT NULL,                 -- berganti setiap pengirim diubah
    tested_at           timestamptz,                   -- NULL = belum terbukti; sakelar di atas tidak berlaku
    last_sent_at        timestamptz,
    last_error          text,
    last_error_at       timestamptz,
    updated_by          uuid REFERENCES users (id),
    updated_at          timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE users
    ADD COLUMN email_verified_at    timestamptz,
    ADD COLUMN must_change_password boolean NOT NULL DEFAULT false;

-- Kode 6 digit. Hanya sidik berkunci (HMAC) yang disimpan; ruang 6 digit terlalu kecil untuk hash biasa.
CREATE TABLE email_codes (
    id          uuid PRIMARY KEY,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    purpose     text NOT NULL CHECK (purpose IN ('first_login', 'change_password')),
    email       text NOT NULL,
    code_hash   text NOT NULL,
    attempts    integer NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL,
    expires_at  timestamptz NOT NULL,
    consumed_at timestamptz
);
CREATE INDEX email_codes_user_idx ON email_codes (user_id, created_at DESC);

-- Antrean email yang dikirim di latar belakang. Isi disandikan karena memuat alamat dan tautan, lalu dihapus setelah selesai.
CREATE TABLE email_outbox (
    id              uuid PRIMARY KEY,
    kind            text NOT NULL,
    sealed_message  bytea,
    attempts        integer NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now(),
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz NOT NULL,
    sent_at         timestamptz,
    failed_at       timestamptz
);
CREATE INDEX email_outbox_due_idx ON email_outbox (next_attempt_at) WHERE sent_at IS NULL AND failed_at IS NULL;
