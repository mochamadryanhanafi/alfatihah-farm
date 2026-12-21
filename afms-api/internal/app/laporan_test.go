package app

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// ---- pembantu (awalan lp) ----------------------------------------------------------------

func (e *lpEnv) get(tok, path string) resp { return e.do("GET", path, tok, nil, nil) }

func lpData(t *testing.T, r resp) map[string]any {
	t.Helper()
	d, _ := r.Body["data"].(map[string]any)
	if d == nil {
		t.Fatalf("tanpa data: status %d body %v", r.Status, r.Body)
	}
	return d
}

func lpColIdx(d map[string]any, key string) int {
	for i, c := range d["columns"].([]any) {
		if c.(map[string]any)["key"] == key {
			return i
		}
	}
	return -1
}

func lpCols(d map[string]any) []string {
	var out []string
	for _, c := range d["columns"].([]any) {
		out = append(out, c.(map[string]any)["key"].(string))
	}
	return out
}

func lpRows(d map[string]any) [][]any {
	var out [][]any
	for _, r := range d["rows"].([]any) {
		out = append(out, r.(map[string]any)["cells"].([]any))
	}
	return out
}

// lpRow mengembalikan baris pertama yang kolom key-nya == val.
func lpRow(t *testing.T, d map[string]any, key string, val any) []any {
	t.Helper()
	i := lpColIdx(d, key)
	if i < 0 {
		t.Fatalf("kolom %q tidak ada: %v", key, lpCols(d))
	}
	for _, r := range lpRows(d) {
		if r[i] == val {
			return r
		}
	}
	t.Fatalf("baris %s=%v tidak ditemukan di %v", key, val, lpRows(d))
	return nil
}

func lpNum(t *testing.T, d map[string]any, row []any, key string) float64 {
	t.Helper()
	i := lpColIdx(d, key)
	if i < 0 {
		t.Fatalf("kolom %q tidak ada: %v", key, lpCols(d))
	}
	if row[i] == nil {
		t.Fatalf("sel %q null", key)
	}
	return row[i].(float64)
}

func lpKPI(t *testing.T, d map[string]any, key string) map[string]any {
	t.Helper()
	for _, k := range d["kpis"].([]any) {
		if m := k.(map[string]any); m["key"] == key {
			return m
		}
	}
	return nil
}

func (e *lpEnv) report(tok, id, query string) map[string]any {
	e.t.Helper()
	path := "/v1/reports/" + id
	if query != "" {
		path += "?" + query
	}
	r := e.get(tok, path)
	if r.Status != 200 {
		e.t.Fatalf("GET %s: %d %v", path, r.Status, r.Body)
	}
	return lpData(e.t, r)
}

func (e *lpEnv) tokens() (su, mgr, fin, abk string) {
	return e.login("superadmin@afms.test"), e.login("manager@afms.test"), e.login("finance@afms.test"), e.login("abk@afms.test")
}

const lpWide = "period=custom&from=2000-01-01&to=2100-01-01"

// ---- katalog & izin ------------------------------------------------------------------------

func TestLpKatalogPerPeran(t *testing.T) {
	e := lpNewEnv(t)
	su, mgr, fin, abk := e.tokens()
	ids := func(tok string) map[string]bool {
		r := e.get(tok, "/v1/reports")
		if r.Status != 200 {
			t.Fatalf("katalog: %d %v", r.Status, r.Body)
		}
		out := map[string]bool{}
		for _, it := range r.Body["data"].([]any) {
			m := it.(map[string]any)
			out[m["id"].(string)] = true
			if m["title"] == "" || m["description"] == "" || m["group"] == "" || m["can_export"] != true {
				t.Errorf("butir katalog tidak lengkap: %v", m)
			}
		}
		sum := r.Body["summary"].(map[string]any)
		if int(sum["total_count"].(float64)) != len(out) || int(r.Body["page"].(map[string]any)["total"].(float64)) != len(out) {
			t.Errorf("ringkasan tidak cocok: %v", sum)
		}
		return out
	}
	if got := ids(su); len(got) != 44 || !got["audit-trail"] || !got["profit-loss"] {
		t.Errorf("super admin harus 44 laporan, dapat %d", len(got))
	}
	// Finance: 43 (tanpa Audit Trail — izin audit.view belum diberikan).
	fi := ids(fin)
	if len(fi) != 43 || fi["audit-trail"] || !fi["payroll"] || !fi["partner-settlements"] {
		t.Errorf("finance: %d laporan, audit-trail=%v", len(fi), fi["audit-trail"])
	}
	// Farm Manager tak punya finance.view: tanpa audit-trail dan 7 laporan serba-rupiah → 36 (lihat ambiguitas §6 no. 2).
	fm := ids(mgr)
	if len(fm) != 36 {
		t.Errorf("manager: mau 36, dapat %d", len(fm))
	}
	for _, hidden := range []string{"audit-trail", "expenses", "revenues", "profit-loss", "profit-loss-batch-history", "payments", "receivables-aging", "partner-settlements"} {
		if fm[hidden] {
			t.Errorf("manager tidak boleh melihat %s", hidden)
		}
	}
	for _, shown := range []string{"invoices", "payroll", "variance", "partners", "livestock-population"} {
		if !fm[shown] {
			t.Errorf("manager harus melihat %s", shown)
		}
	}
	// Urutan: kelompok lalu katalog.
	r := e.get(su, "/v1/reports")
	first := r.Body["data"].([]any)[0].(map[string]any)
	if first["id"] != "livestock-population" {
		t.Errorf("butir pertama: %v", first)
	}
	// ABK: 403 di ketiga endpoint.
	if r := e.get(abk, "/v1/reports"); r.Status != 403 {
		t.Errorf("abk list: %d", r.Status)
	}
	if r := e.get(abk, "/v1/reports/invoices"); r.Status != 403 {
		t.Errorf("abk run: %d", r.Status)
	}
	r = e.do("POST", "/v1/reports/invoices/exports", abk, map[string]any{"format": "csv", "period": "all"}, map[string]string{"Idempotency-Key": "lp-abk-1"})
	if r.Status != 403 {
		t.Errorf("abk export: %d", r.Status)
	}
	// Laporan terlarang / tak dikenal → 404 (bukan 403).
	for _, c := range []struct{ tok, id string }{{mgr, "expenses"}, {mgr, "audit-trail"}, {fin, "audit-trail"}, {su, "tidak-ada"}} {
		if r := e.get(c.tok, "/v1/reports/"+c.id); r.Status != 404 || errCode(r) != "not_found" {
			t.Errorf("%s: mau 404 not_found, dapat %d %s", c.id, r.Status, errCode(r))
		}
	}
	r = e.do("POST", "/v1/reports/expenses/exports", mgr, map[string]any{"format": "csv", "period": "all"}, map[string]string{"Idempotency-Key": "lp-mgr-1"})
	if r.Status != 404 {
		t.Errorf("manager export laporan terlarang: %d", r.Status)
	}
	// Tanpa autentikasi.
	if r := e.get("", "/v1/reports"); r.Status != 401 {
		t.Errorf("tanpa token: %d", r.Status)
	}
}

