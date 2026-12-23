package dokumen

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/salesfee"
)

// docSpec mendefinisikan satu jenis dokumen (docs/endpoints/01-inti-umum.md §3.11).
type docSpec struct {
	perm string
	// load membaca data tersimpan (SELURUH query berlingkup farm_id) dan menyusun model cetak.
	// 404 bila tak ada; 409 state_conflict bila status belum boleh dicetak.
	load func(ctx context.Context, q db.Querier, farmID, docID string, now time.Time) (*docModel, error)
}

// docSpecs: kunci = nilai path `type` (§3.11).
var docSpecs = map[string]docSpec{
	"invoice":       {perm: "invoice.view", load: loadInvoice},
	"weighing-note": {perm: "sales.view", load: loadWeighNote},
	"receipt":       {perm: "payment.view", load: loadReceipt},
	"delivery-note": {perm: "sales.view", load: loadDeliveryNote},
	"payroll-slip":  {perm: "payroll.view", load: loadPayrollSlip},
}

var errNotReady = apperr.StateConflict("Dokumen belum tersedia untuk status ini.")

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func i64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// notFoundOr memetakan "tidak ada baris" → 404, galat lain → 500.
func notFoundOr(err error) error {
	if db.IsNoRows(err) {
		return apperr.NotFound()
	}
	return apperr.Internal(err)
}

func priceUnitLabel(u string) string {
	switch u {
	case "per_kg":
		return "/kg"
	case "per_head":
		return "/ekor"
	case "package":
		return "/paket"
	}
	if u == "" {
		return ""
	}
	return "/" + u
}

// --- invoice -----------------------------------------------------------------------------------

