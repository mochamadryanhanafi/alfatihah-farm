package app

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// Impor data pakan historis dari data-real/staging/feed-purchases.csv + feed-usage.csv (diekstrak dari
// "DATA PAKAN ALFATIHAH FARM.xlsx" oleh data-real/staging/tools/extract-feed.cjs).
//
// Semua tulisan lewat layanan modul Kandang yang sama dengan input manual (CreatePurchase, CreateFeeding,
// CreateAdjustment), sehingga stok, harga rata-rata, kartu stok, dan Biaya sistem pembelian pakan terbentuk
// persis seperti bila dicatat di aplikasi. Seluruh impor = SATU transaksi: pratinjau menjalankan semuanya lalu
// rollback (angka pratinjau = angka commit); tiap baris memakai SAVEPOINT agar baris yang ditolak aturan
// (periode ditutup, dll.) dilewati dan dilaporkan tanpa merusak baris lain.
//
// Penanda sumber di catatan/alasan ("[XLS-PAKAN-BELI #n]", "[XLS-PAKAN-PAKAI #n]", "[XLS-PAKAN-SALDO …]")
// membuat impor aman diulang: baris yang sudah ada dilewati.

// Kolom pemakaian (urutan = feed-usage.csv) → nama item & satuan dasar.
var feedUsageItems = []struct{ Name, Unit string }{
	{"CF", "kg"}, {"Hijauan/Rumput", "kg"}, {"CF GM", "kg"}, {"Kangkung", "karung"}, {"Pollard", "kg"}, {"Sentrat Sapi", "kg"},
}

// ImportRealFeedPurchaseRow = satu baris feed-purchases.csv.
type ImportRealFeedPurchaseRow struct {
	SrcNo, Date, Item    string
	Qty                  float64
	UnitPrice, Total     int64
	Supplier, Pen        string
	InvoiceNo            string
	PayStatus, PaidOn    string
	PIC, Notes, Problems string
}

// ImportRealFeedUsageRow = satu baris feed-usage.csv (Qty mengikuti urutan feedUsageItems).
type ImportRealFeedUsageRow struct {
	SrcNo, Date, Pen, TimeSlot string
	Qty                        [6]float64
	Notes, Problems            string
}

// ImportRealFeedReport adalah hasil import-real-feed.
type ImportRealFeedReport struct {
	Committed bool

	PurchasesTotal, PurchasesWritten, PurchasesExisting int
	PurchaseAmount                                      int64            // rupiah pembelian yang ditulis (= Biaya sistem)
	PurchaseAmountByMonth                               map[string]int64 // YYYY-MM
	Months                                              []string

	UsageTotal, FeedingsWritten, FeedingsExisting int

	Openings         []string // saldo awal yang dibuat (item, jumlah, tanggal)
	TopUps           []string // koreksi tambahan saat stok tetap kurang (mis. ada pemakaian manual di aplikasi)
	Skipped          []string // baris dilewati + alasan
	ItemsCreated     []string
	SuppliersCreated []string
	CategoryCreated  string
	PenMissing       []string // kandang di Excel yang tidak ada di farm (pembelian tetap ditulis tanpa kandang)

	// Catatan yang sudah ada di aplikasi (bukan dari impor ini) per bulan — untuk memeriksa kemungkinan dobel.
	ExistingManualPurchases map[string]int
	ExistingManualFeedings  map[string]int
}

