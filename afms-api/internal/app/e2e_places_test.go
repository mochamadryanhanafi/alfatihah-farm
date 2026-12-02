package app

import (
	"context"
	"strings"
	"testing"

	"afms-api/internal/modules/identity"
	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/tim"
	"afms-api/internal/platform/clientip"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/idem"
	"afms-api/internal/testdb"
)

// Alur ujung-ke-ujung lintas domain dengan adaptor nyata dan FK utuh (testdb.NewIntegration).

// aplLivestockCount adalah port kandang.Livestock minimal untuk uji ini: hanya ActiveCount (dibaca dari tabel
// ternak). Adaptor Livestock penuh dimiliki agen lain; metode lain sengaja nil → panic bila terpanggil.
type aplLivestockCount struct {
	kandang.Livestock
	d *db.DB
}

func (l aplLivestockCount) ActiveCount(ctx context.Context, farmID, penID, blockID string) (int, error) {
	var n int
	err := l.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND pen_id = $2 AND ($3 = '' OR block_id::text = $3) AND status = 'active'`,
		farmID, penID, blockID).Scan(&n)
	return n, err
}

// aplMini merakit router kecil (identity + modul yang didaftarkan reg) di atas basis data terintegrasi,
// untuk modul yang port-nya tak bisa dipasang dari adaptPlaces (tim, kandang).
func aplMini(t *testing.T, reg func(w wireDeps)) *aplEnv {
	t.Helper()
	d := testdb.NewIntegration(t)
	ctx := context.Background()
	if _, err := SeedDev(ctx, d, testPassword); err != nil {
		t.Fatal(err)
	}
	idSvc := identity.NewService(identity.NewPostgres(d))
	router := httpx.NewRouter(httpx.Options{Auth: idSvc, Idem: idem.NewPostgres(d), Tx: d.InTx})
	ip, err := clientip.New(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	identity.NewHandler(idSvc, ip.IP).Register(router)
	reg(wireDeps{DB: d, router: router})
	return &aplEnv{harness: &harness{t: t, app: &App{Router: router, DB: d}}, d: d}
}

// Karantina berawal (catatan kesehatan) dan berakhir (akhiri karantina) membuat dokumen MUTASI-… otomatis lewat
// adaptor Transfers; isi blok dihitung adaptor Places dari tabel ternak; semua nama berasal dari tabel kandang.
func TestAplE2EKarantinaMutasiOtomatis(t *testing.T) {
	e := aplNewEnv(t)
	mgr := e.login("manager@afms.test")
	today := aplToday().Format("2006-01-02")
	krt := devUUID(90010)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, is_quarantine, capacity) VALUES ($1, $2, $3, 'KRT', 'K3-KRT', true, 2)`, krt, DevFarmID, devUUID(103))
	var lid string
	e.scan(`SELECT id::text FROM livestock WHERE eartag = 'DMB-0090'`, nil, &lid)

	body := map[string]any{"date": today, "eartags": []string{"DMB-0090"}, "treatment_type_id": devUUID(10111), "complaint": "Nafsu makan turun",
		"action": "Suntik vitamin", "medicine_item_id": devUUID(20105), "dose": "2 ml", "status_after": "quarantine",
		"quarantine_pen_id": devUUID(103), "quarantine_block_id": krt}

	// obat harus item stok berkategori obat (pakan ditolak oleh adaptor Medicines)
	bad := map[string]any{}
	for k, v := range body {
		bad[k] = v
	}
	bad["medicine_item_id"] = devUUID(20101)
	if r := e.post(mgr, "/v1/health-records", bad); r.Status != 422 {
		t.Fatalf("obat bukan kategori obat mau 422: %d %v", r.Status, r.Body)
	}
	// blok karantina yang bukan karantina ditolak (Block.IsQuarantine dari tabel blocks)
	bad["medicine_item_id"], bad["quarantine_pen_id"], bad["quarantine_block_id"] = devUUID(20105), devUUID(101), devUUID(202)
	if r := e.post(mgr, "/v1/health-records", bad); r.Status != 422 {
		t.Fatalf("blok biasa mau 422: %d %v", r.Status, r.Body)
	}

	d := aplData(t, e.post(mgr, "/v1/health-records", body), 201)
	tr, _ := d["transfer"].(map[string]any)
	inNum, _ := tr["number"].(string)
	if !strings.HasPrefix(inNum, "MUTASI-"+today[:7]+"-") {
		t.Fatalf("nomor mutasi masuk: %v", d)
	}
	rec := d["records"].([]any)[0].(map[string]any)
	if dig(rec, "quarantine", "location", "block_code") != "KRT" || dig(rec, "livestock", "location", "pen_name") != "Kandang 3" ||
		dig(rec, "livestock", "location", "is_quarantine_block") != true {
		t.Fatalf("catatan karantina: %v", rec)
	}
	var effect, reason, health string
	var cnt int
	e.scan(`SELECT t.quarantine_effect, t.reason, t.livestock_count, i.health_status FROM transfers t JOIN transfer_items i ON i.transfer_id = t.id WHERE t.number = $1`, []any{inNum}, &effect, &reason, &cnt, &health)
	if effect != "started" || reason != "quarantine" || cnt != 1 || health != "sick" {
		t.Fatalf("dokumen mutasi masuk: %s %s %d %s", effect, reason, cnt, health)
	}
	// dokumen otomatis terbaca oleh modul Kandang sendiri (jenis/alasan sah menurut CHECK dan kontrak)
	var tid string
	e.scan(`SELECT id::text FROM transfers WHERE number = $1`, []any{inNum}, &tid)
	e.scan(`SELECT l.block_id::text FROM livestock l WHERE l.id = $1`, []any{lid}, &tid) // lokasi ternak diubah oleh Ternak
	if tid != krt {
		t.Fatalf("ternak harus di blok karantina: %s", tid)
	}
	// kapasitas blok karantina (2) dihitung dari ternak aktif → 1 slot tersisa, lalu habis
	pl := aplTernakPlaces{e.d}
	if b, _ := pl.Block(context.Background(), DevFarmID, krt); b == nil || b.Free != 1 || !b.IsQuarantine {
		t.Fatalf("sisa kapasitas karantina: %+v", b)
	}

	// akhiri karantina → kembali ke blok asal, mutasi keluar otomatis
	var qid string
	e.scan(`SELECT active_quarantine_id::text FROM livestock WHERE id = $1`, []any{lid}, &qid)
	q := aplData(t, e.post(mgr, "/v1/quarantines/"+qid+"/end", map[string]any{"is_health_cleared": true, "destination": "origin_block", "notes": "sehat"}), 200)
	endTr, _ := q["end_transfer"].(map[string]any)
	outNum, _ := endTr["number"].(string)
	if q["status"] != "cleared" || !strings.HasPrefix(outNum, "MUTASI-") || outNum == inNum {
		t.Fatalf("akhiri karantina: %v", q)
	}
	e.scan(`SELECT t.quarantine_effect, t.reason, i.to_block_id::text FROM transfers t JOIN transfer_items i ON i.transfer_id = t.id WHERE t.number = $1`, []any{outNum}, &effect, &reason, &tid)
	if effect != "ended" || reason != "other" || tid != devUUID(201) {
		t.Fatalf("dokumen mutasi keluar: %s %s %s", effect, reason, tid)
	}
	e.scan(`SELECT block_id::text, is_quarantined::text FROM livestock WHERE id = $1`, []any{lid}, &tid, &effect)
	if tid != devUUID(201) || effect != "false" {
		t.Fatalf("ternak kembali: %s %s", tid, effect)
	}
	if b, _ := pl.Block(context.Background(), DevFarmID, krt); b.Free != 2 {
		t.Fatalf("blok karantina kosong lagi: %+v", b)
	}
	// dua dokumen berurutan dan tanpa nomor ganda
	if n := e.count(`SELECT count(DISTINCT number) FROM transfers WHERE number IN ($1, $2)`, inNum, outNum); n != 2 {
		t.Fatalf("nomor harus berbeda: %d", n)
	}
}

