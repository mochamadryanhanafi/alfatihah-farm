package app

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/modules/penjualan"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// ImportRealSalesLivestockRow — satu baris data-real/staging/sales-livestock.csv (satu ekor terjual hidup).
type ImportRealSalesLivestockRow struct {
	Row            string
	EartagRaw      string
	Eartag         string
	NoInvoice      string
	CustomerName   string
	ExitDate       string
	ExitWeightKg   float64
	Sex            string
	ExitPen        string
	PricePerKg     int64
	TotalAmount    int64
	PayMethod      string
	PayStatus      string
	EntryDate      string
	BreedName      string
	Origin         string
	SupplierName   string
	PenAwal        string
	BlokAwal       string
	InitialWeightG int64
	Condition      string
	Problems       string
}

// ImportRealSalesInvoiceRow — header satu invoice (data-real/staging/sales-invoices.csv), dihitung dari
// agregat baris sales-livestock.csv milik invoice yang sama.
type ImportRealSalesInvoiceRow struct {
	NoInvoice     string
	InvoiceDate   string
	CustomerName  string
	HeadCount     int
	SumItemTotal  int64
	TotalMismatch bool
	IsPaid        bool
	PayDate       string
	PayMethod     string
}

// ImportRealSalesReport — ringkasan satu jalanan (dry-run atau commit).
type ImportRealSalesReport struct {
	TotalInvoices     int
	SkippedInvoice    []string // invoice tanpa baris bersih sama sekali
	InvoicesInserted  int
	ItemsInserted     int
	CustomersCreated  []string
	BreedsCreated     []string
	SuppliersCreated  []string
	PensCreated       []string
	BlocksCreated     []string
	SkippedExistingLs []string // eartag livestock sudah ada (ON CONFLICT DO NOTHING) — invoice itu dilewati utuh
	Committed         bool
}

func parseKgToG(s string) int64 {
	f, _ := strconv.ParseFloat(s, 64)
	return kgToG(f)
}

// ParseImportRealSalesLivestockCSV membaca data-real/staging/sales-livestock.csv.
func ParseImportRealSalesLivestockCSV(path string) ([]ImportRealSalesLivestockRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("baca header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[h] = i
	}
	var out []ImportRealSalesLivestockRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		g := func(name string) string {
			if i, ok := idx[name]; ok && i < len(rec) {
				return rec[i]
			}
			return ""
		}
		exitKg, _ := strconv.ParseFloat(g("exit_weight_kg"), 64)
		price, _ := strconv.ParseFloat(g("price_per_kg"), 64)
		total, _ := strconv.ParseFloat(g("total_amount"), 64)
		out = append(out, ImportRealSalesLivestockRow{
			Row: g("row"), EartagRaw: g("eartag_raw"), Eartag: g("eartag"), NoInvoice: g("no_invoice"),
			CustomerName: g("customer_name"), ExitDate: g("exit_date"), ExitWeightKg: exitKg, Sex: g("sex"),
			ExitPen: g("exit_pen"), PricePerKg: int64(price), TotalAmount: int64(total),
			PayMethod: g("pay_method"), PayStatus: g("pay_status"), EntryDate: g("entry_date"),
			BreedName: g("breed_name"), Origin: g("origin"), SupplierName: g("supplier_name"),
			PenAwal: g("pen_awal"), BlokAwal: g("blok_awal"), InitialWeightG: parseKgToG(g("initial_weight_kg")),
			Condition: g("condition"), Problems: g("problems"),
		})
	}
	return out, nil
}

// ParseImportRealSalesInvoiceCSV membaca data-real/staging/sales-invoices.csv.
func ParseImportRealSalesInvoiceCSV(path string) ([]ImportRealSalesInvoiceRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("baca header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[h] = i
	}
	var out []ImportRealSalesInvoiceRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		g := func(name string) string {
			if i, ok := idx[name]; ok && i < len(rec) {
				return rec[i]
			}
			return ""
		}
		headCount, _ := strconv.Atoi(g("head_count"))
		sumTotal, _ := strconv.ParseFloat(g("sum_item_total"), 64)
		out = append(out, ImportRealSalesInvoiceRow{
			NoInvoice: g("no_invoice"), InvoiceDate: g("invoice_date"), CustomerName: g("customer_name"),
			HeadCount: headCount, SumItemTotal: int64(sumTotal), TotalMismatch: g("total_mismatch") == "YA",
			IsPaid: g("is_paid") == "ya", PayDate: g("pay_date"), PayMethod: g("pay_method"),
		})
	}
	return out, nil
}

