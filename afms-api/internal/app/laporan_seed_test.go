package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"afms-api/internal/platform/config"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/testdb"
)

// Data uji laporan (pengenal berawalan lp). Semua baris memakai farm contoh kecuali farm lain untuk uji lingkup.
func lpID(n int) string { return fmt.Sprintf("01930000-0000-7000-8000-0000008%05d", n) }

const (
	lpUserManager = "01930000-0000-7000-8000-0000000000a2"
	lpUserABK     = "01930000-0000-7000-8000-0000000000a3"
	lpUserFinance = "01930000-0000-7000-8000-0000000000a4"
)

// ID tetap.
var (
	lpP1, lpP2, lpB1, lpB2     = lpID(1), lpID(2), lpID(3), lpID(4)
	lpS1, lpS2, lpSup, lpPart  = lpID(5), lpID(6), lpID(7), lpID(8)
	lpCust, lpTT, lpEmp, lpPos = lpID(9), lpID(10), lpID(11), lpID(12)
	lpT1                       = lpID(13)
	lpL1, lpL2, lpL3, lpL4     = lpID(21), lpID(22), lpID(23), lpID(24)
	lpL5                       = lpID(25)
	lpInv1, lpInv2, lpInv3     = lpID(60), lpID(61), lpID(62)
	lpOtherFarm, lpOtherCust   = lpID(90), lpID(91)
)

type lpEnv struct {
	*harness
	today time.Time
}

// d(n) = tanggal n hari sebelum hari ini (kalender Jakarta).
func (e *lpEnv) d(n int) time.Time { return e.today.AddDate(0, 0, -n) }

func lpDay(t time.Time) string { return httpx.FormatDate(t) }

// lpNewEnv membuat aplikasi penuh di basis data dengan FK utuh (skema produksi) + data uji.
func lpNewEnv(t *testing.T) *lpEnv {
	t.Helper()
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	n := time.Now().In(httpx.Jakarta)
	e := &lpEnv{harness: &harness{t: t, app: a}, today: time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, httpx.Jakarta)}
	e.seed()
	return e
}

func (e *lpEnv) ex(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("seed gagal: %v\n%s", err, sql)
	}
}

func (e *lpEnv) q(sql string, args ...any) int64 {
	e.t.Helper()
	var n int64
	if err := e.app.DB.Pool().QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("query gagal: %v\n%s", err, sql)
	}
	return n
}