// Intake ternak baru memakai adaptor Parties/Places (supplier, mitra, kapasitas blok dari tabel nyata).
func TestAplE2EIntakeRujukanNyata(t *testing.T) {
	e := aplNewEnv(t)
	mgr := e.login("manager@afms.test")
	today := aplToday().Format("2006-01-02")
	intake := func(eartag string, extra map[string]any) resp {
		b := map[string]any{"eartag": eartag, "sex": "male", "entry_date": today, "initial_weight_g": 30000, "origin": "purchase",
			"supplier_id": devUUID(3001), "pen_id": devUUID(101), "block_id": devUUID(201)}
		for k, v := range extra {
			b[k] = v
		}
		return e.post(mgr, "/v1/livestock-intakes", b)
	}
	ok := intake("DMB-APL1", nil)
	if ok.Status != 201 {
		t.Fatalf("intake: %d %v", ok.Status, ok.Body)
	}
	if n := e.count(`SELECT count(*) FROM livestock WHERE eartag = 'DMB-APL1' AND pen_id = $1 AND block_id = $2`, devUUID(101), devUUID(201)); n != 1 {
		t.Fatal("ternak tak tersimpan di blok tujuan")
	}
	if r := intake("DMB-APL2", map[string]any{"supplier_id": aplNone}); r.Status != 422 {
		t.Fatalf("supplier tak ada mau 422: %d %v", r.Status, r.Body)
	}
	if r := intake("DMB-APL3", map[string]any{"pen_id": devUUID(102)}); r.Status != 422 { // blok A1 bukan milik kandang 2
		t.Fatalf("blok bukan milik kandang mau 422: %d %v", r.Status, r.Body)
	}
	// blok penuh: kapasitas diturunkan hingga habis → intake ditolak
	e.exec(`UPDATE blocks SET capacity = 2 WHERE id = $1`, devUUID(201)) // 2 ekor kini ada (seed + intake)
	if r := intake("DMB-APL4", nil); r.Status != 422 {
		t.Fatalf("blok penuh mau 422: %d %v", r.Status, r.Body)
	}
}

