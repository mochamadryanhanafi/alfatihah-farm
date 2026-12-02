package app

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/selisih"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/testdb"
)

// Uji kontrak perilaku adaptor "places" (adapters_places.go) dan dokumen selisih, dengan skema produksi (FK utuh).

const (
	aplFarmB = "01930000-0000-7000-8000-00000000f0b1" // farm kedua, untuk uji lingkup farm
	aplNone  = "01930000-0000-7000-8000-00000000dead" // uuid sah yang tak ada
)

type aplEnv struct {
	*harness
	d   *db.DB
	seq atomic.Int64
}

func aplNewEnv(t *testing.T) *aplEnv {
	t.Helper()
	d := testdb.NewIntegration(t) // FK lintas domain utuh
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return &aplEnv{harness: &harness{t: t, app: a}, d: d}
}

func (e *aplEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Pool().Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("SQL gagal: %v\n%s", err, sql)
	}
}

func (e *aplEnv) scan(sql string, args []any, dst ...any) {
	e.t.Helper()
	if err := e.d.Pool().QueryRow(context.Background(), sql, args...).Scan(dst...); err != nil {
		e.t.Fatalf("SQL gagal: %v\n%s", err, sql)
	}
}

func (e *aplEnv) count(sql string, args ...any) int {
	e.t.Helper()
	var n int
	e.scan(sql, args, &n)
	return n
}

func (e *aplEnv) post(tok, path string, body any) resp {
	return e.do("POST", path, tok, body, map[string]string{"Idempotency-Key": fmt.Sprintf("apl-%d", e.seq.Add(1))})
}

