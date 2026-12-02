package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afms-api/internal/platform/httpx"
)

func hasKey(v any, key string) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	_, has := m[key]
	return has
}

// onHand membaca stok sisa langsung dari basis data (kebenaran).
func (k *kh) onHand(item string) string {
	var s string
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT trim_scale(on_hand_qty)::text FROM stock_items WHERE id = $1`, item).Scan(&s); err != nil {
		k.t.Fatal(err)
	}
	return s
}

func (k *kh) closePeriod(date time.Time) {
	k.exec(`INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, $2, $3, 'closed', now()) ON CONFLICT (farm_id, year, month) DO UPDATE SET status = 'closed'`,
		DevFarmID, date.Year(), int(date.Month()))
}

// oldDate = tanggal dua bulan lalu (dipakai untuk uji periode tertutup).
func (k *kh) oldDate() time.Time {
	n := time.Now().In(httpx.Jakarta)
	return time.Date(n.Year(), n.Month()-2, 10, 0, 0, 0, 0, httpx.Jakarta)
}

func TestStokItemDaftarDanBuat(t *testing.T) {
	k := newKH(t)

	r := k.get("manager", "/v1/stock-items")
	k.mustStatus(r, 200)
	sum := r.Body["summary"].(map[string]any)
	if dig(r.Body, "page", "total").(float64) != 6 || sum["stock_value_amount"].(float64) != 4051000 || sum["below_minimum_count"].(float64) != 1 ||
		sum["feed_unit"] != "kg" || sum["feed_used_qty"] != "0" {
		t.Fatalf("daftar manager: %v", r.Body)
	}
	byName := map[string]map[string]any{}
	for _, x := range r.Body["data"].([]any) {
		m := x.(map[string]any)
		byName[m["name"].(string)] = m
	}
	if byName["Ampas Tahu"]["stock_status"] != "low" || byName["Konsentrat"]["stock_status"] != "safe" || byName["Konsentrat"]["avg_price"].(float64) != 6000 ||
		byName["Konsentrat"]["stock_value_amount"].(float64) != 2520000 || byName["Konsentrat"]["on_hand_qty"] != "420" || byName["Konsentrat"]["code"] != "PKN-001" {
		t.Fatalf("butir: %v", byName["Konsentrat"])
	}
	if acts := byName["Konsentrat"]["allowed_actions"].([]any); len(acts) != 3 || acts[0] != "edit" || acts[1] != "adjust" || acts[2] != "purchase" {
		t.Fatalf("allowed_actions pakan: %v", acts)
	}
	if acts := byName["Vitamin B-Kompleks"]["allowed_actions"].([]any); len(acts) != 4 || acts[2] != "record_usage" {
		t.Fatalf("allowed_actions non-pakan: %v", acts)
	}
	// ABK: tanpa rupiah di mana pun; tanpa edit/purchase
	r = k.get("abk", "/v1/stock-items")
	k.mustStatus(r, 200)
	for _, x := range r.Body["data"].([]any) {
		for _, f := range []string{"avg_price", "last_price", "stock_value_amount"} {
			if hasKey(x, f) {
				t.Fatalf("ABK tidak boleh menerima %s: %v", f, x)
			}
		}
	}
	if hasKey(r.Body["summary"], "stock_value_amount") || hasKey(r.Body["summary"], "usage_value_amount") {
		t.Fatalf("summary ABK tanpa rupiah: %v", r.Body["summary"])
	}
	if acts := dig(r.Body, "data", 0, "allowed_actions").([]any); len(acts) != 1 || acts[0] != "adjust" {
		t.Fatalf("allowed_actions ABK: %v", acts)
	}
	k.mustErr(k.get("finance", "/v1/stock-items"), 403, "forbidden")
	if dig(k.get("manager", "/v1/stock-items?below_minimum=true").Body, "page", "total").(float64) != 1 {
		t.Fatal("below_minimum")
	}
	if dig(k.get("manager", "/v1/stock-items?category_id="+devUUID(20003)).Body, "page", "total").(float64) != 1 {
		t.Fatal("category_id")
	}
	if dig(k.get("manager", "/v1/stock-items?q=konsen").Body, "page", "total").(float64) != 1 {
		t.Fatal("q")
	}
	if dig(k.get("manager", "/v1/stock-items?status=inactive").Body, "page", "total").(float64) != 0 {
		t.Fatal("status=inactive")
	}
	k.mustStatus(k.get("manager", "/v1/stock-items?status=zzz"), 400)

	// --- buat item ---
	r = k.post("manager", "/v1/stock-items", map[string]any{})
	k.mustErr(r, 422, "validation_failed")
	got := fieldMsgs(r)
	for f, m := range map[string]string{"name": "Nama item wajib diisi.", "category_id": "Kategori wajib dipilih.", "unit": "Satuan wajib diisi.", "status": "Status wajib dipilih."} {
		if got[f] != m {
			t.Errorf("field %s: mau %q, dapat %q", f, m, got[f])
		}
	}
	r = k.post("manager", "/v1/stock-items", map[string]any{"name": "X", "category_id": catPakan, "unit": "kg", "package_unit": "KG", "status": "active"})
	if fieldMsgs(r)["package_unit"] != "Kemasan tidak boleh sama dengan satuan." || fieldMsgs(r)["package_size_qty"] == "" {
		t.Fatalf("galat kemasan: %v", fieldMsgs(r))
	}
	k.mustErr(k.post("manager", "/v1/stock-items", map[string]any{"name": "konsentrat", "category_id": catPakan, "unit": "kg", "status": "active"}), 409, "duplicate")
	k.mustErr(k.post("manager", "/v1/stock-items", map[string]any{"name": "Baru", "category_id": devUUID(99), "unit": "kg", "status": "active"}), 422, "reference_not_found")
	k.mustErr(k.post("abk", "/v1/stock-items", map[string]any{"name": "Baru", "category_id": catPakan, "unit": "kg", "status": "active"}), 403, "forbidden")
	r = k.post("manager", "/v1/stock-items", map[string]any{"name": "Dedak Padi", "category_id": catPakan, "unit": "KG", "package_unit": "karung",
		"package_size_qty": "50", "default_supplier_id": devUUID(3004), "min_qty": "100", "last_price": 5000, "status": "active"})
	k.mustStatus(r, 201)
	d := r.Body["data"].(map[string]any)
	if d["code"] != "PKN-008" || d["unit"] != "kg" || d["on_hand_qty"] != "0" || d["stock_status"] != "out" || d["last_price"].(float64) != 5000 ||
		d["avg_price"].(float64) != 0 || dig(d, "default_supplier", "name") != "CV Pakan Sejahtera" || d["version"].(float64) != 1 || d["package_size_qty"] != "50" {
		t.Fatalf("item baru: %v", d)
	}
	var movs int
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT count(*) FROM stock_movements WHERE item_id = $1`, d["id"]).Scan(&movs); err != nil || movs != 0 {
		t.Fatalf("membuat item tidak boleh membuat pergerakan: %d %v", movs, err)
	}
	dedak := d["id"].(string)

	// --- detail & ubah ---
	r = k.get("abk", "/v1/stock-items/"+itemKons)
	if hasKey(r.Body["data"], "avg_price") || dig(r.Body, "data", "default_supplier", "name") != "CV Pakan Sejahtera" {
		t.Fatalf("detail ABK: %v", r.Body)
	}
	k.mustErr(k.get("manager", "/v1/stock-items/"+devUUID(1)), 404, "not_found")
	k.mustErr(k.patch("abk", "/v1/stock-items/"+itemKons, map[string]any{"version": 1, "name": "Z"}), 403, "forbidden")
	k.mustErr(k.patch("manager", "/v1/stock-items/"+dedak, map[string]any{"version": 99, "name": "Dedak"}), 409, "stale_version")
	k.mustErr(k.patch("manager", "/v1/stock-items/"+dedak, map[string]any{"name": "Dedak"}), 422, "validation_failed")
	k.mustStatus(k.patch("manager", "/v1/stock-items/"+dedak, map[string]any{"version": 1, "last_price": 1}), 400)
	k.mustErr(k.patch("manager", "/v1/stock-items/"+dedak, map[string]any{"version": 1, "name": "KONSENTRAT"}), 409, "duplicate")
	r = k.patch("manager", "/v1/stock-items/"+itemKons, map[string]any{"version": 1, "unit": "ons"})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["unit"] != "Satuan tidak dapat diubah karena item sudah punya transaksi." {
		t.Fatalf("satuan terkunci: %v", r.Body)
	}
	r = k.patch("manager", "/v1/stock-items/"+dedak, map[string]any{"version": 1, "unit": "sak", "package_unit": nil, "status": "inactive", "name": "Dedak Halus"})
	k.mustStatus(r, 200)
	d = r.Body["data"].(map[string]any)
	if d["unit"] != "sak" || d["package_unit"] != nil || d["package_size_qty"] != nil || d["status"] != "inactive" || d["version"].(float64) != 2 || d["name"] != "Dedak Halus" {
		t.Fatalf("ubah item: %v", d)
	}
	if dig(k.get("manager", "/v1/lookups/stock-items?is_feed=true").Body, "page", "total").(float64) != 4 {
		t.Fatal("item nonaktif harus hilang dari pemilih")
	}
	// versi basi pada ubah beruntun
	k.mustErr(k.patch("manager", "/v1/stock-items/"+dedak, map[string]any{"version": 1, "name": "Lagi"}), 409, "stale_version")
}