// Tim memakai adaptor Places (tabel pens/blocks) tanpa bergantung pada tim_place_refs.
func TestAplE2ETimTanpaCermin(t *testing.T) {
	e := aplMini(t, func(w wireDeps) { tim.NewHandler(tim.NewService(w.DB, TimPlaces(w.DB), nil)).Register(w.Handle) })
	e.exec(`DELETE FROM tim_place_refs`) // cermin dikosongkan: seluruh nama harus datang dari tabel kandang
	mgr := e.login("manager@afms.test")

	l := e.do("GET", "/v1/employees?q=Dimas", mgr, nil, nil)
	if l.Status != 200 || dig(l.Body, "data", 0, "placement", "pen", "name") != "Kandang 1" {
		t.Fatalf("daftar ABK: %d %v", l.Status, l.Body)
	}
	pl := map[string]any{"pen_id": devUUID(102), "block_id": devUUID(211), "shift": "night"}
	r := e.post(mgr, "/v1/employees", map[string]any{"name": "Budi Uji", "placement": pl})
	d := aplData(t, r, 201)
	if dig(d, "placement", "pen", "name") != "Kandang 2" || dig(d, "placement", "block", "name") != "A1" {
		t.Fatalf("ABK baru: %v", d)
	}
	// blok milik kandang lain, kandang farm lain, kandang tak ada
	penB, blockB := e.aplFarmBSetup()
	for name, p := range map[string]map[string]any{
		"blok kandang lain": {"pen_id": devUUID(102), "block_id": devUUID(201), "shift": "night"},
		"kandang farm lain": {"pen_id": penB, "block_id": blockB, "shift": "night"},
		"kandang tak ada":   {"pen_id": aplNone, "block_id": devUUID(211), "shift": "night"},
	} {
		if r := e.post(mgr, "/v1/employees", map[string]any{"name": "Budi Gagal", "placement": p}); r.Status != 422 {
			t.Errorf("%s: mau 422, dapat %d %v", name, r.Status, r.Body)
		}
	}
	// pencarian perpindahan ABK menurut nama kandang (Places.Search) memakai tabel kandang
	if r := e.do("GET", "/v1/employee-transfers?q=Kandang%201", mgr, nil, nil); r.Status != 200 || len(r.Body["data"].([]any)) == 0 {
		t.Fatalf("cari menurut kandang: %d %v", r.Status, r.Body)
	}
}