// aplData mengambil objek "data" dari respons sukses atau gagal bila bukan.
func aplData(t *testing.T, r resp, status int) map[string]any {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d (mau %d): %v", r.Status, status, r.Body)
	}
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func aplToday() time.Time {
	n := time.Now().In(httpx.Jakarta)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// aplFarmBSetup membuat farm B dengan satu kandang dan satu blok.
func (e *aplEnv) aplFarmBSetup() (pen, block string) {
	e.exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm B', 'B') ON CONFLICT DO NOTHING`, aplFarmB)
	pen, block = devUUID(90001), devUUID(90002)
	e.exec(`INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'Kandang Farm B', 'KB1')`, pen, aplFarmB)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, 'B-A1', 'KB1-A1', 5)`, block, aplFarmB, pen)
	return pen, block
}

func TestAplTernakPlaces(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	p := aplTernakPlaces{e.d}
	penB, blockB := e.aplFarmBSetup()
	pen1, pen3, a1, q3 := devUUID(101), devUUID(103), devUUID(201), devUUID(224)

	// Pen: ada / farm lain / tak ada / bukan uuid / nonaktif
	if r, err := p.Pen(ctx, DevFarmID, pen1); err != nil || r == nil || r.Name != "Kandang 1" {
		t.Fatalf("Pen: %v %v", r, err)
	}
	for name, c := range map[string][2]string{"farm lain": {DevFarmID, penB}, "tak ada": {DevFarmID, aplNone}, "bukan uuid": {DevFarmID, "bukan-uuid"}, "farm B": {aplFarmB, pen1}} {
		if r, err := p.Pen(ctx, c[0], c[1]); err != nil || r != nil {
			t.Fatalf("Pen %s mau nil, dapat %v %v", name, r, err)
		}
	}
	e.exec(`UPDATE pens SET is_active = false WHERE id = $1`, pen3)
	if r, _ := p.Pen(ctx, DevFarmID, pen3); r != nil {
		t.Fatalf("kandang nonaktif harus nil: %v", r)
	}
	e.exec(`UPDATE pens SET is_active = true WHERE id = $1`, pen3)

	// Block: kode = nama blok; Free = kapasitas − ternak aktif (seed: 1 ekor di K1-A1, kapasitas 12)
	b, err := p.Block(ctx, DevFarmID, a1)
	if err != nil || b == nil || b.Code != "A1" || b.PenID != pen1 || b.IsQuarantine || b.Free != 11 {
		t.Fatalf("Block A1: %+v %v", b, err)
	}
	e.exec(`UPDATE livestock SET status = 'dead' WHERE farm_id = $1 AND block_id = $2`, DevFarmID, a1) // tak aktif → tak menghitung
	if b, _ = p.Block(ctx, DevFarmID, a1); b.Free != 12 {
		t.Fatalf("Free setelah ternak mati: %d", b.Free)
	}
	e.exec(`UPDATE blocks SET is_quarantine = true, capacity = 0 WHERE id = $1`, q3) // kapasitas 0 + 1 ternak aktif → Free dijepit 0
	if b, _ = p.Block(ctx, DevFarmID, q3); b == nil || !b.IsQuarantine || b.Free != 0 {
		t.Fatalf("Block karantina penuh: %+v", b)
	}
	if b, err := p.Block(ctx, DevFarmID, blockB); err != nil || b != nil {
		t.Fatalf("blok farm lain mau nil: %v %v", b, err)
	}
	e.exec(`UPDATE blocks SET is_active = false WHERE id = $1`, devUUID(202))
	if b, _ := p.Block(ctx, DevFarmID, devUUID(202)); b != nil {
		t.Fatal("blok nonaktif harus nil")
	}
	if b, _ := p.Block(ctx, DevFarmID, "xx"); b != nil {
		t.Fatal("bukan uuid harus nil")
	}

	// Resolve massal: kunci tak dikenal dilewati tanpa galat; farm lain tak terbaca
	keys := []ternak.PlaceKey{{PenID: pen1, BlockID: a1}, {PenID: pen1}, {PenID: pen3, BlockID: q3}, {PenID: aplNone}, {PenID: "bukan-uuid", BlockID: "x"}, {PenID: penB, BlockID: blockB}}
	m, err := p.Resolve(ctx, DevFarmID, keys)
	if err != nil || len(m) != 3 {
		t.Fatalf("Resolve: %v %v", m, err)
	}
	if got := m[keys[0]]; got.PenName != "Kandang 1" || got.BlockCode != "A1" || got.Quarantine {
		t.Fatalf("Resolve blok: %+v", got)
	}
	if got := m[keys[1]]; got.PenName != "Kandang 1" || got.BlockCode != "" {
		t.Fatalf("Resolve tanpa blok: %+v", got)
	}
	if got := m[keys[2]]; got.BlockCode != "B2" || !got.Quarantine {
		t.Fatalf("Resolve karantina: %+v", got)
	}
	if m, err := p.Resolve(ctx, DevFarmID, nil); err != nil || len(m) != 0 {
		t.Fatalf("Resolve kosong: %v %v", m, err)
	}
	if err := p.Adjust(ctx, DevFarmID, []ternak.BlockDelta{{BlockID: a1, Heads: 1}}); err != nil {
		t.Fatal(err)
	}
}

func TestAplTernakParties(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	p := aplTernakParties{e.d}
	m := aplTernakMedicines{e.d}
	sup, partner, settled, emp, inactiveEmp := devUUID(3001), devUUID(4001), devUUID(50301), devUUID(5001), devUUID(50603)

	if r, err := p.Supplier(ctx, DevFarmID, sup); err != nil || r == nil || r.Name != "CV Sumber Ternak Makmur" {
		t.Fatalf("Supplier: %v %v", r, err)
	}
	if r, _ := p.Supplier(ctx, aplFarmB, sup); r != nil {
		t.Fatal("supplier farm lain harus nil")
	}
	e.exec(`UPDATE suppliers SET is_active = false WHERE id = $1`, devUUID(3002))
	if r, _ := p.Supplier(ctx, DevFarmID, devUUID(3002)); r != nil {
		t.Fatal("supplier nonaktif harus nil")
	}
	if r, err := p.Partner(ctx, DevFarmID, partner); err != nil || r == nil || r.Name != "Pak Yusuf" {
		t.Fatalf("Partner: %v %v", r, err)
	}
	if r, _ := p.Partner(ctx, DevFarmID, settled); r != nil {
		t.Fatalf("mitra settled tak menerima ternak: %v", r)
	}
	if r, err := p.Employee(ctx, DevFarmID, emp); err != nil || r == nil || r.Name != "Dimas Aryanto" {
		t.Fatalf("Employee: %v %v", r, err)
	}
	if r, _ := p.Employee(ctx, DevFarmID, inactiveEmp); r != nil {
		t.Fatalf("pegawai nonaktif harus nil: %v", r)
	}
	if r, _ := p.Employee(ctx, DevFarmID, "bukan-uuid"); r != nil {
		t.Fatal("bukan uuid harus nil")
	}

	// Medicine: hanya kategori berjenis obat
	if r, err := m.Medicine(ctx, DevFarmID, devUUID(20105)); err != nil || r == nil || r.Name != "Obat Cacing" {
		t.Fatalf("Medicine: %v %v", r, err)
	}
	for _, id := range []string{devUUID(20101), devUUID(20107), aplNone} { // pakan, vitamin, tak ada
		if r, err := m.Medicine(ctx, DevFarmID, id); err != nil || r != nil {
			t.Fatalf("Medicine %s mau nil: %v %v", id, r, err)
		}
	}
	if r, _ := m.Medicine(ctx, aplFarmB, devUUID(20105)); r != nil {
		t.Fatal("obat farm lain harus nil")
	}
	e.exec(`UPDATE stock_items SET status = 'inactive' WHERE id = $1`, devUUID(20105))
	if r, _ := m.Medicine(ctx, DevFarmID, devUUID(20105)); r != nil {
		t.Fatal("obat nonaktif harus nil")
	}
}

func TestAplTernakTransfersCreateAuto(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	tr := aplTernakTransfers{e.d}
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, is_quarantine, capacity) VALUES ($1, $2, $3, 'KRT', 'K3-KRT', true, 4)`, devUUID(90010), DevFarmID, devUUID(103))
	a1, krt := ternak.Place{PenID: devUUID(101), BlockID: devUUID(201)}, ternak.Place{PenID: devUUID(103), BlockID: devUUID(90010)}
	today := aplToday()
	var lids [2]string
	e.scan(`SELECT (SELECT id::text FROM livestock WHERE eartag = 'DMB-0090'), (SELECT id::text FROM livestock WHERE eartag = 'DMB-0091')`, nil, &lids[0], &lids[1])

	var in1, out1 ternak.Ref
	err := e.d.InTx(ctx, func(ctx context.Context) error {
		var err error
		in1, err = tr.CreateAuto(ctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "quarantine_in", Reason: "Karantina · Sakit",
			Moves: []ternak.TransferMove{{LivestockID: lids[0], Eartag: "DMB-0090", From: a1, To: krt}, {LivestockID: lids[1], Eartag: "DMB-0091", From: ternak.Place{PenID: devUUID(101), BlockID: devUUID(202)}, To: krt}}})
		if err != nil {
			return err
		}
		out1, err = tr.CreateAuto(ctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "quarantine_out", Reason: "Keluar karantina",
			Moves: []ternak.TransferMove{{LivestockID: lids[0], Eartag: "DMB-0090", From: krt, To: a1}}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	prefix := "MUTASI-" + today.Format("2006-01") + "-"
	if in1.Name != prefix+"0001" || out1.Name != prefix+"0002" || in1.ID == "" || in1.ID == out1.ID {
		t.Fatalf("nomor/id: %+v %+v", in1, out1)
	}
	var typ, status, reason, effect string
	var qreason *string
	var cnt, qcnt int
	e.scan(`SELECT type, status, reason, quarantine_reason, quarantine_effect, livestock_count, quarantine_count FROM transfers WHERE id = $1`, []any{in1.ID},
		&typ, &status, &reason, &qreason, &effect, &cnt, &qcnt)
	if typ != "animal" || status != "recorded" || reason != "quarantine" || qreason == nil || *qreason != "sick" || effect != "started" || cnt != 2 || qcnt != 2 {
		t.Fatalf("mutasi masuk: %s %s %s %v %s %d %d", typ, status, reason, qreason, effect, cnt, qcnt)
	}
	e.scan(`SELECT reason, quarantine_reason, quarantine_effect FROM transfers WHERE id = $1`, []any{out1.ID}, &reason, &qreason, &effect)
	if reason != "other" || qreason != nil || effect != "ended" {
		t.Fatalf("mutasi keluar: %s %v %s", reason, qreason, effect)
	}
	if n := e.count(`SELECT count(*) FROM transfer_items WHERE transfer_id = $1 AND to_block_id = $2 AND health_status = 'sick' AND quarantine_changed`, in1.ID, devUUID(90010)); n != 2 {
		t.Fatalf("butir mutasi masuk: %d", n)
	}
	// "birth" dikenali dari alasan
	if err := e.d.InTx(ctx, func(ctx context.Context) error {
		r, err := tr.CreateAuto(ctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "quarantine_in", Reason: "Karantina · Melahirkan",
			Moves: []ternak.TransferMove{{LivestockID: lids[1], Eartag: "DMB-0091", From: a1, To: krt}}})
		if err == nil {
			err = e.d.Q(ctx).QueryRow(ctx, `SELECT quarantine_reason FROM transfers WHERE id = $1`, r.ID).Scan(&qreason)
		}
		return err
	}); err != nil || qreason == nil || *qreason != "birth" {
		t.Fatalf("alasan lahir: %v %v", qreason, err)
	}

	// galat → seluruh transaksi dibatalkan (tak ada dokumen setengah jadi, nomor tidak bolong)
	before := e.count(`SELECT count(*) FROM transfers`)
	err = e.d.InTx(ctx, func(ctx context.Context) error {
		if _, err := tr.CreateAuto(ctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "quarantine_in", Reason: "x",
			Moves: []ternak.TransferMove{{LivestockID: lids[0], Eartag: "DMB-0090", From: a1, To: krt}}}); err != nil {
			return err
		}
		_, err := tr.CreateAuto(ctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "quarantine_in", Reason: "x",
			Moves: []ternak.TransferMove{{LivestockID: aplNone, Eartag: "X", From: a1, To: krt}}}) // ternak tak ada → FK
		return err
	})
	if err == nil || e.count(`SELECT count(*) FROM transfers`) != before {
		t.Fatalf("rollback: err=%v before=%d after=%d", err, before, e.count(`SELECT count(*) FROM transfers`))
	}
	if _, err := tr.CreateAuto(ctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "quarantine_in"}); err == nil {
		t.Fatal("tanpa perpindahan harus galat")
	}
	if _, err := tr.CreateAuto(ctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "lain", Moves: []ternak.TransferMove{{LivestockID: lids[0], To: krt}}}); err == nil {
		t.Fatal("jenis tak dikenal harus galat")
	}
	// aktor = pengguna permintaan bila ada
	var uid string
	e.scan(`SELECT user_id::text FROM farm_members WHERE farm_id = $1 ORDER BY user_id DESC LIMIT 1`, []any{DevFarmID}, &uid)
	pctx := auth.WithPrincipal(ctx, &auth.Principal{UserID: uid, FarmID: DevFarmID})
	r, err := tr.CreateAuto(pctx, ternak.AutoTransfer{FarmID: DevFarmID, Date: today, Kind: "quarantine_out", Reason: "Keluar karantina",
		Moves: []ternak.TransferMove{{LivestockID: lids[1], Eartag: "DMB-0091", From: krt, To: a1}}})
	if err != nil {
		t.Fatal(err)
	}
	var pic, createdBy string
	e.scan(`SELECT pic_id::text, created_by::text FROM transfers WHERE id = $1`, []any{r.ID}, &pic, &createdBy)
	if pic != uid || createdBy != uid {
		t.Fatalf("aktor: %s %s mau %s", pic, createdBy, uid)
	}
}