// ---- seluruh laporan dijalankan ------------------------------------------------------------

func TestLpSemuaLaporanBerjalan(t *testing.T) {
	e := lpNewEnv(t)
	su, mgr, fin, _ := e.tokens()
	for role, tok := range map[string]string{"super": su, "manager": mgr, "finance": fin} {
		list := e.get(tok, "/v1/reports")
		for _, it := range list.Body["data"].([]any) {
			id := it.(map[string]any)["id"].(string)
			qs := []string{"period=all", lpWide}
			if role == "super" {
				qs = []string{"", "period=all", lpWide, "period=today", "period=this_week", "period=this_year"}
			}
			for _, q := range qs {
				d := e.report(tok, id, q)
				cols := d["columns"].([]any)
				if len(cols) == 0 || d["id"] != id || d["title"] == "" || d["group"] == "" {
					t.Fatalf("%s/%s: definisi rusak", role, id)
				}
				rows := lpRows(d)
				for _, r := range rows {
					if len(r) != len(cols) {
						t.Fatalf("%s/%s: baris %d sel, %d kolom", role, id, len(r), len(cols))
					}
				}
				if int(d["row_count"].(float64)) != len(rows) || d["is_truncated"] != false || int(d["total_row_count"].(float64)) != len(rows) {
					t.Fatalf("%s/%s: hitungan baris salah", role, id)
				}
				if tot, ok := d["totals"].([]any); ok && len(tot) != len(cols) {
					t.Fatalf("%s/%s: totals %d vs kolom %d", role, id, len(tot), len(cols))
				}
				if len(rows) == 0 && d["totals"] != nil {
					t.Fatalf("%s/%s: tanpa data → totals harus null", role, id)
				}
				if len(d["kpis"].([]any)) == 0 && role == "super" {
					t.Fatalf("%s/%s: tanpa KPI", role, id)
				}
				if q == "period=all" && (d["period_from"] != nil || d["period_to"] != nil) {
					t.Fatalf("%s/%s: period=all → period_from/to null", role, id)
				}
				// Penyembunyian 💰: peran tanpa finance.view hanya boleh melihat kolom uang di laporan gaji (payroll.view).
				if role == "manager" {
					for _, c := range cols {
						if c.(map[string]any)["type"] == "money" && id != "payroll" {
							t.Fatalf("manager menerima kolom uang %v di %s", c, id)
						}
					}
					for _, k := range d["kpis"].([]any) {
						if k.(map[string]any)["type"] == "money" && id != "payroll" {
							t.Fatalf("manager menerima KPI uang %v di %s", k, id)
						}
					}
				}
			}
			// Setiap saringan dicoba dengan nilai valid (memastikan SQL saringan benar).
			d := e.report(tok, id, "")
			for _, f := range d["filters"].([]any) {
				fm := f.(map[string]any)
				var val string
				switch fm["type"] {
				case "select":
					val = fm["options"].([]any)[0].(map[string]any)["value"].(string)
				case "boolean":
					val = "true"
				default:
					val = lpID(999)
				}
				dd := e.report(tok, id, lpWide+"&"+fm["key"].(string)+"="+val)
				act := dd["active_filters"].([]any)
				if len(act) != 1 || act[0].(map[string]any)["key"] != fm["key"] || act[0].(map[string]any)["value_label"] == "" {
					t.Errorf("%s/%s: active_filters salah: %v", role, id, act)
				}
			}
		}
	}
}

// ---- nilai laporan -------------------------------------------------------------------------

