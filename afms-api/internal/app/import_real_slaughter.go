package app

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/modules/penjualan"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// Impor produksi daging (pemotongan) + penjualan daging dari data-real/staging/slaughter.csv & meat-sales.csv
// (diekstrak oleh data-real/staging/tools/extract-slaughter.cjs).
//
// Keputusan pengguna (17 Des 2026):
//   - pemotongan dicatat lewat layanan Pemotongan yang sama dengan input manual (CreateBatch → RecordWeight →
//     CompleteBatch, tanpa jasa potong), satu batch per tanggal potong; ternak yang belum ada di aplikasi dibuat
//     dulu dari MASTER DATA;
//   - semua karkas dianggap sudah keluar cold storage → status karkas "processed", tanpa stok gudang;
//   - ternak yang di aplikasi sudah berstatus lain (terjual/mati/aktif) dilewati & dilaporkan;
//   - penjualan daging = invoice (baris daging per kg + biaya chiller/driver/e-toll), lunas sesuai tanggal bayar,
//     Pendapatan diposting; stok gudang tidak dikurangi.
//
// Satu transaksi; SAVEPOINT per batch/invoice; pratinjau = jalankan semua lalu rollback (angka sama dengan commit).
// Penanda: catatan batch "[XLS-POTONG <tanggal>]", catatan ternak "[XLS-POTONG-TERNAK]", customer_po invoice =
// nomor asli farm (IJ-…). Aman diulang.

// ImportRealSlaughterRow = satu baris slaughter.csv.
type ImportRealSlaughterRow struct {
	SrcNo, Date, EartagRaw, Eartag string
	LiveG, CarcassG                int64
	BlokAsal, OutCSDate, Notes     string
	EntryDate, Sex, BreedName      string
	Origin, SupplierName, Pen      string
	InitialWeightG                 int64
	InitialWeightSource            string
	Problems                       string
}

// ImportRealMeatSaleRow = satu baris meat-sales.csv.
type ImportRealMeatSaleRow struct {
	SrcNo, Date, Customer, Destination, InvoiceNo, PaidDate, Problems string
	WeightG, PricePerKg, TotalSale, Chiller, Etoll, Driver, TotalBill int64
}

// ImportRealSlaughterReport adalah hasil import-real-slaughter.
type ImportRealSlaughterReport struct {
	Committed bool

	SlaughterRows    int
	BatchesCreated   []string // "POTONG-… (tanggal, n ekor)"
	BatchesExisting  []string // tanggal yang sudah diimpor sebelumnya
	Slaughtered      int
	LivestockCreated int
	TotalLiveG       int64
	TotalCarcassG    int64
	Conflicts        []string // ternak sudah ada di aplikasi dengan status lain
	Skipped          []string

	MeatRows          int
	MeatInvoices      []string // "INV-… (IJ-…, tanggal, Rp …)"
	MeatExisting      int
	MeatTotal         int64
	MeatSkipped       []string
	CustomersCreated  []string
	BreedsCreated     []string
	SuppliersCreated  []string
	ExistingManualCnt int // batch potong yang sudah ada di aplikasi (bukan impor ini) — info kemungkinan dobel
}

var errSlaughterDryRun = errors.New("pratinjau import-real-slaughter: rollback")