func TestAplTimPlaces(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	p := aplTimPlaces{e.d}
	penB, blockB := e.aplFarmBSetup()
	pen1, a1, b1k2 := devUUID(101), devUUID(201), devUUID(213)

	if r, err := p.Pen(ctx, DevFarmID, pen1); err != nil || r == nil || r.Name != "Kandang 1" || r.ID != pen1 {
		t.Fatalf("Pen: %v %v", r, err)
	}
	if r, _ := p.Pen(ctx, DevFarmID, penB); r != nil {
		t.Fatal("kandang farm lain harus nil")
	}
	if r, err := p.Block(ctx, DevFarmID, pen1, a1); err != nil || r == nil || r.Name != "A1" {
		t.Fatalf("Block: %v %v", r, err)
	}
	if r, _ := p.Block(ctx, DevFarmID, devUUID(102), a1); r != nil { // blok bukan milik kandang itu
		t.Fatalf("blok di kandang salah harus nil: %v", r)
	}
	if r, _ := p.Block(ctx, DevFarmID, penB, blockB); r != nil {
		t.Fatal("blok farm lain harus nil")
	}
	if r, _ := p.Block(ctx, DevFarmID, "x", a1); r != nil {
		t.Fatal("bukan uuid harus nil")
	}

	names, err := p.Names(ctx, DevFarmID, []string{pen1, a1, b1k2, penB, "bukan-uuid", aplNone, pen1})
	if err != nil || len(names) != 3 || names[pen1] != "Kandang 1" || names[a1] != "A1" || names[b1k2] != "B1" {
		t.Fatalf("Names: %v %v", names, err)
	}
	if m, err := p.Names(ctx, DevFarmID, nil); err != nil || len(m) != 0 {
		t.Fatalf("Names kosong: %v %v", m, err)
	}
	// kandang nonaktif tetap punya nama (riwayat terbaca) tetapi tak lagi lolos validasi Pen
	e.exec(`UPDATE pens SET is_active = false WHERE id = $1`, devUUID(102))
	if m, _ := p.Names(ctx, DevFarmID, []string{devUUID(102)}); m[devUUID(102)] != "Kandang 2" {
		t.Fatalf("nama kandang nonaktif: %v", m)
	}
	if r, _ := p.Pen(ctx, DevFarmID, devUUID(102)); r != nil {
		t.Fatal("kandang nonaktif harus nil di Pen")
	}

	ids, err := p.Search(ctx, DevFarmID, "kandang 1")
	if err != nil || len(ids) != 1 || ids[0] != pen1 {
		t.Fatalf("Search kandang: %v %v", ids, err)
	}
	if ids, _ = p.Search(ctx, DevFarmID, "a1"); len(ids) != 3 { // blok A1 di tiga kandang
		t.Fatalf("Search blok: %v", ids)
	}
	if ids, _ = p.Search(ctx, DevFarmID, "%"); len(ids) != 0 { // karakter LIKE di-escape
		t.Fatalf("Search %%: %v", ids)
	}
	if ids, _ = p.Search(ctx, aplFarmB, "kandang 1"); len(ids) != 0 {
		t.Fatalf("Search farm lain: %v", ids)
	}
}