func TestLpNilaiLaporan(t *testing.T) {
	e := lpNewEnv(t)
	su, _, _, _ := e.tokens()
	rng := fmt.Sprintf("period=custom&from=%s&to=%s", lpDay(e.d(8)), lpDay(e.today))

	// Populasi per kandang (periode d-8 … hari ini).
	d := e.report(su, "livestock-population", rng)
	p1, p2 := lpRow(t, d, "pen", "Kandang LP1"), lpRow(t, d, "pen", "Kandang LP2")
	for _, c := range []struct {
		row                              []any
		opening, in, transfer, out, last float64
	}{{p1, 4, 0, -1, 2, 1}, {p2, 1, 0, 1, 1, 1}} {
		got := []float64{lpNum(t, d, c.row, "opening"), lpNum(t, d, c.row, "in"), lpNum(t, d, c.row, "transfer"), lpNum(t, d, c.row, "out"), lpNum(t, d, c.row, "closing")}
		want := []float64{c.opening, c.in, c.transfer, c.out, c.last}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("populasi %v: mau %v dapat %v", c.row[0], want, got)
		}
		if got[0]+got[1]+got[2]-got[3] != got[4] {
			t.Errorf("persamaan populasi tidak seimbang: %v", got)
		}
	}
	// Seluruh periode: masuk 4 di LP1.
	d = e.report(su, "livestock-population", "period=all")
	if r := lpRow(t, d, "pen", "Kandang LP1"); lpNum(t, d, r, "in") != 4 || lpNum(t, d, r, "opening") != 0 || lpNum(t, d, r, "closing") != 1 {
		t.Errorf("populasi (semua): %v", r)
	}
	d = e.report(su, "livestock-population-by-block", rng)
	if r := lpRow(t, d, "block", "A1LP"); lpNum(t, d, r, "closing") != 1 || lpNum(t, d, r, "capacity") != 10 || lpNum(t, d, r, "transfer") != -1 {
		t.Errorf("populasi blok A1: %v", r)
	}

	// Ternak masuk, keluar, kematian.
	d = e.report(su, "livestock-entries", "period=all&origin=partner_consignment")
	if rows := lpRows(d); len(rows) != 1 || rows[0][lpColIdx(d, "eartag")] != "LP-002" || rows[0][lpColIdx(d, "source")] != "Mitra LP" {
		t.Errorf("ternak masuk (titipan): %v", rows)
	}
	d = e.report(su, "livestock-exits", "period=all")
	if k := lpKPI(t, d, "dead"); k["value"].(float64) < 1 {
		t.Errorf("KPI mati: %v", k)
	}
	if r := lpRow(t, d, "eartag", "LP-003"); r[lpColIdx(d, "category")] != "sold" || lpNum(t, d, r, "exit_weight") != 38000 {
		t.Errorf("keluar LP-003: %v", r)
	}
	d = e.report(su, "livestock-mortality", "period=all")
	if r := lpRow(t, d, "eartag", "LP-004"); lpNum(t, d, r, "loss") != 1500000 || r[lpColIdx(d, "pen")] != "Kandang LP1" {
		t.Errorf("kematian: %v", r)
	}
	if k := lpKPI(t, d, "loss"); k["tone"] != "danger" || k["value"].(float64) < 1500000 {
		t.Errorf("KPI kerugian: %v", k)
	}

	// Pertumbuhan: LP-001 awal 30.000 g (d-12) → 36.500 g (d-1): +6.500 g selama 11 hari.
	d = e.report(su, "weight-growth", rng)
	r := lpRow(t, d, "eartag", "LP-001")
	if lpNum(t, d, r, "start_weight") != 30000 || lpNum(t, d, r, "end_weight") != 36500 || lpNum(t, d, r, "gain") != 6500 || lpNum(t, d, r, "days") != 11 {
		t.Errorf("pertumbuhan LP-001: %v", r)
	}
	if adg := lpNum(t, d, r, "adg"); adg < 0.590 || adg > 0.592 {
		t.Errorf("ADG LP-001: %v", adg)
	}
	// Log timbang (periode d-8…): 3 catatan; selisih terhadap timbang sebelumnya; 1 tidak wajar.
	d = e.report(su, "weighing-log", rng)
	rows := lpRows(d)
	if len(rows) != 3 {
		t.Fatalf("log timbang: %d baris", len(rows))
	}
	if k := lpKPI(t, d, "unusual"); k["value"].(float64) != 1 || k["sub"] != "perlu verifikasi" {
		t.Errorf("KPI tidak wajar: %v", k)
	}
	if tot := d["totals"].([]any); tot[lpColIdx(d, "diff")].(float64) != 7500 { // 3000 + 3500 + 1000
		t.Errorf("total selisih: %v", tot)
	}
	// Filter Tidak Wajar.
	d = e.report(su, "weighing-log", rng+"&is_unusual=true")
	if len(lpRows(d)) != 1 {
		t.Errorf("filter tidak wajar: %d baris", len(lpRows(d)))
	}
	d = e.report(su, "weighing-session-comparison", "")
	r = lpRow(t, d, "eartag", "LP-001")
	if lpNum(t, d, r, "w1") != 36500 || lpNum(t, d, r, "w2") != 33000 || lpNum(t, d, r, "w3") != 30000 || lpNum(t, d, r, "diff") != 3500 {
		t.Errorf("sesi timbang LP-001: %v", r)
	}

	// Kesehatan, treatment, karantina.
	d = e.report(su, "livestock-health", "period=all&is_recovered=true")
	if r := lpRow(t, d, "eartag", "LP-002"); r[lpColIdx(d, "medicine")] != "Amoxicillin" || r[lpColIdx(d, "status_after")] != "quarantine" {
		t.Errorf("kesehatan: %v", r)
	}
	d = e.report(su, "treatments", "period=all")
	if r := lpRow(t, d, "treatment", "Suntik LP"); lpNum(t, d, r, "count") != 1 || r[lpColIdx(d, "medicines")] != "Amoxicillin" {
		t.Errorf("treatment: %v", r)
	}
	d = e.report(su, "quarantine", "period=all&status=cleared")
	if r := lpRow(t, d, "eartag", "LP-002"); lpNum(t, d, r, "days") != 2 || r[lpColIdx(d, "origin")] != "Kandang LP1" {
		t.Errorf("karantina: %v", r)
	}

	// Operasional.
	d = e.report(su, "pens", rng)
	if r := lpRow(t, d, "pen", "Kandang LP1"); lpNum(t, d, r, "capacity") != 10 || lpNum(t, d, r, "population") != 1 || lpNum(t, d, r, "utilization") != 10 || lpNum(t, d, r, "dead") != 1 {
		t.Errorf("kandang LP1: %v", r)
	}
	d = e.report(su, "pen-transfers", "period=all&type=animal")
	if r := lpRow(t, d, "number", "MUTASI-LP-0001"); r[lpColIdx(d, "source")] != "Kandang LP1 / A1LP" || r[lpColIdx(d, "dest")] != "Kandang LP2 / B1LP" {
		t.Errorf("mutasi: %v", r)
	}
	d = e.report(su, "shift-handovers", "period=all")
	if r := lpRow(t, d, "number", "SERAH-TERIMA-LP-0001"); lpNum(t, d, r, "diff") != -1 || r[lpColIdx(d, "giver")] != "ABK Contoh" || r[lpColIdx(d, "feed")] != "low" {
		t.Errorf("serah terima: %v", r)
	}
	d = e.report(su, "team-performance", rng)
	r = lpRow(t, d, "employee", "Agus LP")
	if lpNum(t, d, r, "total") != 2 || lpNum(t, d, r, "done") != 1 || lpNum(t, d, r, "on_time") != 1 || lpNum(t, d, r, "overdue") != 1 || lpNum(t, d, r, "completion") != 50 || lpNum(t, d, r, "punctuality") != 100 {
		t.Errorf("performa: %v", r)
	}
	d = e.report(su, "payroll", "period=all")
	r = lpRow(t, d, "employee", "Agus LP")
	if lpNum(t, d, r, "base") != 2000000 || lpNum(t, d, r, "deduction") != 100000 || lpNum(t, d, r, "total") != 2200000 || r[lpColIdx(d, "status")] != "paid" {
		t.Errorf("gaji: %v", r)
	}

	// Pakan.
	d = e.report(su, "feed", "period=all&pen_id="+lpP1)
	if rows := lpRows(d); len(rows) != 1 || lpNum(t, d, rows[0], "used") != 20 || lpNum(t, d, rows[0], "used_value") != 200000 {
		t.Errorf("pakan LP1: %v", rows)
	}
	d = e.report(su, "feed-stock-card", "period=all&item_id="+lpID(502))
	if rows := lpRows(d); len(rows) != 3 || lpNum(t, d, rows[0], "balance") != 100 || lpNum(t, d, rows[1], "opening") != 100 || lpNum(t, d, rows[2], "balance") != 70 {
		t.Errorf("kartu stok: %v", rows)
	}
	d = e.report(su, "feed-purchases", "period=all&payment_status=unpaid")
	if rows := lpRows(d); len(rows) != 2 || d["totals"].([]any)[lpColIdx(d, "amount")].(float64) != 1500000 {
		t.Errorf("pembelian pakan: %v / %v", rows, d["totals"])
	}
	if k := lpKPI(t, d, "unpaid"); k["value"].(float64) != 1500000 || k["tone"] != "warning" {
		t.Errorf("KPI belum dibayar: %v", k)
	}
	d = e.report(su, "feeding", "period=all&time_slot=morning")
	if rows := lpRows(d); len(rows) != 1 || rows[0][lpColIdx(d, "number")] != "PAKAN-LP-0001" {
		t.Errorf("pemberian pakan: %v", rows)
	}
	d = e.report(su, "feeding-daily", "period=all")
	if len(lpRows(d)) != 2 || d["totals"].([]any)[lpColIdx(d, "value")].(float64) != 300000 {
		t.Errorf("rekap harian: %v", d["totals"])
	}
	d = e.report(su, "feeding-monthly", "period=all")
	if n := len(lpRows(d)); n < 1 || n > 2 || d["totals"].([]any)[lpColIdx(d, "value")].(float64) != 300000 {
		t.Errorf("rekap bulanan: %v", d["totals"])
	}
	d = e.report(su, "feed-cost-by-batch", rng)
	r = lpRow(t, d, "pen", "Kandang LP1")
	if lpNum(t, d, r, "value") != 200000 || lpNum(t, d, r, "head") != 1 || lpNum(t, d, r, "per_head") != 200000 || lpNum(t, d, r, "gain") != 6500 {
		t.Errorf("biaya pakan LP1: %v", r)
	}
	if pk := lpNum(t, d, r, "per_kg"); pk != 30769 { // 200.000 / 6,5 kg
		t.Errorf("biaya per kg: %v", pk)
	}

	// Pemotongan & gudang.
	d = e.report(su, "slaughter", "period=all&status=completed")
	if r := lpRow(t, d, "number", "POTONG-LP-0001"); lpNum(t, d, r, "planned") != 1 || lpNum(t, d, r, "done") != 1 || lpNum(t, d, r, "live_weight") != 35000 || lpNum(t, d, r, "carcass_weight") != 18000 || lpNum(t, d, r, "fee") != 500000 {
		t.Errorf("pemotongan: %v", r)
	}
	d = e.report(su, "slaughter-yield", "period=all")
	if r := lpRow(t, d, "eartag", "LP-005"); lpNum(t, d, r, "shrink") != 17000 || lpNum(t, d, r, "yield") != 51.4 {
		t.Errorf("yield: %v", r)
	}
	d = e.report(su, "carcasses", "period=all&status=stored")
	if r := lpRow(t, d, "number", "KARKAS-LP-0001"); r[lpColIdx(d, "location")] != "R1-LP" {
		t.Errorf("karkas: %v", r)
	}
	d = e.report(su, "cold-storage-stock", "product_id="+lpID(545))
	r = lpRow(t, d, "number", "90001")
	if lpNum(t, d, r, "value") != 1440000 || lpNum(t, d, r, "weight") != 18000 || r[lpColIdx(d, "location")] != "Chiller LP / R1-LP" {
		t.Errorf("stok cold storage: %v", r)
	}
	d = e.report(su, "warehouse-movements", "period=all&type=receipt")
	if r := lpRow(t, d, "number", "90001"); lpNum(t, d, r, "weight_delta") != 18000 || r[lpColIdx(d, "to")] != "R1-LP" {
		t.Errorf("mutasi gudang: %v", r)
	}
	d = e.report(su, "expiry", "")
	if r := lpRow(t, d, "number", "90001"); r[lpColIdx(d, "status")] != "soon" || lpNum(t, d, r, "days_left") != 3 {
		t.Errorf("segera kedaluwarsa: %v", r)
	}
	if r := lpRow(t, d, "number", "90002"); r[lpColIdx(d, "status")] != "expired" || lpNum(t, d, r, "days_left") != -1 {
		t.Errorf("kedaluwarsa: %v", r)
	}
	d = e.report(su, "expiry", "status=expired")
	for _, r := range lpRows(d) {
		if r[lpColIdx(d, "status")] != "expired" {
			t.Errorf("filter expired: %v", r)
		}
	}
	d = e.report(su, "shipments", "period=all&customer_id="+lpCust)
	if r := lpRow(t, d, "number", "KIRIM-LP-0001"); lpNum(t, d, r, "sent_weight") != 70000 || lpNum(t, d, r, "weight_diff") != -2000 || r[lpColIdx(d, "has_variance")] != true {
		t.Errorf("pengiriman: %v", r)
	}

	// Penjualan & keuangan (farm lain tidak ikut).
	d = e.report(su, "invoices", "period=all&customer_id="+lpCust)
	if rows := lpRows(d); len(rows) != 2 {
		t.Fatalf("invoice (bawaan, tanpa batal): %d baris", len(rows))
	}
	r = lpRow(t, d, "number", "INV-LP-0001")
	if r[lpColIdx(d, "status")] != "overdue" || lpNum(t, d, r, "balance") != 4020000 || lpNum(t, d, r, "paid") != 1000000 {
		t.Errorf("INV-LP-0001: %v", r)
	}
	if r := lpRow(t, d, "number", "INV-LP-0002"); r[lpColIdx(d, "status")] != "paid" || lpNum(t, d, r, "balance") != 0 {
		t.Errorf("INV-LP-0002: %v", r)
	}
	for k, want := range map[string]float64{"invoice_count": 2, "total_amount": 7020000, "paid_amount": 3000000, "balance_amount": 4020000, "overdue_amount": 4020000} {
		if got := lpKPI(t, d, k); got == nil || got["value"].(float64) != want {
			t.Errorf("KPI %s: %v mau %v", k, got, want)
		}
	}
	if k := lpKPI(t, d, "overdue_amount"); k["sub"] != "1 invoice" || k["tone"] != "danger" {
		t.Errorf("KPI jatuh tempo: %v", k)
	}
	if dd := e.report(su, "invoices", "period=all&customer_id="+lpCust+"&status=all"); len(lpRows(dd)) != 3 {
		t.Errorf("status=all harus 3 baris")
	}
	if dd := e.report(su, "invoices", "period=all&customer_id="+lpCust+"&status=paid"); len(lpRows(dd)) != 1 {
		t.Errorf("status=paid")
	}
	if dd := e.report(su, "invoices", "period=all&customer_id="+lpCust+"&status=overdue"); len(lpRows(dd)) != 1 {
		t.Errorf("status=overdue")
	}
	// Farm lain tidak bocor.
	all := e.get(su, "/v1/reports/invoices?period=all&status=all")
	if strings.Contains(fmt.Sprint(all.Body), "INV-LAIN-9999") {
		t.Error("invoice farm lain bocor")
	}
	if got, want := lpKPI(t, lpData(t, all), "total_amount")["value"].(float64), float64(e.q(`SELECT COALESCE(SUM(total_amount),0) FROM invoices WHERE farm_id = $1 AND status <> 'cancelled'`, DevFarmID)); got != want {
		t.Errorf("total invoice %v ≠ SQL %v", got, want)
	}

	d = e.report(su, "sales", "period=all&customer_id="+lpCust)
	if len(lpRows(d)) != 3 || d["totals"].([]any)[lpColIdx(d, "subtotal")].(float64) != 7020000 || d["totals"].([]any)[lpColIdx(d, "weight")].(float64) != 38000 {
		t.Errorf("penjualan: %v", d["totals"])
	}
	d = e.report(su, "sales-batches", "period=all&customer_id="+lpCust)
	if rows := lpRows(d); len(rows) != 1 || rows[0][0] != "BATCH-LP-1" {
		t.Errorf("batch penjualan (tanpa draft): %v", rows)
	}
	d = e.report(su, "aqiqah-fertilizer", "period=all&kind=aqiqah&customer_id="+lpCust)
	if rows := lpRows(d); len(rows) != 1 || lpNum(t, d, rows[0], "subtotal") != 1600000 {
		t.Errorf("aqiqah: %v", rows)
	}
	d = e.report(su, "payments", "period=all&customer_id="+lpCust)
	if len(lpRows(d)) != 2 || d["totals"].([]any)[lpColIdx(d, "amount")].(float64) != 3000000 {
		t.Errorf("pembayaran (tanpa void): %v", d["totals"])
	}
	if dd := e.report(su, "payments", "period=all&customer_id="+lpCust+"&status=all"); len(lpRows(dd)) != 3 {
		t.Errorf("pembayaran status=all")
	}
	d = e.report(su, "receivables-aging", "customer_id="+lpCust)
	if rows := lpRows(d); len(rows) != 1 || lpNum(t, d, rows[0], "b1") != 4020000 || lpNum(t, d, rows[0], "balance") != 4020000 || lpNum(t, d, rows[0], "age") != 2 {
		t.Errorf("umur piutang: %v", rows)
	}
	d = e.report(su, "expenses", "period=all&group=operational")
	if r := lpRow(t, d, "number", "BIAYA-LP-0001"); lpNum(t, d, r, "amount") != 800000 || r[lpColIdx(d, "pen")] != "Kandang LP1" {
		t.Errorf("biaya: %v", r)
	}
	d = e.report(su, "expenses", "period=all")
	if got, want := lpKPI(t, d, "amount")["value"].(float64), float64(e.q(`SELECT COALESCE(SUM(amount),0) FROM expenses WHERE farm_id = $1 AND status = 'posted'`, DevFarmID)); got != want {
		t.Errorf("total biaya %v ≠ SQL %v", got, want)
	}
	if strings.Contains(fmt.Sprint(d["rows"]), "BIAYA-LAIN-9999") {
		t.Error("biaya farm lain bocor")
	}
	d = e.report(su, "revenues", "period=all&source=manual")
	if r := lpRow(t, d, "number", "REV-LP-0002"); lpNum(t, d, r, "amount") != 1000000 {
		t.Errorf("pendapatan: %v", r)
	}
	d = e.report(su, "profit-loss", "period=all")
	wantRev := float64(e.q(`SELECT COALESCE(SUM(total_amount),0) FROM revenues WHERE farm_id = $1 AND status = 'posted'`, DevFarmID))
	wantExp := float64(e.q(`SELECT COALESCE(SUM(amount),0) FROM expenses WHERE farm_id = $1 AND status = 'posted'`, DevFarmID))
	if got := lpKPI(t, d, "revenue")["value"].(float64); got != wantRev {
		t.Errorf("laba rugi pendapatan %v ≠ %v", got, wantRev)
	}
	if got := lpKPI(t, d, "expense")["value"].(float64); got != wantExp {
		t.Errorf("laba rugi biaya %v ≠ %v", got, wantExp)
	}
	if got := lpKPI(t, d, "profit")["value"].(float64); got != wantRev-wantExp {
		t.Errorf("laba %v ≠ %v", got, wantRev-wantExp)
	}
	last := lpRows(d)[len(lpRows(d))-1]
	if last[0] != "Laba / Rugi" || last[2].(float64) != wantRev-wantExp {
		t.Errorf("baris laba rugi terakhir: %v", last)
	}
	d = e.report(su, "profit-loss-batch-history", "period=all")
	r = lpRow(t, d, "batch", "BATCH-LP-1")
	if lpNum(t, d, r, "revenue") != 5020000 || lpNum(t, d, r, "cost") != 3000000 || lpNum(t, d, r, "profit") != 2020000 || lpNum(t, d, r, "margin") != 40.2 {
		t.Errorf("riwayat batch: %v", r)
	}

	// Mitra & kontrol.
	d = e.report(su, "partners", "period=all&scheme=custody")
	if r := lpRow(t, d, "name", "Mitra LP"); lpNum(t, d, r, "animals") != 1 || lpNum(t, d, r, "weight") != 29000 || lpNum(t, d, r, "expense") != 200000 {
		t.Errorf("mitra: %v", r)
	}
	d = e.report(su, "partner-settlements", "period=all&partner_id="+lpPart)
	if len(lpRows(d)) != 2 || lpKPI(t, d, "increase")["value"].(float64) != 500000 || lpKPI(t, d, "decrease")["value"].(float64) != 200000 {
		t.Errorf("settlement: %v", d["kpis"])
	}
	d = e.report(su, "variance", "period=all")
	lpRow(t, d, "ref", "SERAH-TERIMA-LP-0001")
	if r := lpRow(t, d, "ref", "KIRIM-LP-0001"); lpNum(t, d, r, "diff") != -1 || r[lpColIdx(d, "number")] != "SELISIH-LP-0001" {
		t.Errorf("selisih pengiriman: %v", r)
	}
	d = e.report(su, "audit-trail", "period=all")
	if r := lpRow(t, d, "action", "expense.create"); r[lpColIdx(d, "reason")] != "Koreksi" || r[lpColIdx(d, "label")] != "BIAYA-LP-0001" || r[lpColIdx(d, "user")] != "Farm Manager Contoh" {
		t.Errorf("audit trail: %v", r)
	}
}