func readCSVMap(path string, need []string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimPrefix(h, "\ufeff")] = i
	}
	for _, k := range need {
		if _, ok := col[k]; !ok {
			return nil, fmt.Errorf("kolom %q tidak ada di %s", k, path)
		}
	}
	var out []map[string]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		m := map[string]string{}
		for k, i := range col {
			if i < len(rec) {
				m[k] = strings.TrimSpace(rec[i])
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func kgStrToG(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return kgToG(f), nil
}

func rpStr(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return int64(f + 0.5), nil
}

// ParseImportRealSlaughterCSV membaca slaughter.csv.
func ParseImportRealSlaughterCSV(path string) ([]ImportRealSlaughterRow, error) {
	rows, err := readCSVMap(path, []string{"src_no", "slaughter_date", "eartag_raw", "eartag", "live_kg", "carcass_kg", "blok_asal",
		"entry_date", "sex", "breed_name", "origin", "supplier_name", "pen", "initial_weight_kg", "initial_weight_source", "problems"})
	if err != nil {
		return nil, err
	}
	out := make([]ImportRealSlaughterRow, 0, len(rows))
	for _, m := range rows {
		r := ImportRealSlaughterRow{SrcNo: m["src_no"], Date: m["slaughter_date"], EartagRaw: m["eartag_raw"], Eartag: m["eartag"],
			BlokAsal: m["blok_asal"], OutCSDate: m["out_cs_date"], Notes: m["notes"], EntryDate: m["entry_date"], Sex: m["sex"],
			BreedName: m["breed_name"], Origin: m["origin"], SupplierName: m["supplier_name"], Pen: m["pen"],
			InitialWeightSource: m["initial_weight_source"], Problems: m["problems"]}
		var e1, e2, e3 error
		r.LiveG, e1 = kgStrToG(m["live_kg"])
		r.CarcassG, e2 = kgStrToG(m["carcass_kg"])
		r.InitialWeightG, e3 = kgStrToG(m["initial_weight_kg"])
		if err := errors.Join(e1, e2, e3); err != nil {
			return nil, fmt.Errorf("slaughter.csv #%s: %w", r.SrcNo, err)
		}
		out = append(out, r)
	}
	return out, nil
}

// ParseImportRealMeatSalesCSV membaca meat-sales.csv.
func ParseImportRealMeatSalesCSV(path string) ([]ImportRealMeatSaleRow, error) {
	rows, err := readCSVMap(path, []string{"src_no", "sale_date", "weight_kg", "price_per_kg", "total_sale", "customer", "destination",
		"chiller_fee", "etoll_fee", "driver_overtime_fee", "total_bill", "invoice_no", "paid_date", "problems"})
	if err != nil {
		return nil, err
	}
	out := make([]ImportRealMeatSaleRow, 0, len(rows))
	for _, m := range rows {
		r := ImportRealMeatSaleRow{SrcNo: m["src_no"], Date: m["sale_date"], Customer: m["customer"], Destination: m["destination"],
			InvoiceNo: m["invoice_no"], PaidDate: m["paid_date"], Problems: m["problems"]}
		var errs []error
		p := func(dst *int64, k string, f func(string) (int64, error)) {
			v, err := f(m[k])
			*dst = v
			errs = append(errs, err)
		}
		p(&r.WeightG, "weight_kg", kgStrToG)
		p(&r.PricePerKg, "price_per_kg", rpStr)
		p(&r.TotalSale, "total_sale", rpStr)
		p(&r.Chiller, "chiller_fee", rpStr)
		p(&r.Etoll, "etoll_fee", rpStr)
		p(&r.Driver, "driver_overtime_fee", rpStr)
		p(&r.TotalBill, "total_bill", rpStr)
		if err := errors.Join(errs...); err != nil {
			return nil, fmt.Errorf("meat-sales.csv #%s: %w", r.SrcNo, err)
		}
		out = append(out, r)
	}
	return out, nil
}

var livestockStatusLabel = map[string]string{"active": "aktif", "dead": "mati", "sold_alive": "terjual hidup", "slaughtered": "dipotong", "exited": "keluar"}

// ImportRealSlaughter menulis pemotongan & penjualan daging historis.
func ImportRealSlaughter(ctx context.Context, d *db.DB, farmID, actorEmail string, rows []ImportRealSlaughterRow, meat []ImportRealMeatSaleRow, commit bool) (*ImportRealSlaughterReport, error) {
	rep := &ImportRealSlaughterReport{SlaughterRows: len(rows), MeatRows: len(meat)}
	svc := GudangService(d)
	if svc == nil {
		return nil, errors.New("layanan Pemotongan & Gudang belum terpasang")
	}
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		var actorID, actorName string
		if err := q.QueryRow(ctx, `SELECT u.id::text, u.display_name FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1 AND fm.is_active
			WHERE lower(u.email) = lower($2) AND u.is_active`, farmID, actorEmail).Scan(&actorID, &actorName); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("akun %q tidak ditemukan atau bukan anggota aktif farm ini", actorEmail)
			}
			return err
		}
		p := &auth.Principal{UserID: actorID, Name: actorName, FarmID: farmID, Permissions: rbac.NewSet("*")}
		ctx = auth.WithPrincipal(ctx, p)

		if err := q.QueryRow(ctx, `SELECT count(*) FROM slaughter_batches WHERE farm_id = $1 AND coalesce(note, '') NOT LIKE '[XLS-POTONG %'`,
			farmID).Scan(&rep.ExistingManualCnt); err != nil {
			return err
		}

		// ---------- Pemotongan ----------
		byDate := map[string][]ImportRealSlaughterRow{}
		var dates []string
		for _, r := range rows {
			if r.Problems != "" {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("Potong #%s %s (%s) — data Excel bermasalah: %s", r.SrcNo, r.EartagRaw, r.Date, r.Problems))
				continue
			}
			if _, ok := byDate[r.Date]; !ok {
				dates = append(dates, r.Date)
			}
			byDate[r.Date] = append(byDate[r.Date], r)
		}
		sort.Strings(dates)
		breeds, suppliers := map[string]string{}, map[string]string{}
		for _, date := range dates {
			marker := "[XLS-POTONG " + date + "]"
			var exists bool
			if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM slaughter_batches WHERE farm_id = $1 AND note LIKE $2 || '%')`,
				farmID, marker).Scan(&exists); err != nil {
				return err
			}
			if exists {
				rep.BatchesExisting = append(rep.BatchesExisting, date)
				continue
			}
			if _, err := q.Exec(ctx, `SAVEPOINT potong_batch`); err != nil {
				return err
			}
			res, err := importSlaughterDate(ctx, q, svc, p, farmID, date, marker, byDate[date], breeds, suppliers, rep)
			if err != nil {
				if _, rerr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT potong_batch`); rerr != nil {
					return rerr
				}
				// Master data yang dibuat di dalam savepoint ikut batal — kosongkan cache agar dicari/dibuat ulang.
				breeds, suppliers = map[string]string{}, map[string]string{}
				rep.BreedsCreated, rep.SuppliersCreated = nil, nil
				var ae *apperr.Error
				if !errors.As(err, &ae) || ae.Status >= 500 {
					return fmt.Errorf("potong %s: %w", date, err)
				}
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("Batch potong %s — ditolak: %s", date, describeAppErr(ae)))
				continue
			}
			if _, err := q.Exec(ctx, `RELEASE SAVEPOINT potong_batch`); err != nil {
				return err
			}
			if res != nil {
				rep.BatchesCreated = append(rep.BatchesCreated, fmt.Sprintf("%s (%s, %d ekor)", res.number, date, res.heads))
				rep.Slaughtered += res.heads
				rep.LivestockCreated += res.created
				rep.TotalLiveG += res.liveG
				rep.TotalCarcassG += res.carcG
			}
		}

		// ---------- Penjualan daging ----------
		customers := map[string]string{}
		rev := miscRevenue{d: d}
		for _, m := range meat {
			label := fmt.Sprintf("Penjualan daging %s (%s)", m.InvoiceNo, m.Date)
			if m.Problems != "" {
				rep.MeatSkipped = append(rep.MeatSkipped, label+" — data Excel bermasalah: "+m.Problems)
				continue
			}
			var exists bool
			if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM invoices WHERE farm_id = $1 AND customer_po = $2)`, farmID, m.InvoiceNo).Scan(&exists); err != nil {
				return err
			}
			if exists {
				rep.MeatExisting++
				continue
			}
			invDate, err := time.Parse("2006-01-02", m.Date)
			if err != nil {
				rep.MeatSkipped = append(rep.MeatSkipped, label+" — tanggal tidak valid")
				continue
			}
			custID, ok := customers[strings.ToLower(m.Customer)]
			if !ok {
				custID, err = getOrCreateByName(ctx, q, farmID, true, "customers", "name", m.Customer, "type", []any{"institution"}, &rep.CustomersCreated)
				if err != nil {
					return err
				}
				customers[strings.ToLower(m.Customer)] = custID
			}
			if _, err := q.Exec(ctx, `SAVEPOINT meat_invoice`); err != nil {
				return err
			}
			number, err := importMeatInvoice(ctx, q, rev, farmID, custID, invDate, m)
			if err != nil {
				if _, rerr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT meat_invoice`); rerr != nil {
					return rerr
				}
				var ae *apperr.Error
				if !errors.As(err, &ae) || ae.Status >= 500 {
					return fmt.Errorf("%s: %w", label, err)
				}
				rep.MeatSkipped = append(rep.MeatSkipped, label+" — ditolak: "+describeAppErr(ae))
				continue
			}
			if _, err := q.Exec(ctx, `RELEASE SAVEPOINT meat_invoice`); err != nil {
				return err
			}
			rep.MeatInvoices = append(rep.MeatInvoices, fmt.Sprintf("%s (%s, %s, Rp %d)", number, m.InvoiceNo, m.Date, m.TotalBill))
			rep.MeatTotal += m.TotalBill
		}

		if !commit {
			return errSlaughterDryRun
		}
		return nil
	})
	if errors.Is(err, errSlaughterDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}

