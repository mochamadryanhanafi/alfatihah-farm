-- Modul Mitra (tulis) — docs/endpoints/07-web-admin.md §6.14: tambah/ubah mitra, kontrak, klaim, settlement.
-- Tanpa BEGIN/COMMIT (runner membungkus). Perubahan pada tabel milik domain keuangan (0500) bersifat ADITIF.

-- Rekening bank mitra (hanya tampil bagi partner.manage).
ALTER TABLE partners
    ADD COLUMN bank_name           text,
    ADD COLUMN bank_account_number text,
    ADD COLUMN bank_account_holder text;

-- explicit_livestock: kontrak yang dibuat/diubah lewat API memegang daftar ternak EKSPLISIT di
-- partner_contract_livestock. Kontrak lama/seed (false) tetap memakai jendela tanggal [start_date, end_date]
-- terhadap tanggal masuk ternak mitra (perilaku adaptor ternak untuk keuangan.ContractStats).
ALTER TABLE partner_contracts
    ADD COLUMN completed_at        timestamptz,
    ADD COLUMN explicit_livestock  boolean NOT NULL DEFAULT false;

-- Nomor urut dokumen mitra yang tidak mengikuti PREFIX-YYYY-MM-NNNN: MTR-NNN (tahun 0, bulan 0),
-- KTR-YYYY-NNNN dan KLM-YYYY-NNNN (bulan 0), STL-YYYY-MM-NNNN. Diisi awal dari nomor terbesar yang sudah ada.
CREATE TABLE partner_doc_sequences (
    farm_id uuid    NOT NULL REFERENCES farms (id),
    prefix  text    NOT NULL,
    year    integer NOT NULL,
    month   integer NOT NULL,
    last    integer NOT NULL,
    PRIMARY KEY (farm_id, prefix, year, month)
);

-- Keterkaitan ternak-kontrak (KEPUTUSAN TERBUKA: alternatif usulan = kolom livestock.contract_id).
-- contract_active didenormalisasi dari status kontrak agar "satu ternak satu kontrak aktif" dijaga indeks unik parsial.
CREATE TABLE partner_contract_livestock (
    contract_id     uuid        NOT NULL REFERENCES partner_contracts (id),
    livestock_id    uuid        NOT NULL,                       -- FK ke livestock(id): _xfk di bawah
    farm_id         uuid        NOT NULL REFERENCES farms (id),
    partner_id      uuid        NOT NULL REFERENCES partners (id),
    contract_active boolean     NOT NULL DEFAULT true,
    added_at        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (contract_id, livestock_id)
);
CREATE UNIQUE INDEX partner_contract_livestock_active_key ON partner_contract_livestock (livestock_id) WHERE contract_active;
CREATE INDEX partner_contract_livestock_livestock_idx ON partner_contract_livestock (livestock_id);
ALTER TABLE partner_contract_livestock
    ADD CONSTRAINT partner_contract_livestock_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);

CREATE TABLE partner_settlements (
    id              uuid PRIMARY KEY,
    farm_id         uuid        NOT NULL REFERENCES farms (id),
    partner_id      uuid        NOT NULL REFERENCES partners (id),
    contract_id     uuid        NOT NULL REFERENCES partner_contracts (id),
    number          text        NOT NULL,                        -- STL-YYYY-MM-NNNN
    status          text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'paid', 'cancelled')),
    period_from     date        NOT NULL,
    period_to       date        NOT NULL,
    net_amount      bigint      NOT NULL,                        -- jumlah baris; > 0 farm berutang ke mitra
    paid_amount     bigint      NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),
    note            text,
    approved_at     timestamptz,
    approved_by     uuid REFERENCES users (id),
    cancelled_at    timestamptz,
    cancelled_by    uuid REFERENCES users (id),
    cancel_reason   text,
    created_by      uuid REFERENCES users (id),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    version         integer     NOT NULL DEFAULT 1,
    UNIQUE (farm_id, number),
    CHECK (period_to >= period_from)
);
CREATE INDEX partner_settlements_partner_idx ON partner_settlements (farm_id, partner_id, created_at DESC, id DESC);
CREATE INDEX partner_settlements_contract_idx ON partner_settlements (contract_id, status);

CREATE TABLE partner_settlement_lines (
    id            uuid PRIMARY KEY,
    farm_id       uuid    NOT NULL REFERENCES farms (id),
    settlement_id uuid    NOT NULL REFERENCES partner_settlements (id),
    seq           integer NOT NULL,
    kind          text    NOT NULL CHECK (kind IN ('profit_share', 'cost_deduction', 'claim', 'manual')),
    description   text    NOT NULL,
    amount        bigint  NOT NULL CHECK (amount <> 0)           -- bertanda: positif = menambah kewajiban farm
);
CREATE INDEX partner_settlement_lines_idx ON partner_settlement_lines (settlement_id, seq);

CREATE TABLE partner_settlement_payments (
    id               uuid PRIMARY KEY,
    farm_id          uuid        NOT NULL REFERENCES farms (id),
    settlement_id    uuid        NOT NULL REFERENCES partner_settlements (id),
    date             date        NOT NULL,
    amount           bigint      NOT NULL CHECK (amount > 0),
    method           text        NOT NULL CHECK (method IN ('transfer', 'cash')),
    reference_number text,
    note             text,
    paid_by          uuid REFERENCES users (id),
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX partner_settlement_payments_idx ON partner_settlement_payments (settlement_id, date, created_at);

-- Ternak yang tercakup saat settlement dibuat (dasar larangan melepas ternak dari kontrak: "sudah masuk settlement").
CREATE TABLE partner_settlement_livestock (
    settlement_id uuid NOT NULL REFERENCES partner_settlements (id),
    livestock_id  uuid NOT NULL,                                 -- FK ke livestock(id): _xfk di bawah
    PRIMARY KEY (settlement_id, livestock_id)
);
ALTER TABLE partner_settlement_livestock
    ADD CONSTRAINT partner_settlement_livestock_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);

CREATE TABLE partner_claims (
    id             uuid PRIMARY KEY,
    farm_id        uuid        NOT NULL REFERENCES farms (id),
    partner_id     uuid        NOT NULL REFERENCES partners (id),
    number         text        NOT NULL,                         -- KLM-YYYY-NNNN
    kind           text        NOT NULL CHECK (kind IN ('mortality', 'cost', 'other')),
    status         text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'approved', 'rejected')),
    direction      text        NOT NULL CHECK (direction IN ('increase', 'decrease')),
    amount         bigint      NOT NULL CHECK (amount > 0),
    date           date        NOT NULL,
    description    text        NOT NULL,
    livestock_id   uuid,                                         -- FK ke livestock(id): _xfk di bawah
    contract_id    uuid REFERENCES partner_contracts (id),
    settlement_id  uuid REFERENCES partner_settlements (id),     -- terisi saat dipakai settlement aktif
    decided_by     uuid REFERENCES users (id),
    decided_at     timestamptz,
    decision_note  text,
    created_by     uuid REFERENCES users (id),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    version        integer     NOT NULL DEFAULT 1,
    UNIQUE (farm_id, number)
);
CREATE INDEX partner_claims_partner_idx ON partner_claims (farm_id, partner_id, date DESC, id DESC);
CREATE INDEX partner_claims_settlement_idx ON partner_claims (settlement_id) WHERE settlement_id IS NOT NULL;
ALTER TABLE partner_claims
    ADD CONSTRAINT partner_claims_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);