// ---- 💰 ------------------------------------------------------------------------------------

func TestLpUangDisembunyikan(t *testing.T) {
	e := lpNewEnv(t)
	_, mgr, fin, _ := e.tokens()
	moneyKeys := []string{"subtotal", "extra", "total", "paid", "balance"}

	m := e.report(mgr, "invoices", "period=all")
	for _, k := range moneyKeys {
		if lpColIdx(m, k) >= 0 {
			t.Errorf("manager menerima kolom uang %s", k)
		}
	}
	if m["totals"] != nil {
		t.Errorf("totals uang bocor: %v", m["totals"])
	}
	for _, k := range []string{"total_amount", "paid_amount", "balance_amount", "overdue_amount"} {
		if lpKPI(t, m, k) != nil {
			t.Errorf("KPI uang %s bocor", k)
		}
	}
	if lpKPI(t, m, "invoice_count") == nil || len(lpRows(m)) < 2 {
		t.Errorf("KPI non-uang/baris harus tetap ada")
	}
	for _, r := range lpRows(m) {
		if len(r) != len(m["columns"].([]any)) {
			t.Fatal("sel tidak sejajar kolom")
		}
	}
	// Nada pada kolom uang tidak boleh bocor (kunci tone harus kolom tampil).
	for _, row := range m["rows"].([]any) {
		for k := range row.(map[string]any)["tones"].(map[string]any) {
			if lpColIdx(m, k) < 0 {
				t.Errorf("tone untuk kolom tersembunyi %s", k)
			}
		}
	}
	f := e.report(fin, "invoices", "period=all")
	for _, k := range moneyKeys {
		if lpColIdx(f, k) < 0 {
			t.Errorf("finance harus menerima kolom %s", k)
		}
	}
	// Gaji: dibuka oleh payroll.view (manager punya).
	if p := e.report(mgr, "payroll", "period=all"); lpColIdx(p, "total") < 0 {
		t.Error("manager (payroll.view) harus melihat kolom gaji")
	}
	// Pakan: kolom nilai disembunyikan untuk manager, kuantitas tetap.
	fd := e.report(mgr, "feed", "period=all")
	if lpColIdx(fd, "purchase_value") >= 0 || lpColIdx(fd, "used") < 0 {
		t.Errorf("laporan pakan manager: %v", lpCols(fd))
	}

	// Berkas ekspor juga bebas uang.
	r := e.do("POST", "/v1/reports/invoices/exports", mgr, map[string]any{"format": "csv", "period": "all"}, map[string]string{"Idempotency-Key": "lp-money-csv"})
	if r.Status != 201 {
		t.Fatalf("ekspor: %d %v", r.Status, r.Body)
	}
	body := e.download(r)
	head := strings.SplitN(strings.TrimPrefix(string(body), "\xEF\xBB\xBF"), "\n", 2)[0]
	for _, bad := range []string{"Subtotal", "Total", "Terbayar", "Sisa", "Biaya Tambahan"} {
		if strings.Contains(head, bad) {
			t.Errorf("CSV manager memuat kolom uang %q: %s", bad, head)
		}
	}
	if strings.Contains(string(body), "5020000") || strings.Contains(string(body), "4020000") {
		t.Error("nilai uang bocor di CSV")
	}
	rf := e.do("POST", "/v1/reports/invoices/exports", fin, map[string]any{"format": "csv", "period": "all"}, map[string]string{"Idempotency-Key": "lp-money-csv-fin"})
	if bf := e.download(rf); !strings.Contains(string(bf), "5020000") {
		t.Error("finance harus menerima nilai uang di CSV")
	}
}