type slaughterDateResult struct {
	number         string
	heads, created int
	liveG, carcG   int64
}

func importSlaughterDate(ctx context.Context, q db.Querier, svc *gudang.Service, p *auth.Principal, farmID, date, marker string,
	rows []ImportRealSlaughterRow, breeds, suppliers map[string]string, rep *ImportRealSlaughterReport) (*slaughterDateResult, error) {
	res := &slaughterDateResult{}
	type pick struct {
		lid string
		r   ImportRealSlaughterRow
	}
	var picks []pick
	for _, r := range rows {
		var lid, status string
		err := q.QueryRow(ctx, `SELECT id::text, status FROM livestock WHERE farm_id = $1 AND lower(eartag) = lower($2)`, farmID, r.Eartag).Scan(&lid, &status)
		if err == nil {
			rep.Conflicts = append(rep.Conflicts, fmt.Sprintf("Potong #%s %s (%s) — di aplikasi sudah tercatat %s", r.SrcNo, r.EartagRaw, date, livestockStatusLabel[status]))
			continue
		}
		if !db.IsNoRows(err) {
			return nil, err
		}
		lid, err = createSlaughterLivestock(ctx, q, farmID, r, breeds, suppliers, rep)
		if err != nil {
			return nil, err
		}
		if lid == "" {
			continue
		}
		res.created++
		picks = append(picks, pick{lid, r})
	}
	if len(picks) == 0 {
		return nil, nil
	}
	ids := make([]string, len(picks))
	for i, pk := range picks {
		ids[i] = pk.lid
	}
	b, err := svc.CreateBatch(ctx, p, gudang.CreateBatchInput{SlaughterDate: date, Reason: gudang.ReasonSale,
		Note: marker + " Produksi daging dari Excel (HEWAN KELUAR (PRODUKSI DAGING)).", LivestockIDs: ids})
	if err != nil {
		return nil, err
	}
	itemOf := map[string]string{}
	for _, it := range b.Items {
		itemOf[it.LivestockID] = it.ID
	}
	for _, pk := range picks {
		if _, err := svc.RecordWeight(ctx, p, b.ID, gudang.RecordInput{ItemID: itemOf[pk.lid], LiveG: pk.r.LiveG, CarcassG: pk.r.CarcassG}); err != nil {
			return nil, err
		}
		res.liveG += pk.r.LiveG
		res.carcG += pk.r.CarcassG
	}
	nb, err := svc.GetBatch(ctx, p, b.ID)
	if err != nil {
		return nil, err
	}
	v := nb.Version
	if _, err := svc.CompleteBatch(ctx, p, b.ID, gudang.CompleteInput{Note: "Data historis Excel; karkas sudah keluar cold storage.", Version: &v}); err != nil {
		return nil, err
	}
	if _, err := q.Exec(ctx, `UPDATE carcasses SET status = 'processed', updated_at = now() WHERE farm_id = $1 AND slaughter_batch_id = $2 AND status = 'fresh'`,
		farmID, b.ID); err != nil {
		return nil, err
	}
	res.number, res.heads = b.Number, len(picks)
	return res, nil
}