func (e *lpEnv) seed() {
	f := DevFarmID
	// --- master kandang ---
	e.ex(`INSERT INTO pens (id, farm_id, name, code) VALUES ($1,$3,'Kandang LP1','LP1'), ($2,$3,'Kandang LP2','LP2')`, lpP1, lpP2, f)
	e.ex(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1,$5,$2,'A1LP','LP1-A1',10), ($3,$5,$4,'B1LP','LP2-B1',8)`, lpB1, lpP1, lpB2, lpP2, f)
	e.ex(`INSERT INTO shifts (id, farm_id, name, start_time, end_time) VALUES ($1,$3,'Pagi LP','07:00','15:00'), ($2,$3,'Sore LP','15:00','23:00')`, lpS1, lpS2, f)
	e.ex(`INSERT INTO suppliers (id, farm_id, name) VALUES ($1,$2,'Supplier LP')`, lpSup, f)
	e.ex(`INSERT INTO partners (id, farm_id, code, name, scheme) VALUES ($1,$2,'MTR-LP1','Mitra LP','custody')`, lpPart, f)
	e.ex(`INSERT INTO customers (id, farm_id, name) VALUES ($1,$2,'Customer LP')`, lpCust, f)
	e.ex(`INSERT INTO treatment_types (id, farm_id, name) VALUES ($1,$2,'Suntik LP')`, lpTT, f)
	e.ex(`INSERT INTO positions (id, farm_id, name) VALUES ($1,$2,'ABK LP')`, lpPos, f)
	e.ex(`INSERT INTO employees (id, farm_id, name, position_id) VALUES ($1,$2,'Agus LP',$3)`, lpEmp, f, lpPos)

	// --- ternak ---
	e.ex(`INSERT INTO transfers (id, farm_id, number, type, status, date, source_pen_id, source_block_id, dest_pen_id, dest_block_id, livestock_count, reason, pic_id, created_by)
		VALUES ($1,$2,'MUTASI-LP-0001','animal','recorded',$3,$4,$5,$6,$7,1,'separation',$8,$8)`, lpT1, f, e.d(4), lpP1, lpB1, lpP2, lpB2, lpUserABK)
	type lv struct {
		id, eartag, sex, status, cond, origin string
		entry                                 int
		initW, lastW                          int64
		pen, block                            string // lokasi sekarang
		ipen, iblock                          string // penempatan saat masuk
		partner                               any
		price                                 any
		supplier                              any
	}
	for i, l := range []lv{
		{lpL1, "LP-001", "male", "active", "healthy", "purchase", 12, 30000, 36500, lpP1, lpB1, lpP1, lpB1, nil, nil, lpSup},
		{lpL2, "LP-002", "female", "active", "sick", "partner_consignment", 11, 28000, 29000, lpP2, lpB2, lpP1, lpB1, lpPart, nil, nil},
		{lpL3, "LP-003", "male", "sold_alive", "healthy", "purchase", 10, 31000, 38000, lpP2, lpB2, lpP2, lpB2, nil, int64(3000000), lpSup},
		{lpL4, "LP-004", "female", "dead", "healthy", "purchase", 10, 24000, 25000, lpP1, lpB1, lpP1, lpB1, nil, nil, lpSup},
		{lpL5, "LP-005", "male", "slaughtered", "healthy", "purchase", 10, 35000, 35000, lpP1, lpB1, lpP1, lpB1, nil, int64(3500000), lpSup},
	} {
		e.ex(`INSERT INTO livestock (id, farm_id, eartag, sex, status, condition, origin, entry_date, initial_weight_g, last_weight_g, last_weighed_on, pen_id, block_id, partner_id, purchase_price_amount, supplier_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$8,$11,$12,$13,$14,$15)`, l.id, f, l.eartag, l.sex, l.status, l.cond, l.origin, e.d(l.entry), l.initW, l.lastW, l.pen, l.block, l.partner, l.price, l.supplier)
		var src any
		if l.origin == "partner_consignment" {
			src = "Mitra LP"
		}
		e.ex(`INSERT INTO livestock_intakes (id, farm_id, livestock_id, entry_date, initial_weight_g, origin, supplier_id, source_name, placement_pen_id, placement_block_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, lpID(300+i), f, l.id, e.d(l.entry), l.initW, l.origin, l.supplier, src, l.ipen, l.iblock)
		e.ex(`INSERT INTO livestock_movements (id, farm_id, livestock_id, type, date, to_pen_id, to_block_id) VALUES ($1,$2,$3,'intake',$4,$5,$6)`, lpID(400+i), f, l.id, e.d(l.entry), l.ipen, l.iblock)
	}
	e.ex(`INSERT INTO livestock_movements (id, farm_id, livestock_id, type, date, from_pen_id, from_block_id, to_pen_id, to_block_id, transfer_id, transfer_number)
		VALUES ($1,$2,$3,'transfer_out',$4,$5,$6,$7,$8,$9,'MUTASI-LP-0001')`, lpID(410), f, lpL2, e.d(4), lpP1, lpB1, lpP2, lpB2, lpT1)
	e.ex(`INSERT INTO transfer_items (id, transfer_id, farm_id, livestock_id, eartag, from_pen_id, from_block_id, to_pen_id, to_block_id) VALUES ($1,$2,$3,$4,'LP-002',$5,$6,$7,$8)`,
		lpID(411), lpT1, f, lpL2, lpP1, lpB1, lpP2, lpB2)
	// keluar
	e.ex(`INSERT INTO livestock_exits (id, farm_id, number, livestock_id, category, source_type, source_number, customer_name, date, origin_pen_id, origin_block_id, exit_weight_g, last_weight_g, cause)
		VALUES ($1,$2,'KELUAR-LP-0003',$3,'sold','invoice','INV-LP-0001','Customer LP',$4,$5,$6,38000,38000,NULL),
		       ($7,$2,'KELUAR-LP-0004',$8,'dead','mortality',NULL,NULL,$9,$10,$11,25000,25000,'Sakit'),
		       ($12,$2,'KELUAR-LP-0005',$13,'slaughtered','slaughter','POTONG-LP-0001',NULL,$14,$10,$11,35000,35000,NULL)`,
		lpID(430), f, lpL3, e.d(2), lpP2, lpB2, lpID(431), lpL4, e.d(3), lpP1, lpB1, lpID(432), lpL5, e.d(5))
	e.ex(`INSERT INTO mortalities (id, farm_id, number, livestock_id, exit_id, date, death_weight_g, cause, officer_name, price_per_kg_amount, loss_amount, status, reported_by_name)
		VALUES ($1,$2,'MATI-LP-0001',$3,$4,$5,25000,'Sakit','Agus LP',60000,1500000,'reported','Agus LP')`, lpID(440), f, lpL4, lpID(431), e.d(3))
	// timbang: L1 d12 awal, d6, d1 ; L2 d11 awal, d4 (tidak wajar)
	for i, w := range []struct {
		l       string
		d       int
		typ     string
		g       int64
		unusual bool
	}{{lpL1, 12, "initial", 30000, false}, {lpL1, 6, "routine", 33000, false}, {lpL1, 1, "routine", 36500, false}, {lpL2, 11, "initial", 28000, false}, {lpL2, 4, "routine", 29000, true}} {
		e.ex(`INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_name, is_unusual) VALUES ($1,$2,$3,$4,$5,$6,'Agus LP',$7)`, lpID(450+i), f, w.l, e.d(w.d), w.typ, w.g, w.unusual)
	}
	e.ex(`INSERT INTO quarantines (id, farm_id, livestock_id, status, source, quarantine_pen_id, quarantine_block_id, origin_pen_id, start_date, end_date, complaint, officer_name)
		VALUES ($1,$2,$3,'cleared','health_record',$4,$5,$6,$7,$8,'Diare','Agus LP')`, lpID(460), f, lpL2, lpP2, lpB2, lpP1, e.d(6), e.d(4))
	e.ex(`INSERT INTO health_records (id, farm_id, livestock_id, date, treatment_type_id, complaint, action, medicine_name, dose, officer_name, status_after, quarantine_id, is_recovered, recorded_by_name)
		VALUES ($1,$2,$3,$4,$5,'Diare','Suntik antibiotik','Amoxicillin','5 ml','Agus LP','quarantine',$6,true,'Agus LP')`, lpID(461), f, lpL2, e.d(6), lpTT, lpID(460))

	// --- tim ---
	e.ex(`INSERT INTO tasks (id, farm_id, number, title, source, task_date, status, is_on_time) VALUES ($1,$3,'TUGAS-LP-0001','Beri pakan','custom',$4,'completed',true), ($2,$3,'TUGAS-LP-0002','Bersihkan kandang','custom',$5,'not_started',NULL)`,
		lpID(470), lpID(471), f, e.d(5), e.d(3))
	e.ex(`INSERT INTO task_assignees (task_id, employee_id, role) VALUES ($1,$3,'primary'), ($2,$3,'primary')`, lpID(470), lpID(471), lpEmp)
	e.ex(`INSERT INTO payrolls (id, farm_id, employee_id, month, status, paid_date, payment_method) VALUES ($1,$2,$3,$4,'paid',$5,'transfer')`, lpID(480), f, lpEmp, e.d(2).Format("2006-01"), e.d(2))
	e.ex(`INSERT INTO payroll_lines (payroll_id, kind, amount) VALUES ($1,'base_salary',2000000), ($1,'incentive',300000), ($1,'deduction',100000)`, lpID(480))
	e.ex(`INSERT INTO handovers (id, farm_id, number, date, handover_time, from_shift_id, to_shift_id, pen_id, block_id, system_count, physical_count, difference, feed_status, water_status, giver_id, receiver_id, variance_number)
		VALUES ($1,$2,'SERAH-TERIMA-LP-0001',$3,'08:00',$4,$5,$6,$7,10,9,-1,'low','sufficient',$8,$9,'SELISIH-LP-0002')`, lpID(481), f, e.d(4), lpS1, lpS2, lpP1, lpB1, lpUserABK, lpUserManager)

	// --- stok & pakan ---
	e.ex(`INSERT INTO stock_categories (id, farm_id, name, kind) VALUES ($1,$3,'Pakan LP','feed'), ($2,$3,'Obat LP','medicine')`, lpID(500), lpID(501), f)
	e.ex(`INSERT INTO stock_items (id, farm_id, code, name, category_id, unit) VALUES ($1,$3,'PKN-LP1','Konsentrat LP',$4,'kg'), ($2,$3,'OBT-LP1','Amoxicillin LP',$5,'ml')`, lpID(502), lpID(503), f, lpID(500), lpID(501))
	e.ex(`INSERT INTO stock_movements (id, farm_id, item_id, type, source_type, source_id, date, qty, unit_price, value_amount, supplier_id, invoice_no)
		VALUES ($1,$2,$3,'purchase','purchase',$4,$5,100,10000,1000000,$6,'INV-SUP-LP1')`, lpID(510), f, lpID(502), lpID(520), e.d(9), lpSup)
	e.ex(`INSERT INTO stock_movements (id, farm_id, item_id, type, source_type, source_id, date, qty, value_amount, pen_id)
		VALUES ($1,$2,$3,'usage','feeding',$4,$5,-20,200000,$6), ($7,$2,$3,'usage','feeding',$8,$9,-10,100000,$10)`, lpID(511), f, lpID(502), lpID(530), e.d(5), lpP1, lpID(512), lpID(531), e.d(3), lpP2)
	e.ex(`INSERT INTO stock_purchases (id, farm_id, delivery_date, invoice_no, supplier_id, pen_id, payment_status, pic_id, total_amount)
		VALUES ($1,$2,$3,'INV-SUP-LP1',$4,$5,'unpaid',$6,1500000)`, lpID(520), f, e.d(9), lpSup, lpP1, lpUserABK)
	e.ex(`INSERT INTO stock_purchase_items (id, purchase_id, farm_id, item_id, position, qty, input_unit, unit_price, line_amount, movement_id)
		VALUES ($1,$2,$3,$4,1,100,'base',10000,1000000,$5), ($6,$2,$3,$7,2,10,'base',50000,500000,NULL)`, lpID(521), lpID(520), f, lpID(502), lpID(510), lpID(522), lpID(503))
	e.ex(`INSERT INTO feedings (id, farm_id, number, date, time_slot, pen_id, block_id, officer_id, purpose) VALUES
		($1,$3,'PAKAN-LP-0001',$4,'morning',$5,$6,$7,'Pakan harian'), ($2,$3,'PAKAN-LP-0002',$8,'evening',$9,NULL,$7,'Pakan harian')`, lpID(530), lpID(531), f, e.d(5), lpP1, lpB1, lpUserABK, e.d(3), lpP2)
	e.ex(`INSERT INTO feeding_items (id, feeding_id, farm_id, item_id, position, qty, avg_price, value_amount, movement_id) VALUES
		($1,$2,$3,$4,1,20,10000,200000,$5), ($6,$7,$3,$4,1,10,10000,100000,$8)`, lpID(532), lpID(530), f, lpID(502), lpID(511), lpID(533), lpID(531), lpID(512))

	// --- pemotongan & gudang ---
	e.ex(`INSERT INTO slaughter_batches (id, farm_id, number, status, slaughter_date, reason, created_by, service_fee_total_amount) VALUES ($1,$2,'POTONG-LP-0001','completed',$3,'sale',$4,500000)`, lpID(540), f, e.d(5), lpUserManager)
	e.ex(`INSERT INTO slaughter_batch_items (id, farm_id, batch_id, livestock_id, eartag, status, live_weight_g, carcass_weight_g, active) VALUES ($1,$2,$3,$4,'LP-005','slaughtered',35000,18000,false)`, lpID(541), f, lpID(540), lpL5)
	e.ex(`INSERT INTO warehouses (id, farm_id, code, name, type) VALUES ($1,$2,'CHL-LP','Chiller LP','chiller')`, lpID(542), f)
	e.ex(`INSERT INTO storage_locations (id, farm_id, warehouse_id, code, zone_name, capacity_weight_g) VALUES ($1,$2,$3,'R1-LP','Rak LP',100000)`, lpID(543), f, lpID(542))
	e.ex(`INSERT INTO carcasses (id, farm_id, number, status, slaughter_batch_id, slaughter_item_id, livestock_id, eartag, slaughter_date, live_weight_g, carcass_weight_g, location_id)
		VALUES ($1,$2,'KARKAS-LP-0001','stored',$3,$4,$5,'LP-005',$6,35000,18000,$7)`, lpID(544), f, lpID(540), lpID(541), lpL5, e.d(5), lpID(543))
	e.ex(`INSERT INTO product_types (id, farm_id, code, name, category_name, unit, shelf_life_days) VALUES ($1,$2,'PRD-LP1','Karkas Domba LP','Karkas','ekor',14)`, lpID(545), f)
	e.ex(`INSERT INTO product_stocks (id, farm_id, number, product_type_id, qty, weight_g, initial_weight_g, location_id, received_on, expires_on, cost_per_kg_price) VALUES
		($1,$3,'90001',$4,1,18000,18000,$5,$6,$7,80000), ($2,$3,'90002',$4,1,5000,5000,$5,$6,$8,80000)`, lpID(546), lpID(547), f, lpID(545), lpID(543), e.d(5), e.today.AddDate(0, 0, 3), e.d(1))
	e.ex(`INSERT INTO product_movements (id, farm_id, product_stock_id, type, occurred_at, qty_delta, weight_delta_g, balance_qty, balance_weight_g, to_location_id, actor_name)
		VALUES ($1,$2,$3,'receipt',$4,1,18000,1,18000,$5,'Agus LP')`, lpID(548), f, lpID(546), e.d(5).Add(10*time.Hour), lpID(543))

	// --- penjualan ---
	e.ex(`INSERT INTO sales_services (id, farm_id, kind, name, unit, default_price) VALUES ($1,$2,'aqiqah','Jasa Aqiqah LP','paket',800000)`, lpID(550), f)
	e.ex(`INSERT INTO sales_orders (id, farm_id, number, status, customer_id, order_date, sale_type, sales_batch_number, subtotal_amount, total_amount, total_qty, total_weight_g)
		VALUES ($1,$3,'SO-LP-0001','completed',$4,$5,'mixed','BATCH-LP-1',5020000,5020000,3,38000), ($2,$3,'SO-LP-0002','draft',$4,$5,'mixed',NULL,0,0,0,0)`, lpID(551), lpID(552), f, lpCust, e.d(8))
	e.ex(`INSERT INTO sales_order_items (id, farm_id, sales_order_id, seq, item_type, title, livestock_id, eartag, qty, unit, weight_g, price_unit, unit_price, price_source, subtotal_amount)
		VALUES ($1,$2,$3,1,'livestock','Domba LP-003',$4,'LP-003',1,'ekor',38000,'kg',90000,'default',3420000)`, lpID(553), f, lpID(551), lpL3)
	e.ex(`INSERT INTO sales_order_items (id, farm_id, sales_order_id, seq, item_type, title, service_id, qty, unit, price_unit, unit_price, price_source, subtotal_amount)
		VALUES ($1,$2,$3,2,'service','Jasa Aqiqah',$4,2,'paket','paket',800000,'default',1600000)`, lpID(555), f, lpID(551), lpID(550))
	e.ex(`INSERT INTO invoices (id, farm_id, number, status, customer_id, sales_order_id, invoice_date, due_date, customer_po, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type)
		VALUES ($1,$2,'INV-LP-0001','partially_paid',$3,$4,$5,$6,'PO-1',5020000,5020000,1000000,'x','mixed')`, lpInv1, f, lpCust, lpID(551), e.d(7), e.d(2))
	e.ex(`INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type)
		VALUES ($1,$3,'INV-LP-0002','paid',$4,$5,$6,2000000,2000000,2000000,'x','mixed'), ($2,$3,'INV-LP-0003','cancelled',$4,$7,$6,700000,700000,0,'x','mixed')`, lpInv2, lpInv3, f, lpCust, e.d(6), e.today.AddDate(0, 0, 14), e.d(5))
	e.ex(`INSERT INTO invoice_items (id, farm_id, invoice_id, seq, sales_order_item_id, item_type, title, eartag, livestock_id, qty, unit, weight_g, price_unit, unit_price, subtotal_amount) VALUES
		($1,$4,$5,1,$6,'livestock','Domba LP-003','LP-003',$7,1,'ekor',38000,'kg',90000,3420000),
		($2,$4,$5,2,$8,'service','Jasa Aqiqah',NULL,NULL,2,'paket',NULL,'paket',800000,1600000),
		($3,$4,$9,1,NULL,'custom','Paket LP',NULL,NULL,1,'paket',NULL,'paket',2000000,2000000)`, lpID(560), lpID(561), lpID(562), f, lpInv1, lpID(553), lpL3, lpID(555), lpInv2)
	e.ex(`INSERT INTO payments (id, farm_id, number, status, invoice_id, customer_id, payment_date, method, amount, outcome, void_reason, voided_at) VALUES
		($1,$4,'BAYAR-LP-0001','posted',$5,$6,$7,'transfer',1000000,'partial',NULL,NULL),
		($2,$4,'BAYAR-LP-0002','void',$5,$6,$7,'cash',500000,'partial','salah input',now()),
		($3,$4,'BAYAR-LP-0003','posted',$8,$6,$7,'qris',2000000,'full',NULL,NULL)`, lpID(570), lpID(571), lpID(572), f, lpInv1, lpCust, e.d(5), lpInv2)
	e.ex(`INSERT INTO delivery_notes (id, farm_id, number, type, invoice_id, customer_id, date, destination) VALUES ($1,$2,'SJ-LP-0001','live_animal',$3,$4,$5,'Solo')`, lpID(580), f, lpInv1, lpCust, e.d(6))
	e.ex(`INSERT INTO delivery_note_items (id, farm_id, delivery_note_id, seq, source_type, title, qty, unit, weight_g) VALUES ($1,$2,$3,1,'livestock','Domba',2,'ekor',70000)`, lpID(581), f, lpID(580))
	e.ex(`INSERT INTO shipments (id, farm_id, delivery_note_id, number, status, departed_at, received_at, received_qty, received_weight_g, qty_diff, weight_diff_g, has_variance, variance_number)
		VALUES ($1,$2,$3,'KIRIM-LP-0001','received',$4,$5,1,68000,-1,-2000,true,'SELISIH-LP-0001')`, lpID(582), f, lpID(580), e.d(6).Add(8*time.Hour), e.d(6).Add(12*time.Hour))

	// --- keuangan ---
	e.ex(`INSERT INTO revenues (id, farm_id, number, date, status, source, source_ref, party_name, category_name, total_amount, invoice_id, invoice_number) VALUES
		($1,$2,'REV-LP-0001',$3,'posted','invoice','invoice-lp1','Customer LP','Penjualan domba',3420000,$4,'INV-LP-0001')`, lpID(590), f, e.d(7), lpInv1)
	e.ex(`INSERT INTO revenues (id, farm_id, number, date, status, source, party_name, category_name, total_amount) VALUES
		($1,$3,'REV-LP-0002',$4,'posted','manual','Lain','Lain-lain',1000000), ($2,$3,'REV-LP-0003',$4,'void','manual','Lain','Lain-lain',777000)`, lpID(591), lpID(592), f, e.d(3))
	e.ex(`INSERT INTO expenses (id, farm_id, number, date, status, source, category_id, amount, description, pen_id, partner_id) VALUES
		($1,$4,'BIAYA-LP-0001',$5,'posted','manual',$6,800000,'Listrik',$7,NULL),
		($2,$4,'BIAYA-LP-0002',$8,'posted','manual',$9,200000,'Transport mitra',NULL,$10),
		($3,$4,'BIAYA-LP-0003',$8,'void','manual',$6,99000,'Salah',NULL,NULL)`, lpID(593), lpID(594), lpID(595), f, e.d(8), DevCategoryOperational, lpP1, e.d(4), DevCategoryTransport, lpPart)
	e.ex(`INSERT INTO partner_ledger_entries (id, farm_id, partner_id, date, description, direction, amount, balance_after_amount) VALUES
		($1,$3,$4,$5,'Biaya perawatan','increase',500000,500000), ($2,$3,$4,$5,'Pembayaran','decrease',200000,300000)`, lpID(596), lpID(597), f, lpPart, e.d(4))
	e.ex(`INSERT INTO audit_log (id, farm_id, user_id, action, entity_type, changes) VALUES ($1,$2,$3,'expense.create','expense','{"_reason":"Koreksi","_label":"BIAYA-LP-0001"}')`, lpID(598), f, lpUserManager)

	// --- farm lain (uji lingkup) ---
	e.ex(`INSERT INTO farms (id, name, short_name) VALUES ($1,'Farm Lain','Lain')`, lpOtherFarm)
	e.ex(`INSERT INTO customers (id, farm_id, name) VALUES ($1,$2,'Customer Farm Lain')`, lpOtherCust, lpOtherFarm)
	e.ex(`INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type)
		VALUES ($1,$2,'INV-LAIN-9999','unpaid',$3,$4,$4,99999999,99999999,0,'x','mixed')`, lpID(92), lpOtherFarm, lpOtherCust, e.d(1))
	e.ex(`INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1,$2,'Kategori Lain','other')`, lpID(94), lpOtherFarm)
	e.ex(`INSERT INTO expenses (id, farm_id, number, date, status, source, category_id, amount) VALUES ($1,$2,'BIAYA-LAIN-9999',$3,'posted','manual',$4,88888888)`,
		lpID(93), lpOtherFarm, e.d(1), lpID(94))
}