func loadInvoice(ctx context.Context, q db.Querier, farmID, docID string, now time.Time) (*docModel, error) {
	var (
		number, status, words, saleType        string
		invDate, dueDate                       time.Time
		termDays                               int
		po, shipAddr, cancelReason             *string
		soNumber, noteNumber                   *string
		subtotal, extra, total, paid, overpaid int64
		cName                                  string
		cCompany, cAddr, cPhone                *string
	)
	err := q.QueryRow(ctx, `SELECT i.number, i.status, i.amount_in_words, i.sale_type, i.invoice_date, i.due_date, i.term_days,
			i.customer_po, i.ship_address, i.cancel_reason, i.subtotal_amount, i.extra_cost_amount, i.total_amount,
			i.paid_amount, i.overpaid_amount, c.name, c.company, c.address, c.phone, so.number, w.number
		FROM invoices i JOIN customers c ON c.id = i.customer_id AND c.farm_id = i.farm_id
		LEFT JOIN sales_orders so ON so.id = i.sales_order_id AND so.farm_id = i.farm_id
		LEFT JOIN weigh_notes w ON w.id = i.weigh_note_id AND w.farm_id = i.farm_id
		WHERE i.farm_id = $1 AND i.id = $2`, farmID, docID).
		Scan(&number, &status, &words, &saleType, &invDate, &dueDate, &termDays, &po, &shipAddr, &cancelReason, &subtotal, &extra, &total,
			&paid, &overpaid, &cName, &cCompany, &cAddr, &cPhone, &soNumber, &noteNumber)
	if err != nil {
		return nil, notFoundOr(err)
	}
	kop := loadLetterhead(ctx, q, farmID)
	m := &docModel{kop: kop, title: "INVOICE", number: number, fileName: "Invoice-" + number + ".pdf",
		headRight: []kv{{"No.", number}, {"Tanggal", fmtDate(invDate)}}, signPlace: true, signDate: invDate}
	switch {
	case status == "cancelled":
		m.badge = "DIBATALKAN"
	case status == "paid":
		m.badge = "LUNAS"
	case status == "partially_paid":
		m.badge = "DIBAYAR SEBAGIAN"
	case dueDate.Before(now.In(jakarta).Truncate(24 * time.Hour)):
		m.badge = "JATUH TEMPO"
	default:
		m.badge = "BELUM DIBAYAR"
	}
	m.subtitle = "Invoice Penjualan"
	m.strong = map[string]bool{"Jenis penjualan": true, "Termin pembayaran": true, "Jatuh tempo": true}
	kepada := cName
	if str(cCompany) != "" && str(cCompany) != cName {
		kepada += "\n(" + str(cCompany) + ")"
	}
	m.party = []kv{{"Kepada", kepada}}
	if str(cAddr) != "" {
		m.party = append(m.party, kv{"Alamat", str(cAddr)})
	}
	if str(cPhone) != "" {
		m.party = append(m.party, kv{"Telepon", str(cPhone)})
	}
	if str(shipAddr) != "" {
		m.party = append(m.party, kv{"Kirim ke", str(shipAddr)})
	}
	if termDays > 0 {
		m.party = append(m.party, kv{"Termin pembayaran", fmt.Sprintf("Tempo %d hari\n(jatuh tempo %s)", termDays, fmtDate(dueDate))})
	} else {
		m.party = append(m.party, kv{"Jatuh tempo", fmtDate(dueDate)})
	}
	if l, ok := saleTypeLabel[saleType]; ok {
		m.meta = append(m.meta, kv{"Jenis penjualan", l})
	}
	if str(po) != "" {
		m.meta = append(m.meta, kv{"No. PO", str(po)})
	}
	if str(soNumber) != "" {
		m.meta = append(m.meta, kv{"No. SO", str(soNumber)})
	}
	if str(noteNumber) != "" {
		m.meta = append(m.meta, kv{"No. Nota", str(noteNumber)})
	}
	m.cols = []col{{"No", 26, false}, {"Deskripsi", 185, false}, {"Bobot (kg)", 62, true}, {"Qty", 58, true}, {"Harga", 85, true}, {"Jumlah", 89.28, true}}
	rows, err := q.Query(ctx, `SELECT title, subtitle, trim_scale(qty)::text, unit, weight_g, price_unit, unit_price, subtotal_amount
		FROM invoice_items WHERE farm_id = $1 AND invoice_id = $2 ORDER BY seq`, farmID, docID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	type item struct {
		desc, bobot, qty, unit, pu string
		price, subtotal            int64
	}
	var items []item
	var sumG int64
	var sumQty int
	qtySummable, weightAll := true, true
	for rows.Next() {
		var it item
		var title string
		var sub *string
		var wg *int64
		if err := rows.Scan(&title, &sub, &it.qty, &it.unit, &wg, &it.pu, &it.price, &it.subtotal); err != nil {
			return nil, apperr.Internal(err)
		}
		it.desc = title
		if s := str(sub); s != "" {
			it.desc += "\n" + s
		}
		if wg != nil && *wg > 0 {
			it.bobot = strings.TrimSuffix(fmtKg(*wg), " kg")
			sumG += *wg
		} else {
			weightAll = false
		}
		if q, err := strconv.Atoi(it.qty); err == nil {
			sumQty += q
		} else {
			qtySummable = false
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	// Satuan yang sama di semua baris dipindah ke judul kolom: "Qty (ekor)", "Harga / kg".
	sameUnit, samePU := len(items) > 0, len(items) > 0
	for _, it := range items {
		sameUnit = sameUnit && it.unit == items[0].unit && it.unit != ""
		samePU = samePU && it.pu == items[0].pu && it.pu != ""
	}
	if sameUnit {
		m.cols[3].title = "Qty (" + items[0].unit + ")"
	}
	if samePU {
		m.cols[4].title = "Harga " + strings.Replace(priceUnitLabel(items[0].pu), "/", "/ ", 1)
	}
	for i, it := range items {
		qty := fmtQty(it.qty)
		if !sameUnit {
			qty += " " + it.unit
		}
		price := fmtRupiah(it.price)
		if !samePU {
			price += priceUnitLabel(it.pu)
		}
		m.rows = append(m.rows, []string{fmt.Sprint(i + 1), it.desc, it.bobot, qty, price, fmtRupiah(it.subtotal)})
	}
	// Baris total tabel: jumlah bobot/qty baris yang tercetak; nilai rupiah dari kolom tersimpan subtotal_amount.
	foot := []string{"", "Total", "", "", "", fmtRupiah(subtotal)}
	if weightAll && sumG > 0 {
		foot[2] = strings.TrimSuffix(fmtKg(sumG), " kg")
	}
	if qtySummable && sameUnit {
		foot[3] = fmt.Sprint(sumQty)
	}
	m.foot = foot
	m.totals = []kv{{"Subtotal", fmtRupiah(subtotal)}}
	frows, err := q.Query(ctx, `SELECT kind, amount, coalesce(note, '') FROM invoice_fees WHERE farm_id = $1 AND invoice_id = $2`, farmID, docID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer frows.Close()
	type fee struct {
		kind, note string
		amt        int64
	}
	var fees []fee
	for frows.Next() {
		var f fee
		if err := frows.Scan(&f.kind, &f.amt, &f.note); err != nil {
			return nil, apperr.Internal(err)
		}
		fees = append(fees, f)
	}
	if err := frows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	// Nama, keterangan, dan urutan biaya sama dengan layar (05 §3 extra_cost_kind).
	slices.SortStableFunc(fees, func(a, b fee) int { return salesfee.Rank(a.kind) - salesfee.Rank(b.kind) })
	for _, f := range fees {
		m.totals = append(m.totals, kv{salesfee.LabelNote(f.kind, f.note), fmtRupiah(f.amt)})
	}
	m.totals = append(m.totals, kv{"Grand Total", fmtRupiah(total)})
	m.words = words
	if paid > 0 {
		m.notes = append(m.notes, "Sudah dibayar: "+fmtRupiah(paid)+" · Sisa tagihan: "+fmtRupiah(max(total-paid, 0)))
	}
	if overpaid > 0 {
		m.notes = append(m.notes, "Kelebihan bayar: "+fmtRupiah(overpaid))
	}
	if status == "cancelled" && str(cancelReason) != "" {
		m.notes = append(m.notes, "Dibatalkan: "+str(cancelReason))
	}
	if kop.bankAccount != "" || kop.bankHolder != "" || kop.bankName != "" || kop.paymentInfo != "" {
		m.pay = &payInfo{holder: kop.bankHolder, account: kop.bankAccount, bank: kop.bankName, freeText: kop.paymentInfo,
			note: "Mohon cantumkan nomor invoice " + number + " pada berita transfer."}
	}
	m.closing = kop.invoiceFooter
	return m, nil
}

// saleTypeLabel: label jenis penjualan (sama dengan web, lib/penjualan SALE_TYPE).
var saleTypeLabel = map[string]string{
	"live_animal": "Hewan Hidup", "meat_cut": "Daging Potong", "carcass": "Karkas",
	"aqiqah_service": "Jasa Potong Aqiqah", "fertilizer": "Pupuk Kandang (Kohe)", "mixed": "Campuran",
}

// --- nota timbang ------------------------------------------------------------------------------

func loadWeighNote(ctx context.Context, q db.Querier, farmID, docID string, _ time.Time) (*docModel, error) {
	var (
		number, status, cName string
		date                  time.Time
		heads                 int
		totalG                *int64
		po, checker, note     *string
	)
	err := q.QueryRow(ctx, `SELECT w.number, w.status, w.date, w.head_count, w.total_weight_g, w.customer_po, w.checker_name, w.note, c.name
		FROM weigh_notes w JOIN customers c ON c.id = w.customer_id AND c.farm_id = w.farm_id
		WHERE w.farm_id = $1 AND w.id = $2`, farmID, docID).Scan(&number, &status, &date, &heads, &totalG, &po, &checker, &note, &cName)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if status == "draft" {
		return nil, errNotReady
	}
	m := &docModel{kop: loadLetterhead(ctx, q, farmID), title: "NOTA TIMBANG", number: number, fileName: "Nota-Timbang-" + number + ".pdf",
		headRight: []kv{{"No.", number}, {"Tanggal", fmtDate(date)}}}
	if status == "cancelled" {
		m.badge = "DIBATALKAN"
	}
	if str(po) != "" {
		m.meta = append(m.meta, kv{"No. PO", str(po)})
	}
	if str(checker) != "" {
		m.meta = append(m.meta, kv{"Pemeriksa", str(checker)})
	}
	m.party = []kv{{"Customer", cName}}
	m.cols = []col{{"No", 34, false}, {"Eartag", 190, false}, {"Kategori", 171, false}, {"Bobot", 110.28, true}}
	rows, err := q.Query(ctx, `SELECT eartag, category_name, weight_g FROM weigh_note_items WHERE farm_id = $1 AND weigh_note_id = $2 ORDER BY seq`, farmID, docID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var eartag string
		var cat *string
		var wg int64
		if err := rows.Scan(&eartag, &cat, &wg); err != nil {
			return nil, apperr.Internal(err)
		}
		n++
		m.rows = append(m.rows, []string{fmt.Sprint(n), eartag, str(cat), fmtKg(wg)})
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	m.foot = []string{"", "Total", fmt.Sprintf("%d ekor", heads), ""}
	if totalG != nil {
		m.foot[3] = fmtKg(*totalG)
	}
	if str(note) != "" {
		m.notes = []string{"Catatan: " + str(note)}
	}
	m.signers = []signer{{label: "Pemeriksa", name: str(checker)}, {label: "Customer", name: cName}}
	return m, nil
}

// --- kwitansi ----------------------------------------------------------------------------------

func loadReceipt(ctx context.Context, q db.Querier, farmID, docID string, _ time.Time) (*docModel, error) {
	var (
		number, payer, purpose, invNumber, invStatus, words string
		payNumber, payStatus, payOutcome                    string
		date                                                time.Time
		amount, paid                                        int64
		isVoid                                              bool
	)
	// Kwitansi per pembayaran (05 §3): terbilang = nominal kwitansi (disimpan saat terbit), status dari pembayaran penerbit.
	// Kwitansi lama (tanpa payment_id): terbilang & status turunan invoice seperti dulu.
	err := q.QueryRow(ctx, `SELECT r.number, r.payer_name, r.purpose, r.date, r.amount, r.is_void, i.number, i.status,
			coalesce(r.amount_in_words, i.amount_in_words), i.paid_amount, coalesce(rp.number, ''), coalesce(rp.status, ''), coalesce(rp.outcome, '')
		FROM receipts r JOIN invoices i ON i.id = r.invoice_id AND i.farm_id = r.farm_id
		LEFT JOIN payments rp ON rp.id = r.payment_id AND rp.farm_id = r.farm_id
		WHERE r.farm_id = $1 AND r.id = $2`, farmID, docID).Scan(&number, &payer, &purpose, &date, &amount, &isVoid, &invNumber, &invStatus, &words, &paid,
		&payNumber, &payStatus, &payOutcome)
	if err != nil {
		return nil, notFoundOr(err)
	}
	kop := loadLetterhead(ctx, q, farmID)
	m := &docModel{kop: kop, title: "KWITANSI", number: number, fileName: "Kwitansi-" + number + ".pdf",
		headRight: []kv{{"No.", number}, {"Tanggal", fmtDate(date)}}}
	switch {
	case isVoid || invStatus == "cancelled" || payStatus == "void":
		m.badge = "DIBATALKAN"
	case payNumber != "" && payOutcome == "partial":
		m.badge = "PEMBAYARAN SEBAGIAN"
	case payNumber != "":
		m.badge = "LUNAS"
	case invStatus == "paid":
		m.badge = "LUNAS"
	case paid > 0:
		m.badge = "UANG MUKA"
	default:
		m.badge = "BELUM DIBAYAR"
	}
	m.meta = []kv{{"Invoice", invNumber}}
	if payNumber != "" {
		m.meta = append(m.meta, kv{"Pembayaran", payNumber})
	}
	m.party = []kv{{"Diterima dari", payer}, {"Untuk pembayaran", purpose}}
	m.big = fmtRupiah(amount)
	m.words = words
	if kop.receiptNote != "" {
		m.notes = []string{kop.receiptNote}
	}
	m.signers = []signer{{label: "Penerima", name: kop.receiverName, title: kop.receiverTitle}}
	return m, nil
}

// --- surat jalan -------------------------------------------------------------------------------

func loadDeliveryNote(ctx context.Context, q db.Querier, farmID, docID string, _ time.Time) (*docModel, error) {
	var (
		number, status, typ, dest, cName                     string
		date                                                 time.Time
		city, purpose, origin, destUnit, vehicle, plate, drv *string
		note, voidReason, invNumber                          *string
	)
	err := q.QueryRow(ctx, `SELECT d.number, d.status, d.type, d.destination, d.destination_city, d.purpose, d.origin_unit, d.destination_unit,
			d.vehicle, d.plate_number, d.driver_name, d.note, d.void_reason, d.date, c.name, i.number
		FROM delivery_notes d
		JOIN customers c ON c.id = d.customer_id AND c.farm_id = d.farm_id
		LEFT JOIN invoices i ON i.id = d.invoice_id AND i.farm_id = d.farm_id
		WHERE d.farm_id = $1 AND d.id = $2`, farmID, docID).
		Scan(&number, &status, &typ, &dest, &city, &purpose, &origin, &destUnit, &vehicle, &plate, &drv, &note, &voidReason, &date, &cName, &invNumber)
	if err != nil {
		return nil, notFoundOr(err)
	}
	m := &docModel{kop: loadLetterhead(ctx, q, farmID), title: "SURAT JALAN", number: number, fileName: "Surat-Jalan-" + number + ".pdf",
		headRight: []kv{{"No.", number}, {"Tanggal", fmtDate(date)}}}
	if status == "void" {
		m.badge = "DIBATALKAN"
	}
	jenis := "Ternak hidup"
	if typ == "meat_product" {
		jenis = "Produk daging"
	}
	m.meta = []kv{{"Jenis", jenis}}
	if str(invNumber) != "" {
		m.meta = append(m.meta, kv{"Invoice", str(invNumber)})
	}
	if str(purpose) != "" {
		m.meta = append(m.meta, kv{"Keperluan", str(purpose)})
	}
	if v := joinNonEmpty(" · ", str(vehicle), str(plate)); v != "" {
		m.meta = append(m.meta, kv{"Kendaraan", v})
	}
	if str(drv) != "" {
		m.meta = append(m.meta, kv{"Pengemudi", str(drv)})
	}
	m.party = []kv{{"Penerima", cName}, {"Tujuan", joinNonEmpty(", ", dest, str(city))}}
	if str(origin) != "" {
		m.party = append(m.party, kv{"Unit asal", str(origin)})
	}
	if str(destUnit) != "" {
		m.party = append(m.party, kv{"Unit tujuan", str(destUnit)})
	}
	m.cols = []col{{"No", 30, false}, {"Barang", 265, false}, {"Jumlah", 100, true}, {"Berat", 110.28, true}}
	rows, err := q.Query(ctx, `SELECT title, subtitle, trim_scale(qty)::text, unit, weight_g, note
		FROM delivery_note_items WHERE farm_id = $1 AND delivery_note_id = $2 ORDER BY seq`, farmID, docID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	n := 0
	var totalG int64
	for rows.Next() {
		var title, qty, unit string
		var sub, inote *string
		var wg int64
		if err := rows.Scan(&title, &sub, &qty, &unit, &wg, &inote); err != nil {
			return nil, apperr.Internal(err)
		}
		n++
		totalG += wg
		desc := title
		if str(sub) != "" {
			desc += "\n" + str(sub)
		}
		if str(inote) != "" {
			desc += "\n" + str(inote)
		}
		w := ""
		if wg > 0 {
			w = fmtKg(wg)
		}
		m.rows = append(m.rows, []string{fmt.Sprint(n), desc, fmtQty(qty) + " " + unit, w})
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	if totalG > 0 {
		m.foot = []string{"", "Total", "", fmtKg(totalG)}
	}
	if str(note) != "" {
		m.notes = append(m.notes, "Catatan: "+str(note))
	}
	if status == "void" && str(voidReason) != "" {
		m.notes = append(m.notes, "Dibatalkan: "+str(voidReason))
	}
	m.signers = []signer{{label: "Pengirim"}, {label: "Pengemudi", name: str(drv)}, {label: "Penerima", name: cName}}
	return m, nil
}

// --- slip gaji ---------------------------------------------------------------------------------

func loadPayrollSlip(ctx context.Context, q db.Querier, farmID, docID string, _ time.Time) (*docModel, error) {
	var (
		month, status, empName  string
		paidDate                *time.Time
		method, approver, payer *string
		score                   *int
	)
	err := q.QueryRow(ctx, `SELECT p.month, p.status, p.paid_date, p.payment_method, p.approved_by_name, p.paid_by_name, p.performance_score, e.name
		FROM payrolls p JOIN employees e ON e.id = p.employee_id AND e.farm_id = p.farm_id
		WHERE p.farm_id = $1 AND p.id = $2`, farmID, docID).Scan(&month, &status, &paidDate, &method, &approver, &payer, &score, &empName)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if status != "paid" {
		return nil, errNotReady
	}
	m := &docModel{kop: loadLetterhead(ctx, q, farmID), title: "SLIP GAJI", number: fmtMonth(month),
		fileName: "Slip-Gaji-" + fileSafe(empName) + "-" + month + ".pdf", employeeName: empName, period: month,
		headRight: []kv{{"Periode", fmtMonth(month)}}}
	if paidDate != nil {
		m.meta = append(m.meta, kv{"Tanggal bayar", fmtDate(*paidDate)})
	}
	if method != nil {
		label := "Transfer"
		if *method == "cash" {
			label = "Tunai"
		}
		m.meta = append(m.meta, kv{"Metode", label})
	}
	m.party = []kv{{"Nama", empName}}
	if score != nil {
		m.party = append(m.party, kv{"Skor performa", fmt.Sprint(*score)})
	}
	m.cols = []col{{"Komponen", 345, false}, {"Jumlah", 160.28, true}}
	labels := map[string]string{"base_salary": "Gaji pokok", "incentive": "Insentif", "overtime": "Lembur", "performance_bonus": "Bonus performa", "deduction": "Potongan"}
	order := []string{"base_salary", "incentive", "overtime", "performance_bonus", "deduction"}
	rows, err := q.Query(ctx, `SELECT kind, amount FROM payroll_lines WHERE payroll_id = $1`, docID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	amounts := map[string]int64{}
	for rows.Next() {
		var k string
		var a int64
		if err := rows.Scan(&k, &a); err != nil {
			return nil, apperr.Internal(err)
		}
		amounts[k] = a
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	// Total = pokok + insentif + lembur + bonus − potongan (rumus yang sama dengan modul tim; tidak ada kolom total tersimpan).
	var total int64
	for _, k := range order {
		a, ok := amounts[k]
		if !ok {
			continue
		}
		if k == "deduction" {
			m.rows = append(m.rows, []string{labels[k], "- " + fmtRupiah(a)})
			total -= a
		} else {
			m.rows = append(m.rows, []string{labels[k], fmtRupiah(a)})
			total += a
		}
	}
	m.totals = []kv{{"Total diterima", fmtRupiah(total)}}
	m.signers = []signer{{label: "Pembayar", name: str(payer)}, {label: "Penerima", name: empName}}
	return m, nil
}

// --- service ------------------------------------------------------------------------------------

type renderedDoc struct {
	pdf          []byte
	pageCount    int
	fileName     string
	number       string
	employeeName string
	period       string
}

// render membuat PDF dokumen (tanpa pemeriksaan izin; izin diperiksa pemanggil).
func (s *Service) render(ctx context.Context, spec docSpec, farmID, docID string) (*renderedDoc, error) {
	if !id.Valid(docID) || !id.Valid(farmID) {
		return nil, apperr.NotFound()
	}
	m, err := spec.load(ctx, s.d.Q(ctx), farmID, docID, s.now())
	if err != nil {
		return nil, err
	}
	m.logo = s.logoFor(ctx, farmID, m.kop.logoUploadID)
	pdf, pages := renderModel(m)
	number := m.number
	if m.period != "" {
		number = "" // slip gaji: nomor null
	}
	return &renderedDoc{pdf: pdf, pageCount: pages, fileName: m.fileName, number: number, employeeName: m.employeeName, period: m.period}, nil
}
