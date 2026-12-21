package app

import (
	"context"
	"testing"
	"time"

	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

func fqSetup(t *testing.T) (context.Context, *db.DB, string) {
	t.Helper()
	d := testdb.New(t)
	ctx := context.Background()
	if _, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Bootstrap(ctx, d, bootInput()); err != nil {
		t.Fatal(err)
	}
	var farmID string
	if err := d.Pool().QueryRow(ctx, `SELECT id FROM farms LIMIT 1`).Scan(&farmID); err != nil {
		t.Fatal(err)
	}
	// S0001–S0003 terjual (sold_alive + catatan keluar 2026-06-30 / 2026-07-01).
	if _, err := ImportRealSalesLivestock(ctx, d, farmID, irsHeaders(), irsItems(), true); err != nil {
		t.Fatal(err)
	}
	// H0001 & H0002 aktif.
	lrows := []ImportRealLivestockRow{
		{Row: "2", EartagRaw: "H0001", Eartag: "H0001", EntryDate: "2026-06-01", Sex: "male", Origin: "born_on_farm",
			PenTerkini: "Kandang 1", Condition: "healthy", InitialWeightG: 10000, LastWeightG: 10000},
		{Row: "3", EartagRaw: "H0002", Eartag: "H0002", EntryDate: "2026-06-01", Sex: "female", Origin: "born_on_farm",
			PenTerkini: "Kandang 1", Condition: "healthy", InitialWeightG: 10000, LastWeightG: 10000},
	}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, lrows, true); err != nil {
		t.Fatal(err)
	}
	return ctx, d, farmID
}

