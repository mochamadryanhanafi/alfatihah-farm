-- 0001_core.sql — tabel inti lintas modul (PostgreSQL 16). Dijalankan runner migrasi dalam satu transaksi (tanpa BEGIN/COMMIT).
-- Tabel modul bisnis ditulis per modul saat diimplementasikan (lihat docs/DATA-MODEL.md).
-- Konvensi: id uuid (UUID v7 dari aplikasi), uang bigint rupiah, bobot bigint gram,
-- waktu timestamptz, tanggal kalender farm bertipe date, semua tabel bisnis punya farm_id.


CREATE TABLE farms (
    id          uuid PRIMARY KEY,
    name        text NOT NULL,
    short_name  text NOT NULL,
    location    text,
    is_active   boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id             uuid PRIMARY KEY,
    name           text NOT NULL,
    display_name   text NOT NULL,
    email          text NOT NULL,
    phone          text,
    password_hash  text NOT NULL,                 -- pbkdf2-sha256$iter$salt$hash
    language       text NOT NULL DEFAULT 'id' CHECK (language IN ('id', 'en')),
    is_active      boolean NOT NULL DEFAULT true,
    version        integer NOT NULL DEFAULT 1,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

-- Peran dan izinnya dikelola di web; aplikasi hanya membaca.
CREATE TABLE roles (
    id                 uuid PRIMARY KEY,
    code               text NOT NULL UNIQUE,      -- super_admin, farm_manager, abk, finance, management, cold_storage, auditor
    label              text NOT NULL,
    can_manage_on_web  boolean NOT NULL DEFAULT false
);

CREATE TABLE role_permissions (
    role_id     uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission  text NOT NULL,                    -- 'domain.action', 'domain.*', atau '*'
    PRIMARY KEY (role_id, permission)
);

-- Keanggotaan: peran pengguna per farm (izin dihitung per farm).
CREATE TABLE farm_members (
    farm_id      uuid NOT NULL REFERENCES farms (id),
    user_id      uuid NOT NULL REFERENCES users (id),
    role_id      uuid NOT NULL REFERENCES roles (id),
    employee_id  uuid,                            -- rujukan ke employees.id (modul Tim Kandang)
    is_active    boolean NOT NULL DEFAULT true,
    PRIMARY KEY (farm_id, user_id)
);
CREATE INDEX farm_members_user_idx ON farm_members (user_id);

-- Sesi: hanya hash token yang disimpan. Refresh token lama disimpan di session_refresh_history
-- agar pemakaian ulang terdeteksi (di luar masa toleransi → seluruh sesi pengguna dicabut).
CREATE TABLE sessions (
    id                  uuid PRIMARY KEY,
    user_id             uuid NOT NULL REFERENCES users (id),
    access_hash         text NOT NULL,
    access_expires_at   timestamptz NOT NULL,
    refresh_hash        text NOT NULL,
    refresh_expires_at  timestamptz NOT NULL,
    prev_access_hash    text,                     -- access token lama, tetap berlaku sampai prev_access_until
    prev_access_until   timestamptz,
    revoked_at          timestamptz,
    created_at          timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX sessions_access_hash_key ON sessions (access_hash);
CREATE UNIQUE INDEX sessions_refresh_hash_key ON sessions (refresh_hash);
CREATE INDEX sessions_prev_access_hash_idx ON sessions (prev_access_hash) WHERE prev_access_hash IS NOT NULL;
CREATE INDEX sessions_user_idx ON sessions (user_id) WHERE revoked_at IS NULL;

CREATE TABLE session_refresh_history (
    hash        text PRIMARY KEY,
    session_id  uuid NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    rotated_at  timestamptz NOT NULL
);
CREATE INDEX session_refresh_history_session_idx ON session_refresh_history (session_id, rotated_at DESC);

-- Percobaan login gagal (pembatas laju bersama antar-proses).
CREATE TABLE login_attempts (
    email       text NOT NULL,
    ip          inet NOT NULL,
    attempted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX login_attempts_lookup_idx ON login_attempts (email, ip, attempted_at);

-- Idempotensi (docs/API-CONVENTIONS.md §7). Baris dibuat di awal permintaan, diisi di akhir.
CREATE TABLE idempotency_keys (
    key           text PRIMARY KEY,               -- user_id|method|path|Idempotency-Key
    body_hash     text NOT NULL,
    status        integer,                        -- NULL = masih diproses
    content_type  text,
    body          bytea,
    expires_at    timestamptz NOT NULL
);
CREATE INDEX idempotency_keys_expiry_idx ON idempotency_keys (expires_at);

-- Penomoran dokumen: dikunci FOR UPDATE di dalam transaksi pembuat dokumen.
CREATE TABLE document_sequences (
    farm_id  uuid NOT NULL REFERENCES farms (id),
    prefix   text NOT NULL,                       -- SO, NT, INV, KW, SJ, KIRIM, BAYAR, BIAYA, POTONG, KARKAS, MUTASI, …
    year     integer NOT NULL,
    month    integer NOT NULL CHECK (month BETWEEN 1 AND 12),
    last     integer NOT NULL DEFAULT 0,
    PRIMARY KEY (farm_id, prefix, year, month)
);

-- Periode akuntansi; CLOSED menolak mutasi bertanggal di dalamnya (422 period_closed).
CREATE TABLE accounting_periods (
    farm_id    uuid NOT NULL REFERENCES farms (id),
    year       integer NOT NULL,
    month      integer NOT NULL CHECK (month BETWEEN 1 AND 12),
    status     text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    closed_at  timestamptz,
    closed_by  uuid REFERENCES users (id),
    PRIMARY KEY (farm_id, year, month)
);

-- Jejak audit: ditulis dalam transaksi yang sama dengan mutasinya. Tanpa nominal mentah di kolom summary.
CREATE TABLE audit_log (
    id           uuid PRIMARY KEY,
    farm_id      uuid REFERENCES farms (id),
    user_id      uuid REFERENCES users (id),
    action       text NOT NULL,                   -- 'expense.create', 'sales_order.submit', …
    entity_type  text NOT NULL,
    entity_id    uuid,
    changes      jsonb,                           -- field yang berubah (sebelum/sesudah)
    request_id   text,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_entity_idx ON audit_log (entity_type, entity_id);
CREATE INDEX audit_log_farm_time_idx ON audit_log (farm_id, created_at DESC);

-- Outbox transaksional: notifikasi, pembuatan PDF, ekspor laporan.
CREATE TABLE outbox (
    id            uuid PRIMARY KEY,
    farm_id       uuid REFERENCES farms (id),
    topic         text NOT NULL,
    payload       jsonb NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    processed_at  timestamptz,
    attempts      integer NOT NULL DEFAULT 0
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE processed_at IS NULL;

-- Unggahan berkas; yang tidak dirujuk dihapus setelah 24 jam.
CREATE TABLE uploads (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    user_id       uuid NOT NULL REFERENCES users (id),
    purpose       text NOT NULL,
    content_type  text NOT NULL,
    size          bigint NOT NULL,
    storage_key   text NOT NULL,
    attached_at   timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Modul acuan: Biaya (docs/endpoints/06-keuangan-tim-laporan.md §4.1).
CREATE TABLE expense_categories (
    id         uuid PRIMARY KEY,
    farm_id    uuid NOT NULL REFERENCES farms (id),
    name       text NOT NULL,
    "group"    text NOT NULL CHECK ("group" IN ('purchase', 'feed', 'medical', 'slaughter', 'transport', 'labor', 'operational', 'other')),
    is_active  boolean NOT NULL DEFAULT true
);

CREATE TABLE expenses (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    number        text NOT NULL,                  -- BIAYA-YYYY-MM-NNNN
    date          date NOT NULL,
    status        text NOT NULL DEFAULT 'posted' CHECK (status IN ('posted', 'void')),
    source        text NOT NULL CHECK (source IN ('manual', 'system')),
    source_ref    text,
    category_id   uuid NOT NULL REFERENCES expense_categories (id),
    amount        bigint NOT NULL CHECK (amount > 0),
    description   text,
    supplier_id   uuid,
    pen_id        uuid,
    livestock_id  uuid,
    partner_id    uuid,
    product_id    uuid,
    void_reason   text,
    voided_at     timestamptz,
    created_by    uuid REFERENCES users (id),     -- NULL untuk biaya sistem
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    version       integer NOT NULL DEFAULT 1,
    UNIQUE (farm_id, number)
);
CREATE INDEX expenses_farm_date_idx ON expenses (farm_id, date DESC, number DESC);
CREATE INDEX expenses_farm_category_idx ON expenses (farm_id, category_id);
-- Biaya sistem diposting idempoten per transaksi sumber (source_ref), mis. 'stock-purchase-<uuid>'.
CREATE UNIQUE INDEX expenses_system_ref_key ON expenses (farm_id, source_ref) WHERE source = 'system' AND source_ref IS NOT NULL;