// download mengambil berkas dari URL bertanda tangan lewat AdminToolsFileHandler.
func (e *lpEnv) download(r resp) []byte {
	e.t.Helper()
	if r.Status != 201 {
		e.t.Fatalf("ekspor: %d %v", r.Status, r.Body)
	}
	data := r.Body["data"].(map[string]any)
	u, err := url.Parse(data["url"].(string))
	if err != nil {
		e.t.Fatal(err)
	}
	req := httptest.NewRequest("GET", u.RequestURI(), nil)
	rec := httptest.NewRecorder()
	AdminToolsFileHandler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		e.t.Fatalf("unduh %s: %d %s", u.Path, rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != data["content_type"] || rec.Body.Len() != int(data["size"].(float64)) {
		e.t.Fatalf("tipe/ukuran tidak cocok: %s %d vs %v", rec.Header().Get("Content-Type"), rec.Body.Len(), data)
	}
	return rec.Body.Bytes()
}

// ---- parameter & galat ---------------------------------------------------------------------

func TestLpParameterDanGalat(t *testing.T) {
	e := lpNewEnv(t)
	su, _, _, _ := e.tokens()
	for _, q := range []string{
		"bukan_saringan=1", "status=ngawur", "period=kemarin", "period=custom", "period=custom&from=2026-02-01&to=2026-01-01",
		"is_unusual=mungkin", "pen_id=bukan-uuid", "period=custom&from=x&to=y",
	} {
		id := "invoices"
		if strings.HasPrefix(q, "is_unusual") || strings.HasPrefix(q, "pen_id") {
			id = "weighing-log"
		}
		if r := e.get(su, "/v1/reports/"+id+"?"+q); r.Status != 400 || errCode(r) != "bad_request" {
			t.Errorf("%s ?%s: mau 400 bad_request, dapat %d %s", id, q, r.Status, errCode(r))
		}
	}
	// Saringan milik laporan lain ditolak.
	if r := e.get(su, "/v1/reports/expenses?customer_id="+lpCust); r.Status != 400 {
		t.Errorf("saringan milik laporan lain: %d", r.Status)
	}
	// Nilai kosong = tidak dikirim.
	if r := e.get(su, "/v1/reports/invoices?customer_id=&status="); r.Status != 200 {
		t.Errorf("nilai kosong: %d", r.Status)
	}
	// Definisi saringan: lookup + depends_on + help.
	d := e.report(su, "weighing-log", "")
	var block map[string]any
	for _, f := range d["filters"].([]any) {
		if f.(map[string]any)["key"] == "block_id" {
			block = f.(map[string]any)
		}
	}
	if block == nil || block["depends_on"] != "pen_id" || block["lookup"] != "blocks" || block["type"] != "lookup" {
		t.Errorf("filter blok: %v", block)
	}
	inv := e.report(su, "invoices", "")
	for _, f := range inv["filters"].([]any) {
		if m := f.(map[string]any); m["key"] == "status" && (m["help"] == nil || m["default"] != nil) {
			t.Errorf("filter status invoice: %v", m)
		}
	}
	// Kolom status membawa opsi (label + nada).
	st := inv["columns"].([]any)[lpColIdx(inv, "status")].(map[string]any)
	if len(st["options"].([]any)) != 5 || st["options"].([]any)[0].(map[string]any)["tone"] == "" {
		t.Errorf("opsi status: %v", st)
	}
	// export: format pdf dengan batas, xlsx/csv tanpa batas.
	ex := inv["export"].(map[string]any)["formats"].([]any)
	if len(ex) != 3 || ex[0].(map[string]any)["max_rows"].(float64) != 3000 || ex[1].(map[string]any)["max_rows"] != nil {
		t.Errorf("export: %v", ex)
	}
	wl := e.report(su, "weighing-log", "")
	if wl["export"].(map[string]any)["formats"].([]any)[0].(map[string]any)["max_rows"].(float64) != 400 {
		t.Errorf("log timbang PDF maks 400 baris")
	}
}

func TestLpTerpotong500(t *testing.T) {
	e := lpNewEnv(t)
	su, _, _, _ := e.tokens()
	e.ex(`INSERT INTO audit_log (id, farm_id, user_id, action, entity_type, created_at)
		SELECT gen_random_uuid(), $1, $2, 'lp.massal', 'lp', now() - (g || ' seconds')::interval FROM generate_series(1, 640) g`, DevFarmID, lpUserManager)
	d := e.report(su, "audit-trail", "period=all")
	if d["is_truncated"] != true || d["row_count"].(float64) != 500 || len(lpRows(d)) != 500 || d["total_row_count"].(float64) < 641 {
		t.Fatalf("terpotong: row_count=%v total=%v trunc=%v", d["row_count"], d["total_row_count"], d["is_truncated"])
	}
	if lpKPI(t, d, "count")["value"].(float64) != d["total_row_count"].(float64) {
		t.Error("KPI harus mencakup seluruh data, bukan 500 baris")
	}
	// Ekspor CSV memuat SELURUH baris.
	r := e.do("POST", "/v1/reports/audit-trail/exports", su, map[string]any{"format": "csv", "period": "all"}, map[string]string{"Idempotency-Key": "lp-big-csv"})
	body := e.download(r)
	recs, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xEF\xBB\xBF")))).ReadAll()
	// Ekspor mencatat audit barunya sendiri, jadi jumlah baris ≥ total saat laporan dijalankan.
	if err != nil || len(recs)-1 < int(d["total_row_count"].(float64)) {
		t.Fatalf("CSV: %d baris (err %v), mau ≥ %v", len(recs)-1, err, d["total_row_count"])
	}
	if int(r.Body["data"].(map[string]any)["row_count"].(float64)) != len(recs)-1 {
		t.Error("row_count respons salah")
	}
}

// ---- ekspor --------------------------------------------------------------------------------

func TestLpEkspor(t *testing.T) {
	e := lpNewEnv(t)
	su, _, _, _ := e.tokens()
	post := func(tok, id string, body any, key string) resp {
		return e.do("POST", "/v1/reports/"+id+"/exports", tok, body, map[string]string{"Idempotency-Key": key})
	}
	// Validasi: semua galat sekaligus.
	r := post(su, "invoices", map[string]any{}, "lp-v1")
	if r.Status != 422 || errCode(r) != "validation_failed" {
		t.Fatalf("body kosong: %d %v", r.Status, r.Body)
	}
	fields := map[string]string{}
	for _, f := range r.Body["error"].(map[string]any)["fields"].([]any) {
		m := f.(map[string]any)
		fields[m["field"].(string)] = m["code"].(string) + "|" + m["message"].(string)
	}
	if fields["format"] != "not_allowed|Format tidak didukung untuk laporan ini." || fields["period"] != "invalid|Periode tidak valid." {
		t.Errorf("galat validasi: %v", fields)
	}
	r = post(su, "invoices", map[string]any{"format": "csv", "period": "custom"}, "lp-v2")
	if r.Status != 422 || !strings.Contains(fmt.Sprint(r.Body), "Tanggal Mulai dan Tanggal Akhir wajib diisi.") {
		t.Errorf("custom tanpa tanggal: %d %v", r.Status, r.Body)
	}
	r = post(su, "invoices", map[string]any{"format": "csv", "period": "all", "filters": map[string]any{"nope": "x", "status": "ngawur"}}, "lp-v3")
	if r.Status != 422 || !strings.Contains(fmt.Sprint(r.Body), "Saringan tidak dikenal.") || !strings.Contains(fmt.Sprint(r.Body), "filters.status") {
		t.Errorf("saringan: %d %v", r.Status, r.Body)
	}
	if r := post(su, "invoices", map[string]any{"format": "docx", "period": "all"}, "lp-v4"); r.Status != 422 {
		t.Errorf("format docx: %d", r.Status)
	}
	if r := post(su, "invoices", map[string]any{"format": "csv", "period": "all", "ekstra": 1}, "lp-v5"); r.Status != 400 {
		t.Errorf("field asing: %d", r.Status)
	}
	if r := post(su, "tidak-ada", map[string]any{"format": "csv", "period": "all"}, "lp-v6"); r.Status != 404 {
		t.Errorf("slug tak dikenal: %d", r.Status)
	}
	if r := e.do("POST", "/v1/reports/invoices/exports", su, map[string]any{"format": "csv", "period": "all"}, nil); r.Status != 400 && r.Status != 422 {
		t.Errorf("tanpa Idempotency-Key: %d", r.Status)
	}

	// CSV
	body := map[string]any{"format": "csv", "period": "all", "filters": map[string]any{"customer_id": lpCust}}
	r = post(su, "invoices", body, "lp-csv")
	if r.Status != 201 {
		t.Fatalf("CSV: %d %v", r.Status, r.Body)
	}
	data := r.Body["data"].(map[string]any)
	if data["filename"] != "laporan-invoice-semua.csv" || data["content_type"] != "text/csv; charset=utf-8" || data["row_count"].(float64) != 2 {
		t.Fatalf("CSV: %v", data)
	}
	exp, _ := data["expires_at"].(string)
	if exp == "" || !strings.HasSuffix(exp, "+07:00") {
		t.Errorf("expires_at: %q", exp)
	}
	csvBytes := e.download(r)
	recs, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(csvBytes, []byte("\xEF\xBB\xBF")))).ReadAll()
	if err != nil || len(recs) != 3 || recs[0][0] != "No. Invoice" {
		t.Fatalf("isi CSV: %v %v", recs, err)
	}
	// Replay dengan kunci sama → respons sama persis (tidak membuat berkas/audit baru).
	before := e.q(`SELECT COUNT(*) FROM audit_log WHERE action = 'export.export' AND entity_type = 'report'`)
	r2 := post(su, "invoices", body, "lp-csv")
	if r2.Status != 201 || r2.Body["data"].(map[string]any)["url"] != data["url"] {
		t.Errorf("replay: %d %v", r2.Status, r2.Body)
	}
	if after := e.q(`SELECT COUNT(*) FROM audit_log WHERE action = 'export.export' AND entity_type = 'report'`); after != before {
		t.Errorf("replay tidak boleh mengaudit ulang: %d → %d", before, after)
	}
	// Kunci beda → berkas baru + audit.
	r3 := post(su, "invoices", body, "lp-csv-2")
	if r3.Status != 201 || r3.Body["data"].(map[string]any)["url"] == data["url"] {
		t.Errorf("kunci baru harus membuat berkas baru")
	}
	if after := e.q(`SELECT COUNT(*) FROM audit_log WHERE action = 'export.export' AND entity_type = 'report'`); after != before+1 {
		t.Errorf("audit ekspor: %d → %d", before, after)
	}
	if n := e.q(`SELECT COUNT(*) FROM audit_log WHERE action = 'export.export' AND changes->>'report_id' = 'invoices' AND changes->>'format' = 'csv'`); n < 2 {
		t.Errorf("audit memuat report_id/format: %d", n)
	}

	// XLSX
	r = post(su, "invoices", map[string]any{"format": "xlsx", "period": "all"}, "lp-xlsx")
	xb := e.download(r)
	zr, err := zip.NewReader(bytes.NewReader(xb), int64(len(xb)))
	if err != nil {
		t.Fatalf("xlsx bukan zip: %v", err)
	}
	var sheet string
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			sheet = string(b)
		}
	}
	if !strings.Contains(sheet, "INV-LP-0001") || !strings.Contains(sheet, "<v>5020000</v>") || !strings.Contains(sheet, ">Total<") {
		t.Errorf("isi xlsx: %.300s", sheet)
	}
	if r.Body["data"].(map[string]any)["content_type"] != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Errorf("content-type xlsx")
	}

	// PDF
	r = post(su, "invoices", map[string]any{"format": "pdf", "period": "this_month"}, "lp-pdf")
	pb := e.download(r)
	if !bytes.HasPrefix(pb, []byte("%PDF-1.4")) || !bytes.HasSuffix(bytes.TrimSpace(pb), []byte("%%EOF")) || r.Body["data"].(map[string]any)["content_type"] != "application/pdf" {
		t.Errorf("pdf tidak valid")
	}
	if fn := r.Body["data"].(map[string]any)["filename"].(string); !strings.HasSuffix(fn, ".pdf") || !strings.HasPrefix(fn, "laporan-invoice-") {
		t.Errorf("nama berkas: %v", fn)
	}
	// PDF berkop farm (modul dokumen lewat port): A4 lanskap, kaki "… — AFMS · judul", nomor halaman.
	for _, w := range []string{"/MediaBox [0 0 841.89 595.28]", " AFMS ", "Dicetak ", "Halaman 1 dari "} {
		if !bytes.Contains(pb, []byte(w)) {
			t.Errorf("PDF laporan tidak memuat %q", w)
		}
	}
	// Unduhan bawaan = attachment; ?inline=1 (tombol Cetak Laporan) = dibuka di penampil browser.
	pu, _ := url.Parse(r.Body["data"].(map[string]any)["url"].(string))
	for q, want := range map[string]string{"": "attachment;", "&inline=1": "inline;"} {
		rec := httptest.NewRecorder()
		AdminToolsFileHandler.ServeHTTP(rec, httptest.NewRequest("GET", pu.RequestURI()+q, nil))
		if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Disposition"), want) {
			t.Errorf("disposition %q: %d %q", q, rec.Code, rec.Header().Get("Content-Disposition"))
		}
	}

	// Batas PDF → 422 out_of_range; Excel/CSV tak terbatas.
	svc := laporanReports.get()
	svc.SetMaxPDF(1)
	defer svc.SetMaxPDF(0)
	r = post(su, "invoices", map[string]any{"format": "pdf", "period": "all"}, "lp-pdf-big")
	if r.Status != 422 || errCode(r) != "out_of_range" || r.Body["error"].(map[string]any)["message"] != "PDF maksimal 1 baris. Persempit periode atau bagikan sebagai Excel atau CSV." {
		t.Errorf("batas PDF: %d %v", r.Status, r.Body)
	}
	if r := post(su, "invoices", map[string]any{"format": "xlsx", "period": "all"}, "lp-xlsx-big"); r.Status != 201 {
		t.Errorf("xlsx tak boleh dibatasi: %d", r.Status)
	}
	svc.SetMaxPDF(0)

	// Tanda tangan palsu ditolak.
	u, _ := url.Parse(data["url"].(string))
	bad := httptest.NewRecorder()
	AdminToolsFileHandler.ServeHTTP(bad, httptest.NewRequest("GET", u.Path+"?exp="+u.Query().Get("exp")+"&sig=palsu", nil))
	if bad.Code != http.StatusForbidden {
		t.Errorf("tanda tangan palsu: %d", bad.Code)
	}
}