// createSlaughterLivestock membuat ternak (aktif, sebelum dipotong) dari MASTER DATA. "" = dilewati (dilaporkan).
func createSlaughterLivestock(ctx context.Context, q db.Querier, farmID string, r ImportRealSlaughterRow, breeds, suppliers map[string]string, rep *ImportRealSlaughterReport) (string, error) {
	skip := func(why string) (string, error) {
		rep.Skipped = append(rep.Skipped, fmt.Sprintf("Potong #%s %s (%s) — %s", r.SrcNo, r.EartagRaw, r.Date, why))
		return "", nil
	}
	var penID string
	if err := q.QueryRow(ctx, `SELECT id::text FROM pens WHERE farm_id = $1 AND lower(name) = lower($2)`, farmID, r.Pen).Scan(&penID); err != nil {
		if db.IsNoRows(err) {
			return skip("kandang " + orDash(r.Pen) + " tidak ada di aplikasi")
		}
		return "", err
	}
	var blockID *string
	if r.BlokAsal != "" {
		var bid string
		err := q.QueryRow(ctx, `SELECT id::text FROM blocks WHERE farm_id = $1 AND pen_id = $2 AND lower(name) = lower($3)`, farmID, penID, r.BlokAsal).Scan(&bid)
		if err == nil {
			blockID = &bid
		} else if !db.IsNoRows(err) {
			return "", err
		}
	}
	var breedID, supplierID *string
	if r.BreedName != "" {
		bid, ok := breeds[strings.ToLower(r.BreedName)]
		if !ok {
			var err error
			if bid, err = getOrCreateByName(ctx, q, farmID, true, "breeds", "name", r.BreedName, "", nil, &rep.BreedsCreated); err != nil {
				return "", err
			}
			breeds[strings.ToLower(r.BreedName)] = bid
		}
		breedID = &bid
	}
	if r.Origin == "purchase" && r.SupplierName != "" {
		sid, ok := suppliers[strings.ToLower(r.SupplierName)]
		if !ok {
			var err error
			if sid, err = getOrCreateByName(ctx, q, farmID, true, "suppliers", "name", r.SupplierName, "", nil, &rep.SuppliersCreated); err != nil {
				return "", err
			}
			suppliers[strings.ToLower(r.SupplierName)] = sid
		}
		supplierID = &sid
	}
	if r.InitialWeightG <= 0 {
		return skip("bobot awal tidak ada")
	}
	lid := id.New()
	notes := fmt.Sprintf("[XLS-POTONG-TERNAK] Dibuat dari MASTER DATA untuk riwayat pemotongan %s (eartag asli: %s).", r.Date, r.EartagRaw)
	if _, err := q.Exec(ctx, `INSERT INTO livestock
		(id, farm_id, eartag, sex, breed_id, status, condition, origin, supplier_id, entry_date, initial_weight_g,
		 last_weight_g, last_weighed_on, pen_id, block_id, notes, version)
		VALUES ($1,$2,$3,$4,$5,'active','healthy',$6,$7,$8,$9,$9,$8,$10,$11,$12,1)`,
		lid, farmID, r.Eartag, r.Sex, breedID, r.Origin, supplierID, r.EntryDate, r.InitialWeightG, penID, blockID, notes); err != nil {
		return "", err
	}
	if _, err := q.Exec(ctx, `INSERT INTO livestock_intakes
		(id, farm_id, livestock_id, entry_date, initial_weight_g, origin, supplier_id, source_name, placement_pen_id, placement_block_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8,''),$9,$10)`,
		id.New(), farmID, lid, r.EntryDate, r.InitialWeightG, r.Origin, supplierID, r.SupplierName, penID, blockID); err != nil {
		return "", err
	}
	if _, err := q.Exec(ctx, `INSERT INTO livestock_movements (id, farm_id, livestock_id, type, date, to_pen_id, to_block_id)
		VALUES ($1,$2,$3,'intake',$4,$5,$6)`, id.New(), farmID, lid, r.EntryDate, penID, blockID); err != nil {
		return "", err
	}
	if _, err := q.Exec(ctx, `INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_name, notes)
		VALUES ($1,$2,$3,$4,'initial',$5,$6,$7)`, id.New(), farmID, lid, r.EntryDate, r.InitialWeightG, importOfficerName, importWeighingNote); err != nil {
		return "", err
	}
	return lid, nil
}

