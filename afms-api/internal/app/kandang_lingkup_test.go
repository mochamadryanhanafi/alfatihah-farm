package app

import (
	"testing"

	"afms-api/internal/platform/httpx"
)

func TestKandangPeriodeTertutupPenghapusan(t *testing.T) {
	k := newKH(t)
	// pembelian, pemakaian, dan penyesuaian bertanggal di periode yang kemudian ditutup: penghapusan & penyesuaian ditolak.
	r := k.purchase("manager", nil)
	k.mustStatus(r, 201)
	pid := dig(r.Body, "data", "id").(string)
	u := k.post("manager", "/v1/stock-items/"+itemVit+"/usages", map[string]any{"qty": "2", "date": k.today, "pen_id": penK1, "officer_id": k.userID("abk")})
	k.mustStatus(u, 201)
	uid := dig(u.Body, "data", "id").(string)
	old := k.oldDate()
	k.exec(`UPDATE stock_purchases SET delivery_date = $2 WHERE id = $1`, pid, old)
	k.exec(`UPDATE stock_movements SET date = $2 WHERE id = $1`, uid, old)
	k.closePeriod(old)

	r = k.post("manager", "/v1/stock-purchases/"+pid+"/delete", map[string]any{"reason": "x"})
	k.mustErr(r, 422, "period_closed")
	if fieldMsgs(r)["delivery_date"] == "" {
		t.Fatalf("galat di delivery_date: %v", r.Body)
	}
	k.mustErr(k.post("manager", "/v1/stock-items/"+itemVit+"/delete-movement", map[string]any{"movement_id": uid, "reason": "x"}), 422, "period_closed")
	k.mustErr(k.post("manager", "/v1/stock-items/"+itemVit+"/adjustments", map[string]any{"date": httpx.FormatDate(old), "system_qty": "178", "physical_qty": "170", "reason": "x"}), 422, "period_closed")
	if k.onHand(itemKons) != "920" {
		t.Fatalf("penolakan tidak boleh mengubah stok: %s", k.onHand(itemKons))
	}
}

func TestKandangLingkupFarm(t *testing.T) {
	k := newKH(t)
	other, mgr := devUUID(5001), k.userID("manager")
	k.exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'L')`, other)
	k.exec(`INSERT INTO stock_categories (id, farm_id, name, kind) VALUES ($1, $2, 'Pakan', 'feed')`, devUUID(5010), other)
	k.exec(`INSERT INTO stock_items (id, farm_id, code, name, category_id, unit, on_hand_qty) VALUES ($1, $2, 'PKN-001', 'Pakan X', $3, 'kg', 100)`, devUUID(5011), other, devUUID(5010))
	k.exec(`INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'Kandang X', 'X1')`, devUUID(5002), other)
	k.exec(`INSERT INTO feedings (id, farm_id, number, date, time_slot, pen_id, officer_id, purpose) VALUES ($1, $2, 'PAKAN-X-0001', current_date, 'morning', $3, $4, 'x')`, devUUID(5020), other, devUUID(5002), mgr)
	k.exec(`INSERT INTO stock_purchases (id, farm_id, delivery_date, payment_status, pic_id, total_amount) VALUES ($1, $2, current_date, 'unpaid', $3, 1000)`, devUUID(5030), other, mgr)

	item, feeding, purchase := devUUID(5011), devUUID(5020), devUUID(5030)
	for _, p := range []string{"/v1/stock-items/" + item, "/v1/stock-items/" + item + "/movements", "/v1/stock-items/" + item + "/daily", "/v1/feedings/" + feeding} {
		k.mustErr(k.get("manager", p), 404, "not_found")
	}
	k.mustErr(k.post("manager", "/v1/stock-items/"+item+"/adjustments", map[string]any{"date": k.today, "system_qty": "100", "physical_qty": "90", "reason": "x"}), 404, "not_found")
	k.mustErr(k.post("manager", "/v1/stock-items/"+item+"/usages", map[string]any{"qty": "1", "date": k.today, "pen_id": penK1, "officer_id": mgr}), 404, "not_found")
	k.mustErr(k.patch("manager", "/v1/stock-items/"+item, map[string]any{"version": 1, "name": "Z"}), 404, "not_found")
	k.mustErr(k.post("manager", "/v1/feedings/"+feeding+"/remove-item", map[string]any{"feeding_item_id": devUUID(1), "reason": "x"}), 404, "not_found")
	k.mustErr(k.post("manager", "/v1/stock-purchases/"+purchase+"/mark-paid", map[string]any{}), 404, "not_found")
	k.mustErr(k.post("manager", "/v1/stock-purchases/"+purchase+"/delete", map[string]any{"reason": "x"}), 404, "not_found")
	// pakan ke kandang atau dengan item farm lain → reference_not_found
	k.mustErr(k.post("manager", "/v1/feedings", map[string]any{"time_slot": "morning", "date": k.today, "pen_id": devUUID(5002), "purpose": "x",
		"items": []any{map[string]any{"item_id": itemKons, "qty": "1"}}}), 422, "reference_not_found")
	k.mustErr(k.post("manager", "/v1/feedings", map[string]any{"time_slot": "morning", "date": k.today, "pen_id": penK1, "purpose": "x",
		"items": []any{map[string]any{"item_id": item, "qty": "1"}}}), 422, "reference_not_found")
	if dig(k.get("manager", "/v1/stock-items").Body, "page", "total").(float64) != 6 || dig(k.get("manager", "/v1/stock-purchases?period=all").Body, "page", "total").(float64) != 0 ||
		dig(k.get("manager", "/v1/feedings?period=all").Body, "page", "total").(float64) != 0 {
		t.Fatal("daftar tidak boleh memuat data farm lain")
	}
}
