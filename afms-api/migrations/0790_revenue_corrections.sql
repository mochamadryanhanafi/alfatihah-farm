-- 0790_revenue_corrections.sql — koreksi Pendapatan dari Adjustment `revenue_correction` (07-web-admin §6.6, WA-15).
-- Tambahan aditif atas tabel Keuangan (0500): entri koreksi bertanda `source = 'system'` boleh bernominal NEGATIF
-- (negatif = kredit/pengurang), sama seperti 0750 melonggarkan expenses.amount. Posting invoice (keuangan.PostRevenue)
-- tetap hanya menulis nominal > 0 dan source = 'invoice'; pelonggaran ini hanya dipakai keuangan.PostCorrection.

ALTER TABLE revenues DROP CONSTRAINT revenues_source_check;
ALTER TABLE revenues ADD CONSTRAINT revenues_source_check CHECK (source IN ('invoice', 'manual', 'system'));

ALTER TABLE revenues DROP CONSTRAINT revenues_total_amount_check;
ALTER TABLE revenues ADD CONSTRAINT revenues_total_amount_check CHECK (total_amount > 0 OR (total_amount <> 0 AND source = 'system'));

-- Alokasi per kandang/kelompok produk ikut bertanda agar Profitabilitas menjumlahkan koreksi dengan benar.
ALTER TABLE revenue_lines DROP CONSTRAINT revenue_lines_amount_check;
ALTER TABLE revenue_lines ADD CONSTRAINT revenue_lines_amount_check CHECK (amount <> 0);
