package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// fakeKeuanganPorts memenuhi port Ternak, Kandang, dan Produk untuk uji.
type fakeKeuanganPorts struct {
	keuangan.NoPorts
}

func (fakeKeuanganPorts) PartnerPositions(_ context.Context, _ string, ids []string) (map[string]keuangan.LivestockPosition, error) {
	out := map[string]keuangan.LivestockPosition{}
	for _, id := range ids {
		switch id {
		case seedPartnerYusuf:
			out[id] = keuangan.LivestockPosition{InStockCount: 10, DeadCount: 1, TotalWeightG: 367000, PenNames: []string{"Kandang 2"}}
		case seedPartnerHasan:
			out[id] = keuangan.LivestockPosition{InStockCount: 12, DeadCount: 2, TotalWeightG: 444000, PenNames: []string{"Kandang 1", "Kandang 3"}}
		}
	}
	return out, nil
}

var fakeEartags = []string{"DMB-0090", "DMB-0091", "DMB-0092"}

func (fakeKeuanganPorts) ListActive(_ context.Context, _, partnerID string, q keuangan.LivestockQuery) ([]keuangan.PartnerLivestock, int, error) {
	if partnerID != seedPartnerYusuf {
		return nil, 0, nil
	}
	tags := append([]string(nil), fakeEartags...)
	if q.Desc {
		tags = []string{tags[2], tags[1], tags[0]}
	}
	var out []keuangan.PartnerLivestock
	for _, tg := range tags {
		if q.After != "" && ((!q.Desc && tg <= q.After) || (q.Desc && tg >= q.After)) {
			continue
		}
		w := int64(38500)
		out = append(out, keuangan.PartnerLivestock{LivestockID: id.New(), Eartag: tg, PenName: "Kandang 2", EntryDate: time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC), LastWeightG: &w})
	}
	total := len(tags)
	if len(out) > q.Limit {
		out = out[:q.Limit]
	}
	return out, total, nil
}

func (fakeKeuanganPorts) ContractStats(_ context.Context, _ string, ids []string) (map[string]keuangan.ContractLivestock, error) {
	out := map[string]keuangan.ContractLivestock{}
	for _, id := range ids {
		switch id {
		case "01930000-0000-7000-8000-000000050353":
			out[id] = keuangan.ContractLivestock{Total: 12, Active: 12, PenNames: []string{"Kandang 1", "Kandang 3"}}
		case "01930000-0000-7000-8000-000000050354":
			out[id] = keuangan.ContractLivestock{Total: 30, Active: 0, PenNames: []string{"Kandang 1"}}
		}
	}
	return out, nil
}

func (fakeKeuanganPorts) PenInfos(context.Context, string, []string) (map[string]keuangan.PenInfo, error) {
	return map[string]keuangan.PenInfo{seedPen1: {Name: "Kandang 1", HeadCount: 16}, seedPen2: {Name: "Kandang 2", HeadCount: 16}}, nil
}

func withFakePorts(t *testing.T) {
	t.Helper()
	old := keuanganDeps
	keuanganDeps = func(*db.DB) keuangan.Deps {
		f := fakeKeuanganPorts{}
		return keuangan.Deps{Livestock: f, Pens: f, Products: f}
	}
	t.Cleanup(func() { keuanganDeps = old })
}

// ---- pembantu ----

func kgData(r resp) []any { d, _ := r.Body["data"].([]any); return d }

func row(r resp, i int) map[string]any { return kgData(r)[i].(map[string]any) }

func obj(m map[string]any, k string) map[string]any { o, _ := m[k].(map[string]any); return o }

func pageOf(r resp) map[string]any { return obj(r.Body, "page") }

func get(h *harness, tok, path string) resp { return h.do("GET", path, tok, nil, nil) }

func rawJSON(r resp) string { b, _ := json.Marshal(r.Body); return string(b) }

func mustStatus(t *testing.T, r resp, want int, what string) {
	t.Helper()
	if r.Status != want {
		t.Fatalf("%s: mau %d, dapat %d %v", what, want, r.Status, r.Body)
	}
}

