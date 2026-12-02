package app

import (
	"strings"
	"sync"
	"testing"

	"afms-api/internal/platform/httpx"
)

func (k *kh) feed(role string, over map[string]any) resp {
	body := map[string]any{"time_slot": "evening", "date": k.today, "pen_id": penK2, "purpose": "Pakan harian", "items": []any{
		map[string]any{"item_id": itemKons, "qty": "12"},
		map[string]any{"item_id": itemRumput, "qty": "20"},
		map[string]any{"item_id": devUUID(20103), "qty": "5.5"}}}
	for key, v := range over {
		if v == nil {
			delete(body, key)
		} else {
			body[key] = v
		}
	}
	return k.post(role, "/v1/feedings", body)
}

func TestPakanAlurLengkap(t *testing.T) {
	k := newKH(t)
	mgr, abk := k.userID("manager"), k.userID("abk")

	// form
	r := k.get("abk", "/v1/feedings/form")
	k.mustStatus(r, 200)
	if r.Body["data"].(map[string]any)["default_pen"] != nil || dig(r.Body, "data", "default_date") != k.today || dig(r.Body, "data", "officer", "id") != abk ||
		dig(r.Body, "data", "default_purpose") != "Pakan harian" || len(dig(r.Body, "data", "items").([]any)) != 4 {
		t.Fatalf("form: %v", r.Body)
	}
	switch dig(r.Body, "data", "default_time_slot") {
	case "morning", "midday", "evening", "night":
	default:
		t.Fatalf("default_time_slot: %v", r.Body)
	}
	if hasKey(dig(r.Body, "data", "items", 0), "last_price") || hasKey(dig(r.Body, "data", "items", 0), "avg_price") {
		t.Fatal("form tanpa field uang")
	}
	k.mem.Placements[abk] = penK2
	if dig(k.get("abk", "/v1/feedings/form").Body, "data", "default_pen", "code") != "K2" {
		t.Fatal("default_pen dari penempatan")
	}
	k.mustErr(k.get("finance", "/v1/feedings/form"), 403, "forbidden")

	// validasi
	r = k.post("manager", "/v1/feedings", map[string]any{"items": []any{}})
	k.mustErr(r, 422, "validation_failed")
	got := fieldMsgs(r)
	for f, m := range map[string]string{"time_slot": "Waktu pemberian wajib dipilih.", "items": "Isi jumlah minimal satu jenis pakan.", "pen_id": "Kandang wajib dipilih.",
		"purpose": "Tujuan wajib diisi.", "date": "Tanggal wajib diisi."} {
		if got[f] != m {
			t.Errorf("field %s: mau %q, dapat %q", f, m, got[f])
		}
	}
	r = k.feed("manager", map[string]any{"items": []any{map[string]any{"item_id": itemKons, "qty": "0"}}})
	if fieldMsgs(r)["items.0.qty"] != "Jumlah harus lebih dari 0." {
		t.Errorf("qty nol: %v", fieldMsgs(r))
	}
	r = k.feed("manager", map[string]any{"items": []any{map[string]any{"item_id": itemVit, "qty": "1"}}})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["items.0.item_id"] != "Item ini bukan pakan." {
		t.Errorf("bukan pakan: %v", fieldMsgs(r))
	}
	r = k.feed("manager", map[string]any{"items": []any{map[string]any{"item_id": itemRumput, "qty": "1", "input_unit": "package"}}})
	if fieldMsgs(r)["items.0.input_unit"] != "Item ini tidak punya satuan kemasan." {
		t.Errorf("kemasan: %v", fieldMsgs(r))
	}
	r = k.feed("manager", map[string]any{"block_id": blkK1A1})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["block_id"] != "Blok tidak ada di kandang ini." {
		t.Errorf("blok: %v", fieldMsgs(r))
	}
	k.mustErr(k.feed("finance", nil), 403, "forbidden")

	// stok kurang → seluruh permintaan ditolak (baris lain tidak diterapkan); satu galat per baris bermasalah
	r = k.feed("manager", map[string]any{"items": []any{map[string]any{"item_id": itemKons, "qty": "12"}, map[string]any{"item_id": itemAmpas, "qty": "40"}}})
	k.mustErr(r, 422, "insufficient_stock")
	if r.Body["error"].(map[string]any)["message"] != "Ada jumlah yang melebihi stok." || fieldMsgs(r)["items.1.qty"] != "Stok Ampas Tahu tidak cukup: tersedia 35 kg." || len(fieldMsgs(r)) != 1 {
		t.Fatalf("stok kurang: %v", r.Body)
	}
	if k.onHand(itemKons) != "420" {
		t.Fatalf("penolakan harus atomik, Konsentrat=%s", k.onHand(itemKons))
	}
	var nFeed int
	_ = k.app.DB.Pool().QueryRow(ctxBG, `SELECT count(*) FROM feedings`).Scan(&nFeed)
	if nFeed != 0 {
		t.Fatalf("tidak boleh ada catatan: %d", nFeed)
	}

	// sukses (manager): Rp 72.000 + 20.000 + 8.250 = 100.250; 37,5 kg
	r = k.feed("manager", nil)
	k.mustStatus(r, 201)
	d := r.Body["data"].(map[string]any)
	if !strings.HasPrefix(d["number"].(string), "PAKAN-"+k.today[:7]+"-0001") || d["total_qty"] != "37.5" || d["unit"] != "kg" || d["total_value_amount"].(float64) != 100250 ||
		d["item_count"].(float64) != 3 || d["is_deleted"] != false || dig(d, "officer", "id") != mgr || dig(d, "pen", "code") != "K2" || d["block"] != nil ||
		dig(d, "items", 0, "value_amount").(float64) != 72000 || dig(d, "items", 0, "avg_price").(float64) != 6000 || dig(d, "items", 2, "qty") != "5.5" {
		t.Fatalf("pemberian pakan: %v", d)
	}
	if acts := d["allowed_actions"].([]any); len(acts) != 2 || acts[0] != "remove_item" || acts[1] != "create_again" {
		t.Fatalf("allowed_actions: %v", acts)
	}
	if k.onHand(itemKons) != "408" || k.onHand(itemRumput) != "160" || k.onHand(devUUID(20103)) != "634.5" {
		t.Fatalf("stok: %s %s %s", k.onHand(itemKons), k.onHand(itemRumput), k.onHand(devUUID(20103)))
	}
	f1 := d["id"].(string)
	line1 := dig(d, "items", 0, "id").(string)
	// satuan kemasan: 1 karung = 50 kg
	r = k.feed("abk", map[string]any{"pen_id": penK1, "time_slot": "morning", "items": []any{map[string]any{"item_id": itemKons, "qty": "1", "input_unit": "package"}}})
	k.mustStatus(r, 201)
	if dig(r.Body, "data", "total_qty") != "50" || hasKey(r.Body["data"], "total_value_amount") || hasKey(dig(r.Body, "data", "items", 0), "value_amount") {
		t.Fatalf("pakan ABK (kemasan, tanpa rupiah): %v", r.Body)
	}
	f2 := dig(r.Body, "data", "id").(string)
	if dig(r.Body, "data", "officer", "id") != abk {
		t.Fatal("petugas = pengguna token")
	}

	// kartu stok memuat baris pakan dengan nomor
	r = k.get("manager", "/v1/stock-items/"+itemKons+"/movements?type=usage")
	if dig(r.Body, "data", 0, "source_type") != "feeding" || dig(r.Body, "data", 0, "source_number") == nil || dig(r.Body, "data", 0, "time_slot") != "morning" ||
		dig(r.Body, "data", 0, "qty") != "-50" || dig(r.Body, "data", 0, "pen", "code") != "K1" {
		t.Fatalf("movement pakan: %v", dig(r.Body, "data", 0))
	}

	// daftar: ABK melihat catatan petugas lain; tanpa uang; summary ikut saringan
	r = k.get("abk", "/v1/feedings")
	k.mustStatus(r, 200)
	sum := r.Body["summary"].(map[string]any)
	if dig(r.Body, "page", "total").(float64) != 2 || sum["total_qty"] != "87.5" || hasKey(sum, "total_value_amount") ||
		dig(sum, "by_item", 0, "name") != "Konsentrat" || dig(sum, "by_item", 0, "qty") != "62" || dig(r.Body, "data", 0, "time_slot") != "morning" ||
		hasKey(dig(r.Body, "data", 0), "allowed_actions") || hasKey(dig(r.Body, "data", 0, "items", 0), "avg_price") {
		t.Fatalf("daftar ABK: %v", r.Body)
	}
	r = k.get("manager", "/v1/feedings?pen_id="+penK2)
	if dig(r.Body, "page", "total").(float64) != 1 || r.Body["summary"].(map[string]any)["total_qty"] != "37.5" || r.Body["summary"].(map[string]any)["total_value_amount"].(float64) != 100250 {
		t.Fatalf("daftar saringan kandang: %v", r.Body)
	}
	if dig(k.get("manager", "/v1/feedings?time_slot=morning,night").Body, "page", "total").(float64) != 1 {
		t.Fatal("time_slot koma")
	}
	r = k.get("manager", "/v1/feedings?item_id="+itemRumput)
	if dig(r.Body, "page", "total").(float64) != 1 || r.Body["summary"].(map[string]any)["total_qty"] != "20" {
		t.Fatalf("saringan item: %v", r.Body)
	}
	k.mustStatus(k.get("manager", "/v1/feedings?time_slot=zzz"), 400)
	if dig(k.get("manager", "/v1/feedings?period=last_month").Body, "page", "total").(float64) != 0 {
		t.Fatal("last_month mau kosong")
	}

	// detail ABK: tanpa uang, aksi hapus ada
	r = k.get("abk", "/v1/feedings/"+f1)
	k.mustStatus(r, 200)
	if hasKey(r.Body["data"], "total_value_amount") || hasKey(dig(r.Body, "data", "items", 0), "value_amount") ||
		dig(r.Body, "data", "items", 0, "allowed_actions", 0) != "delete" {
		t.Fatalf("detail ABK: %v", r.Body)
	}
	k.mustErr(k.get("manager", "/v1/feedings/"+devUUID(1)), 404, "not_found")

	// hapus catatan (baris)
	rm := func(role, fid, line, reason string) resp {
		return k.post(role, "/v1/feedings/"+fid+"/remove-item", map[string]any{"feeding_item_id": line, "reason": reason})
	}
	r = rm("manager", f1, line1, "")
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["reason"] != "Alasan wajib diisi." {
		t.Fatalf("alasan: %v", r.Body)
	}
	r = rm("manager", f1, devUUID(1), "salah")
	k.mustErr(r, 422, "reference_not_found")
	if fieldMsgs(r)["feeding_item_id"] != "Baris pakan tidak ditemukan." {
		t.Fatalf("baris tak ada: %v", r.Body)
	}
	k.mustErr(rm("manager", devUUID(1), line1, "salah"), 404, "not_found")
	r = rm("manager", f1, line1, "Salah catat")
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "item_count").(float64) != 2 || dig(r.Body, "data", "total_qty") != "25.5" || dig(r.Body, "data", "total_value_amount").(float64) != 28250 || k.onHand(itemKons) != "370" {
		t.Fatalf("hapus baris: konsentrat=%s %v", k.onHand(itemKons), r.Body)
	}
	r = rm("manager", f1, line1, "lagi")
	k.mustErr(r, 409, "state_conflict")
	if r.Body["error"].(map[string]any)["message"] != "Catatan ini sudah dihapus." {
		t.Fatalf("pesan: %v", r.Body)
	}
	// hapus lewat Kartu Stok (delete-movement) untuk baris pakan lain
	r = k.get("manager", "/v1/stock-items/"+itemRumput+"/movements?type=usage")
	mov := dig(r.Body, "data", 0, "id").(string)
	r = k.post("abk", "/v1/stock-items/"+itemRumput+"/delete-movement", map[string]any{"movement_id": mov, "reason": "Pakan batal"})
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "item_state", "on_hand_qty") != "180" {
		t.Fatalf("delete-movement pakan: %v", r.Body)
	}
	// baris terakhir dihapus → is_deleted, hilang dari daftar, tetap terbaca
	r = k.get("manager", "/v1/feedings/"+f1)
	lastLine := dig(r.Body, "data", "items", 0, "id").(string)
	r = rm("manager", f1, lastLine, "Batal semua")
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "is_deleted") != true || len(dig(r.Body, "data", "items").([]any)) != 0 || dig(r.Body, "data", "item_count").(float64) != 0 {
		t.Fatalf("catatan terhapus: %v", r.Body)
	}
	r = k.get("manager", "/v1/feedings")
	if dig(r.Body, "page", "total").(float64) != 1 || dig(r.Body, "data", 0, "id") != f2 {
		t.Fatalf("catatan terhapus tidak boleh tampil: %v", r.Body)
	}
	if k.onHand(itemKons) != "370" || k.onHand(itemRumput) != "180" || k.onHand(devUUID(20103)) != "640" {
		t.Fatalf("stok kembali: %s %s %s", k.onHand(itemKons), k.onHand(itemRumput), k.onHand(devUUID(20103)))
	}

	// periode tertutup
	k.closePeriod(k.oldDate())
	k.exec(`UPDATE feedings SET date = $1 WHERE id = $2`, k.oldDate(), f2)
	r = rm("manager", f2, dig(k.get("manager", "/v1/feedings/"+f2).Body, "data", "items", 0, "id").(string), "x")
	k.mustErr(r, 422, "period_closed")
	acts := dig(k.get("manager", "/v1/feedings/"+f2).Body, "data", "allowed_actions").([]any)
	if len(acts) != 1 || acts[0] != "create_again" {
		t.Fatalf("periode tertutup: remove_item harus hilang: %v", acts)
	}
	k.mustErr(k.feed("manager", map[string]any{"date": httpx.FormatDate(k.oldDate())}), 422, "period_closed")
	k.exec(`UPDATE stock_items SET status = 'inactive' WHERE id = $1`, itemRumput)
	k.mustErr(k.feed("manager", nil), 409, "state_conflict")
}

