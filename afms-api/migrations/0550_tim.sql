-- Modul Tim Kandang (rentang 0550–0599): jabatan, Data ABK, penempatan, tugas, perpindahan, performa, gaji.
-- Kontrak: docs/endpoints/06-keuangan-tim-laporan.md §4.5–4.9 dan §5.5–5.9.
-- FK hanya ke tabel inti (0001_core) dan tabel di berkas ini. Rujukan kandang/blok = kolom uuid biasa
-- (FK ke pens/blocks ditambah di 0900).

CREATE TABLE positions (
    id         uuid PRIMARY KEY,
    farm_id    uuid NOT NULL REFERENCES farms (id),
    name       text NOT NULL,
    is_active  boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, name)
);

-- Cermin nama kandang/blok untuk modul ini (adaptor bawaan CachePlaces). Koordinator boleh menggantinya
-- dengan adaptor yang membaca tabel kandang sebenarnya; tabel ini tidak dipakai bila port diganti.
CREATE TABLE tim_place_refs (
    farm_id uuid NOT NULL REFERENCES farms (id),
    id      uuid NOT NULL,
    kind    text NOT NULL CHECK (kind IN ('pen', 'block')),
    name    text NOT NULL,
    pen_id  uuid,                                  -- untuk kind = 'block': kandang induknya
    PRIMARY KEY (farm_id, id)
);