func importMeatInvoice(ctx context.Context, q db.Querier, rev miscRevenue, farmID, custID string, invDate time.Time, m ImportRealMeatSaleRow) (string, error) {
	if err := miscPeriodClosed(ctx, q, farmID, invDate); err != nil {
		return "", err
	}
	number, err := docseq.Next(ctx, q, farmID, "INV", invDate)
	if err != nil {
		return "", err
	}
	invID := id.New()
	fees := m.Chiller + m.Etoll + m.Driver
	paid := m.PaidDate != ""
	if _, err := q.Exec(ctx, `INSERT INTO invoices
		(id, farm_id, number, status, customer_id, invoice_date, due_date, term_days, customer_po,
		 subtotal_amount, extra_cost_amount, total_amount, paid_amount, amount_in_words, ship_date, ship_address, sale_type, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$6,0,$7,$8,$9,$10,$11,$12,$6,NULLIF($13,''),'meat_cut',now())`,
		invID, farmID, number, invoiceStatus(paid), custID, invDate, m.InvoiceNo, m.TotalSale, fees, m.TotalBill,
		paidAmountOf(paid, m.TotalBill), penjualan.Terbilang(m.TotalBill), m.Destination); err != nil {
		return "", err
	}
	if _, err := q.Exec(ctx, `INSERT INTO invoice_items
		(id, farm_id, invoice_id, seq, item_type, title, subtitle, qty, unit, weight_g, price_unit, unit_price, subtotal_amount)
		VALUES ($1,$2,$3,1,'custom','Daging domba',$4,$5,'kg',$6,'per_kg',$7,$8)`,
		id.New(), farmID, invID, "Data historis Excel (PENJUALAN DAGING DOMBA); no. asli "+m.InvoiceNo,
		float64(m.WeightG)/1000, m.WeightG, m.PricePerKg, m.TotalSale); err != nil {
		return "", err
	}
	for _, f := range []struct {
		kind string
		amt  int64
	}{{"chiller", m.Chiller}, {"driver_overtime", m.Driver}, {"other", m.Etoll}} {
		if f.amt <= 0 {
			continue
		}
		note := ""
		if f.kind == "other" {
			note = "E-toll"
		}
		if _, err := q.Exec(ctx, `INSERT INTO invoice_fees (id, farm_id, invoice_id, kind, amount, note) VALUES ($1,$2,$3,$4,$5,NULLIF($6,''))`,
			id.New(), farmID, invID, f.kind, f.amt, note); err != nil {
			return "", err
		}
	}
	if paid {
		payDate, err := time.Parse("2006-01-02", m.PaidDate)
		if err != nil {
			payDate = invDate
		}
		kw, err := docseq.Next(ctx, q, farmID, "KW", payDate)
		if err != nil {
			return "", err
		}
		pay, err := docseq.Next(ctx, q, farmID, "BAYAR", payDate)
		if err != nil {
			return "", err
		}
		payID := id.New()
		if _, err := q.Exec(ctx, `INSERT INTO payments
			(id, farm_id, number, invoice_id, customer_id, payment_date, method, amount, outcome, note)
			VALUES ($1,$2,$3,$4,$5,$6,'other',$7,'full',$8)`,
			payID, farmID, pay, invID, custID, payDate, m.TotalBill,
			"Data historis Excel; metode bayar tidak tercatat di sumber."); err != nil {
			return "", err
		}
		// Kwitansi per pembayaran (05 §3): tertaut ke pembayaran, terbilang nominalnya.
		if _, err := q.Exec(ctx, `INSERT INTO receipts (id, farm_id, number, invoice_id, payer_name, date, amount, purpose, kind, receiver_id, payment_id, amount_in_words)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'payment',NULL,$9,$10)`,
			id.New(), farmID, kw, invID, m.Customer, payDate, m.TotalBill,
			fmt.Sprintf("Pelunasan Invoice %s (data historis; no. asli %s)", number, m.InvoiceNo), payID, penjualan.Terbilang(m.TotalBill)); err != nil {
			return "", err
		}
	}
	if err := rev.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: farmID, Kind: "payment", InvoiceID: invID, InvoiceNumber: number, CustomerID: custID}); err != nil {
		return "", err
	}
	return number, nil
}

func describeAppErr(ae *apperr.Error) string {
	msg := ae.Message
	for _, f := range ae.Fields {
		msg += "; " + f.Message
	}
	return msg
}