func TestLpEksporAsinkron(t *testing.T) {
	e := lpNewEnv(t)
	su, mgr, _, abk := e.tokens()
	do := func(tok, id string, body any, key string) resp {
		return e.do("POST", "/v1/reports/"+id+"/export-jobs", tok, body, map[string]string{"Idempotency-Key": key})
	}
	r := do(su, "invoices", map[string]any{"format": "xlsx", "period": "all"}, "lp-job-1")
	if r.Status != 202 {
		t.Fatalf("export-jobs: %d %v", r.Status, r.Body)
	}
	if r := do(su, "invoices", map[string]any{"format": "docx", "period": "all"}, "lp-job-2"); r.Status != 422 {
		t.Errorf("format salah: %d %v", r.Status, r.Body)
	}
	if r := do(mgr, "expenses", map[string]any{"format": "csv", "period": "all"}, "lp-job-3"); r.Status != 404 {
		t.Errorf("laporan terlarang: %d", r.Status)
	}
	if r := do(abk, "invoices", map[string]any{"format": "csv", "period": "all"}, "lp-job-4"); r.Status != 403 {
		t.Errorf("abk: %d", r.Status)
	}
	if laporanReports.get() == nil {
		t.Fatal("proxy ReportExporter belum terisi")
	}
}

// ---- konkurensi ---------------------------------------------------------------------------

func TestLpKonkurensi(t *testing.T) {
	e := lpNewEnv(t)
	su, _, fin, _ := e.tokens()
	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tok := su
			if i%2 == 1 {
				tok = fin
			}
			for _, p := range []string{"/v1/reports/invoices?period=all", "/v1/reports/livestock-population?period=all", "/v1/reports/profit-loss?period=all", "/v1/reports"} {
				req := httptest.NewRequest("GET", p, nil)
				req.Header.Set("Authorization", "Bearer "+tok)
				req.Header.Set("X-Farm-Id", DevFarmID)
				rec := httptest.NewRecorder()
				e.app.Router.ServeHTTP(rec, req)
				if rec.Code != 200 {
					errs <- fmt.Sprintf("%s: %d %s", p, rec.Code, rec.Body.String())
					return
				}
				var out map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
					errs <- err.Error()
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for m := range errs {
		t.Error(m)
	}
}
