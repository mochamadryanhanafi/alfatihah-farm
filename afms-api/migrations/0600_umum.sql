-- 0600_umum.sql — modul Umum: notifikasi, kontak admin farm, pembatas laju ganti password, indeks unggahan.
-- Tabel `uploads` sudah ada di 0001_core.sql (dipakai apa adanya). Tanpa BEGIN/COMMIT (runner membungkus).

-- Notifikasi: satu baris per kejadian per farm. Teks dirender saat dibuat TANPA rupiah (message_plain) dan,
-- bila perlu, dengan rupiah (message); API memilih menurut izin finance.view pembaca.
CREATE TABLE notifications (
    id                   uuid PRIMARY KEY,
    farm_id              uuid NOT NULL REFERENCES farms (id),
    type                 text NOT NULL CHECK (type ~ '^[a-z][a-z0-9_]*$'),   -- enum terbuka: domain lain menambah jenis baru
    severity             text NOT NULL CHECK (severity IN ('important', 'warning', 'info')),
    title                text NOT NULL,
    message              text NOT NULL,                     -- boleh memuat rupiah (💰)
    message_plain        text,                              -- tanpa rupiah; NULL = message sudah bebas rupiah
    required_permission  text NOT NULL,                     -- izin untuk melihat (pola domain.action / domain.*)
    target_screen        text,                              -- ID layar AFMS-NNN; NULL = tanpa tujuan
    target_id            text,
    target_params        jsonb NOT NULL DEFAULT '{}'::jsonb,
    target_permission    text,                              -- izin untuk membuka tujuan; NULL = ikut required_permission
    user_id              uuid REFERENCES users (id),        -- penerima khusus; NULL = semua yang berizin di farm
    dedup_key            text,                              -- membuat Notify idempoten (outbox bisa mengulang)
    created_at           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_farm_time_idx ON notifications (farm_id, created_at DESC, id DESC);
CREATE INDEX notifications_farm_perm_idx ON notifications (farm_id, required_permission);
CREATE UNIQUE INDEX notifications_dedup_key ON notifications (farm_id, dedup_key) WHERE dedup_key IS NOT NULL;

-- Status baca per pengguna.
CREATE TABLE notification_reads (
    notification_id  uuid NOT NULL REFERENCES notifications (id) ON DELETE CASCADE,
    user_id          uuid NOT NULL REFERENCES users (id),
    read_at          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (notification_id, user_id)
);
CREATE INDEX notification_reads_user_idx ON notification_reads (user_id);

-- Kontak admin farm (GET /v1/meta → admin_contact; kontrak §6 P-2: per farm).
CREATE TABLE farm_admin_contacts (
    farm_id     uuid PRIMARY KEY REFERENCES farms (id),
    name        text NOT NULL,
    phone       text NOT NULL,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- Percobaan ganti password (pembatas laju 5/menit per pengguna). Ditulis di luar transaksi permintaan
-- agar percobaan yang berakhir 422 tetap tercatat.
CREATE TABLE password_change_attempts (
    user_id       uuid NOT NULL REFERENCES users (id),
    attempted_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX password_change_attempts_idx ON password_change_attempts (user_id, attempted_at);

-- Pembersihan unggahan yang tidak dirujuk > 24 jam.
CREATE INDEX uploads_unattached_idx ON uploads (created_at) WHERE attached_at IS NULL;
