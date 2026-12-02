package app

import (
	"strings"
	"testing"
)

func TestSerahTerima(t *testing.T) {
	k := newKH(t)
	k.animals(6, penK1, blkK1A1)
	mgr, abk := k.userID("manager"), k.userID("abk")
	base := func(over map[string]any) map[string]any {
		b := map[string]any{"date": k.today, "handover_time": "14:00", "from_shift_id": shiftPagi, "to_shift_id": shiftSiang, "receiver_id": mgr,
			"pen_id": penK1, "physical_count": 6, "feed_status": "sufficient", "water_status": "sufficient"}
		for key, v := range over {
			if v == nil {
				delete(b, key)
			} else {
				b[key] = v
			}
		}
		return b
	}

	// validasi: semua galat sekaligus
	r := k.post("abk", "/v1/handovers", map[string]any{"from_shift_id": shiftPagi, "to_shift_id": shiftPagi, "receiver_id": abk})
	k.mustErr(r, 422, "validation_failed")
	got := fieldMsgs(r)
	for f, m := range map[string]string{"date": "Tanggal wajib diisi.", "handover_time": "Jam serah terima wajib diisi.",
		"to_shift_id": "Shift berikutnya harus berbeda dari shift asal.", "receiver_id": "Petugas menerima harus berbeda dari petugas menyerahkan.",
		"pen_id": "Kandang wajib dipilih.", "physical_count": "Jumlah fisik wajib diisi.", "feed_status": "Status pakan wajib dipilih.",
		"water_status": "Status air wajib dipilih."} {
		if got[f] != m {
			t.Errorf("field %s: mau %q, dapat %q", f, m, got[f])
		}
	}
	r = k.post("abk", "/v1/handovers", base(map[string]any{"sick_count": -1, "block_id": blkK2A1}))
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["sick_count"] != "Jumlah tidak boleh kurang dari 0." {
		t.Errorf("hitungan negatif: %v", fieldMsgs(r))
	}
	r = k.post("abk", "/v1/handovers", base(map[string]any{"block_id": blkK2A1}))
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["block_id"] != "Blok tidak ada di kandang ini." {
		t.Errorf("blok bukan milik kandang: %v", fieldMsgs(r))
	}
	k.mustErr(k.post("abk", "/v1/handovers", base(map[string]any{"receiver_id": devUUID(999)})), 422, "reference_not_found")
	k.mustErr(k.post("abk", "/v1/handovers", base(map[string]any{"from_shift_id": devUUID(999)})), 422, "reference_not_found")
	k.mustErr(k.post("finance", "/v1/handovers", base(nil)), 403, "forbidden")

	// sesuai: tanpa selisih; system_count dibekukan saat simpan
	r = k.post("abk", "/v1/handovers", base(nil))
	k.mustStatus(r, 201)
	d := r.Body["data"].(map[string]any)
	if !strings.HasPrefix(d["number"].(string), "SERAH-TERIMA-"+k.today[:7]+"-0001") || d["system_count"].(float64) != 6 || d["difference"].(float64) != 0 ||
		d["variance"] != nil || dig(d, "giver", "name") != "ABK Contoh" || dig(d, "receiver", "id") != mgr || d["block"] != nil ||
		dig(d, "from_shift", "start_time") != "06:00" || len(d["allowed_actions"].([]any)) != 0 || d["feed_status"] != "sufficient" {
		t.Fatalf("serah terima sesuai: %v", d)
	}
	// selisih −1: dokumen selisih dibuat lewat port
	r = k.post("abk", "/v1/handovers", base(map[string]any{"physical_count": 5, "feed_status": "low", "issue": "Satu ekor belum ketemu", "follow_up": "Cari lagi", "dead_count": 1}))
	k.mustStatus(r, 201)
	d = r.Body["data"].(map[string]any)
	if d["difference"].(float64) != -1 || d["system_count"].(float64) != 6 || dig(d, "variance", "number") == nil ||
		!strings.HasPrefix(dig(d, "variance", "number").(string), "SELISIH-") || d["issue"] != "Satu ekor belum ketemu" || d["notes"] != nil {
		t.Fatalf("serah terima selisih: %v", d)
	}
	if len(k.mem.Variance.Items) != 1 || k.mem.Variance.Items[0].Difference != -1 || k.mem.Variance.Items[0].HandoverNumber != d["number"] {
		t.Fatalf("port Variance: %+v", k.mem.Variance.Items)
	}
	// untuk blok tertentu
	r = k.post("manager", "/v1/handovers", base(map[string]any{"receiver_id": abk, "block_id": blkK1A1, "physical_count": 6}))
	k.mustStatus(r, 201)
	if dig(r.Body, "data", "block", "code") != "K1-A1" || dig(r.Body, "data", "system_count").(float64) != 6 {
		t.Fatalf("serah terima blok: %v", r.Body)
	}
	// populasi sistem tidak berubah oleh serah terima
	if n, _ := k.mem.Livestock.ActiveCount(ctxBG, DevFarmID, penK1, ""); n != 6 {
		t.Fatalf("serah terima tidak boleh mengubah populasi: %d", n)
	}

	// daftar + ringkasan tetap
	r = k.get("abk", "/v1/handovers")
	k.mustStatus(r, 200)
	sum := r.Body["summary"].(map[string]any)
	if dig(r.Body, "page", "total").(float64) != 3 || sum["today_count"].(float64) != 3 || sum["difference_count_this_month"].(float64) != 1 ||
		dig(r.Body, "data", 0, "handover_time") != "14:00" {
		t.Fatalf("daftar: %v", r.Body)
	}
	r = k.get("abk", "/v1/handovers?has_difference=true")
	if dig(r.Body, "page", "total").(float64) != 1 || r.Body["summary"].(map[string]any)["today_count"].(float64) != 3 {
		t.Fatalf("has_difference: %v", r.Body)
	}
	if dig(k.get("abk", "/v1/handovers?pen_id="+penK2).Body, "page", "total").(float64) != 0 {
		t.Fatal("pen_id K2 mau kosong")
	}
	if dig(k.get("abk", "/v1/handovers?shift_id="+shiftPagi).Body, "page", "total").(float64) != 3 {
		t.Fatal("shift_id asal")
	}
	k.mustStatus(k.get("abk", "/v1/handovers?has_difference=ya"), 400)
	id := dig(r.Body, "data", 0, "id").(string)
	r = k.get("abk", "/v1/handovers/"+id)
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "variance", "number") == nil || dig(r.Body, "data", "follow_up") != "Cari lagi" {
		t.Fatalf("detail: %v", r.Body)
	}
	k.mustErr(k.get("abk", "/v1/handovers/"+devUUID(1)), 404, "not_found")
	k.mustErr(k.get("finance", "/v1/handovers"), 403, "forbidden")
}
