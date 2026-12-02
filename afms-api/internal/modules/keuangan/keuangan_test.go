package keuangan_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
	"afms-api/internal/testdb"
)

func newFarm(t *testing.T, d *db.DB) string {
	t.Helper()
	farm := id.New()
	if _, err := d.Pool().Exec(context.Background(), `INSERT INTO farms (id, name, short_name) VALUES ($1, 'F', 'F')`, farm); err != nil {
		t.Fatal(err)
	}
	return farm
}

func day(y int, m time.Month, dd int) time.Time { return time.Date(y, m, dd, 0, 0, 0, 0, time.UTC) }

func rev(farm, ref string, date time.Time, lines ...keuangan.RevenueLine) keuangan.RevenueInput {
	return keuangan.RevenueInput{FarmID: farm, Date: date, SourceRef: ref, InvoiceID: id.New(), InvoiceNumber: "INV-" + ref,
		PartyName: "Customer", CategoryName: "Penjualan domba", Lines: lines}
}

func TestPostRevenueIdempotenVoidDanValidasi(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	farm := newFarm(t, d)
	pen := id.New()
	in := rev(farm, "invoice-1", day(2026, 11, 13), keuangan.RevenueLine{PenID: pen, ProductGroup: "live_animal", Amount: 1_000_000})

	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		id1, n1, err := keuangan.PostRevenue(ctx, q, in)
		if err != nil {
			return err
		}
		// Posting ulang: baris sama, total & alokasi diperbarui.
		in.Lines = []keuangan.RevenueLine{{PenID: pen, ProductGroup: "live_animal", Amount: 700_000}, {ProductGroup: "service", Amount: 300_000}}
		in.Description = "Revisi"
		id2, n2, err := keuangan.PostRevenue(ctx, q, in)
		if err != nil {
			return err
		}
		if id1 != id2 || n1 != n2 || n1 != "REV-2026-11-0001" {
			t.Errorf("harus baris sama: %s/%s vs %s/%s", id1, n1, id2, n2)
		}
		_, n3, err := keuangan.PostRevenue(ctx, q, rev(farm, "invoice-2", day(2026, 11, 14), keuangan.RevenueLine{ProductGroup: "carcass", Amount: 5}))
		if n3 != "REV-2026-11-0002" {
			t.Errorf("nomor berikutnya mau 0002, dapat %s", n3)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	var nLines int
	if err := d.Pool().QueryRow(ctx, `SELECT total_amount, (SELECT count(*) FROM revenue_lines l WHERE l.revenue_id = r.id) FROM revenues r WHERE source_ref = 'invoice-1'`).Scan(&total, &nLines); err != nil {
		t.Fatal(err)
	}
	if total != 1_000_000 || nLines != 2 {
		t.Fatalf("total/baris: %d/%d", total, nLines)
	}

	// Void: tidak dihitung lagi; posting ulang ditolak (tidak dihidupkan).
	if err := keuangan.VoidRevenue(ctx, d.Pool(), farm, "invoice-1", "Invoice dibatalkan"); err != nil {
		t.Fatal(err)
	}
	var status string
	_ = d.Pool().QueryRow(ctx, `SELECT status FROM revenues WHERE source_ref = 'invoice-1'`).Scan(&status)
	if status != "void" {
		t.Fatalf("mau void, dapat %s", status)
	}
	if _, _, err := keuangan.PostRevenue(ctx, d.Pool(), in); !errors.Is(err, keuangan.ErrRevenueVoided) {
		t.Fatalf("mau ErrRevenueVoided, dapat %v", err)
	}
	if err := keuangan.VoidRevenue(ctx, d.Pool(), farm, "tidak-ada", "x"); err != nil {
		t.Fatalf("void tak ada tidak boleh galat: %v", err)
	}

	// Validasi masukan.
	good := rev(farm, "invoice-3", day(2026, 11, 13), keuangan.RevenueLine{ProductGroup: "service", Amount: 1})
	bad := map[string]func(*keuangan.RevenueInput){
		"tanpa source_ref": func(r *keuangan.RevenueInput) { r.SourceRef = "" },
		"tanpa baris":      func(r *keuangan.RevenueInput) { r.Lines = nil },
		"nominal 0":        func(r *keuangan.RevenueInput) { r.Lines = []keuangan.RevenueLine{{ProductGroup: "service", Amount: 0}} },
		"kelompok salah":   func(r *keuangan.RevenueInput) { r.Lines = []keuangan.RevenueLine{{ProductGroup: "x", Amount: 1}} },
		"kandang bukan uuid": func(r *keuangan.RevenueInput) {
			r.Lines = []keuangan.RevenueLine{{PenID: "abc", ProductGroup: "service", Amount: 1}}
		},
		"tanpa pihak":   func(r *keuangan.RevenueInput) { r.PartyName = " " },
		"invoice salah": func(r *keuangan.RevenueInput) { r.InvoiceID = "bukan-uuid" },
	}
	for name, mut := range bad {
		in := good
		in.Lines = append([]keuangan.RevenueLine(nil), good.Lines...)
		mut(&in)
		if _, _, err := keuangan.PostRevenue(ctx, d.Pool(), in); err == nil {
			t.Errorf("%s: harus ditolak", name)
		}
	}
}

func TestPostRevenueKonkurensi(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	farm := newFarm(t, d)

	// 8 invoice berbeda paralel → nomor unik; 6 pemanggil paralel untuk SourceRef yang sama → satu baris.
	var wg sync.WaitGroup
	errs := make(chan error, 32)
	post := func(ref string) {
		defer wg.Done()
		errs <- d.InTx(ctx, func(ctx context.Context) error {
			_, _, err := keuangan.PostRevenue(ctx, d.Q(ctx), rev(farm, ref, day(2026, 11, 13), keuangan.RevenueLine{ProductGroup: "service", Amount: 10}))
			return err
		})
	}
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go post(fmt.Sprintf("inv-%d", i))
	}
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go post("inv-sama")
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var rows, distinct int
	if err := d.Pool().QueryRow(ctx, `SELECT count(*), count(DISTINCT number) FROM revenues WHERE farm_id = $1`, farm).Scan(&rows, &distinct); err != nil {
		t.Fatal(err)
	}
	if rows != 9 || distinct != 9 {
		t.Fatalf("mau 9 baris dengan nomor unik, dapat %d/%d", rows, distinct)
	}
	var lines int
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM revenue_lines WHERE farm_id = $1`, farm).Scan(&lines)
	if lines != 9 {
		t.Fatalf("alokasi harus 1 per pendapatan, dapat %d", lines)
	}
}

func TestPostLedgerSaldoKonkurensiDanIdempoten(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	farm := newFarm(t, d)
	partner := id.New()
	if _, err := d.Pool().Exec(ctx, `INSERT INTO partners (id, farm_id, name, scheme) VALUES ($1, $2, 'Mitra', 'custody')`, partner, farm); err != nil {
		t.Fatal(err)
	}
	post := func(ctx context.Context, dir string, amt int64, ref string) error {
		_, err := keuangan.PostLedger(ctx, d.Q(ctx), keuangan.LedgerInput{FarmID: farm, PartnerID: partner, Date: day(2026, 11, 1),
			Description: "x", Direction: dir, Amount: amt, SourceRef: ref})
		return err
	}
	if err := d.InTx(ctx, func(ctx context.Context) error {
		if err := post(ctx, keuangan.DirIncrease, 1000, "a"); err != nil {
			return err
		}
		if err := post(ctx, keuangan.DirIncrease, 1000, "a"); err != nil { // idempoten
			return err
		}
		return post(ctx, keuangan.DirDecrease, 300, "b")
	}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := d.InTx(ctx, func(ctx context.Context) error { return post(ctx, keuangan.DirIncrease, 10, "") }); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var n int
	var last, sum int64
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM partner_ledger_entries WHERE partner_id = $1`, partner).Scan(&n)
	_ = d.Pool().QueryRow(ctx, `SELECT balance_after_amount FROM partner_ledger_entries WHERE partner_id = $1 ORDER BY seq DESC LIMIT 1`, partner).Scan(&last)
	_ = d.Pool().QueryRow(ctx, `SELECT sum(CASE direction WHEN 'increase' THEN amount ELSE -amount END) FROM partner_ledger_entries WHERE partner_id = $1`, partner).Scan(&sum)
	if n != 12 || last != 800 || sum != 800 {
		t.Fatalf("mau 12 entri & saldo 800, dapat %d entri, saldo berjalan %d, jumlah %d", n, last, sum)
	}
	// Mitra farm lain / arah salah ditolak.
	if _, err := keuangan.PostLedger(ctx, d.Pool(), keuangan.LedgerInput{FarmID: newFarm(t, d), PartnerID: partner, Date: day(2026, 11, 1), Description: "x", Direction: keuangan.DirIncrease, Amount: 1}); err == nil {
		t.Fatal("mitra farm lain harus ditolak")
	}
	if _, err := keuangan.PostLedger(ctx, d.Pool(), keuangan.LedgerInput{FarmID: farm, PartnerID: partner, Date: day(2026, 11, 1), Description: "x", Direction: "sideways", Amount: 1}); err == nil {
		t.Fatal("arah salah harus ditolak")
	}
}