func mapPaymentMethod(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "transfer":
		return "transfer"
	case "tunai", "cash":
		return "cash"
	case "qris":
		return "qris"
	case "giro":
		return "giro"
	default:
		return "other"
	}
}

// ImportRealSalesLivestock menulis 20 invoice penjualan ternak hidup (data-real/staging/sales-*.csv) ke farm
// PRODUKSI: customer, invoice+baris, kwitansi+pembayaran (bila lunas), ternak baru berstatus sold_alive +
// catatan Ternak Keluar (exit) yang merujuk invoice. Nomor invoice/kwitansi/pembayaran dibuat SERVER (docseq),
// BUKAN nomor asli farm (IJ-…/TB-…) — nomor asli disimpan di `notes` masing-masing (keputusan pengguna
// 2026-12-07; lihat data-real/staging/README.md). Karkas/produk daging TIDAK termasuk (domain pemotongan).
//
// commit=false (dry-run): hanya membaca, tidak menulis. commit=true: satu transaksi per PANGGILAN (seluruh
// invoice); gagal di satu invoice membatalkan semuanya — jalankan lagi setelah memperbaiki data sumbernya.
func ImportRealSalesLivestock(ctx context.Context, d *db.DB, farmID string, headers []ImportRealSalesInvoiceRow, items []ImportRealSalesLivestockRow, commit bool) (*ImportRealSalesReport, error) {
	rep := &ImportRealSalesReport{TotalInvoices: len(headers)}

	byInvoice := map[string][]ImportRealSalesLivestockRow{}
	for _, it := range items {
		if it.Problems != "" {
			continue
		}
		byInvoice[it.NoInvoice] = append(byInvoice[it.NoInvoice], it)
	}

	run := func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT true FROM farms WHERE id = $1`, farmID).Scan(&exists); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("farm_id %s tidak ditemukan — periksa AFMS_IMPORT_FARM_ID", farmID)
			}
			return err
		}

		customerID := map[string]string{}
		breedID := map[string]string{}
		supplierID := map[string]string{}
		penID := map[string]string{}
		penCodeOf := map[string]string{}
		blockID := map[string]string{}

		getOrCreate := func(table, nameCol, name string, extraCols string, extraVals []any, created *[]string) (string, error) {
			return getOrCreateByName(ctx, q, farmID, commit, table, nameCol, name, extraCols, extraVals, created)
		}
		resolvePen := func(name string) (string, error) {
			if name == "" {
				return "", fmt.Errorf("nama kandang kosong")
			}
			if cached, ok := penID[strings.ToLower(name)]; ok {
				return cached, nil
			}
			pid, err := getOrCreate("pens", "name", name, "code", []any{penCode(name)}, &rep.PensCreated)
			if err != nil {
				return "", err
			}
			penID[strings.ToLower(name)] = pid
			penCodeOf[strings.ToLower(name)] = penCode(name)
			return pid, nil
		}
		resolveBlock := func(penName, blockName string) (*string, error) {
			if blockName == "" {
				return nil, nil
			}
			key := strings.ToLower(penName) + "|" + strings.ToLower(blockName)
			if cached, ok := blockID[key]; ok {
				return &cached, nil
			}
			pid, err := resolvePen(penName)
			if err != nil {
				return nil, err
			}
			var bid string
			err = q.QueryRow(ctx, `SELECT id FROM blocks WHERE farm_id = $1 AND pen_id = $2 AND lower(name) = lower($3)`, farmID, pid, blockName).Scan(&bid)
			if err != nil {
				if !db.IsNoRows(err) {
					return nil, err
				}
				bid = id.New()
				if commit {
					if _, err := q.Exec(ctx, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1,$2,$3,$4,$5,1)`,
						bid, farmID, pid, blockName, blockCode(penCodeOf[strings.ToLower(penName)], blockName)); err != nil {
						return nil, err
					}
				}
				rep.BlocksCreated = append(rep.BlocksCreated, penName+" / "+blockName)
			}
			blockID[key] = bid
			return &bid, nil
		}

	headerLoop:
		for _, h := range headers {
			rows := byInvoice[h.NoInvoice]
			if len(rows) == 0 {
				rep.SkippedInvoice = append(rep.SkippedInvoice, h.NoInvoice+": tidak ada baris bersih")
				continue
			}
			invDate, err := time.Parse("2006-01-02", h.InvoiceDate)
			if err != nil {
				rep.SkippedInvoice = append(rep.SkippedInvoice, h.NoInvoice+": tanggal invoice tidak valid")
				continue
			}

			// Cek dulu semua eartag di invoice ini belum ada (ON CONFLICT per-baris akan merepotkan rollback
			// parsial dalam satu invoice; lebih aman: skip SELURUH invoice bila satu saja eartag-nya sudah ada).
			for _, it := range rows {
				var already bool
				if err := q.QueryRow(ctx, `SELECT true FROM livestock WHERE farm_id = $1 AND eartag = $2`, farmID, it.Eartag).Scan(&already); err == nil {
					rep.SkippedExistingLs = append(rep.SkippedExistingLs, h.NoInvoice+"/"+it.Eartag)
					continue headerLoop
				} else if !db.IsNoRows(err) {
					return err
				}
			}

			custID, err := func() (string, error) {
				if cached, ok := customerID[strings.ToLower(h.CustomerName)]; ok {
					return cached, nil
				}
				cid, err := getOrCreate("customers", "name", h.CustomerName, "", nil, &rep.CustomersCreated)
				if err != nil {
					return "", err
				}
				customerID[strings.ToLower(h.CustomerName)] = cid
				return cid, nil
			}()
			if err != nil {
				return err
			}

			// Pra-resolusi ras/supplier/kandang/blok utk SEMUA baris, dry-run maupun commit — getOrCreate/
			// resolvePen/resolveBlock sendiri yang menahan INSERT sampai commit=true (lihat fungsinya di atas),
			// sehingga laporan dry-run tetap menunjukkan master data baru yang AKAN dibuat, bukan menebak.
			for _, it := range rows {
				if it.BreedName != "" {
					if _, ok := breedID[strings.ToLower(it.BreedName)]; !ok {
						bid, err := getOrCreate("breeds", "name", it.BreedName, "", nil, &rep.BreedsCreated)
						if err != nil {
							return err
						}
						breedID[strings.ToLower(it.BreedName)] = bid
					}
				}
				if it.Origin == "purchase" && it.SupplierName != "" {
					if _, ok := supplierID[strings.ToLower(it.SupplierName)]; !ok {
						sid, err := getOrCreate("suppliers", "name", it.SupplierName, "", nil, &rep.SuppliersCreated)
						if err != nil {
							return err
						}
						supplierID[strings.ToLower(it.SupplierName)] = sid
					}
				}
				if _, err := resolvePen(it.ExitPen); err != nil {
					return fmt.Errorf("kandang keluar %s: %w", it.Eartag, err)
				}
				awalPenName := it.PenAwal
				if awalPenName == "" {
					awalPenName = it.ExitPen
				}
				if _, err := resolvePen(awalPenName); err != nil {
					return err
				}
				if _, err := resolveBlock(awalPenName, it.BlokAwal); err != nil {
					return err
				}
			}

			if !commit {
				rep.InvoicesInserted++
				rep.ItemsInserted += len(rows)
				continue
			}

			invNumber, err := docseq.Next(ctx, q, farmID, "INV", invDate)
			if err != nil {
				return fmt.Errorf("nomor invoice %s: %w", h.NoInvoice, err)
			}
			invID := id.New()
			totalAmount := h.SumItemTotal
			// invoices tidak punya kolom notes bebas (lihat migrasi) — nomor invoice ASLI farm (IJ-…) disimpan
			// di customer_po (field referensi PO pelanggan, tempat paling sesuai yang tersedia), sesuai
			// keputusan pengguna 2026-12-07: sistem buat nomor baru, nomor asli tetap tertelusur.
			if _, err := q.Exec(ctx, `INSERT INTO invoices
				(id, farm_id, number, status, customer_id, invoice_date, due_date, term_days, customer_po,
				 subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type, created_at)
				VALUES ($1,$2,$3,$4,$5,$6,$6,0,$7,$8,$8,$9,$10,'live_animal',now())`,
				invID, farmID, invNumber, invoiceStatus(h.IsPaid), custID, invDate, h.NoInvoice, totalAmount,
				paidAmountOf(h.IsPaid, totalAmount), penjualan.Terbilang(totalAmount)); err != nil {
				return fmt.Errorf("invoice %s: %w", h.NoInvoice, err)
			}

			for seq, it := range rows {
				var bID *string
				if it.BreedName != "" {
					if cached, ok := breedID[strings.ToLower(it.BreedName)]; ok {
						bID = &cached
					} else {
						bid, err := getOrCreate("breeds", "name", it.BreedName, "", nil, &rep.BreedsCreated)
						if err != nil {
							return err
						}
						breedID[strings.ToLower(it.BreedName)] = bid
						bID = &bid
					}
				}
				var sID *string
				if it.Origin == "purchase" && it.SupplierName != "" {
					if cached, ok := supplierID[strings.ToLower(it.SupplierName)]; ok {
						sID = &cached
					} else {
						sid, err := getOrCreate("suppliers", "name", it.SupplierName, "", nil, &rep.SuppliersCreated)
						if err != nil {
							return err
						}
						supplierID[strings.ToLower(it.SupplierName)] = sid
						sID = &sid
					}
				}
				exitPenID, err := resolvePen(it.ExitPen)
				if err != nil {
					return fmt.Errorf("kandang keluar %s: %w", it.Eartag, err)
				}
				awalPenName := it.PenAwal
				if awalPenName == "" {
					awalPenName = it.ExitPen
				}
				awalPenID, err := resolvePen(awalPenName)
				if err != nil {
					return err
				}
				awalBlockID, err := resolveBlock(awalPenName, it.BlokAwal)
				if err != nil {
					return err
				}
				exitWeightG := kgToG(it.ExitWeightKg)
				lid := id.New()
				entryNotes := fmt.Sprintf("Eksit ke %s (eartag asli: %s); diimpor dari data historis penjualan.", it.CustomerName, it.EartagRaw)
				if _, err := q.Exec(ctx, `INSERT INTO livestock
					(id, farm_id, eartag, sex, breed_id, status, condition, origin, supplier_id,
					 entry_date, initial_weight_g, last_weight_g, last_weighed_on, pen_id, block_id, notes, version)
					VALUES ($1,$2,$3,$4,$5,'sold_alive',$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,1)`,
					lid, farmID, it.Eartag, it.Sex, bID, it.Condition, it.Origin, sID,
					it.EntryDate, it.InitialWeightG, exitWeightG, it.ExitDate, exitPenID, nil, entryNotes); err != nil {
					return fmt.Errorf("livestock %s: %w", it.Eartag, err)
				}
				if _, err := q.Exec(ctx, `INSERT INTO livestock_intakes
					(id, farm_id, livestock_id, entry_date, initial_weight_g, origin, supplier_id, source_name, placement_pen_id, placement_block_id)
					VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8,''),$9,$10)`,
					id.New(), farmID, lid, it.EntryDate, it.InitialWeightG, it.Origin, sID, it.SupplierName, awalPenID, awalBlockID); err != nil {
					return fmt.Errorf("intake %s: %w", it.Eartag, err)
				}
				if _, err := q.Exec(ctx, `INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_name, notes)
					VALUES ($1,$2,$3,$4,'initial',$5,$6,$7)`,
					id.New(), farmID, lid, it.EntryDate, it.InitialWeightG, importOfficerName, importWeighingNote); err != nil {
					return fmt.Errorf("weighing awal %s: %w", it.Eartag, err)
				}

				exitDate, err := time.Parse("2006-01-02", it.ExitDate)
				if err != nil {
					exitDate = invDate
				}
				exitNumber, err := docseq.Next(ctx, q, farmID, "KELUAR", exitDate)
				if err != nil {
					return fmt.Errorf("nomor keluar %s: %w", it.Eartag, err)
				}
				exitID := id.New()
				if _, err := q.Exec(ctx, `INSERT INTO livestock_exits
					(id, farm_id, number, livestock_id, category, source_type, source_id, source_number,
					 customer_id, customer_name, date, origin_pen_id, exit_weight_g, last_weight_g, notes, recorded_at)
					VALUES ($1,$2,$3,$4,'sold','invoice',$5,$6,$7,$8,$9,$10,$11,$11,$12,now())`,
					exitID, farmID, exitNumber, lid, invID, invNumber, custID, it.CustomerName,
					it.ExitDate, exitPenID, exitWeightG, fmt.Sprintf("Eartag asli: %s.", it.EartagRaw)); err != nil {
					return fmt.Errorf("exit %s: %w", it.Eartag, err)
				}

				if _, err := q.Exec(ctx, `INSERT INTO invoice_items
					(id, farm_id, invoice_id, seq, item_type, title, subtitle, livestock_id, eartag, breed_name,
					 qty, unit, weight_g, price_unit, unit_price, subtotal_amount)
					VALUES ($1,$2,$3,$4,'livestock',$5,$6,$7,$8,$9,1,'ekor',$10,'per_kg',$11,$12)`,
					id.New(), farmID, invID, seq+1, invoiceItemTitle(it.BreedName), "Eartag asli: "+it.EartagRaw,
					lid, it.Eartag, it.BreedName, exitWeightG, it.PricePerKg, it.TotalAmount); err != nil {
					return fmt.Errorf("invoice item %s: %w", it.Eartag, err)
				}
			}

			if h.IsPaid {
				// Kwitansi per pembayaran (05 §3): nomor kwitansi tetap diambil lebih dulu (urutan nomor sama seperti impor lama).
				kwNumber, err := docseq.Next(ctx, q, farmID, "KW", invDate)
				if err != nil {
					return fmt.Errorf("nomor kwitansi %s: %w", h.NoInvoice, err)
				}
				payNumber, err := docseq.Next(ctx, q, farmID, "BAYAR", invDate)
				if err != nil {
					return fmt.Errorf("nomor pembayaran %s: %w", h.NoInvoice, err)
				}
				payDate := invDate
				if h.PayDate != "" {
					if t, err := time.Parse("2006-01-02", h.PayDate); err == nil {
						payDate = t
					}
				}
				payID := id.New()
				if _, err := q.Exec(ctx, `INSERT INTO payments
					(id, farm_id, number, invoice_id, customer_id, payment_date, method, amount, outcome, note)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'full',$9)`,
					payID, farmID, payNumber, invID, custID, payDate, mapPaymentMethod(h.PayMethod), totalAmount,
					"Tanggal bayar historis tidak presisi di sumber; disamakan dengan tanggal invoice."); err != nil {
					return fmt.Errorf("pembayaran %s: %w", h.NoInvoice, err)
				}
				if _, err := q.Exec(ctx, `INSERT INTO receipts (id, farm_id, number, invoice_id, payer_name, date, amount, purpose, kind, receiver_id, payment_id, amount_in_words)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'payment',NULL,$9,$10)`,
					id.New(), farmID, kwNumber, invID, h.CustomerName, payDate, totalAmount,
					fmt.Sprintf("Pelunasan Invoice %s (data historis; no. asli %s)", invNumber, h.NoInvoice), payID, penjualan.Terbilang(totalAmount)); err != nil {
					return fmt.Errorf("kwitansi %s: %w", h.NoInvoice, err)
				}
			}

			rep.InvoicesInserted++
			rep.ItemsInserted += len(rows)
		}
		return nil
	}

	if commit {
		if err := d.InTx(ctx, run); err != nil {
			return rep, fmt.Errorf("import-real-sales: %w", err)
		}
		rep.Committed = true
	} else if err := run(ctx); err != nil {
		return rep, fmt.Errorf("import-real-sales (dry-run): %w", err)
	}
	return rep, nil
}

func invoiceStatus(paid bool) string {
	if paid {
		return "paid"
	}
	return "unpaid"
}

func paidAmountOf(paid bool, total int64) int64 {
	if paid {
		return total
	}
	return 0
}

func invoiceItemTitle(breedName string) string {
	if breedName == "" {
		return "Domba Hidup"
	}
	return "Domba " + breedName
}