CREATE TABLE employees (
    id                    uuid PRIMARY KEY,
    farm_id               uuid NOT NULL REFERENCES farms (id),
    name                  text NOT NULL,
    nickname              text,                    -- nama tampil/panggilan (PIC Agus)
    photo_upload_id       uuid REFERENCES uploads (id),
    status                text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    position_id           uuid REFERENCES positions (id),
    phone                 text,
    join_date             date,
    notes                 text,
    -- Gaji tetap ABK; diatur di web, hanya-baca di API (💰, hanya payroll.view).
    base_salary_amount    bigint NOT NULL DEFAULT 0 CHECK (base_salary_amount >= 0),
    incentive_amount      bigint NOT NULL DEFAULT 0 CHECK (incentive_amount >= 0),
    deduction_amount      bigint NOT NULL DEFAULT 0 CHECK (deduction_amount >= 0),
    version               integer NOT NULL DEFAULT 1,
    created_by            uuid REFERENCES users (id),
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX employees_farm_idx ON employees (farm_id, status, lower(name));

-- Riwayat penempatan. Penempatan berlaku = baris terbaru dengan effective_date <= hari ini
-- (tanggal mendatang berlaku otomatis pada harinya).
CREATE TABLE employee_placements (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    employee_id    uuid NOT NULL REFERENCES employees (id),
    pen_id         uuid NOT NULL,                  -- FK→pens(id) di 0900
    block_id       uuid NOT NULL,                  -- FK→blocks(id) di 0900
    shift          text NOT NULL CHECK (shift IN ('morning', 'afternoon', 'night')),
    effective_date date NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX employee_placements_idx ON employee_placements (farm_id, employee_id, effective_date DESC, created_at DESC);

CREATE TABLE task_categories (
    id         uuid PRIMARY KEY,
    farm_id    uuid NOT NULL REFERENCES farms (id),
    name       text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    is_active  boolean NOT NULL DEFAULT true,
    UNIQUE (farm_id, name)
);

CREATE TABLE task_templates (
    id          uuid PRIMARY KEY,
    farm_id     uuid NOT NULL REFERENCES farms (id),
    name        text NOT NULL,
    category_id uuid REFERENCES task_categories (id),
    is_active   boolean NOT NULL DEFAULT true,
    UNIQUE (farm_id, name)
);

CREATE TABLE tasks (
    id               uuid PRIMARY KEY,
    farm_id          uuid NOT NULL REFERENCES farms (id),
    number           text NOT NULL,                -- TUGAS-YYYY-MM-NNNN (dari tanggal tugas)
    title            text NOT NULL,
    description      text,
    source           text NOT NULL CHECK (source IN ('template', 'custom')),
    template_id      uuid REFERENCES task_templates (id),
    category_id      uuid REFERENCES task_categories (id),
    task_date        date NOT NULL,
    pen_id           uuid,                         -- FK→pens(id) di 0900
    block_id         uuid,                         -- FK→blocks(id) di 0900
    -- Status tersimpan; "overdue" adalah status turunan (task_date lewat) dan tidak disimpan.
    status           text NOT NULL DEFAULT 'not_started' CHECK (status IN ('not_started', 'in_progress', 'completed', 'verified', 'rejected', 'cancelled')),
    started_at       timestamptz,
    completed_at     timestamptz,
    is_on_time       boolean,
    completion_note  text,
    proof_upload_id  uuid REFERENCES uploads (id),
    version          integer NOT NULL DEFAULT 1,
    created_by       uuid REFERENCES users (id),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, number)
);
CREATE INDEX tasks_farm_date_idx ON tasks (farm_id, task_date, id);
CREATE INDEX tasks_farm_status_idx ON tasks (farm_id, status, task_date);

CREATE TABLE task_assignees (
    task_id     uuid NOT NULL REFERENCES tasks (id),
    employee_id uuid NOT NULL REFERENCES employees (id),
    role        text NOT NULL CHECK (role IN ('primary', 'assistant')),
    PRIMARY KEY (task_id, employee_id)
);
CREATE UNIQUE INDEX task_assignees_one_primary ON task_assignees (task_id) WHERE role = 'primary';
CREATE INDEX task_assignees_employee_idx ON task_assignees (employee_id, role);

-- Riwayat status (append-only).
CREATE TABLE task_events (
    id            uuid PRIMARY KEY,
    farm_id       uuid NOT NULL REFERENCES farms (id),
    task_id       uuid NOT NULL REFERENCES tasks (id),
    event         text NOT NULL CHECK (event IN ('created', 'started', 'completed', 'verified', 'rejected', 'cancelled', 'reopened')),
    at            timestamptz NOT NULL,
    actor_user_id uuid REFERENCES users (id),
    actor_name    text NOT NULL,
    note          text
);
CREATE INDEX task_events_task_idx ON task_events (task_id, at, id);

CREATE TABLE employee_transfers (
    id              uuid PRIMARY KEY,
    farm_id         uuid NOT NULL REFERENCES farms (id),
    employee_id     uuid NOT NULL REFERENCES employees (id),
    effective_date  date NOT NULL,
    type            text NOT NULL CHECK (type IN ('pen', 'block', 'shift', 'combination', 'entry')),
    from_pen_id     uuid,                          -- FK→pens(id) di 0900
    from_block_id   uuid,                          -- FK→blocks(id) di 0900
    from_shift      text CHECK (from_shift IN ('morning', 'afternoon', 'night')),
    to_pen_id       uuid NOT NULL,                 -- FK→pens(id) di 0900
    to_block_id     uuid NOT NULL,                 -- FK→blocks(id) di 0900
    to_shift        text NOT NULL CHECK (to_shift IN ('morning', 'afternoon', 'night')),
    reason          text NOT NULL,
    created_by      uuid REFERENCES users (id),
    created_at      timestamptz NOT NULL
);
CREATE INDEX employee_transfers_idx ON employee_transfers (farm_id, effective_date DESC, created_at DESC, id);
CREATE INDEX employee_transfers_employee_idx ON employee_transfers (employee_id, effective_date DESC);

-- Masukan bulanan skor performa selain tugas: kehadiran shift (dari rekap kehadiran). Tugas dihitung langsung
-- dari tabel tasks; skor tidak disimpan (dihitung server tiap dibaca).
CREATE TABLE performance_scores (
    farm_id              uuid NOT NULL REFERENCES farms (id),
    employee_id          uuid NOT NULL REFERENCES employees (id),
    month                text NOT NULL CHECK (month ~ '^\d{4}-(0[1-9]|1[0-2])$'),
    attendance_present   integer NOT NULL DEFAULT 0 CHECK (attendance_present >= 0),
    attendance_scheduled integer NOT NULL DEFAULT 0 CHECK (attendance_scheduled >= 0),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (farm_id, employee_id, month),
    CHECK (attendance_present <= attendance_scheduled)
);

CREATE TABLE performance_notes (
    id             uuid PRIMARY KEY,
    farm_id        uuid NOT NULL REFERENCES farms (id),
    employee_id    uuid NOT NULL REFERENCES employees (id),
    month          text NOT NULL CHECK (month ~ '^\d{4}-(0[1-9]|1[0-2])$'),
    note           text,
    bonus_score    integer CHECK (bonus_score BETWEEN 0 AND 100),
    author_user_id uuid REFERENCES users (id),
    author_name    text NOT NULL,
    created_at     timestamptz NOT NULL,
    CHECK (note IS NOT NULL OR bonus_score IS NOT NULL)
);
CREATE INDEX performance_notes_idx ON performance_notes (farm_id, employee_id, month, created_at DESC, id);

CREATE TABLE payrolls (
    id                 uuid PRIMARY KEY,
    farm_id            uuid NOT NULL REFERENCES farms (id),
    employee_id        uuid NOT NULL REFERENCES employees (id),
    month              text NOT NULL CHECK (month ~ '^\d{4}-(0[1-9]|1[0-2])$'),
    status             text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'paid')),
    performance_score  integer CHECK (performance_score BETWEEN 0 AND 100),
    approved_by        uuid REFERENCES users (id),
    approved_by_name   text,
    approved_at        timestamptz,
    paid_by            uuid REFERENCES users (id),
    paid_by_name       text,
    paid_date          date,
    payment_method     text CHECK (payment_method IN ('transfer', 'cash')),
    has_slip           boolean NOT NULL DEFAULT false,
    expense_id         uuid REFERENCES expenses (id),  -- biaya sistem hasil pembayaran
    version            integer NOT NULL DEFAULT 1,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (farm_id, employee_id, month)
);
CREATE INDEX payrolls_farm_month_idx ON payrolls (farm_id, month, status);

-- Komponen gaji per kind; total = pokok + insentif + lembur + bonus performa − potongan (dihitung query).
CREATE TABLE payroll_lines (
    payroll_id uuid NOT NULL REFERENCES payrolls (id),
    kind       text NOT NULL CHECK (kind IN ('base_salary', 'incentive', 'overtime', 'performance_bonus', 'deduction')),
    amount     bigint NOT NULL CHECK (amount >= 0),
    PRIMARY KEY (payroll_id, kind)
);
