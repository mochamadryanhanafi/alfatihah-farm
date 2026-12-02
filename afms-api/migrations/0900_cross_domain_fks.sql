-- 0900_cross_domain_fks.sql — kunci asing lintas domain.
-- Modul domain ditulis terisolasi (tabel domain lain tidak ada saat migrasinya dibuat), jadi rujukan lintas domain
-- semula berupa kolom uuid biasa. Setelah semua migrasi domain ada, kuncinya dipasang di sini.
--
-- Sengaja TIDAK diberi FK:
--   * *.officer_id / pic_id pada ternak (weighings, quarantines, health_records, mortalities): bisa berisi user id
--     bila akun tak punya ABK (Q-14); nama petugas disimpan sebagai snapshot.
--   * livestock_exits.source_id, adjustments.source_id: polimorfik (invoice / pemotongan / kematian / biaya / pendapatan).
--   * handovers.variance_id: dokumen selisih (SELISIH-…) belum punya pemilik/tabel.
--   * stock_movements.ref_id, product_movements.ref_id, product_reservations.ref_id: teks bebas.

-- Biaya (tabel inti) → domain
ALTER TABLE expenses ADD CONSTRAINT expenses_supplier_id_xfk  FOREIGN KEY (supplier_id)  REFERENCES suppliers (id);
ALTER TABLE expenses ADD CONSTRAINT expenses_pen_id_xfk       FOREIGN KEY (pen_id)       REFERENCES pens (id);
ALTER TABLE expenses ADD CONSTRAINT expenses_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);
ALTER TABLE expenses ADD CONSTRAINT expenses_partner_id_xfk   FOREIGN KEY (partner_id)   REFERENCES partners (id);
ALTER TABLE expenses ADD CONSTRAINT expenses_product_id_xfk   FOREIGN KEY (product_id)   REFERENCES product_types (id);

-- Ternak → Kandang, Keuangan, Stok, Penjualan
ALTER TABLE livestock ADD CONSTRAINT livestock_pen_id_xfk      FOREIGN KEY (pen_id)      REFERENCES pens (id);
ALTER TABLE livestock ADD CONSTRAINT livestock_block_id_xfk    FOREIGN KEY (block_id)    REFERENCES blocks (id);
ALTER TABLE livestock ADD CONSTRAINT livestock_supplier_id_xfk FOREIGN KEY (supplier_id) REFERENCES suppliers (id);
ALTER TABLE livestock ADD CONSTRAINT livestock_partner_id_xfk  FOREIGN KEY (partner_id)  REFERENCES partners (id);
ALTER TABLE livestock_movements ADD CONSTRAINT livestock_movements_from_pen_id_xfk   FOREIGN KEY (from_pen_id)   REFERENCES pens (id);
ALTER TABLE livestock_movements ADD CONSTRAINT livestock_movements_to_pen_id_xfk     FOREIGN KEY (to_pen_id)     REFERENCES pens (id);
ALTER TABLE livestock_movements ADD CONSTRAINT livestock_movements_from_block_id_xfk FOREIGN KEY (from_block_id) REFERENCES blocks (id);
ALTER TABLE livestock_movements ADD CONSTRAINT livestock_movements_to_block_id_xfk   FOREIGN KEY (to_block_id)   REFERENCES blocks (id);
ALTER TABLE livestock_movements ADD CONSTRAINT livestock_movements_transfer_id_xfk   FOREIGN KEY (transfer_id)   REFERENCES transfers (id);
ALTER TABLE livestock_intakes ADD CONSTRAINT livestock_intakes_placement_pen_id_xfk   FOREIGN KEY (placement_pen_id)   REFERENCES pens (id);
ALTER TABLE livestock_intakes ADD CONSTRAINT livestock_intakes_placement_block_id_xfk FOREIGN KEY (placement_block_id) REFERENCES blocks (id);
ALTER TABLE livestock_intakes ADD CONSTRAINT livestock_intakes_supplier_id_xfk        FOREIGN KEY (supplier_id)        REFERENCES suppliers (id);
ALTER TABLE quarantines ADD CONSTRAINT quarantines_quarantine_pen_id_xfk   FOREIGN KEY (quarantine_pen_id)   REFERENCES pens (id);
ALTER TABLE quarantines ADD CONSTRAINT quarantines_origin_pen_id_xfk       FOREIGN KEY (origin_pen_id)       REFERENCES pens (id);
ALTER TABLE quarantines ADD CONSTRAINT quarantines_quarantine_block_id_xfk FOREIGN KEY (quarantine_block_id) REFERENCES blocks (id);
ALTER TABLE quarantines ADD CONSTRAINT quarantines_origin_block_id_xfk     FOREIGN KEY (origin_block_id)     REFERENCES blocks (id);
ALTER TABLE quarantines ADD CONSTRAINT quarantines_end_transfer_id_xfk     FOREIGN KEY (end_transfer_id)     REFERENCES transfers (id);
ALTER TABLE health_records ADD CONSTRAINT health_records_medicine_item_id_xfk FOREIGN KEY (medicine_item_id) REFERENCES stock_items (id);
ALTER TABLE livestock_exits ADD CONSTRAINT livestock_exits_origin_pen_id_xfk   FOREIGN KEY (origin_pen_id)   REFERENCES pens (id);
ALTER TABLE livestock_exits ADD CONSTRAINT livestock_exits_origin_block_id_xfk FOREIGN KEY (origin_block_id) REFERENCES blocks (id);
ALTER TABLE livestock_exits ADD CONSTRAINT livestock_exits_customer_id_xfk     FOREIGN KEY (customer_id)     REFERENCES customers (id);