func feedCSV(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("baca header %s: %w", path, err)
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
		for i, h := range header {
			if i < len(rec) {
				m[h] = strings.TrimSpace(rec[i])
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func feedFloat(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }

// ParseImportRealFeedPurchasesCSV membaca feed-purchases.csv.
func ParseImportRealFeedPurchasesCSV(path string) ([]ImportRealFeedPurchaseRow, error) {
	rows, err := feedCSV(path)
	if err != nil {
		return nil, err
	}
	out := make([]ImportRealFeedPurchaseRow, 0, len(rows))
	for _, g := range rows {
		out = append(out, ImportRealFeedPurchaseRow{SrcNo: g["src_no"], Date: g["delivery_date"], Item: g["item"], Qty: feedFloat(g["qty"]),
			UnitPrice: int64(math.Round(feedFloat(g["unit_price"]))), Total: int64(math.Round(feedFloat(g["total"]))), Supplier: g["supplier"],
			Pen: g["pen"], InvoiceNo: g["invoice_no"], PayStatus: g["payment_status"], PaidOn: g["paid_date"], PIC: g["pic"], Notes: g["notes"],
			Problems: g["problems"]})
	}
	return out, nil
}

// ParseImportRealFeedUsageCSV membaca feed-usage.csv.
func ParseImportRealFeedUsageCSV(path string) ([]ImportRealFeedUsageRow, error) {
	rows, err := feedCSV(path)
	if err != nil {
		return nil, err
	}
	cols := []string{"cf_kg", "hijauan_kg", "cf_gm_kg", "kangkung_karung", "pollard_kg", "sentrat_sapi_kg"}
	out := make([]ImportRealFeedUsageRow, 0, len(rows))
	for _, g := range rows {
		r := ImportRealFeedUsageRow{SrcNo: g["src_no"], Date: g["date"], Pen: g["pen"], TimeSlot: g["time_slot"], Notes: g["notes"], Problems: g["problems"]}
		for i, c := range cols {
			r.Qty[i] = feedFloat(g[c])
		}
		out = append(out, r)
	}
	return out, nil
}

// feedQty: angka → string kuantitas modul Kandang (maks. 3 desimal, titik desimal).
func feedQty(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
}

func feedClip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

// errFeedDryRun memaksa rollback transaksi pratinjau.
var errFeedDryRun = errors.New("pratinjau: rollback")

// ImportRealFeed menulis pembelian & pemakaian pakan historis ke farmID atas nama actorEmail (akun aktif anggota
// farm; dicatat sebagai PIC/petugas karena Excel tidak menyebut akun aplikasi — nama asli disimpan di catatan).
func ImportRealFeed(ctx context.Context, d *db.DB, farmID, actorEmail string, purchases []ImportRealFeedPurchaseRow, usage []ImportRealFeedUsageRow, commit bool) (*ImportRealFeedReport, error) {
	rep := &ImportRealFeedReport{Committed: commit, PurchasesTotal: len(purchases), UsageTotal: len(usage),
		PurchaseAmountByMonth: map[string]int64{}, ExistingManualPurchases: map[string]int{}, ExistingManualFeedings: map[string]int{}}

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
		ports := newKandangPorts(d)
		svc := kandang.NewService(kandang.Deps{DB: d, Livestock: ports.Livestock, Variance: ports.Variance, Placements: ports.Placements})

		// Catatan manual yang sudah ada (bukan dari impor ini), untuk diperiksa pengguna.
		if err := feedCountByMonth(ctx, q, `SELECT to_char(delivery_date, 'YYYY-MM'), count(*) FROM stock_purchases
			WHERE farm_id = $1 AND deleted_at IS NULL AND coalesce(notes, '') NOT LIKE '%[XLS-PAKAN-BELI #%' GROUP BY 1`, farmID, rep.ExistingManualPurchases); err != nil {
			return err
		}
		if err := feedCountByMonth(ctx, q, `SELECT to_char(date, 'YYYY-MM'), count(*) FROM feedings
			WHERE farm_id = $1 AND coalesce(notes, '') NOT LIKE '%[XLS-PAKAN-PAKAI #%' GROUP BY 1`, farmID, rep.ExistingManualFeedings); err != nil {
			return err
		}

		// Kategori pakan.
		var catID string
		err := q.QueryRow(ctx, `SELECT id::text FROM stock_categories WHERE farm_id = $1 AND kind = 'feed' AND is_active ORDER BY sort_order, name LIMIT 1`, farmID).Scan(&catID)
		if db.IsNoRows(err) {
			catID = id.New()
			if _, err := q.Exec(ctx, `INSERT INTO stock_categories (id, farm_id, name, kind) VALUES ($1, $2, 'Pakan', 'feed')`, catID, farmID); err != nil {
				return err
			}
			rep.CategoryCreated = "Pakan"
		} else if err != nil {
			return err
		}

		// Item: cari menurut nama (tanpa beda huruf besar), buat lewat layanan bila belum ada.
		units := map[string]string{}
		for _, it := range feedUsageItems {
			units[strings.ToLower(it.Name)] = it.Unit
		}
		itemIDs := map[string]string{}
		item := func(name string) (string, error) {
			key := strings.ToLower(name)
			if v, ok := itemIDs[key]; ok {
				return v, nil
			}
			var iid string
			err := q.QueryRow(ctx, `SELECT id::text FROM stock_items WHERE farm_id = $1 AND lower(name) = $2`, farmID, key).Scan(&iid)
			if db.IsNoRows(err) {
				unit := units[key]
				if unit == "" {
					unit = "kg"
				}
				v, err := svc.CreateItem(ctx, p, kandang.ItemInput{Name: kandang.Opt[string]{Set: true, Value: name},
					CategoryID: kandang.Opt[string]{Set: true, Value: catID}, Unit: kandang.Opt[string]{Set: true, Value: unit},
					MinQty: kandang.Opt[string]{Set: true, Value: "0"}, Status: kandang.Opt[string]{Set: true, Value: "active"}})
				if err != nil {
					return "", fmt.Errorf("buat item %q: %w", name, err)
				}
				iid = v.ID
				rep.ItemsCreated = append(rep.ItemsCreated, name+" ("+unit+")")
			} else if err != nil {
				return "", err
			}
			itemIDs[key] = iid
			return iid, nil
		}
		pens := map[string]string{}
		pen := func(name string) (string, error) {
			key := strings.ToLower(strings.TrimSpace(name))
			if key == "" {
				return "", nil
			}
			if v, ok := pens[key]; ok {
				return v, nil
			}
			var pid string
			err := q.QueryRow(ctx, `SELECT id::text FROM pens WHERE farm_id = $1 AND lower(name) = $2 ORDER BY is_active DESC LIMIT 1`, farmID, key).Scan(&pid)
			if err != nil && !db.IsNoRows(err) {
				return "", err
			}
			pens[key] = pid
			return pid, nil
		}
		exists := func(table, col, marker string) (bool, error) {
			var ok bool
			err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+table+` WHERE farm_id = $1 AND `+col+` LIKE '%' || $2 || '%')`, farmID, marker).Scan(&ok)
			return ok, err
		}
		// savepoint menjalankan fn; galat aturan (apperr) → rollback ke savepoint, dilaporkan, impor lanjut.
		savepoint := func(label string, fn func() error) (bool, error) {
			if _, err := q.Exec(ctx, `SAVEPOINT feed_row`); err != nil {
				return false, err
			}
			if err := fn(); err != nil {
				if _, rerr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT feed_row`); rerr != nil {
					return false, rerr
				}
				var ae *apperr.Error
				if errors.As(err, &ae) {
					msg := ae.Message
					for _, f := range ae.Fields {
						msg += "; " + f.Field + ": " + f.Message
					}
					rep.Skipped = append(rep.Skipped, label+" — "+msg)
					return false, nil
				}
				return false, fmt.Errorf("%s: %w", label, err)
			}
			_, err := q.Exec(ctx, `RELEASE SAVEPOINT feed_row`)
			return err == nil, err
		}

		// Urutan kejadian: per tanggal, pembelian sebelum pemakaian (stok masuk dulu, seperti di kandang).
		type ev struct {
			date string
			kind int // 0 beli, 1 pakai
			idx  int
		}
		var evs []ev
		for i, r := range purchases {
			if r.Problems != "" {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("Pembelian #%s — data Excel bermasalah: %s", r.SrcNo, r.Problems))
				continue
			}
			evs = append(evs, ev{r.Date, 0, i})
		}
		for i, r := range usage {
			if r.Problems != "" {
				if !strings.Contains(r.Problems, "tanpa_jumlah") { // baris kosong tidak perlu dilaporkan
					rep.Skipped = append(rep.Skipped, fmt.Sprintf("Pemakaian #%s (%s) — data Excel bermasalah: %s", r.SrcNo, r.Date, r.Problems))
				}
				continue
			}
			evs = append(evs, ev{r.Date, 1, i})
		}
		sort.SliceStable(evs, func(a, b int) bool {
			if evs[a].date != evs[b].date {
				return evs[a].date < evs[b].date
			}
			return evs[a].kind < evs[b].kind
		})

		// Saldo awal: kekurangan terbesar per item bila Excel saja yang dihitung (pemakaian sebelum/ tanpa pembelian).
		bal, low, first := map[string]float64{}, map[string]float64{}, map[string]string{}
		for _, e := range evs {
			if e.kind == 0 {
				r := purchases[e.idx]
				k := strings.ToLower(r.Item)
				bal[k] += r.Qty
				if first[k] == "" {
					first[k] = r.Date
				}
				continue
			}
			r := usage[e.idx]
			for i, it := range feedUsageItems {
				if r.Qty[i] <= 0 {
					continue
				}
				k := strings.ToLower(it.Name)
				if first[k] == "" {
					first[k] = r.Date
				}
				bal[k] -= r.Qty[i]
				if bal[k] < low[k] {
					low[k] = bal[k]
				}
			}
		}
		names := map[string]string{}
		for _, r := range purchases {
			names[strings.ToLower(r.Item)] = r.Item
		}
		for _, it := range feedUsageItems {
			names[strings.ToLower(it.Name)] = it.Name
		}
		keys := make([]string, 0, len(low))
		for k := range low {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			need := math.Round(-low[k]*1000) / 1000
			if need <= 0 {
				continue
			}
			marker := "[XLS-PAKAN-SALDO " + names[k] + "]"
			if ok, err := exists("stock_movements", "note", marker); err != nil {
				return err
			} else if ok {
				continue
			}
			iid, err := item(names[k])
			if err != nil {
				return err
			}
			label := fmt.Sprintf("Saldo awal %s %s per %s", names[k], feedQty(need), first[k])
			okRow, err := savepoint(label, func() error {
				var cur string
				if err := q.QueryRow(ctx, `SELECT on_hand_qty::text FROM stock_items WHERE id = $1`, iid).Scan(&cur); err != nil {
					return err
				}
				_, err := svc.CreateAdjustment(ctx, p, iid, kandang.AdjustmentInput{Date: first[k], SystemQty: feedQty(feedFloat(cur)),
					PhysicalQty: feedQty(feedFloat(cur) + need),
					Reason:      feedClip("Saldo awal: pemakaian di Excel melebihi pembelian yang tercatat (tidak ada catatan pembelian/harga). Nilai Rp 0. "+marker, 200)})
				return err
			})
			if err != nil {
				return err
			}
			if okRow {
				rep.Openings = append(rep.Openings, label)
			}
		}

		supplierIDs := map[string]string{}
		for _, e := range evs {
			if e.kind == 0 {
				r := purchases[e.idx]
				marker := "[XLS-PAKAN-BELI #" + r.SrcNo + "]"
				if ok, err := exists("stock_purchases", "coalesce(notes, '')", marker); err != nil {
					return err
				} else if ok {
					rep.PurchasesExisting++
					continue
				}
				iid, err := item(r.Item)
				if err != nil {
					return err
				}
				sid := ""
				if s := strings.TrimSpace(r.Supplier); s != "" {
					if v, ok := supplierIDs[strings.ToLower(s)]; ok {
						sid = v
					} else {
						v, err := getOrCreateByName(ctx, q, farmID, true, "suppliers", "name", s, "", nil, &rep.SuppliersCreated)
						if err != nil {
							return err
						}
						supplierIDs[strings.ToLower(s)] = v
						sid = v
					}
				}
				pid, err := pen(r.Pen)
				if err != nil {
					return err
				}
				note := "Impor Excel PEMBELIAN PAKAN."
				if r.Pen != "" && pid == "" {
					note += " Kandang tujuan: " + r.Pen + " (belum ada di aplikasi)."
					if !feedContains(rep.PenMissing, r.Pen) {
						rep.PenMissing = append(rep.PenMissing, r.Pen)
					}
				}
				if r.PIC != "" {
					note += " PIC: " + r.PIC + "."
				}
				if r.Notes != "" {
					note += " " + r.Notes
				}
				note = feedClip(note, 200-utf8.RuneCountInString(marker)-1) + " " + marker
				price := r.UnitPrice
				label := fmt.Sprintf("Pembelian #%s (%s %s %s kg)", r.SrcNo, r.Date, r.Item, feedQty(r.Qty))
				okRow, err := savepoint(label, func() error {
					_, err := svc.CreatePurchase(ctx, p, kandang.PurchaseInput{DeliveryDate: r.Date, InvoiceNo: r.InvoiceNo, SupplierID: sid, PenID: pid,
						PaymentStatus: r.PayStatus, PaidDate: r.PaidOn, PicID: actorID, Notes: note,
						Items: []kandang.PurchaseLineInput{{ItemID: iid, Qty: feedQty(r.Qty), InputUnit: kandang.InputBase, UnitPrice: &price}}})
					return err
				})
				if err != nil {
					return err
				}
				if okRow {
					rep.PurchasesWritten++
					amt := int64(math.Round(r.Qty * float64(r.UnitPrice)))
					rep.PurchaseAmount += amt
					m := r.Date[:7]
					if _, ok := rep.PurchaseAmountByMonth[m]; !ok {
						rep.Months = append(rep.Months, m)
					}
					rep.PurchaseAmountByMonth[m] += amt
				}
				continue
			}

			r := usage[e.idx]
			marker := "[XLS-PAKAN-PAKAI #" + r.SrcNo + "]"
			if ok, err := exists("feedings", "coalesce(notes, '')", marker); err != nil {
				return err
			} else if ok {
				rep.FeedingsExisting++
				continue
			}
			pid, err := pen(r.Pen)
			if err != nil {
				return err
			}
			label := fmt.Sprintf("Pemakaian #%s (%s %s)", r.SrcNo, r.Date, r.Pen)
			if pid == "" {
				rep.Skipped = append(rep.Skipped, label+" — kandang tidak ada di aplikasi")
				continue
			}
			var lines []kandang.FeedingLineInput
			for i, it := range feedUsageItems {
				if r.Qty[i] <= 0 {
					continue
				}
				iid, err := item(it.Name)
				if err != nil {
					return err
				}
				// Stok tetap kurang (mis. sudah ada pemakaian manual di aplikasi): tambah tepat sebesar kekurangannya.
				var cur string
				if err := q.QueryRow(ctx, `SELECT on_hand_qty::text FROM stock_items WHERE id = $1`, iid).Scan(&cur); err != nil {
					return err
				}
				if short := math.Round((r.Qty[i]-feedFloat(cur))*1000) / 1000; short > 0 {
					tl := fmt.Sprintf("Koreksi %s +%s per %s", it.Name, feedQty(short), r.Date)
					ok, err := savepoint(tl, func() error {
						_, err := svc.CreateAdjustment(ctx, p, iid, kandang.AdjustmentInput{Date: r.Date, SystemQty: feedQty(feedFloat(cur)),
							PhysicalQty: feedQty(feedFloat(cur) + short),
							Reason:      "Pemakaian di Excel melebihi stok aplikasi saat impor; ditambah sebesar kekurangan. Nilai Rp 0. [XLS-PAKAN-KOREKSI #" + r.SrcNo + "]"})
						return err
					})
					if err != nil {
						return err
					}
					if ok {
						rep.TopUps = append(rep.TopUps, tl)
					}
				}
				lines = append(lines, kandang.FeedingLineInput{ItemID: iid, Qty: feedQty(r.Qty[i]), InputUnit: kandang.InputBase})
			}
			note := "Impor Excel PEMAKAIAN PAKAN HARIAN."
			if r.Notes != "" {
				note += " " + r.Notes
			}
			note = feedClip(note, 200-utf8.RuneCountInString(marker)-1) + " " + marker
			okRow, err := savepoint(label, func() error {
				_, err := svc.CreateFeeding(ctx, p, kandang.FeedingInput{TimeSlot: r.TimeSlot, Date: r.Date, PenID: pid, Purpose: "Pakan harian", Notes: note, Items: lines})
				return err
			})
			if err != nil {
				return err
			}
			if okRow {
				rep.FeedingsWritten++
			}
		}
		sort.Strings(rep.Months)
		if !commit {
			return errFeedDryRun
		}
		return nil
	})
	if errors.Is(err, errFeedDryRun) {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return rep, nil
}

func feedCountByMonth(ctx context.Context, q db.Querier, sql, farmID string, out map[string]int) error {
	rows, err := q.Query(ctx, sql, farmID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var m string
		var n int
		if err := rows.Scan(&m, &n); err != nil {
			return err
		}
		out[m] = n
	}
	return rows.Err()
}

func feedContains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