func TestAplKeuanganPens(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	p := aplKeuanganPens{e.d}
	penB, _ := e.aplFarmBSetup()
	pen1, pen2 := devUUID(101), devUUID(102)

	m, err := p.PenInfos(ctx, DevFarmID, []string{pen1, pen2, penB, "bukan-uuid", aplNone, pen1})
	if err != nil || len(m) != 2 || m[pen1].Name != "Kandang 1" || m[pen1].HeadCount != 4 || m[pen2].HeadCount != 4 {
		t.Fatalf("PenInfos: %+v %v", m, err)
	}
	e.exec(`UPDATE livestock SET status = 'sold_alive' WHERE eartag = 'DMB-0090'`)
	if m, _ = p.PenInfos(ctx, DevFarmID, []string{pen1}); m[pen1].HeadCount != 3 {
		t.Fatalf("ternak keluar tak dihitung: %+v", m)
	}
	if m, err = p.PenInfos(ctx, DevFarmID, nil); err != nil || len(m) != 0 {
		t.Fatalf("kosong: %v %v", m, err)
	}
	if m, _ = p.PenInfos(ctx, aplFarmB, []string{pen1}); len(m) != 0 {
		t.Fatalf("farm lain: %v", m)
	}
}

func TestAplKandangPlacements(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	p := aplKandangPlacements{e.d}
	var userID, empID string
	e.scan(`SELECT user_id::text, employee_id::text FROM farm_members WHERE employee_id IS NOT NULL LIMIT 1`, nil, &userID, &empID)
	e.exec(`DELETE FROM employee_placements WHERE employee_id = $1`, empID)

	if pen, err := p.DefaultPen(ctx, DevFarmID, userID); err != nil || pen != "" {
		t.Fatalf("tanpa penempatan mau kosong: %q %v", pen, err)
	}
	ins := func(pen, date string) {
		e.exec(`INSERT INTO employee_placements (id, farm_id, employee_id, pen_id, block_id, shift, effective_date) VALUES ($1, $2, $3, $4, $5, 'morning', $6)`,
			devUUID(int(e.seq.Add(1))+95000), DevFarmID, empID, pen, devUUID(201), date)
	}
	ins(devUUID(101), "2000-01-01")
	ins(devUUID(102), "2000-02-01") // terbaru yang sudah berlaku
	ins(devUUID(103), "2999-01-01") // mendatang: belum berlaku
	if pen, err := p.DefaultPen(ctx, DevFarmID, userID); err != nil || pen != devUUID(102) {
		t.Fatalf("penempatan terbaru: %q %v", pen, err)
	}
	e.exec(`UPDATE pens SET is_active = false WHERE id = $1`, devUUID(102)) // kandang nonaktif → tak ada
	if pen, _ := p.DefaultPen(ctx, DevFarmID, userID); pen != "" {
		t.Fatalf("kandang nonaktif: %q", pen)
	}
	e.exec(`UPDATE pens SET is_active = true WHERE id = $1`, devUUID(102))
	if pen, _ := p.DefaultPen(ctx, aplFarmB, userID); pen != "" {
		t.Fatalf("farm lain: %q", pen)
	}
	// pengguna tanpa ABK, uuid tak sah, tak dikenal
	var other string
	e.scan(`SELECT user_id::text FROM farm_members WHERE employee_id IS NULL LIMIT 1`, nil, &other)
	for _, u := range []string{other, "bukan-uuid", aplNone} {
		if pen, err := p.DefaultPen(ctx, DevFarmID, u); err != nil || pen != "" {
			t.Fatalf("pengguna %s: %q %v", u, pen, err)
		}
	}
}