// ---- Profitabilitas dengan port palsu ----

type fakePorts struct {
	keuangan.NoPorts
	pens     map[string]keuangan.PenInfo
	products map[string]string
}

func (f fakePorts) PenInfos(context.Context, string, []string) (map[string]keuangan.PenInfo, error) {
	return f.pens, nil
}

func (f fakePorts) ProductGroups(context.Context, string, []string) (map[string]string, error) {
	return f.products, nil
}

func TestProfitabilitas(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	farm := newFarm(t, d)
	otherFarm := newFarm(t, d)
	penA, penB, prodMeat := id.New(), id.New(), id.New()
	cat := id.New()
	for _, f := range []string{farm, otherFarm} {
		if _, err := d.Pool().Exec(ctx, `INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $2, 'Pakan', 'feed')`, map[string]string{farm: cat, otherFarm: id.New()}[f], f); err != nil {
			t.Fatal(err)
		}
	}
	expense := func(f, num string, date time.Time, amount int64, pen, product any, status string) {
		t.Helper()
		var c string
		_ = d.Pool().QueryRow(ctx, `SELECT id FROM expense_categories WHERE farm_id = $1`, f).Scan(&c)
		if _, err := d.Pool().Exec(ctx, `INSERT INTO expenses (id, farm_id, number, date, status, source, category_id, amount, pen_id, product_id)
			VALUES ($1, $2, $3, $4, $5, 'manual', $6, $7, $8, $9)`, id.New(), f, num, date, status, c, amount, pen, product); err != nil {
			t.Fatal(err)
		}
	}
	// Pendapatan: A 1.000, B 400 + service 100 tanpa kandang; void tidak dihitung; Oktober di luar periode.
	if err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		for _, r := range []keuangan.RevenueInput{
			rev(farm, "i1", day(2026, 11, 3), keuangan.RevenueLine{PenID: penA, ProductGroup: "live_animal", Amount: 1000}),
			rev(farm, "i2", day(2026, 11, 4), keuangan.RevenueLine{PenID: penB, ProductGroup: "meat_cut", Amount: 400}, keuangan.RevenueLine{ProductGroup: "service", Amount: 100}),
			rev(farm, "i3", day(2026, 11, 5), keuangan.RevenueLine{PenID: penA, ProductGroup: "carcass", Amount: 9999}),
			rev(farm, "i4", day(2026, 10, 5), keuangan.RevenueLine{PenID: penA, ProductGroup: "live_animal", Amount: 777}),
			rev(otherFarm, "x1", day(2026, 11, 3), keuangan.RevenueLine{PenID: penA, ProductGroup: "live_animal", Amount: 55555}),
		} {
			if _, _, err := keuangan.PostRevenue(ctx, q, r); err != nil {
				return err
			}
		}
		return keuangan.VoidRevenue(ctx, q, farm, "i3", "batal")
	}); err != nil {
		t.Fatal(err)
	}
	expense(farm, "B1", day(2026, 11, 3), 300, penA, nil, "posted")
	expense(farm, "B2", day(2026, 11, 4), 700, penB, prodMeat, "posted")
	expense(farm, "B3", day(2026, 11, 6), 50, nil, nil, "posted")
	expense(farm, "B4", day(2026, 11, 6), 9999, penA, nil, "void")
	expense(farm, "B5", day(2026, 10, 6), 123, penA, nil, "posted")
	expense(otherFarm, "B6", day(2026, 11, 3), 88888, penA, nil, "posted")

	svc := keuangan.NewService(keuangan.NewStore(d), keuangan.Deps{
		Pens:     fakePorts{pens: map[string]keuangan.PenInfo{penA: {Name: "Kandang 1", HeadCount: 16}, penB: {Name: "Kandang 2", HeadCount: 12}}},
		Products: fakePorts{products: map[string]string{prodMeat: "meat_cut"}},
	})
	p := &auth.Principal{FarmID: farm, Permissions: rbac.NewSet("finance.view")}
	from, to := day(2026, 11, 1), day(2026, 11, 30)

	rows, sum, err := svc.Profitability(ctx, p, "pen", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Name != "Kandang 1" || rows[1].Name != "Kandang 2" || rows[2].Name != "Tanpa kandang (umum)" || rows[2].PenID != "" {
		t.Fatalf("baris tab kandang: %+v", rows)
	}
	a, b, u := rows[0], rows[1], rows[2]
	if a.RevenueAmount != 1000 || a.CostAmount != 300 || a.ProfitAmount != 700 || *a.MarginPercent != 70 || *a.HeadCount != 16 {
		t.Errorf("kandang 1: %+v", a)
	}
	if b.RevenueAmount != 400 || b.CostAmount != 700 || b.ProfitAmount != -300 || *b.MarginPercent != -75 {
		t.Errorf("kandang 2: %+v", b)
	}
	if u.RevenueAmount != 100 || u.CostAmount != 50 || u.ProfitAmount != 50 || u.HeadCount != nil {
		t.Errorf("umum: %+v", u)
	}
	if sum.RevenueAmount != 1500 || sum.CostAmount != 1050 || sum.ProfitAmount != 450 || *sum.MarginPercent != 30 {
		t.Errorf("ringkasan kandang: %+v", sum)
	}

	rows, sum2, err := svc.Profitability(ctx, p, "product", from, to)
	if err != nil {
		t.Fatal(err)
	}
	// live_animal 1000/0, meat_cut 400/700 (biaya via product_id), service 100/0, tanpa produk 0/350.
	if len(rows) != 4 || rows[0].ProductGroup != "live_animal" || rows[1].ProductGroup != "meat_cut" || rows[2].ProductGroup != "service" ||
		rows[3].Name != "Tanpa produk (umum)" || rows[3].ProductGroup != "" || rows[3].CostAmount != 350 || rows[3].MarginPercent != nil {
		t.Fatalf("baris tab produk: %+v", rows)
	}
	if rows[1].CostAmount != 700 || rows[1].RevenueAmount != 400 {
		t.Errorf("daging potong: %+v", rows[1])
	}
	if sum2.RevenueAmount != sum.RevenueAmount || sum2.CostAmount != sum.CostAmount || *sum2.MarginPercent != *sum.MarginPercent {
		t.Errorf("kedua tab harus menjumlah ke angka sama: %+v vs %+v", sum2, sum)
	}

	// Tanpa data: kosong, ringkasan nol, margin null.
	rows, sum3, err := svc.Profitability(ctx, p, "", day(2030, 1, 1), day(2030, 1, 31))
	if err != nil || len(rows) != 0 || sum3.RevenueAmount != 0 || sum3.MarginPercent != nil {
		t.Fatalf("kosong: %v %+v %+v", err, rows, sum3)
	}
	// Periode tak terbatas mencakup Oktober.
	_, all, _ := svc.Profitability(ctx, p, "pen", time.Time{}, time.Time{})
	if all.RevenueAmount != 1500+777 || all.CostAmount != 1050+123 {
		t.Errorf("semua periode: %+v", all)
	}
	if _, _, err := svc.Profitability(ctx, p, "salah", from, to); err == nil {
		t.Error("view salah harus 400")
	}
}
