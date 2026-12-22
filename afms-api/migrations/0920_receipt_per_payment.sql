-- Kwitansi per pembayaran (05 §3 "Aturan kwitansi"): kwitansi terbit saat pembayaran dicatat, satu per pembayaran,
-- nominal = nominal pembayaran. Kwitansi lama (auto_from_sales_order) tetap ada sampai dirapikan perintah `fix-receipts`.

ALTER TABLE receipts DROP CONSTRAINT receipts_kind_check;
ALTER TABLE receipts ADD CONSTRAINT receipts_kind_check CHECK (kind IN ('payment', 'auto_from_sales_order'));
ALTER TABLE receipts ALTER COLUMN kind SET DEFAULT 'payment';

ALTER TABLE receipts
    ADD COLUMN payment_id      uuid REFERENCES payments (id),
    ADD COLUMN amount_in_words text,               -- terbilang nominal kwitansi; NULL = kwitansi lama (pakai terbilang invoice)
    ADD COLUMN voided_at       timestamptz;

-- Dulu satu kwitansi aktif per invoice; kini satu kwitansi aktif per pembayaran.
DROP INDEX receipts_invoice_key;
CREATE UNIQUE INDEX receipts_payment_key ON receipts (payment_id) WHERE NOT is_void AND payment_id IS NOT NULL;
CREATE INDEX receipts_farm_invoice_idx ON receipts (farm_id, invoice_id);
