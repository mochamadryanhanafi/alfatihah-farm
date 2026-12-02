package app

import (
	"fmt"

	"afms-api/internal/modules/kandang"
	"strings"
	"sync"
	"testing"
)

func (k *kh) transfer(role string, over map[string]any) resp {
	body := map[string]any{"type": "block", "date": k.today, "source_pen_id": penK1, "source_block_id": blkK1A1, "dest_pen_id": penK1,
		"dest_block_id": blkK1A2, "reason": "separation"}
	for key, v := range over {
		if v == nil {
			delete(body, key)
		} else {
			body[key] = v
		}
	}
	return k.post(role, "/v1/transfers", body)
}

func TestMutasiValidasi(t *testing.T) {
	k := newKH(t)
	a := k.animals(3, penK1, blkK1A1)

	r := k.post("manager", "/v1/transfers", map[string]any{})
	k.mustErr(r, 422, "validation_failed")
	want := map[string]string{"type": "Jenis mutasi wajib dipilih.", "date": "Tanggal mutasi wajib diisi.", "livestock_ids": "Pilih minimal satu ternak.",
		"dest_pen_id": "Kandang tujuan wajib dipilih.", "dest_block_id": "Blok tujuan wajib dipilih.", "reason": "Alasan mutasi wajib dipilih."}
	got := fieldMsgs(r)
	for f, m := range want {
		if got[f] != m {
			t.Errorf("field %s: mau %q, dapat %q", f, m, got[f])
		}
	}

	cases := []struct {
		name  string
		over  map[string]any
		field string
		msg   string
	}{
		{"kandang sama", map[string]any{"type": "pen", "dest_pen_id": penK1, "source_block_id": nil}, "dest_pen_id", "Mutasi Kandang harus ke kandang lain."},
		{"blok beda kandang", map[string]any{"dest_pen_id": penK2}, "dest_pen_id", "Mutasi Blok harus di kandang yang sama."},
		{"blok sama", map[string]any{"dest_block_id": blkK1A1}, "dest_block_id", "Blok tujuan sama dengan blok asal."},
		{"tanggal depan", map[string]any{"date": "2999-01-01"}, "date", "Tanggal mutasi tidak boleh melewati hari ini."},
		{"alasan lain", map[string]any{"reason": "other"}, "reason_note", "Keterangan alasan wajib diisi."},
		{"alasan karantina", map[string]any{"reason": "quarantine"}, "quarantine_reason", "Alasan karantina wajib dipilih."},
		{"blok asal", map[string]any{"source_block_id": nil}, "source_block_id", "Blok asal wajib dipilih."},
		{"kandang asal", map[string]any{"source_pen_id": nil}, "source_pen_id", "Kandang asal wajib dipilih."},
	}
	for _, c := range cases {
		over := map[string]any{"livestock_ids": a[:1]}
		for kk, v := range c.over {
			over[kk] = v
		}
		r := k.transfer("manager", over)
		k.mustErr(r, 422, "validation_failed")
		if fieldMsgs(r)[c.field] != c.msg {
			t.Errorf("%s: field %s mau %q, dapat %v", c.name, c.field, c.msg, fieldMsgs(r))
		}
	}
	// ternak dobel
	r = k.transfer("manager", map[string]any{"livestock_ids": []string{a[0], a[0]}})
	k.mustErr(r, 422, "validation_failed")
	if _, ok := fieldMsgs(r)["livestock_ids.1"]; !ok {
		t.Errorf("duplikat harus bergalat di livestock_ids.1: %v", fieldMsgs(r))
	}
	k.mustErr(k.transfer("finance", map[string]any{"livestock_ids": a[:1]}), 403, "forbidden")
	k.mustErr(k.transfer("manager", map[string]any{"livestock_ids": []string{devUUID(424242)}}), 422, "reference_not_found")
	r = k.transfer("manager", map[string]any{"livestock_ids": []string{devUUID(424242)}})
	if r.Body["error"].(map[string]any)["message"] != "Mutasi tidak dapat diproses." || fieldMsgs(r)["livestock_ids.0"] != "Ternak tidak ditemukan." {
		t.Errorf("reference_not_found: %v", r.Body)
	}
}

