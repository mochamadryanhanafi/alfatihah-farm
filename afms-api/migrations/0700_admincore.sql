-- 0700_admincore.sql — modul admincore: Pengaturan, User & akun, Role & Hak Akses, Audit Trail
-- (docs/endpoints/07-web-admin.md §6.1, §6.3, §6.4, §6.5). Tanpa BEGIN/COMMIT (runner membungkus).
-- FK hanya ke tabel 0001_core dan tabel di berkas ini.

-- ---------------------------------------------------------------------------------------------
-- Role: kolom tambahan (roles dari 0001 hanya code/label/can_manage_on_web).
-- name API = label; is_system API = is_builtin ATAU code termasuk daftar bawaan (dihitung di aplikasi).
-- ---------------------------------------------------------------------------------------------
ALTER TABLE roles
    ADD COLUMN description  text,
    ADD COLUMN is_builtin   boolean     NOT NULL DEFAULT false,
    ADD COLUMN home_variant text        NOT NULL DEFAULT 'staff'
        CHECK (home_variant IN ('super_admin', 'manager', 'finance', 'staff', 'cold_storage')),
    ADD COLUMN version      integer     NOT NULL DEFAULT 1,
    ADD COLUMN created_at   timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at   timestamptz NOT NULL DEFAULT now();

UPDATE roles SET is_builtin = true
 WHERE code IN ('super_admin', 'farm_manager', 'abk', 'finance', 'management', 'cold_storage', 'auditor');
UPDATE roles SET home_variant = CASE code
        WHEN 'super_admin'  THEN 'super_admin'
        WHEN 'farm_manager' THEN 'manager'
        WHEN 'management'   THEN 'manager'
        WHEN 'auditor'      THEN 'manager'
        WHEN 'finance'      THEN 'finance'
        WHEN 'cold_storage' THEN 'cold_storage'
        ELSE 'staff' END
 WHERE code IN ('super_admin', 'farm_manager', 'abk', 'finance', 'management', 'cold_storage', 'auditor');

-- Nama role unik tanpa peka huruf.
CREATE UNIQUE INDEX roles_label_lower_key ON roles (lower(label));

-- ---------------------------------------------------------------------------------------------
-- User: "Diundang" = belum menetapkan kata sandi (password_hash berisi penanda tak-dapat-dipakai).
-- ---------------------------------------------------------------------------------------------
ALTER TABLE users ADD COLUMN password_pending boolean NOT NULL DEFAULT false;

-- Undangan / atur ulang kata sandi: token sekali pakai, hanya hash yang disimpan.
CREATE TABLE user_invitations (
    id          uuid PRIMARY KEY,
    user_id     uuid        NOT NULL REFERENCES users (id),
    farm_id     uuid        NOT NULL REFERENCES farms (id),   -- farm tempat undangan dibuat
    purpose     text        NOT NULL CHECK (purpose IN ('invite', 'reset')),
    token_hash  text        NOT NULL,
    delivery    text        NOT NULL CHECK (delivery IN ('email', 'manual')),
    created_by  uuid        REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL,
    consumed_at timestamptz,
    revoked_at  timestamptz
);
CREATE UNIQUE INDEX user_invitations_token_key ON user_invitations (token_hash);
CREATE INDEX user_invitations_user_idx ON user_invitations (user_id, created_at DESC);

-- ---------------------------------------------------------------------------------------------
-- Pengaturan per farm: satu baris per (farm, kelompok); value = jsonb bertipe dari aplikasi.
-- Baris yang belum ada = nilai bawaan (version 1).
-- ---------------------------------------------------------------------------------------------
CREATE TABLE farm_settings (
    farm_id    uuid        NOT NULL REFERENCES farms (id),
    key        text        NOT NULL CHECK (key IN ('general', 'numbering', 'document_templates', 'language')),
    value      jsonb       NOT NULL,
    version    integer     NOT NULL DEFAULT 1,
    updated_by uuid        REFERENCES users (id),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (farm_id, key)
);

-- Urutan nomor gaya "formal": reset per TAHUN (gaya sederhana memakai document_sequences per bulan).
CREATE TABLE numbering_year_sequences (
    farm_id uuid    NOT NULL REFERENCES farms (id),
    prefix  text    NOT NULL,
    year    integer NOT NULL,
    last    integer NOT NULL DEFAULT 0,
    PRIMARY KEY (farm_id, prefix, year)
);

-- ---------------------------------------------------------------------------------------------
-- Token API: hanya hash SHA-256 yang disimpan; token penuh ditampilkan SEKALI saat dibuat.
-- ---------------------------------------------------------------------------------------------
CREATE TABLE api_tokens (
    id           uuid PRIMARY KEY,
    farm_id      uuid        NOT NULL REFERENCES farms (id),
    user_id      uuid        NOT NULL REFERENCES users (id),    -- pemilik; token bertindak sebagai pemilik
    name         text        NOT NULL,
    prefix       text        NOT NULL,                          -- 13 karakter awal ("afms_pat_ab12")
    token_hash   text        NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    expires_on   date,
    revoked_at   timestamptz,
    revoked_by   uuid        REFERENCES users (id)
);
CREATE UNIQUE INDEX api_tokens_hash_key ON api_tokens (token_hash);
CREATE INDEX api_tokens_farm_idx ON api_tokens (farm_id, created_at DESC) WHERE revoked_at IS NULL;
CREATE INDEX api_tokens_user_idx ON api_tokens (user_id) WHERE revoked_at IS NULL;

-- ---------------------------------------------------------------------------------------------
-- Rahasia token API tidak boleh tersimpan di tabel idempotensi (docs §6.1.6): respons 201 asli tetap
-- dikirim lengkap ke klien oleh router, tetapi salinan yang disimpan untuk pemutaran ulang dibersihkan
-- dari `data.secret` dan diberi peringatan `secret_already_shown`. Kunci: "<user>|POST|/v1/api-tokens|<key>".
-- ---------------------------------------------------------------------------------------------
CREATE FUNCTION admincore_strip_api_token_secret() RETURNS trigger AS $$
DECLARE
    j jsonb;
BEGIN
    IF NEW.body IS NOT NULL AND NEW.status = 201 AND NEW.key LIKE '%|POST|/v1/api-tokens|%' THEN
        j := convert_from(NEW.body, 'UTF8')::jsonb;
        IF (j #> '{data,secret}') IS NOT NULL THEN
            j := jsonb_set(j #- '{data,secret}', '{warnings}',
                '[{"code": "secret_already_shown", "message": "Token sudah pernah ditampilkan. Hapus token ini lalu buat ulang bila belum tersalin."}]'::jsonb);
            NEW.body := convert_to(j::text, 'UTF8');
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER admincore_strip_api_token_secret
    BEFORE INSERT OR UPDATE ON idempotency_keys
    FOR EACH ROW EXECUTE FUNCTION admincore_strip_api_token_secret();