func strs(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

func labels(r resp) []string {
	var out []string
	for _, d := range kgData(r) {
		out = append(out, d.(map[string]any)["label"].(string))
	}
	return out
}

// ---- Pendapatan ----

func TestKeuanganPendapatan(t *testing.T) {
	h := newHarness(t)
	kgSeedInvoiceRevenues(t, h)
	fin := h.login("finance@afms.test")

	r := get(h, fin, "/v1/revenues?period=all")
	mustStatus(t, r, 200, "daftar")
	sum := obj(r.Body, "summary")
	// Seed: 14.000.000 + 3.200.000 + 600.000 + 350.000 (manual) posted; 2.750.000 void.
	if pageOf(r)["total"].(float64) != 5 || sum["total_amount"].(float64) != 18_150_000 || sum["posted_count"].(float64) != 4 {
		t.Fatalf("ringkasan/total: %v %v", pageOf(r), sum)
	}
	first := row(r, 0)
	if first["date"] != "2026-11-12" || first["number"] != "REV-2026-11-0004" {
		t.Fatalf("urutan -date,-number: %v", first)
	}
	if inv := obj(first, "invoice"); inv["number"] != "INV-2026-11-0010" {
		t.Fatalf("invoice: %v", first)
	}
	// Baris manual: invoice null, bukan hilang.
	var manual map[string]any
	for _, d := range kgData(r) {
		if d.(map[string]any)["source"] == "manual" {
			manual = d.(map[string]any)
		}
	}
	if v, ok := manual["invoice"]; !ok || v != nil || manual["description"] != "Jasa angkut" {
		t.Fatalf("manual: %v", manual)
	}

	// Void tetap tampil; summary tidak mengikuti status.
	r = get(h, fin, "/v1/revenues?period=all&status=void")
	if pageOf(r)["total"].(float64) != 1 || row(r, 0)["status"] != "void" || obj(r.Body, "summary")["total_amount"].(float64) != 18_150_000 {
		t.Fatalf("status=void: %v", r.Body)
	}
	// Pencarian: nama pihak & nomor invoice; summary mengikuti q.
	r = get(h, fin, "/v1/revenues?period=all&q=sate")
	if pageOf(r)["total"].(float64) != 1 || obj(r.Body, "summary")["total_amount"].(float64) != 3_200_000 {
		t.Fatalf("q=sate: %v", r.Body)
	}
	if r = get(h, fin, "/v1/revenues?period=all&q=0007"); pageOf(r)["total"].(float64) != 1 {
		t.Fatalf("q=nomor invoice: %v", r.Body)
	}
	if r = get(h, fin, "/v1/revenues?period=all&q=%25"); pageOf(r)["total"].(float64) != 0 {
		t.Fatalf("karakter LIKE harus di-escape: %v", r.Body)
	}
	// Kosong karena saringan / periode tanpa data.
	r = get(h, fin, "/v1/revenues?period=custom&from=2030-01-01&to=2030-01-31")
	if len(kgData(r)) != 0 || kgData(r) == nil || pageOf(r)["total"].(float64) != 0 || obj(r.Body, "summary")["total_amount"].(float64) != 0 {
		t.Fatalf("kosong: %v", r.Body)
	}

	// Paging kursor: dua-dua, tanpa duplikat, urutan terjaga; juga sort=number.
	for _, sort := range []string{"-date", "date", "-number", "number"} {
		seen := map[string]bool{}
		cursor, n := "", 0
		var nums []string
		for {
			path := "/v1/revenues?period=all&limit=2&sort=" + sort
			if cursor != "" {
				path += "&cursor=" + cursor
			}
			r = get(h, fin, path)
			mustStatus(t, r, 200, "paging "+sort)
			for _, d := range kgData(r) {
				num := d.(map[string]any)["number"].(string)
				if seen[num] {
					t.Fatalf("%s: duplikat %s", sort, num)
				}
				seen[num] = true
				nums = append(nums, num)
				n++
			}
			if pageOf(r)["has_more"] != true {
				if pageOf(r)["next_cursor"] != nil {
					t.Fatalf("next_cursor harus null di halaman terakhir")
				}
				break
			}
			cursor = pageOf(r)["next_cursor"].(string)
		}
		if n != 5 {
			t.Fatalf("%s: mau 5 baris, dapat %d (%v)", sort, n, nums)
		}
		if sort == "number" && nums[0] != "REV-2026-11-0001" || sort == "-number" && nums[0] != "REV-2026-11-0005" {
			t.Fatalf("%s: urutan %v", sort, nums)
		}
	}

	// Galat parameter.
	for _, p := range []string{"status=zzz", "sort=amount", "cursor=%25%25", "limit=0"} {
		if r := get(h, fin, "/v1/revenues?period=all&"+p); r.Status != 400 || errCode(r) != "bad_request" {
			t.Errorf("%s: mau 400 bad_request, dapat %d %s", p, r.Status, errCode(r))
		}
	}
	for _, p := range []string{"period=custom", "period=besok"} {
		if r := get(h, fin, "/v1/revenues?"+p); r.Status != 400 {
			t.Errorf("%s mau 400, dapat %d", p, r.Status)
		}
	}
	// Kursor JSON valid tapi isi sampah → 400 (bukan 500).
	bad := "eyJkIjoieHl6IiwibiI6IlJFViJ9" // {"d":"xyz","n":"REV"}
	if r := get(h, fin, "/v1/revenues?period=all&cursor="+bad); r.Status != 400 {
		t.Errorf("kursor sampah mau 400, dapat %d", r.Status)
	}

	// Lingkup farm: pendapatan farm lain tidak muncul.
	other := id.New()
	if _, err := h.app.DB.Pool().Exec(context.Background(), `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Lain', 'L')`, other); err != nil {
		t.Fatal(err)
	}
	if _, _, err := keuangan.PostRevenue(context.Background(), h.app.DB.Pool(), keuangan.RevenueInput{FarmID: other, Date: seedDate(2026, 11, 1), SourceRef: "o1",
		InvoiceID: id.New(), InvoiceNumber: "INV-X", PartyName: "X", CategoryName: "Y", Lines: []keuangan.RevenueLine{{ProductGroup: "service", Amount: 99_999_999}}}); err != nil {
		t.Fatal(err)
	}
	r = get(h, fin, "/v1/revenues?period=all")
	if pageOf(r)["total"].(float64) != 5 || obj(r.Body, "summary")["total_amount"].(float64) != 18_150_000 {
		t.Fatalf("farm lain bocor: %v", r.Body)
	}
}

// ---- Profitabilitas ----

func TestKeuanganProfitabilitas(t *testing.T) {
	withFakePorts(t)
	h := newHarness(t)
	kgSeedInvoiceRevenues(t, h)
	fin := h.login("finance@afms.test")
	ctx := context.Background()
	var cat string
	if err := h.app.DB.Pool().QueryRow(ctx, `SELECT id FROM expense_categories WHERE farm_id = $1 AND "group" = 'feed' LIMIT 1`, DevFarmID).Scan(&cat); err != nil {
		t.Fatal(err)
	}
	for i, e := range []struct {
		amount int64
		pen    any
		status string
	}{{6_000_000, seedPen1, "posted"}, {2_000_000, nil, "posted"}, {7_777_777, seedPen1, "void"}} {
		if _, err := h.app.DB.Pool().Exec(ctx, `INSERT INTO expenses (id, farm_id, number, date, status, source, category_id, amount, pen_id)
			VALUES ($1, $2, $3, '2026-11-10', $4, 'manual', $5, $6, $7)`, id.New(), DevFarmID, fmt.Sprintf("BIAYA-T-%d", i), e.status, cat, e.amount, e.pen); err != nil {
			t.Fatal(err)
		}
	}

	r := get(h, fin, "/v1/profitability?period=all")
	mustStatus(t, r, 200, "tab kandang")
	k1, k2, umum := row(r, 0), row(r, 1), row(r, 2)
	if k1["name"] != "Kandang 1" || k1["pen_id"] != seedPen1 || k1["head_count"].(float64) != 16 || k1["product_group"] != nil ||
		k1["revenue_amount"].(float64) != 14_000_000 || k1["cost_amount"].(float64) != 6_000_000 || k1["profit_amount"].(float64) != 8_000_000 || k1["margin_percent"].(float64) != 57.1 {
		t.Fatalf("kandang 1: %v", k1)
	}
	if k2["name"] != "Kandang 2" || k2["cost_amount"].(float64) != 0 || k2["margin_percent"].(float64) != 100 {
		t.Fatalf("kandang 2: %v", k2)
	}
	if umum["name"] != "Tanpa kandang (umum)" || umum["pen_id"] != nil || umum["head_count"] != nil ||
		umum["revenue_amount"].(float64) != 950_000 || umum["cost_amount"].(float64) != 2_000_000 || umum["profit_amount"].(float64) != -1_050_000 || umum["margin_percent"].(float64) != -110.5 {
		t.Fatalf("umum: %v", umum)
	}
	sum := obj(r.Body, "summary")
	if pageOf(r)["total"].(float64) != 3 || pageOf(r)["has_more"] != false || sum["revenue_amount"].(float64) != 18_150_000 || sum["cost_amount"].(float64) != 8_000_000 ||
		sum["profit_amount"].(float64) != 10_150_000 || sum["margin_percent"].(float64) != 55.9 {
		t.Fatalf("ringkasan: %v %v", pageOf(r), sum)
	}

	// Tab produk: biaya tanpa produk → "Tanpa produk (umum)"; jumlah sama dengan tab kandang.
	r = get(h, fin, "/v1/profitability?period=all&view=product")
	mustStatus(t, r, 200, "tab produk")
	names := []string{}
	for _, d := range kgData(r) {
		names = append(names, d.(map[string]any)["name"].(string))
	}
	if strings.Join(names, "|") != "Hewan hidup|Karkas|Daging potong|Jasa aqiqah & pupuk|Tanpa produk (umum)" {
		// karkas hanya dari invoice yang void → tidak tampil
		if strings.Join(names, "|") != "Hewan hidup|Daging potong|Jasa aqiqah & pupuk|Tanpa produk (umum)" {
			t.Fatalf("baris produk: %v", names)
		}
	}
	if s2 := obj(r.Body, "summary"); s2["revenue_amount"].(float64) != 18_150_000 || s2["cost_amount"].(float64) != 8_000_000 {
		t.Fatalf("tab produk ringkasan: %v", s2)
	}

	// Kosong.
	r = get(h, fin, "/v1/profitability?period=custom&from=2030-01-01&to=2030-01-31")
	s3 := obj(r.Body, "summary")
	if r.Status != 200 || len(kgData(r)) != 0 || kgData(r) == nil || s3["revenue_amount"].(float64) != 0 || s3["margin_percent"] != nil {
		t.Fatalf("kosong: %v", r.Body)
	}
	if r := get(h, fin, "/v1/profitability?view=bulan"); r.Status != 400 || errCode(r) != "bad_request" {
		t.Fatalf("view salah mau 400, dapat %d", r.Status)
	}
	// Tanpa adaptor Kandang: baris tetap ada dengan nama cadangan dan tanpa populasi.
}

// Adaptor keuangan.Pens nyata (adapters_places) kini terpasang di produksi: nama kandang dan populasi
// aktif datang dari tabel pens/livestock, bukan nama cadangan "Kandang" tanpa populasi.
func TestKeuanganProfitabilitasAdaptorPens(t *testing.T) {
	h := newHarness(t)
	kgSeedInvoiceRevenues(t, h)
	r := get(h, h.login("finance@afms.test"), "/v1/profitability?period=all")
	mustStatus(t, r, 200, "adaptor pens")
	if n, _ := row(r, 0)["name"].(string); n == "" || n == "Kandang" {
		t.Fatalf("nama kandang harus dari tabel pens: %v", row(r, 0))
	}
	if row(r, 0)["head_count"] == nil {
		t.Fatalf("populasi kandang harus terisi: %v", row(r, 0))
	}
}

// ---- Mitra ----

func TestKeuanganMitraFinance(t *testing.T) {
	withFakePorts(t)
	h := newHarness(t)
	fin := h.login("finance@afms.test")

	r := get(h, fin, "/v1/partners")
	mustStatus(t, r, 200, "daftar mitra")
	if pageOf(r)["total"].(float64) != 3 {
		t.Fatalf("total: %v", pageOf(r))
	}
	ratna, hasan, yusuf := row(r, 0), row(r, 1), row(r, 2)
	if ratna["name"] != "Ibu Ratna" || hasan["name"] != "Pak Hasan" || yusuf["name"] != "Pak Yusuf" {
		t.Fatalf("urutan nama: %v %v %v", ratna["name"], hasan["name"], yusuf["name"])
	}
	if ratna["liability_amount"].(float64) != 0 || ratna["active_livestock_count"].(float64) != 0 || len(ratna["pen_names"].([]any)) != 0 || ratna["status"] != "settled" {
		t.Fatalf("ratna: %v", ratna)
	}
	if hasan["liability_amount"].(float64) != 15_000_000 || hasan["active_livestock_count"].(float64) != 12 || hasan["scheme"] != "profit_sharing" ||
		strings.Join(strs(hasan["pen_names"]), ",") != "Kandang 1,Kandang 3" || hasan["pic_name"] != "Hasan" {
		t.Fatalf("hasan: %v", hasan)
	}
	if yusuf["liability_amount"].(float64) != 7_200_000 {
		t.Fatalf("yusuf: %v", yusuf)
	}
	if _, ok := hasan["position"]; ok {
		t.Fatal("daftar tidak memuat position")
	}
	sum := obj(r.Body, "summary")
	if sum["partner_count"].(float64) != 3 || sum["livestock_in_stock_count"].(float64) != 22 || sum["liability_amount"].(float64) != 22_200_000 {
		t.Fatalf("ringkasan: %v", sum)
	}

	// Saringan; summary tidak ikut.
	r = get(h, fin, "/v1/partners?q=zzz")
	if pageOf(r)["total"].(float64) != 0 || len(kgData(r)) != 0 || obj(r.Body, "summary")["partner_count"].(float64) != 3 {
		t.Fatalf("q=zzz: %v", r.Body)
	}
	if r = get(h, fin, "/v1/partners?q=hasan"); len(kgData(r)) != 1 {
		t.Fatalf("q=hasan: %v", r.Body)
	}
	if r = get(h, fin, "/v1/partners?q=yusuf"); len(kgData(r)) != 1 { // cari lewat PIC "Yusuf" juga
		t.Fatalf("q=yusuf: %v", r.Body)
	}
	if r = get(h, fin, "/v1/partners?status=settled"); len(kgData(r)) != 1 || row(r, 0)["name"] != "Ibu Ratna" {
		t.Fatalf("status=settled: %v", r.Body)
	}
	if r = get(h, fin, "/v1/partners?sort=-name"); row(r, 0)["name"] != "Pak Yusuf" {
		t.Fatalf("sort=-name: %v", r.Body)
	}
	for _, p := range []string{"status=x", "sort=liability"} {
		if r := get(h, fin, "/v1/partners?"+p); r.Status != 400 {
			t.Errorf("%s mau 400, dapat %d", p, r.Status)
		}
	}
	// Paging 1 per halaman, kedua arah.
	for _, sort := range []string{"name", "-name"} {
		var got []string
		cursor := ""
		for i := 0; i < 5; i++ {
			path := "/v1/partners?limit=1&sort=" + sort
			if cursor != "" {
				path += "&cursor=" + cursor
			}
			r = get(h, fin, path)
			mustStatus(t, r, 200, "paging mitra")
			got = append(got, row(r, 0)["name"].(string))
			if pageOf(r)["has_more"] != true {
				break
			}
			cursor = pageOf(r)["next_cursor"].(string)
		}
		want := "Ibu Ratna,Pak Hasan,Pak Yusuf"
		if sort == "-name" {
			want = "Pak Yusuf,Pak Hasan,Ibu Ratna"
		}
		if strings.Join(got, ",") != want {
			t.Fatalf("paging %s: %v", sort, got)
		}
	}

	// Detail.
	r = get(h, fin, "/v1/partners/"+seedPartnerYusuf)
	mustStatus(t, r, 200, "detail")
	d := obj(r.Body, "data")
	pos := obj(d, "position")
	if d["liability_amount"].(float64) != 7_200_000 || pos["in_stock_count"].(float64) != 10 || pos["dead_count"].(float64) != 1 ||
		pos["total_weight_g"].(float64) != 367000 || pos["liability_amount"].(float64) != 7_200_000 ||
		strings.Join(strs(d["allowed_actions"]), ",") != "view_ledger" {
		t.Fatalf("detail: %v", d)
	}
	if r = get(h, fin, "/v1/partners/"+seedPartnerRatna); obj(r.Body, "data")["pen_names"] == nil {
		t.Fatalf("pen_names harus [] bukan null: %v", r.Body)
	}

	// Ternak aktif (port): paging + sort.
	r = get(h, fin, "/v1/partners/"+seedPartnerYusuf+"/livestock?limit=2")
	mustStatus(t, r, 200, "ternak")
	if len(kgData(r)) != 2 || pageOf(r)["total"].(float64) != 3 || pageOf(r)["has_more"] != true || row(r, 0)["eartag"] != "DMB-0090" ||
		row(r, 0)["last_weight_g"].(float64) != 38500 || row(r, 0)["entry_date"] != "2026-09-02" || row(r, 0)["pen_name"] != "Kandang 2" {
		t.Fatalf("ternak hal 1: %v", r.Body)
	}
	r2 := get(h, fin, "/v1/partners/"+seedPartnerYusuf+"/livestock?limit=2&cursor="+pageOf(r)["next_cursor"].(string))
	if len(kgData(r2)) != 1 || row(r2, 0)["eartag"] != "DMB-0092" || pageOf(r2)["has_more"] != false {
		t.Fatalf("ternak hal 2: %v", r2.Body)
	}
	if r = get(h, fin, "/v1/partners/"+seedPartnerYusuf+"/livestock?sort=-eartag"); row(r, 0)["eartag"] != "DMB-0092" {
		t.Fatalf("ternak -eartag: %v", r.Body)
	}
	if r = get(h, fin, "/v1/partners/"+seedPartnerRatna+"/livestock"); r.Status != 200 || len(kgData(r)) != 0 || kgData(r) == nil {
		t.Fatalf("ternak kosong: %v", r.Body)
	}
	if r = get(h, fin, "/v1/partners/"+seedPartnerYusuf+"/livestock?sort=weight"); r.Status != 400 {
		t.Fatalf("sort salah mau 400, dapat %d", r.Status)
	}

	// Kontrak: terbaru dulu; rasio; statistik dari port.
	r = get(h, fin, "/v1/partners/"+seedPartnerHasan+"/contracts")
	mustStatus(t, r, 200, "kontrak")
	c0, c1 := row(r, 0), row(r, 1)
	if c0["number"] != "KTR-2026-0007" || c0["status"] != "active" || obj(c0, "share_ratio")["first"].(float64) != 60 || obj(c0, "share_ratio")["second"].(float64) != 40 ||
		c0["start_date"] != "2026-09-01" || c0["end_date"] != "2026-12-31" || c0["livestock_count"].(float64) != 12 || c0["active_livestock_count"].(float64) != 12 ||
		strings.Join(strs(c0["pen_names"]), ",") != "Kandang 1,Kandang 3" {
		t.Fatalf("kontrak 0: %v", c0)
	}
	if c1["number"] != "KTR-2026-0002" || c1["status"] != "completed" || c1["active_livestock_count"].(float64) != 0 || c1["livestock_count"].(float64) != 30 {
		t.Fatalf("kontrak 1: %v", c1)
	}
	if r = get(h, fin, "/v1/partners/"+seedPartnerYusuf+"/contracts"); row(r, 0)["share_ratio"] != nil {
		t.Fatalf("custody tanpa rasio: %v", r.Body)
	}
	r = get(h, fin, "/v1/partners/"+seedPartnerHasan+"/contracts?limit=1")
	r2 = get(h, fin, "/v1/partners/"+seedPartnerHasan+"/contracts?limit=1&cursor="+pageOf(r)["next_cursor"].(string))
	if row(r, 0)["number"] != "KTR-2026-0007" || row(r2, 0)["number"] != "KTR-2026-0002" || pageOf(r2)["has_more"] != false {
		t.Fatalf("paging kontrak: %v / %v", r.Body, r2.Body)
	}

	// Ledger: terbaru di atas, saldo berjalan dari server.
	r = get(h, fin, "/v1/partners/"+seedPartnerHasan+"/ledger")
	mustStatus(t, r, 200, "ledger")
	l0, l1 := row(r, 0), row(r, 1)
	sm := obj(r.Body, "summary")
	if l0["date"] != "2026-10-29" || l0["direction"] != "decrease" || l0["amount"].(float64) != 5_000_000 || l0["balance_after_amount"].(float64) != 15_000_000 ||
		l1["direction"] != "increase" || l1["balance_after_amount"].(float64) != 20_000_000 || sm["balance_amount"].(float64) != 15_000_000 || sm["entry_count"].(float64) != 2 {
		t.Fatalf("ledger: %v", r.Body)
	}
	r = get(h, fin, "/v1/partners/"+seedPartnerYusuf+"/ledger?limit=2")
	r2 = get(h, fin, "/v1/partners/"+seedPartnerYusuf+"/ledger?limit=2&cursor="+pageOf(r)["next_cursor"].(string))
	if row(r, 0)["description"] != "Bagi hasil siklus Oktober" || row(r, 1)["direction"] != "decrease" || len(kgData(r2)) != 1 || row(r2, 0)["balance_after_amount"].(float64) != 6_000_000 ||
		obj(r2.Body, "summary")["entry_count"].(float64) != 3 {
		t.Fatalf("paging ledger: %v / %v", r.Body, r2.Body)
	}
	if r = get(h, fin, "/v1/partners/"+seedPartnerRatna+"/ledger"); r.Status != 200 || len(kgData(r)) != 0 || obj(r.Body, "summary")["balance_amount"].(float64) != 0 {
		t.Fatalf("ledger kosong: %v", r.Body)
	}

	// 404: id tak ada, bukan UUID, dan mitra farm lain.
	other := id.New()
	foreign := id.New()
	if _, err := h.app.DB.Pool().Exec(context.Background(), `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Lain', 'L')`, other); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.Pool().Exec(context.Background(), `INSERT INTO partners (id, farm_id, name, scheme) VALUES ($1, $2, 'Mitra Farm Lain', 'custody')`, foreign, other); err != nil {
		t.Fatal(err)
	}
	for _, pid := range []string{id.New(), "bukan-uuid", foreign} {
		for _, sub := range []string{"", "/livestock", "/contracts", "/ledger"} {
			if r := get(h, fin, "/v1/partners/"+pid+sub); r.Status != 404 || errCode(r) != "not_found" {
				t.Errorf("%s%s mau 404 not_found, dapat %d %s", pid, sub, r.Status, errCode(r))
			}
		}
	}
	if r = get(h, fin, "/v1/partners"); pageOf(r)["total"].(float64) != 3 || obj(r.Body, "summary")["partner_count"].(float64) != 3 {
		t.Fatalf("mitra farm lain bocor: %v", r.Body)
	}
	if r = get(h, fin, "/v1/lookups/partners"); strings.Contains(rawJSON(r), "Farm Lain") {
		t.Fatalf("lookup membocorkan mitra farm lain")
	}
}

// Farm Manager: partner.view tanpa finance.view → tanpa satu pun nilai rupiah, tab Ledger tidak ada.
func TestKeuanganMitraTanpaUang(t *testing.T) {
	withFakePorts(t)
	h := newHarness(t)
	mgr := h.login("manager@afms.test")

	for _, path := range []string{"/v1/partners", "/v1/partners/" + seedPartnerHasan, "/v1/partners/" + seedPartnerHasan + "/contracts",
		"/v1/partners/" + seedPartnerYusuf + "/livestock", "/v1/lookups/partners"} {
		r := get(h, mgr, path)
		mustStatus(t, r, 200, path)
		raw := rawJSON(r)
		for _, forbidden := range []string{"liability", "balance", "amount"} {
			if strings.Contains(raw, forbidden) {
				t.Errorf("%s memuat %q tanpa finance.view: %s", path, forbidden, raw)
			}
		}
	}
	r := get(h, mgr, "/v1/partners/"+seedPartnerHasan)
	d := obj(r.Body, "data")
	if acts, ok := d["allowed_actions"].([]any); !ok || len(acts) != 0 {
		t.Fatalf("allowed_actions harus [] : %v", d["allowed_actions"])
	}
	if _, ok := obj(d, "position")["liability_amount"]; ok || obj(d, "position")["in_stock_count"].(float64) != 12 {
		t.Fatalf("position: %v", d["position"])
	}
	// Ringkasan daftar tetap memuat hitungan non-rupiah.
	r = get(h, mgr, "/v1/partners")
	if s := obj(r.Body, "summary"); s["partner_count"].(float64) != 3 || s["livestock_in_stock_count"].(float64) != 22 {
		t.Fatalf("ringkasan: %v", s)
	}
	// Ledger: 403 (butuh finance.view DAN partner.view).
	if r := get(h, mgr, "/v1/partners/"+seedPartnerHasan+"/ledger"); r.Status != 403 || errCode(r) != "forbidden" {
		t.Fatalf("ledger manager mau 403, dapat %d %s", r.Status, errCode(r))
	}
}

// ABK (tanpa partner.view dan finance.view) ditolak di semua endpoint modul; Farm Manager ditolak di yang berduit.
func TestKeuanganOtorisasi(t *testing.T) {
	h := newHarness(t)
	abk, mgr, fin := h.login("abk@afms.test"), h.login("manager@afms.test"), h.login("finance@afms.test")
	all := []string{"/v1/revenues", "/v1/profitability", "/v1/partners", "/v1/partners/" + seedPartnerHasan, "/v1/partners/" + seedPartnerHasan + "/livestock",
		"/v1/partners/" + seedPartnerHasan + "/contracts", "/v1/partners/" + seedPartnerHasan + "/ledger", "/v1/lookups/expense-categories", "/v1/lookups/partners"}
	moneyOnly := map[string]bool{"/v1/revenues": true, "/v1/profitability": true, "/v1/partners/" + seedPartnerHasan + "/ledger": true, "/v1/lookups/expense-categories": true}
	for _, p := range all {
		if r := get(h, abk, p); r.Status != 403 || errCode(r) != "forbidden" || len(r.Body["error"].(map[string]any)) == 0 || r.Body["data"] != nil {
			t.Errorf("abk %s mau 403 tanpa data, dapat %d", p, r.Status)
		}
		if r := get(h, fin, p); r.Status != 200 {
			t.Errorf("finance %s mau 200, dapat %d", p, r.Status)
		}
		r := get(h, mgr, p)
		if moneyOnly[p] && r.Status != 403 || !moneyOnly[p] && r.Status != 200 {
			t.Errorf("manager %s: status %d", p, r.Status)
		}
		if r := get(h, "", p); r.Status != 401 {
			t.Errorf("tanpa token %s mau 401, dapat %d", p, r.Status)
		}
	}
}

// ---- Lookup ----

func TestKeuanganLookup(t *testing.T) {
	h := newHarness(t)
	fin := h.login("finance@afms.test")

	r := get(h, fin, "/v1/lookups/expense-categories")
	mustStatus(t, r, 200, "kategori")
	// Urutan master: kelompok menurut enum, lalu nama.
	got := strings.Join(labels(r), "|")
	want := "Pembelian Ternak|Pakan|Obat-obatan|Vaksin|Jasa Pemotongan|Packaging|Transport|Transportasi|Gaji ABK / Karyawan|Listrik & Air|Maintenance|Operasional Kandang|Biaya Lain-lain"
	if got != want {
		t.Fatalf("urutan kategori:\n%s\n%s", got, want)
	}
	vaksin := row(r, 3)
	if vaksin["sublabel"] != "Obat & Vaksin" || vaksin["group"] != "medical" || vaksin["disabled"] != false {
		t.Fatalf("butir: %v", vaksin)
	}
	if pageOf(r)["total"].(float64) != 13 || r.Body["summary"] != nil {
		t.Fatalf("page/summary: %v", r.Body)
	}
	if r = get(h, fin, "/v1/lookups/expense-categories?group=operational"); strings.Join(labels(r), "|") != "Listrik & Air|Maintenance|Operasional Kandang" {
		t.Fatalf("group: %v", labels(r))
	}
	if r = get(h, fin, "/v1/lookups/expense-categories?q=zzz"); len(kgData(r)) != 0 || kgData(r) == nil || pageOf(r)["total"].(float64) != 0 {
		t.Fatalf("q kosong: %v", r.Body)
	}
	if r = get(h, fin, "/v1/lookups/expense-categories?q=pak"); strings.Join(labels(r), "|") != "Pakan" {
		t.Fatalf("q=pak: %v", labels(r))
	}
	if r = get(h, fin, "/v1/lookups/expense-categories?group=ngawur"); r.Status != 400 {
		t.Fatalf("group salah mau 400, dapat %d", r.Status)
	}
	// Paging offset.
	var all []string
	cursor := ""
	for i := 0; i < 10; i++ {
		path := "/v1/lookups/expense-categories?limit=5"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		r = get(h, fin, path)
		all = append(all, labels(r)...)
		if pageOf(r)["has_more"] != true {
			break
		}
		cursor = pageOf(r)["next_cursor"].(string)
	}
	if strings.Join(all, "|") != want {
		t.Fatalf("paging lookup: %v", all)
	}

	// Kategori nonaktif & farm lain tidak muncul.
	if _, err := h.app.DB.Pool().Exec(context.Background(), `UPDATE expense_categories SET is_active = false WHERE name = 'Maintenance'`); err != nil {
		t.Fatal(err)
	}
	if r = get(h, fin, "/v1/lookups/expense-categories?group=operational"); strings.Contains(strings.Join(labels(r), "|"), "Maintenance") {
		t.Fatalf("kategori nonaktif tampil")
	}

	// Mitra: bawaan active.
	r = get(h, fin, "/v1/lookups/partners")
	mustStatus(t, r, 200, "mitra")
	if strings.Join(labels(r), "|") != "Pak Hasan|Pak Yusuf" || row(r, 0)["sublabel"] != "Bagi hasil" || row(r, 0)["scheme"] != "profit_sharing" || row(r, 1)["sublabel"] != "Titip ternak" {
		t.Fatalf("lookup mitra: %v", r.Body)
	}
	if r = get(h, fin, "/v1/lookups/partners?status=settled"); strings.Join(labels(r), "|") != "Ibu Ratna" {
		t.Fatalf("settled: %v", labels(r))
	}
	if r = get(h, fin, "/v1/lookups/partners?q=zzz"); len(kgData(r)) != 0 {
		t.Fatalf("q=zzz: %v", r.Body)
	}
	if r = get(h, fin, "/v1/lookups/partners?status=batal"); r.Status != 400 {
		t.Fatalf("status salah mau 400, dapat %d", r.Status)
	}
}

// ---- Rute & seed ----

func TestKeuanganRuteTerdaftarDanSeedIdempoten(t *testing.T) {
	h := newHarness(t)
	mine := map[string]bool{
		"GET /v1/revenues": true, "GET /v1/profitability": true, "GET /v1/partners": true, "GET /v1/partners/{id}": true,
		"GET /v1/partners/{id}/livestock": true, "GET /v1/partners/{id}/contracts": true, "GET /v1/partners/{id}/ledger": true,
		"GET /v1/lookups/expense-categories": true, "GET /v1/lookups/partners": true,
	}
	n := 0
	for _, rt := range designedRoutes {
		if mine[rt.Method+" "+rt.Path] {
			n++
			if !h.app.Router.Implemented(rt) {
				t.Errorf("%s %s belum terimplementasi", rt.Method, rt.Path)
			}
		}
	}
	if n != len(mine) {
		t.Fatalf("rute modul di desain: %d, mau %d", n, len(mine))
	}

	count := func() (int, int, int, int) {
		var a, b, c, e int
		_ = h.app.DB.Pool().QueryRow(context.Background(), `SELECT (SELECT count(*) FROM partners), (SELECT count(*) FROM partner_ledger_entries),
			(SELECT count(*) FROM revenues), (SELECT count(*) FROM expense_categories)`).Scan(&a, &b, &c, &e)
		return a, b, c, e
	}
	a1, b1, c1, e1 := count()
	if err := h.app.DB.InTx(context.Background(), func(ctx context.Context) error { return seedKeuangan(ctx, h.app.DB) }); err != nil {
		t.Fatal(err)
	}
	if a2, b2, c2, e2 := count(); a1 != a2 || b1 != b2 || c1 != c2 || e1 != e2 || a1 != 3 || b1 != 5 || c1 != 1 { // pendapatan: hanya 1 manual (pendapatan-invoice tak di-seed; lihat kgSeedInvoiceRevenues)
		t.Fatalf("seed tidak idempoten: %d/%d/%d/%d → %d/%d/%d/%d", a1, b1, c1, e1, a2, b2, c2, e2)
	}
}