func TestMutasiAlurDanKarantina(t *testing.T) {
	k := newKH(t)
	a := k.animals(5, penK1, blkK1A1)
	b := k.animals(3, penK1, blkK1B1)

	// --- sukses: pindah blok ---
	key := map[string]string{"Idempotency-Key": "mutasi-1"}
	body := map[string]any{"type": "block", "date": k.today, "source_pen_id": penK1, "source_block_id": blkK1A1, "dest_pen_id": penK1,
		"dest_block_id": blkK1A2, "livestock_ids": a[:2], "reason": "separation", "notes": "uji"}
	r := k.do("POST", "/v1/transfers", k.as("abk"), body, key) // ABK punya transfer.manage
	k.mustStatus(r, 201)
	d := r.Body["data"].(map[string]any)
	num := d["number"].(string)
	if !strings.HasPrefix(num, "MUTASI-"+k.today[:7]+"-0001") || d["status"] != "recorded" || d["livestock_count"].(float64) != 2 ||
		d["quarantine_effect"] != "none" || dig(d, "source_block", "code") != "K1-A1" || dig(d, "dest_block", "code") != "K1-A2" ||
		dig(d, "items", 0, "result") != "moved" || dig(d, "pic", "name") != "ABK Contoh" || d["notes"] != "uji" {
		t.Fatalf("hasil mutasi: %v", d)
	}
	if k.mem.Livestock.Get(a[0]).BlockID != blkK1A2 || k.mem.Livestock.Get(a[2]).BlockID != blkK1A1 {
		t.Fatal("lokasi ternak harus diperbarui lewat port")
	}
	// putar ulang idempoten
	r2 := k.do("POST", "/v1/transfers", k.as("abk"), body, key)
	if r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" || dig(r2.Body, "data", "id") != d["id"] {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	var cnt int
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT count(*) FROM transfers`).Scan(&cnt); err != nil || cnt != 1 {
		t.Fatalf("mutasi ganda: %d %v", cnt, err)
	}
	// detail + blok saat ini + recent_events
	id := d["id"].(string)
	r = k.get("abk", "/v1/transfers/"+id)
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "items", 0, "current_block", "code") != "K1-A2" || dig(r.Body, "data", "created_by", "name") != "ABK Contoh" ||
		len(dig(r.Body, "data", "quarantine_items").([]any)) != 0 {
		t.Fatalf("detail: %v", r.Body)
	}
	r = k.get("abk", "/v1/blocks/"+blkK1A2)
	if dig(r.Body, "data", "recent_events", 0, "direction") != "in" || dig(r.Body, "data", "recent_events", 0, "transfer_id") != id ||
		dig(r.Body, "data", "recent_events", 0, "from", "block", "code") != "K1-A1" {
		t.Fatalf("recent_events A2: %v", dig(r.Body, "data", "recent_events"))
	}
	if dig(k.get("abk", "/v1/blocks/"+blkK1A1).Body, "data", "recent_events", 0, "direction") != "out" {
		t.Fatal("recent_events A1 mau out")
	}

	// --- konflik: ternak sudah pindah ---
	k.mustErr(k.transfer("manager", map[string]any{"livestock_ids": a[:1], "dest_block_id": blkK1B2}), 409, "state_conflict")
	// ternak nonaktif
	k.mut(a[4], func(x *kandang.Animal) { x.Active = false })
	r = k.transfer("manager", map[string]any{"livestock_ids": a[4:5], "dest_block_id": blkK1B2})
	k.mustErr(r, 409, "state_conflict")
	if r.Body["error"].(map[string]any)["message"] != "Sebagian ternak sudah berpindah atau tidak aktif. Muat ulang daftar ternak." {
		t.Fatalf("pesan konflik: %v", r.Body)
	}

	// --- kapasitas ---
	k.exec(`UPDATE blocks SET capacity = 1 WHERE id = $1`, blkK1B2)
	r = k.transfer("manager", map[string]any{"livestock_ids": a[2:4], "dest_block_id": blkK1B2})
	k.mustErr(r, 422, "out_of_range")
	if fieldMsgs(r)["dest_block_id"] != "Blok B2 (K1-B2) tidak cukup: sisa 1 ekor." {
		t.Fatalf("pesan kapasitas: %v", fieldMsgs(r))
	}
	k.exec(`UPDATE blocks SET capacity = 12 WHERE id = $1`, blkK1B2)

	// --- karantina ---
	k.exec(`UPDATE blocks SET is_quarantine = true WHERE id = $1`, blkK1B2)
	r = k.transfer("manager", map[string]any{"livestock_ids": a[2:3], "dest_block_id": blkK1B2})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["dest_block_id"] != "Blok B2 adalah blok karantina — pilih alasan Karantina (Sakit / Melahirkan) agar ternak tercatat di halaman Karantina." ||
		r.Body["error"].(map[string]any)["message"] != "Mutasi tidak dapat diproses." {
		t.Fatalf("galat blok karantina: %v", r.Body)
	}
	// alasan karantina tetapi tujuan blok biasa
	r = k.transfer("manager", map[string]any{"livestock_ids": a[2:3], "dest_block_id": blkK1A2, "reason": "quarantine", "quarantine_reason": "sick"})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["reason"] != "Alasan Karantina hanya untuk tujuan blok karantina." {
		t.Fatalf("galat alasan: %v", fieldMsgs(r))
	}
	// masuk karantina → started
	r = k.transfer("manager", map[string]any{"livestock_ids": a[2:4], "dest_block_id": blkK1B2, "reason": "quarantine", "quarantine_reason": "sick"})
	k.mustStatus(r, 201)
	if dig(r.Body, "data", "quarantine_effect") != "started" || dig(r.Body, "data", "quarantine_count").(float64) != 2 ||
		dig(r.Body, "data", "quarantine_reason") != "sick" || !k.mem.Livestock.Get(a[2]).Quarantined {
		t.Fatalf("mulai karantina: %v", r.Body)
	}
	if len(dig(r.Body, "data", "quarantine_items").([]any)) != 2 || dig(r.Body, "data", "quarantine_items", 0, "quarantine_days") != nil {
		t.Fatalf("quarantine_items started: %v", dig(r.Body, "data", "quarantine_items"))
	}
	// pindah antar blok karantina tidak mengubah episode
	k.exec(`UPDATE blocks SET is_quarantine = true WHERE id = $1`, blkK1B1)
	r = k.transfer("manager", map[string]any{"livestock_ids": a[2:3], "source_block_id": blkK1B2, "dest_block_id": blkK1B1, "reason": "quarantine", "quarantine_reason": "sick"})
	k.mustStatus(r, 201)
	if dig(r.Body, "data", "quarantine_effect") != "none" {
		t.Fatalf("antar karantina mau none: %v", r.Body)
	}
	k.exec(`UPDATE blocks SET is_quarantine = false WHERE id = $1`, blkK1B1)
	// keluar karantina → ended + hari karantina
	k.mut(a[3], func(x *kandang.Animal) { x.Quarantined, x.QuarantineDay = true, 6 })
	r = k.transfer("manager", map[string]any{"livestock_ids": a[3:4], "source_block_id": blkK1B2, "dest_block_id": blkK1B1, "reason": "other", "reason_note": "Sudah sehat"})
	k.mustStatus(r, 201)
	if dig(r.Body, "data", "quarantine_effect") != "ended" || dig(r.Body, "data", "quarantine_count").(float64) != 1 ||
		dig(r.Body, "data", "quarantine_items", 0, "quarantine_days").(float64) != 6 || dig(r.Body, "data", "reason_note") != "Sudah sehat" {
		t.Fatalf("akhir karantina: %v", r.Body)
	}
	if k.mem.Livestock.Get(a[3]).Quarantined {
		t.Fatal("episode karantina harus ditutup")
	}

	// --- mutasi hewan: beda kandang → galat; beda blok → source_block null ---
	c := k.animals(2, penK2, blkK2A1)
	r = k.post("manager", "/v1/transfers", map[string]any{"type": "animal", "date": k.today, "livestock_ids": []string{b[0], c[0]},
		"dest_pen_id": penK3, "dest_block_id": blkK3A1, "reason": "capacity"})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["livestock_ids"] != "Ternak yang dipilih harus berada di kandang asal yang sama." {
		t.Fatalf("beda kandang: %v", r.Body)
	}
	r = k.post("manager", "/v1/transfers", map[string]any{"type": "animal", "date": k.today, "livestock_ids": []string{b[0], a[0]},
		"dest_pen_id": penK3, "dest_block_id": blkK3A1, "reason": "capacity"})
	k.mustStatus(r, 201)
	if r.Body["data"].(map[string]any)["source_block"] != nil || dig(r.Body, "data", "source_pen", "code") != "K1" || dig(r.Body, "data", "type") != "animal" {
		t.Fatalf("mutasi hewan multi-blok: %v", r.Body)
	}

	// --- mutasi lama berstatus Dikirim: in_transit tidak bisa dimutasi lagi, aksi receive diabaikan mobile ---
	tid := devUUID(8001)
	k.exec(`INSERT INTO transfers (id, farm_id, number, type, status, date, source_pen_id, dest_pen_id, livestock_count, reason, pic_id, created_by)
		VALUES ($1, $2, 'MUTASI-2026-10-0014', 'pen', 'sent', '2026-10-30', $3, $4, 1, 'capacity', $5, $5)`, tid, DevFarmID, penK2, penK3, k.userID("manager"))
	k.exec(`INSERT INTO transfer_items (id, transfer_id, farm_id, livestock_id, eartag, to_pen_id, result) VALUES ($1, $2, $3, $4, 'DMB-X', $5, 'in_transit')`,
		devUUID(8002), tid, DevFarmID, c[1], penK3)
	k.mustErr(k.post("manager", "/v1/transfers", map[string]any{"type": "animal", "date": k.today, "livestock_ids": c[1:2],
		"dest_pen_id": penK3, "dest_block_id": blkK3A1, "reason": "capacity"}), 409, "state_conflict")
	r = k.get("manager", "/v1/transfers/"+tid)
	if acts := dig(r.Body, "data", "allowed_actions").([]any); len(acts) != 1 || acts[0] != "receive" {
		t.Fatalf("receive untuk Dikirim: %v", acts)
	}
	if dig(k.get("abk", "/v1/transfers?status=sent&period=all").Body, "page", "total").(float64) != 1 {
		t.Fatal("filter status=sent")
	}

	// --- daftar & ringkasan ---
	r = k.get("manager", "/v1/transfers")
	k.mustStatus(r, 200)
	sum := r.Body["summary"].(map[string]any)
	cb := sum["count_by_type"].(map[string]any)
	if sum["transfer_count"].(float64) != 5 || cb["block"].(float64) != 4 || cb["animal"].(float64) != 1 {
		t.Fatalf("summary: %v", sum)
	}
	if dig(r.Body, "page", "total").(float64) != 5 { // 5 recorded bulan ini; yang Dikirim berdate Oktober
		t.Fatalf("total daftar: %v", dig(r.Body, "page"))
	}
	r = k.get("manager", "/v1/transfers?type=animal")
	if dig(r.Body, "page", "total").(float64) != 1 || r.Body["summary"].(map[string]any)["transfer_count"].(float64) != 5 {
		t.Fatalf("filter tipe tidak boleh mengubah summary: %v", r.Body)
	}
	if dig(k.get("manager", "/v1/transfers?pen_id="+penK3).Body, "page", "total").(float64) != 1 {
		t.Fatal("pen_id cocok dengan asal ATAU tujuan")
	}
	r = k.get("manager", "/v1/transfers?limit=2")
	if len(r.Body["data"].([]any)) != 2 || dig(r.Body, "page", "has_more") != true {
		t.Fatalf("paging: %v", r.Body["page"])
	}
	cur := dig(r.Body, "page", "next_cursor").(string)
	r = k.get("manager", "/v1/transfers?limit=2&cursor="+cur)
	if len(r.Body["data"].([]any)) != 2 {
		t.Fatalf("halaman 2: %v", r.Body)
	}
	k.mustStatus(k.get("manager", "/v1/transfers?type=zzz"), 400)
	k.mustStatus(k.get("manager", "/v1/transfers?sort=zzz"), 400)
	k.mustErr(k.get("manager", "/v1/transfers/"+devUUID(1)), 404, "not_found")
	k.mustErr(k.get("finance", "/v1/transfers"), 403, "forbidden")
}

func TestMutasiKandidat(t *testing.T) {
	k := newKH(t)
	a := k.animals(4, penK1, blkK1A1)
	k.animals(2, penK1, blkK1A2)
	k.mut(a[0], func(x *kandang.Animal) { x.Quarantined, x.QuarantineDay = true, 6 })

	k.mustErr(k.get("manager", "/v1/transfers/candidates"), 422, "validation_failed")
	k.mustErr(k.get("manager", "/v1/transfers/candidates?type=pen"), 422, "validation_failed")
	k.mustErr(k.get("manager", "/v1/transfers/candidates?type=block&source_pen_id="+penK1), 422, "validation_failed")
	k.mustErr(k.get("finance", "/v1/transfers/candidates?type=animal"), 403, "forbidden")
	k.mustErr(k.get("abk", "/v1/transfers/candidates?type=block&source_pen_id="+penK1+"&source_block_id="+blkK2A1), 422, "reference_not_found")

	r := k.get("abk", "/v1/transfers/candidates?type=block&source_pen_id="+penK1+"&source_block_id="+blkK1A1)
	k.mustStatus(r, 200)
	sum := r.Body["summary"].(map[string]any)
	if dig(r.Body, "page", "total").(float64) != 4 || sum["source_population"].(float64) != 4 || sum["quarantined_count"].(float64) != 1 ||
		dig(r.Body, "data", 0, "is_quarantined") != true || dig(r.Body, "data", 0, "quarantine_day").(float64) != 6 ||
		dig(r.Body, "data", 0, "block", "code") != "K1-A1" || dig(r.Body, "data", 1, "quarantine_day") != nil {
		t.Fatalf("kandidat blok: %v", r.Body)
	}
	r = k.get("abk", "/v1/transfers/candidates?type=pen&source_pen_id="+penK1+"&limit=4")
	if dig(r.Body, "page", "total").(float64) != 6 || dig(r.Body, "page", "has_more") != true || len(r.Body["data"].([]any)) != 4 {
		t.Fatalf("kandidat kandang: %v", r.Body)
	}
	cur := dig(r.Body, "page", "next_cursor").(string)
	r = k.get("abk", "/v1/transfers/candidates?type=pen&source_pen_id="+penK1+"&limit=4&cursor="+cur)
	if len(r.Body["data"].([]any)) != 2 || dig(r.Body, "page", "has_more") != false {
		t.Fatalf("halaman 2 kandidat: %v", r.Body)
	}
	// animal: bawaan hanya yang dikarantina; scope=all semua
	r = k.get("abk", "/v1/transfers/candidates?type=animal")
	if dig(r.Body, "page", "total").(float64) != 1 {
		t.Fatalf("animal quarantined: %v", r.Body)
	}
	r = k.get("abk", "/v1/transfers/candidates?type=animal&scope=all&q="+k.mem.Livestock.Get(a[1]).Eartag)
	if dig(r.Body, "page", "total").(float64) != 1 || dig(r.Body, "data", 0, "livestock_id") != a[1] {
		t.Fatalf("animal all + q: %v", r.Body)
	}
}

func TestMutasiKonkurensiKapasitas(t *testing.T) {
	k := newKH(t)
	k.animals(6, penK2, blkK2B1) // tujuan: isi 6 dari 12 → sisa 6
	x := k.animals(5, penK2, blkK2A2)
	y := k.animals(5, penK2, blkK2A2)
	k.as("manager")
	var wg sync.WaitGroup
	results := make([]resp, 2)
	for i, set := range [][]string{x, y} {
		wg.Add(1)
		go func(i int, set []string) {
			defer wg.Done()
			results[i] = k.post("manager", "/v1/transfers", map[string]any{"type": "animal", "date": k.today, "livestock_ids": set,
				"dest_pen_id": penK2, "dest_block_id": blkK2B1, "reason": "capacity"})
		}(i, set)
	}
	wg.Wait()
	ok, full := 0, 0
	for _, r := range results {
		switch {
		case r.Status == 201:
			ok++
		case r.Status == 422 && errCode(r) == "out_of_range":
			full++
		default:
			t.Fatalf("hasil tak terduga: %d %v", r.Status, r.Body)
		}
	}
	if ok != 1 || full != 1 {
		t.Fatalf("mau tepat satu sukses dan satu out_of_range, dapat ok=%d full=%d", ok, full)
	}
	if n, _ := k.mem.Livestock.ActiveCount(ctxBG, DevFarmID, penK2, blkK2B1); n != 11 {
		t.Fatalf("isi blok tujuan mau 11, dapat %d", n)
	}
	_ = fmt.Sprint
}