// Serah terima dengan selisih → dokumen SELISIH + notifikasi; penempatan ABK menentukan kandang bawaan form pakan.
func TestAplE2ESerahTerimaSelisih(t *testing.T) {
	e := aplMini(t, func(w wireDeps) {
		svc := kandang.NewService(kandang.Deps{DB: w.DB, Livestock: aplLivestockCount{d: w.DB}, Variance: KandangVariance(w.DB), Placements: KandangPlacements(w.DB)})
		kandang.NewHandler(svc).Register(w.Handle)
	})
	abk := e.login("abk@afms.test")
	today := aplToday().Format("2006-01-02")
	var shiftA, shiftB, mgrID string
	e.scan(`SELECT (SELECT id::text FROM shifts ORDER BY sort_order, name LIMIT 1), (SELECT id::text FROM shifts ORDER BY sort_order DESC, name DESC LIMIT 1), (SELECT user_id::text FROM farm_members WHERE employee_id IS NULL ORDER BY user_id LIMIT 1)`, nil, &shiftA, &shiftB, &mgrID)
	base := func(phys int, block string) map[string]any {
		b := map[string]any{"date": today, "handover_time": "14:00", "from_shift_id": shiftA, "to_shift_id": shiftB, "receiver_id": mgrID,
			"pen_id": devUUID(101), "physical_count": phys, "feed_status": "sufficient", "water_status": "sufficient"}
		if block != "" {
			b["block_id"] = block
		}
		return b
	}

	// sesuai: kandang 1 berisi 4 ekor → tanpa dokumen selisih
	d := aplData(t, e.post(abk, "/v1/handovers", base(4, "")), 201)
	if d["system_count"].(float64) != 4 || d["difference"].(float64) != 0 || d["variance"] != nil {
		t.Fatalf("sesuai: %v", d)
	}
	if n := e.count(`SELECT count(*) FROM variance_documents`); n != 0 {
		t.Fatalf("tanpa selisih tak membuat dokumen: %d", n)
	}

	// selisih −1 pada seluruh kandang
	d = aplData(t, e.post(abk, "/v1/handovers", base(3, "")), 201)
	vnum, _ := dig(d, "variance", "number").(string)
	vid, _ := dig(d, "variance", "id").(string)
	if d["difference"].(float64) != -1 || vnum != "SELISIH-"+today[:7]+"-0001" || vid == "" {
		t.Fatalf("selisih: %v", d)
	}
	var source, srcNum, status string
	var diff int
	var hv string
	e.scan(`SELECT source, source_number, status, difference FROM variance_documents WHERE id = $1`, []any{vid}, &source, &srcNum, &status, &diff)
	e.scan(`SELECT variance_id::text FROM handovers WHERE number = $1`, []any{d["number"]}, &hv)
	if source != "handover" || srcNum != d["number"] || status != "open" || diff != -1 || hv != vid { // handovers.variance_id → FK utuh ke dokumen
		t.Fatalf("dokumen selisih: %s %s %s %d %s", source, srcNum, status, diff, hv)
	}
	// selisih untuk satu blok → dokumen kedua dengan baris "Blok …"
	d2 := aplData(t, e.post(abk, "/v1/handovers", base(0, devUUID(201))), 201)
	vid2, _ := dig(d2, "variance", "id").(string)
	var label string
	e.scan(`SELECT label FROM variance_lines WHERE variance_id = $1`, []any{vid2}, &label)
	if label != "Blok A1" || dig(d2, "variance", "number") != "SELISIH-"+today[:7]+"-0002" {
		t.Fatalf("selisih blok: %q %v", label, d2)
	}

	// notifikasi handover_variance (diterima pemegang variance.view; pengiriman ke pengguna ditangani modul umum)
	if n := e.count(`SELECT count(*) FROM notifications WHERE type = 'handover_variance' AND dedup_key LIKE 'handover_variance:%'`); n != 2 {
		t.Fatalf("jumlah notifikasi: %d", n)
	}

	// penempatan ABK → kandang bawaan form pakan (adaptor Placements)
	e.exec(`DELETE FROM employee_placements WHERE employee_id = $1`, devUUID(5001))
	f := e.do("GET", "/v1/feedings/form", abk, nil, nil)
	if f.Status != 200 || dig(f.Body, "data", "default_pen") != nil {
		t.Fatalf("tanpa penempatan: %d %v", f.Status, f.Body)
	}
	e.exec(`INSERT INTO employee_placements (id, farm_id, employee_id, pen_id, block_id, shift, effective_date) VALUES ($1, $2, $3, $4, $5, 'morning', '2000-01-01')`,
		devUUID(95001), DevFarmID, devUUID(5001), devUUID(102), devUUID(211))
	if f = e.do("GET", "/v1/feedings/form", abk, nil, nil); dig(f.Body, "data", "default_pen", "code") != "K2" {
		t.Fatalf("kandang bawaan: %v", f.Body)
	}
}