func TestStokPenyesuaianPemakaianHapus(t *testing.T) {
	k := newKH(t)
	adj := func(role string, sys, phys string) resp {
		return k.post(role, "/v1/stock-items/"+itemKons+"/adjustments", map[string]any{"date": k.today, "system_qty": sys, "physical_qty": phys, "reason": "Hasil hitung fisik gudang"})
	}
	// validasi
	r := k.post("manager", "/v1/stock-items/"+itemKons+"/adjustments", map[string]any{})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["physical_qty"] != "Stok fisik wajib diisi." || fieldMsgs(r)["reason"] != "Alasan penyesuaian wajib diisi." {
		t.Fatalf("validasi penyesuaian: %v", fieldMsgs(r))
	}
	r = k.post("manager", "/v1/stock-items/"+itemKons+"/adjustments", map[string]any{"date": "2999-01-01", "system_qty": "420", "physical_qty": "1", "reason": "x"})
	if fieldMsgs(r)["date"] != "Tanggal tidak boleh melewati hari ini." {
		t.Fatalf("tanggal depan: %v", fieldMsgs(r))
	}
	// sama dengan sistem
	r = adj("manager", "420", "420")
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["physical_qty"] != "Stok fisik Konsentrat sama dengan stok sistem (420 kg); tidak ada yang dikoreksi." {
		t.Fatalf("pesan sama: %v", r.Body)
	}
	// system_qty basi
	k.mustErr(adj("manager", "400", "380"), 409, "stale_version")
	// sukses (manager lihat nilai)
	r = adj("manager", "420", "417.5")
	k.mustStatus(r, 201)
	d := r.Body["data"].(map[string]any)
	if d["before_qty"] != "420" || d["after_qty"] != "417.5" || d["difference_qty"] != "-2.5" || d["value_amount"].(float64) != 15000 ||
		dig(d, "item_state", "on_hand_qty") != "417.5" || dig(d, "item_state", "version").(float64) != 2 || dig(d, "item", "unit") != "kg" {
		t.Fatalf("penyesuaian: %v", d)
	}
	adjMovement := d["id"].(string)
	// ABK boleh menyesuaikan tetapi tanpa nilai
	r = adj("abk", "417.5", "420")
	k.mustStatus(r, 201)
	if hasKey(r.Body["data"], "value_amount") || dig(r.Body, "data", "difference_qty") != "2.5" {
		t.Fatalf("penyesuaian ABK: %v", r.Body)
	}
	k.mustErr(adj("finance", "420", "1"), 403, "forbidden")
	// harga rata-rata tidak berubah oleh penyesuaian
	if dig(k.get("manager", "/v1/stock-items/"+itemKons).Body, "data", "avg_price").(float64) != 6000 {
		t.Fatal("penyesuaian tidak boleh mengubah avg_price")
	}

	// kartu stok: transaksi & per hari
	r = k.get("manager", "/v1/stock-items/"+itemKons+"/movements?period=all")
	k.mustStatus(r, 200)
	if dig(r.Body, "page", "total").(float64) != 3 || dig(r.Body, "data", 0, "type") != "adjustment" || dig(r.Body, "data", 0, "before_qty") != "417.5" ||
		dig(r.Body, "data", 0, "note") != "Hasil hitung fisik gudang" || dig(r.Body, "data", 0, "unit") != "kg" {
		t.Fatalf("movements: %v", r.Body)
	}
	if acts := dig(r.Body, "data", 0, "allowed_actions").([]any); len(acts) != 1 || acts[0] != "delete" {
		t.Fatalf("delete action: %v", acts)
	}
	r = k.get("abk", "/v1/stock-items/"+itemKons+"/movements?period=all&type=adjustment")
	if hasKey(dig(r.Body, "data", 0), "value_amount") || dig(r.Body, "page", "total").(float64) != 3 {
		t.Fatalf("movements ABK / filter type: %v", r.Body)
	}
	r = k.get("manager", "/v1/stock-items/"+itemKons+"/daily?period=custom&from="+k.today+"&to="+k.today)
	k.mustStatus(r, 200)
	if dig(r.Body, "page", "total").(float64) != 1 || dig(r.Body, "data", 0, "opening_qty") != "420" || dig(r.Body, "data", 0, "in_qty") != "2.5" ||
		dig(r.Body, "data", 0, "out_qty") != "2.5" || dig(r.Body, "data", 0, "closing_qty") != "420" {
		t.Fatalf("daily: %v", r.Body)
	}
	r = k.get("manager", "/v1/stock-items/"+itemKons+"/daily?period=all&limit=5")
	if dig(r.Body, "data", 0, "date") != k.today || len(r.Body["data"].([]any)) != 5 || dig(r.Body, "page", "has_more") != true ||
		r.Body["summary"].(map[string]any)["in_qty"] != "422.5" || r.Body["summary"].(map[string]any)["out_qty"] != "2.5" {
		t.Fatalf("daily all: %v", r.Body)
	}
	k.mustErr(k.get("manager", "/v1/stock-items/"+devUUID(1)+"/daily"), 404, "not_found")

	// --- pemakaian non-pakan ---
	usage := func(role, item string, over map[string]any) resp {
		b := map[string]any{"qty": "2", "date": k.today, "pen_id": penK1, "officer_id": k.userID("abk"), "notes": "Vitamin pagi"}
		for kk, v := range over {
			if v == nil {
				delete(b, kk)
			} else {
				b[kk] = v
			}
		}
		return k.post(role, "/v1/stock-items/"+item+"/usages", b)
	}
	r = usage("manager", itemVit, map[string]any{"qty": nil, "pen_id": nil, "officer_id": nil, "date": nil})
	k.mustErr(r, 422, "validation_failed")
	got := fieldMsgs(r)
	if got["qty"] != "Jumlah dipakai wajib diisi." || got["pen_id"] != "Pilih kandang untuk alokasi pemakaian." || got["officer_id"] != "Petugas wajib dipilih." || got["date"] != "Tanggal wajib diisi." {
		t.Fatalf("validasi pemakaian: %v", got)
	}
	r = usage("manager", itemKons, nil)
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["item_id"] != "Pemakaian pakan dicatat lewat Pemberian Pakan." {
		t.Fatalf("pakan: %v", r.Body)
	}
	r = usage("manager", itemVit, map[string]any{"qty": "500"})
	k.mustErr(r, 422, "insufficient_stock")
	if fieldMsgs(r)["qty"] != "Stok Vitamin B-Kompleks tidak cukup: tersedia 180 ml." {
		t.Fatalf("stok kurang: %v", r.Body)
	}
	k.mustErr(usage("manager", itemVit, map[string]any{"pen_id": devUUID(99)}), 422, "reference_not_found")
	k.exec(`UPDATE stock_items SET status = 'inactive' WHERE id = $1`, itemObat)
	k.mustErr(usage("manager", itemObat, nil), 409, "state_conflict")
	k.closePeriod(k.oldDate())
	r = usage("manager", itemVit, map[string]any{"date": httpx.FormatDate(k.oldDate())})
	k.mustErr(r, 422, "period_closed")
	r = usage("manager", itemVit, nil)
	k.mustStatus(r, 201)
	d = r.Body["data"].(map[string]any)
	if d["value_amount"].(float64) != 700 || dig(d, "item_state", "on_hand_qty") != "178" || d["qty"] != "2" || d["unit"] != "ml" || dig(d, "officer", "name") != "ABK Contoh" ||
		dig(d, "pen", "code") != "K1" || d["notes"] != "Vitamin pagi" {
		t.Fatalf("pemakaian: %v", d)
	}
	usageMovement := d["id"].(string)
	r = usage("abk", itemVit, nil)
	k.mustStatus(r, 201)
	if hasKey(r.Body["data"], "value_amount") {
		t.Fatalf("pemakaian ABK tanpa rupiah: %v", r.Body)
	}
	if k.onHand(itemVit) != "176" {
		t.Fatalf("stok vitamin mau 176, dapat %s", k.onHand(itemVit))
	}

	// --- hapus transaksi ---
	del := func(role, item, mov, reason string) resp {
		return k.post(role, "/v1/stock-items/"+item+"/delete-movement", map[string]any{"movement_id": mov, "reason": reason})
	}
	r = del("manager", itemVit, usageMovement, "")
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["reason"] != "Alasan wajib diisi." {
		t.Fatalf("alasan: %v", r.Body)
	}
	k.mustErr(del("manager", itemVit, devUUID(1), "salah"), 422, "reference_not_found")
	k.mustErr(del("manager", itemKons, usageMovement, "salah item"), 422, "reference_not_found") // milik item lain
	r = del("manager", itemVit, usageMovement, "Salah catat")
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "item_state", "on_hand_qty") != "178" || dig(r.Body, "data", "item_state", "stock_status") != "safe" {
		t.Fatalf("hapus pemakaian: %v", r.Body)
	}
	k.mustErr(del("manager", itemVit, usageMovement, "lagi"), 409, "state_conflict")
	// hapus penyesuaian membalik selisih (ada penyesuaian lain sesudahnya: 417.5 → 420 → balik 2.5)
	r = del("abk", itemKons, adjMovement, "Koreksi keliru")
	k.mustStatus(r, 200)
	if k.onHand(itemKons) != "422.5" { // 420 +2.5 (penyesuaian ABK) − (−2.5) dibalik = 422.5
		t.Fatalf("stok setelah hapus penyesuaian: %s", k.onHand(itemKons))
	}
	// hapus penyesuaian positif yang membuat stok minus
	k.exec(`UPDATE stock_items SET on_hand_qty = 1 WHERE id = $1`, itemKons)
	var posAdj string
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT id FROM stock_movements WHERE item_id = $1 AND qty = 2.5 AND deleted_at IS NULL`, itemKons).Scan(&posAdj); err != nil {
		t.Fatal(err)
	}
	r = del("abk", itemKons, posAdj, "uji")
	k.mustErr(r, 422, "insufficient_stock")
	if r.Body["error"].(map[string]any)["message"] != "Transaksi tidak dapat dihapus: stok Konsentrat akan menjadi minus." {
		t.Fatalf("pesan minus: %v", r.Body)
	}
	k.closePeriod(time.Now().In(httpx.Jakarta))
	k.mustErr(del("manager", itemVit, usageMovement, "x"), 409, "state_conflict") // sudah dihapus lebih dulu daripada periode
	r = usage("manager", itemVit, nil)
	k.mustErr(r, 422, "period_closed")
	_ = strings.TrimSpace
	_ = fmt.Sprint
}