// --- dokumen selisih ----------------------------------------------------------------------------

func TestAplSelisihCreate(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	today := aplToday()
	hid, hid2 := devUUID(91001), devUUID(91002)
	var doc, doc2, again selisih.Doc
	err := e.d.InTx(ctx, func(ctx context.Context) error {
		q := e.d.Q(ctx)
		var err error
		if doc, err = selisih.Create(ctx, q, selisih.Input{FarmID: DevFarmID, Source: selisih.SourceHandover, SourceID: hid, SourceNumber: "SERAH-TERIMA-X",
			Date: today, PenID: devUUID(101), BlockID: devUUID(201), SystemCount: 6, PhysicalCount: 5,
			Lines: []selisih.Line{{Label: "Blok A1", Unit: "ekor", Expected: 6, Actual: 5}}}); err != nil {
			return err
		}
		if again, err = selisih.Create(ctx, q, selisih.Input{FarmID: DevFarmID, Source: selisih.SourceHandover, SourceID: hid, Date: today, SystemCount: 9, PhysicalCount: 1}); err != nil {
			return err
		}
		doc2, err = selisih.Create(ctx, q, selisih.Input{FarmID: DevFarmID, Source: selisih.SourceHandover, SourceID: hid2, Date: today, PenID: devUUID(101), SystemCount: 2, PhysicalCount: 4})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	prefix := "SELISIH-" + today.Format("2006-01") + "-"
	if doc.Number != prefix+"0001" || !doc.Created || again.Number != doc.Number || again.ID != doc.ID || again.Created || doc2.Number != prefix+"0002" {
		t.Fatalf("nomor/idempotensi: %+v %+v %+v", doc, again, doc2)
	}
	var sys, phys, diff int
	var status, src string
	var block *string
	e.scan(`SELECT system_count, physical_count, difference, status, source_number, block_id::text FROM variance_documents WHERE id = $1`, []any{doc.ID}, &sys, &phys, &diff, &status, &src, &block)
	if sys != 6 || phys != 5 || diff != -1 || status != "open" || src != "SERAH-TERIMA-X" || block == nil {
		t.Fatalf("baris dokumen: %d %d %d %s %s %v", sys, phys, diff, status, src, block)
	}
	var exp, act, d2 float64
	e.scan(`SELECT expected::float8, actual::float8, difference::float8 FROM variance_lines WHERE variance_id = $1 AND seq = 1`, []any{doc.ID}, &exp, &act, &d2)
	if exp != 6 || act != 5 || d2 != -1 {
		t.Fatalf("baris selisih: %v %v %v", exp, act, d2)
	}

	// nomor yang sudah diterbitkan pemanggil dipakai apa adanya; pengiriman: selisih milli-qty
	qty, w := int64(-1500), int64(-300)
	var ship selisih.Doc
	if err := e.d.InTx(ctx, func(ctx context.Context) error {
		var err error
		ship, err = selisih.Create(ctx, e.d.Q(ctx), selisih.Input{FarmID: DevFarmID, Source: selisih.SourceShipment, SourceID: devUUID(91003), Date: today,
			Number: "SELISIH-2026-01-0099", QtyDiffMilli: &qty, WeightDiffG: &w})
		return err
	}); err != nil || ship.Number != "SELISIH-2026-01-0099" {
		t.Fatalf("pengiriman: %+v %v", ship, err)
	}
	var q float64
	e.scan(`SELECT qty_diff::float8 FROM variance_documents WHERE id = $1`, []any{ship.ID}, &q)
	if q != -1.5 {
		t.Fatalf("qty_diff: %v", q)
	}

	// validasi masukan
	for name, in := range map[string]selisih.Input{
		"tanpa selisih":   {FarmID: DevFarmID, Source: selisih.SourceHandover, SourceID: hid, Date: today, SystemCount: 3, PhysicalCount: 3},
		"sumber salah":    {FarmID: DevFarmID, Source: "lain", SourceID: hid, Date: today},
		"farm tak sah":    {FarmID: "x", Source: selisih.SourceHandover, SourceID: hid, Date: today, PhysicalCount: 1},
		"tanpa tanggal":   {FarmID: DevFarmID, Source: selisih.SourceHandover, SourceID: hid, PhysicalCount: 1},
		"kirim tanpa isi": {FarmID: DevFarmID, Source: selisih.SourceShipment, SourceID: hid, Date: today},
	} {
		if _, err := selisih.Create(ctx, e.d.Q(ctx), in); err == nil {
			t.Errorf("%s: mau galat", name)
		}
	}
	// rollback: nomor tidak bolong dan dokumen tidak tersisa
	before := e.count(`SELECT count(*) FROM variance_documents`)
	_ = e.d.InTx(ctx, func(ctx context.Context) error {
		if _, err := selisih.Create(ctx, e.d.Q(ctx), selisih.Input{FarmID: DevFarmID, Source: selisih.SourceHandover, SourceID: devUUID(91004), Date: today, SystemCount: 1, PhysicalCount: 0}); err != nil {
			return err
		}
		return fmt.Errorf("batal")
	})
	if e.count(`SELECT count(*) FROM variance_documents`) != before {
		t.Fatal("dokumen tersisa setelah rollback")
	}
}

func TestAplSelisihKonkuren(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	today := aplToday()
	const n = 12
	var wg sync.WaitGroup
	docs := make([]selisih.Doc, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// 12 pembuat: 6 sumber berbeda, masing-masing diminta dua kali bersamaan
			errs[i] = e.d.InTx(ctx, func(ctx context.Context) error {
				var err error
				docs[i], err = selisih.Create(ctx, e.d.Q(ctx), selisih.Input{FarmID: DevFarmID, Source: selisih.SourceHandover, SourceID: devUUID(92000 + i/2), Date: today, SystemCount: 5, PhysicalCount: 4})
				return err
			})
		}(i)
	}
	wg.Wait()
	nums := map[string]bool{}
	for i := 0; i < n; i++ {
		if errs[i] != nil {
			t.Fatalf("pembuat %d: %v", i, errs[i])
		}
		nums[docs[i].Number] = true
		if i%2 == 1 && docs[i].ID != docs[i-1].ID {
			t.Fatalf("sumber sama harus satu dokumen: %+v %+v", docs[i], docs[i-1])
		}
	}
	if len(nums) != 6 || e.count(`SELECT count(*) FROM variance_documents`) != 6 {
		t.Fatalf("mau 6 dokumen berbeda, dapat nomor=%d baris=%d", len(nums), e.count(`SELECT count(*) FROM variance_documents`))
	}
}

// aplShipment membuat surat jalan + pengiriman (tanpa selisih) dan mengembalikan id pengiriman.
func (e *aplEnv) aplShipment(n int) string {
	cust, dn, sh := devUUID(93000+n), devUUID(93100+n), devUUID(93200+n)
	e.exec(`INSERT INTO customers (id, farm_id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, cust, DevFarmID, fmt.Sprintf("Pelanggan %d", n))
	e.exec(`INSERT INTO delivery_notes (id, farm_id, number, type, customer_id, date, destination) VALUES ($1, $2, $3, 'meat_product', $4, '2026-11-20', 'Solo')`,
		dn, DevFarmID, fmt.Sprintf("SJ-APL-%04d", n), cust)
	e.exec(`INSERT INTO shipments (id, farm_id, delivery_note_id, number, status, departed_at) VALUES ($1, $2, $3, $4, 'in_transit', now())`,
		sh, DevFarmID, dn, fmt.Sprintf("KIRIM-APL-%04d", n))
	return sh
}

func TestAplSelisihPengirimanTrigger(t *testing.T) {
	e := aplNewEnv(t)
	sh := e.aplShipment(1)
	if e.count(`SELECT count(*) FROM variance_documents WHERE source = 'shipment'`) != 0 {
		t.Fatal("pengiriman tanpa selisih tak membuat dokumen")
	}
	// penerimaan dengan selisih (UPDATE seperti penjualan.svc_delivery) → dokumen dibuat dengan nomor yang sama
	e.exec(`UPDATE shipments SET status = 'received', received_at = '2026-11-21T10:00:00+07', qty_diff = -1, weight_diff_g = -300, has_variance = true, variance_number = 'SELISIH-2026-11-0007' WHERE id = $1`, sh)
	var number, srcNum, date, status string
	var qd float64
	var wd int64
	e.scan(`SELECT number, source_number, date::text, status, qty_diff::float8, weight_diff_g FROM variance_documents WHERE source = 'shipment' AND source_id = $1`, []any{sh}, &number, &srcNum, &date, &status, &qd, &wd)
	if number != "SELISIH-2026-11-0007" || srcNum != "KIRIM-APL-0001" || date != "2026-11-21" || status != "open" || qd != -1 || wd != -300 {
		t.Fatalf("dokumen pengiriman: %s %s %s %s %v %d", number, srcNum, date, status, qd, wd)
	}
	// diubah lagi (mis. status completed) → tetap satu dokumen
	e.exec(`UPDATE shipments SET status = 'completed', has_variance = true, variance_number = 'SELISIH-2026-11-0007' WHERE id = $1`, sh)
	if n := e.count(`SELECT count(*) FROM variance_documents WHERE source = 'shipment'`); n != 1 {
		t.Fatalf("idempoten: %d", n)
	}
	// nomor bentrok (dokumen lain sudah memakainya) tidak boleh menggagalkan penerimaan
	sh2 := e.aplShipment(2)
	e.exec(`UPDATE shipments SET status = 'received', received_at = now(), qty_diff = 1, weight_diff_g = 10, has_variance = true, variance_number = 'SELISIH-2026-11-0007' WHERE id = $1`, sh2)
	if n := e.count(`SELECT count(*) FROM variance_documents WHERE source = 'shipment'`); n != 1 {
		t.Fatalf("bentrok diabaikan: %d", n)
	}
	e.exec(`DELETE FROM shipments WHERE id = $1`, sh2) // pengiriman dengan dokumen selisih boleh dihapus (polimorfik, tanpa FK)
	// pengiriman baru langsung dengan selisih (INSERT) juga tercakup
	e.exec(`INSERT INTO shipments (id, farm_id, delivery_note_id, number, status, received_at, qty_diff, weight_diff_g, has_variance, variance_number)
		SELECT $1, farm_id, id, 'KIRIM-2026-11-0099', 'received', now(), 2, 5, true, 'SELISIH-2026-11-0008' FROM delivery_notes WHERE id = $2`, devUUID(93300), devUUID(93102))
	if n := e.count(`SELECT count(*) FROM variance_documents WHERE source = 'shipment'`); n != 2 {
		t.Fatalf("INSERT dengan selisih: %d", n)
	}
}

func TestAplKandangVarianceAdapter(t *testing.T) {
	e := aplNewEnv(t)
	ctx := context.Background()
	v := aplKandangVariance{e.d}
	today := aplToday()
	var id1, num1, id2, num2 string
	err := e.d.InTx(ctx, func(ctx context.Context) error {
		var err error
		hv := kandang.HandoverVariance{HandoverID: devUUID(94001), HandoverNumber: "SERAH-TERIMA-1", Date: today, PenID: devUUID(101), BlockID: devUUID(201), SystemCount: 6, PhysicalCount: 4, Difference: -2}
		if id1, num1, err = v.CreateFromHandover(ctx, DevFarmID, hv); err != nil {
			return err
		}
		id2, num2, err = v.CreateFromHandover(ctx, DevFarmID, hv) // ulang: dokumen & notifikasi tidak ganda
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 || num1 != num2 || num1 != "SELISIH-"+today.Format("2006-01")+"-0001" {
		t.Fatalf("idempoten: %s %s %s %s", id1, num1, id2, num2)
	}
	var title, msg, perm, tgt string
	e.scan(`SELECT title, message, required_permission, target_screen FROM notifications WHERE type = 'handover_variance' AND dedup_key = $1`, []any{"handover_variance:" + devUUID(94001)}, &title, &msg, &perm, &tgt)
	if title != "Variance Serah Terima Shift: Kandang 1" || msg != "Expected vs actual berbeda 2 ekor." || perm != "variance.view" || tgt != "AFMS-209" {
		t.Fatalf("notifikasi: %q %q %q %q", title, msg, perm, tgt)
	}
	if n := e.count(`SELECT count(*) FROM notifications WHERE type = 'handover_variance' AND dedup_key LIKE 'handover_variance:%' AND farm_id = $1`, DevFarmID); n != 1 {
		t.Fatalf("notifikasi ganda: %d", n)
	}
	// kandang farm lain / tak ada → galat (serah terima tak mungkin menunjuknya)
	if err := e.d.InTx(ctx, func(ctx context.Context) error {
		_, _, err := v.CreateFromHandover(ctx, aplFarmB, kandang.HandoverVariance{HandoverID: devUUID(94002), Date: today, PenID: devUUID(101), SystemCount: 1, PhysicalCount: 0})
		return err
	}); err == nil {
		t.Fatal("kandang farm lain harus galat")
	}
}