func TestPakanKonkurensi(t *testing.T) {
	k := newKH(t)
	k.as("manager")
	var wg sync.WaitGroup
	res := make([]resp, 5)
	for i := range res {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res[i] = k.post("manager", "/v1/feedings", map[string]any{"time_slot": "morning", "date": k.today, "pen_id": penK1, "purpose": "Pakan harian",
				"items": []any{map[string]any{"item_id": itemRumput, "qty": "50"}}})
		}(i)
	}
	wg.Wait()
	ok, bad := 0, 0
	for _, r := range res {
		switch {
		case r.Status == 201:
			ok++
		case r.Status == 422 && errCode(r) == "insufficient_stock":
			bad++
		default:
			t.Fatalf("hasil tak terduga: %d %v", r.Status, r.Body)
		}
	}
	// 180 kg / 50 kg = 3 sukses; stok tidak pernah minus
	if ok != 3 || bad != 2 || k.onHand(itemRumput) != "30" {
		t.Fatalf("ok=%d bad=%d stok=%s", ok, bad, k.onHand(itemRumput))
	}
	var n int
	_ = k.app.DB.Pool().QueryRow(ctxBG, `SELECT count(DISTINCT number) FROM feedings`).Scan(&n)
	if n != 3 {
		t.Fatalf("nomor pakan harus unik: %d", n)
	}

	// pemakaian non-pakan paralel pada item yang sama
	var wg2 sync.WaitGroup
	res2 := make([]resp, 8)
	officer := k.userID("abk")
	for i := range res2 {
		wg2.Add(1)
		go func(i int) {
			defer wg2.Done()
			res2[i] = k.post("abk", "/v1/stock-items/"+itemVit+"/usages", map[string]any{"qty": "50", "date": k.today, "pen_id": penK1, "officer_id": officer})
		}(i)
	}
	wg2.Wait()
	ok = 0
	for _, r := range res2 {
		if r.Status == 201 {
			ok++
		} else if !(r.Status == 422 && errCode(r) == "insufficient_stock") {
			t.Fatalf("pemakaian paralel: %d %v", r.Status, r.Body)
		}
	}
	if ok != 3 || k.onHand(itemVit) != "30" { // 180 / 50 = 3 sukses
		t.Fatalf("pemakaian paralel ok=%d stok=%s", ok, k.onHand(itemVit))
	}
}