-- Kandang → Ternak
ALTER TABLE transfer_items ADD CONSTRAINT transfer_items_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);

-- Gudang → Ternak, Biaya
ALTER TABLE slaughter_batch_items ADD CONSTRAINT slaughter_batch_items_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);
ALTER TABLE carcasses             ADD CONSTRAINT carcasses_livestock_id_xfk             FOREIGN KEY (livestock_id) REFERENCES livestock (id);
ALTER TABLE slaughter_batches     ADD CONSTRAINT slaughter_batches_expense_id_xfk       FOREIGN KEY (expense_id)   REFERENCES expenses (id);

-- Keuangan → Penjualan, Kandang
ALTER TABLE revenues      ADD CONSTRAINT revenues_invoice_id_xfk FOREIGN KEY (invoice_id) REFERENCES invoices (id);
ALTER TABLE revenue_lines ADD CONSTRAINT revenue_lines_pen_id_xfk FOREIGN KEY (pen_id)    REFERENCES pens (id);

-- Tim → Kandang; keanggotaan (inti) → Tim
ALTER TABLE employee_placements ADD CONSTRAINT employee_placements_pen_id_xfk   FOREIGN KEY (pen_id)   REFERENCES pens (id);
ALTER TABLE employee_placements ADD CONSTRAINT employee_placements_block_id_xfk FOREIGN KEY (block_id) REFERENCES blocks (id);
ALTER TABLE tasks ADD CONSTRAINT tasks_pen_id_xfk   FOREIGN KEY (pen_id)   REFERENCES pens (id);
ALTER TABLE tasks ADD CONSTRAINT tasks_block_id_xfk FOREIGN KEY (block_id) REFERENCES blocks (id);
ALTER TABLE employee_transfers ADD CONSTRAINT employee_transfers_from_pen_id_xfk   FOREIGN KEY (from_pen_id)   REFERENCES pens (id);
ALTER TABLE employee_transfers ADD CONSTRAINT employee_transfers_to_pen_id_xfk     FOREIGN KEY (to_pen_id)     REFERENCES pens (id);
ALTER TABLE employee_transfers ADD CONSTRAINT employee_transfers_from_block_id_xfk FOREIGN KEY (from_block_id) REFERENCES blocks (id);
ALTER TABLE employee_transfers ADD CONSTRAINT employee_transfers_to_block_id_xfk   FOREIGN KEY (to_block_id)   REFERENCES blocks (id);
ALTER TABLE farm_members ADD CONSTRAINT farm_members_employee_id_xfk FOREIGN KEY (employee_id) REFERENCES employees (id);

-- Penjualan → Ternak, Gudang
ALTER TABLE sales_order_items ADD CONSTRAINT sales_order_items_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);
ALTER TABLE sales_order_items ADD CONSTRAINT sales_order_items_stock_id_xfk     FOREIGN KEY (stock_id)     REFERENCES product_stocks (id);
ALTER TABLE sales_order_items ADD CONSTRAINT sales_order_items_product_id_xfk   FOREIGN KEY (product_id)   REFERENCES product_types (id);
ALTER TABLE sales_order_items ADD CONSTRAINT sales_order_items_carcass_id_xfk   FOREIGN KEY (carcass_id)   REFERENCES carcasses (id);
ALTER TABLE invoice_items ADD CONSTRAINT invoice_items_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);
ALTER TABLE invoice_items ADD CONSTRAINT invoice_items_stock_id_xfk     FOREIGN KEY (stock_id)     REFERENCES product_stocks (id);
ALTER TABLE invoice_items ADD CONSTRAINT invoice_items_product_id_xfk   FOREIGN KEY (product_id)   REFERENCES product_types (id);
ALTER TABLE invoice_items ADD CONSTRAINT invoice_items_carcass_id_xfk   FOREIGN KEY (carcass_id)   REFERENCES carcasses (id);
ALTER TABLE weigh_note_items ADD CONSTRAINT weigh_note_items_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);
ALTER TABLE delivery_note_items ADD CONSTRAINT delivery_note_items_livestock_id_xfk FOREIGN KEY (livestock_id) REFERENCES livestock (id);
ALTER TABLE delivery_note_items ADD CONSTRAINT delivery_note_items_stock_id_xfk     FOREIGN KEY (stock_id)     REFERENCES product_stocks (id);
ALTER TABLE delivery_note_items ADD CONSTRAINT delivery_note_items_product_id_xfk   FOREIGN KEY (product_id)   REFERENCES product_types (id);
ALTER TABLE delivery_note_items ADD CONSTRAINT delivery_note_items_carcass_id_xfk   FOREIGN KEY (carcass_id)   REFERENCES carcasses (id);