// Karantina aktif milik ternak yang sudah keluar (warisan impor lama) ditutup seperti alur keluar di aplikasi;
// karantina ternak aktif tidak disentuh; ternak keluar tanpa catatan keluar dilewati; jalankan ulang = tanpa efek.
func TestCloseExitedQuarantinesMenutupYangSudahKeluarSaja(t *testing.T) {
	ctx, d, farmID := fqSetup(t)
	pool := d.Pool()

	// S0002 dibuat "mati" (kategori keluar dead); H0002 dibuat mati TANPA catatan keluar.
	if _, err := pool.Exec(ctx, `UPDATE livestock SET status = 'dead' WHERE eartag = 'S0002'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE livestock_exits SET category = 'dead' WHERE livestock_id = (SELECT id FROM livestock WHERE eartag = 'S0002')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE livestock SET status = 'dead' WHERE eartag = 'H0002'`); err != nil {
		t.Fatal(err)
	}

	insertActive := func(eartag, start string) string {
		qid := id.New()
		if _, err := pool.Exec(ctx, `INSERT INTO quarantines (id, farm_id, livestock_id, status, source, quarantine_pen_id, origin_pen_id, start_date)
			SELECT $1, $2, l.id, 'active', 'health_record', l.pen_id, l.pen_id, $4 FROM livestock l WHERE l.farm_id = $2 AND l.eartag = $3`,
			qid, farmID, eartag, start); err != nil {
			t.Fatalf("sisip karantina %s: %v", eartag, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE livestock SET is_quarantined = true, active_quarantine_id = $1 WHERE farm_id = $2 AND eartag = $3`, qid, farmID, eartag); err != nil {
			t.Fatal(err)
		}
		return qid
	}
	qS1 := insertActive("S0001", "2026-06-01") // terjual 2026-06-30 → cleared, selesai 2026-06-30
	qS2 := insertActive("S0002", "2026-06-10") // mati → dead
	qS3 := insertActive("S0003", "2026-07-05") // terjual 2026-07-01 (sebelum mulai) → selesai dijepit ke 2026-07-05
	qH1 := insertActive("H0001", "2026-07-01") // ternak aktif → tetap aktif
	qH2 := insertActive("H0002", "2026-07-01") // mati tanpa catatan keluar → dilewati

	dry, err := CloseExitedQuarantines(ctx, d, farmID, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.ToDead != 1 || dry.ToCleared != 2 || dry.SkippedNoExit != 1 || dry.ByStatus["sold_alive"] != 2 || dry.ByStatus["dead"] != 2 {
		t.Fatalf("dry-run tak sesuai: %+v", dry)
	}
	var active int
	pool.QueryRow(ctx, `SELECT count(*) FROM quarantines WHERE farm_id = $1 AND status = 'active'`, farmID).Scan(&active)
	if active != 5 {
		t.Fatalf("dry-run tidak boleh mengubah: aktif=%d", active)
	}

	rep, err := CloseExitedQuarantines(ctx, d, farmID, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.ToDead != 1 || rep.ToCleared != 2 || rep.SkippedNoExit != 1 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}

	check := func(qid, wantStatus, wantEnd string) {
		t.Helper()
		var st string
		var end *time.Time
		var notes *string
		if err := pool.QueryRow(ctx, `SELECT status, end_date, end_notes FROM quarantines WHERE id = $1`, qid).Scan(&st, &end, &notes); err != nil {
			t.Fatal(err)
		}
		gotEnd := ""
		if end != nil {
			gotEnd = end.Format("2006-01-02")
		}
		if st != wantStatus || gotEnd != wantEnd {
			t.Fatalf("karantina %s: status=%s end=%s, mau %s %s", qid, st, gotEnd, wantStatus, wantEnd)
		}
		if wantStatus != "active" && (notes == nil || *notes != endNotesExited) {
			t.Fatalf("karantina %s: end_notes tak sesuai: %v", qid, notes)
		}
	}
	check(qS1, "cleared", "2026-06-30")
	check(qS2, "dead", "2026-06-30")
	check(qS3, "cleared", "2026-07-05")
	check(qH1, "active", "")
	check(qH2, "active", "")

	var flagged int
	pool.QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND eartag IN ('S0001','S0002','S0003') AND (is_quarantined OR active_quarantine_id IS NOT NULL)`, farmID).Scan(&flagged)
	if flagged != 0 {
		t.Fatalf("tanda karantina ternak keluar belum dikosongkan: %d", flagged)
	}
	var h1 bool
	pool.QueryRow(ctx, `SELECT is_quarantined FROM livestock WHERE farm_id = $1 AND eartag = 'H0001'`, farmID).Scan(&h1)
	if !h1 {
		t.Fatal("ternak aktif yang dikarantina tidak boleh disentuh")
	}

	again, err := CloseExitedQuarantines(ctx, d, farmID, true)
	if err != nil {
		t.Fatal(err)
	}
	if again.ToDead != 0 || again.ToCleared != 0 || again.SkippedNoExit != 1 {
		t.Fatalf("jalankan ulang harus tanpa efek: %+v", again)
	}
}

// Impor riwayat sakit untuk ternak yang sudah terjual: karantina "belum sembuh" langsung ditutup dalam transaksi
// impor yang sama, sehingga "Dikarantina aktif" tidak menghitung ternak yang sudah keluar.
func TestImportRealHealthMenutupKarantinaTernakYangSudahKeluar(t *testing.T) {
	ctx, d, farmID := fqSetup(t)
	rows := []ImportRealHealthRow{
		{Row: "2", EartagRaw: "S0001", Eartag: "S0001", SickDate: "2026-06-01", Complaint: "Demam", Action: "Ketosol",
			BlokAwal: "A1", BlokKarantina: "F1", Officer: "Wildan", TreatmentType: "Suntik"},
		{Row: "3", EartagRaw: "H0001", Eartag: "H0001", SickDate: "2026-07-01", Complaint: "Demam", Action: "Ketosol",
			BlokAwal: "A1", BlokKarantina: "F1", Officer: "Wildan", TreatmentType: "Suntik"},
	}
	rep, err := ImportRealHealthActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Inserted != 2 || rep.ClosedExited != 1 {
		t.Fatalf("impor tak sesuai: %+v", rep)
	}
	var s1, h1 string
	d.Pool().QueryRow(ctx, `SELECT q.status FROM quarantines q JOIN livestock l ON l.id = q.livestock_id WHERE l.eartag = 'S0001'`).Scan(&s1)
	d.Pool().QueryRow(ctx, `SELECT q.status FROM quarantines q JOIN livestock l ON l.id = q.livestock_id WHERE l.eartag = 'H0001'`).Scan(&h1)
	if s1 != "cleared" || h1 != "active" {
		t.Fatalf("status karantina: S0001=%s (mau cleared), H0001=%s (mau active)", s1, h1)
	}
}
