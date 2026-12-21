package app

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ImportRealHealthRow — satu baris data-real/staging/health-quarantine.csv (sheet RIWAYAT SAKIT, subset
// Pindah Karantina = Ya — satu-satunya bagian sheet itu yang konsisten; lihat README).
type ImportRealHealthRow struct {
	Row           string
	EartagRaw     string
	Eartag        string
	SickDate      string
	Complaint     string
	Action        string
	BlokAwal      string
	BlokKarantina string
	Recovered     bool
	RecoveredDate string
	Officer       string
	TreatmentType string
	Problems      string
}

// ImportRealHealthReport — ringkasan satu jalanan.
type ImportRealHealthReport struct {
	TotalRows             int
	SkippedProblem        []string
	SkippedNoLivestock    []string
	SkippedActiveConflict []string // ternak sudah punya episode karantina aktif (unique constraint) — dilewati, tidak ditimpa
	SkippedExisting       int
	Inserted              int
	TreatmentTypesCreated []string
	BlocksCreated         []string
	// Karantina aktif milik ternak yang sudah keluar (mati/terjual) yang langsung ditutup setelah impor
	// (CloseExitedQuarantines) — sheet sumber tidak pernah menandai ternak itu "sembuh".
	ClosedExited int
	Committed    bool
}

// ParseImportRealHealthCSV membaca data-real/staging/health-quarantine.csv.
func ParseImportRealHealthCSV(path string) ([]ImportRealHealthRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("baca header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[h] = i
	}
	var out []ImportRealHealthRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		g := func(name string) string {
			if i, ok := idx[name]; ok && i < len(rec) {
				return rec[i]
			}
			return ""
		}
		out = append(out, ImportRealHealthRow{
			Row: g("row"), EartagRaw: g("eartag_raw"), Eartag: g("eartag"), SickDate: g("sick_date"),
			Complaint: g("complaint"), Action: g("action"), BlokAwal: g("blok_awal"), BlokKarantina: g("blok_karantina"),
			Recovered: g("recovered") == "1", RecoveredDate: g("recovered_date"), Officer: g("officer"),
			TreatmentType: g("treatment_type"), Problems: g("problems"),
		})
	}
	return out, nil
}

// ImportRealHealthActive menulis riwayat sakit+karantina (subset Pindah Karantina=Ya, sheet RIWAYAT SAKIT)
// sebagai health_records + quarantines ke ternak yang SUDAH ADA di farm. Blok awal/karantina diasumsikan
// berada di KANDANG TERKINI ternak (sheet sumber tidak menyebut nama kandang, hanya kode blok) — ini perkiraan
// yang disebutkan jelas di `notes`, bukan ditebak diam-diam.
//
// Satu ternak hanya boleh punya SATU episode karantina aktif (constraint database): bila ternak itu sudah
// punya episode aktif (dari baris lain di batch ini atau yang sudah tersimpan), baris berikutnya yang
// SETELAHNYA tidak sembuh juga dilewati & dilaporkan — tidak menimpa / tidak mengarang penyelesaian.
//
// commit=false (dry-run): hanya membaca. commit=true: satu transaksi.
func ImportRealHealthActive(ctx context.Context, d *db.DB, farmID string, rows []ImportRealHealthRow, commit bool) (*ImportRealHealthReport, error) {
	rep := &ImportRealHealthReport{TotalRows: len(rows)}

	run := func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT true FROM farms WHERE id = $1`, farmID).Scan(&exists); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("farm_id %s tidak ditemukan — periksa AFMS_IMPORT_FARM_ID", farmID)
			}
			return err
		}

		treatmentTypeID := map[string]string{}
		blockUnderPen := map[string]string{} // key: penID|blockName

		getOrCreate := func(table, nameCol, name string, extraCols string, extraVals []any, created *[]string) (string, error) {
			return getOrCreateByName(ctx, q, farmID, commit, table, nameCol, name, extraCols, extraVals, created)
		}
		resolveBlockUnderPen := func(penID, blockName string) (*string, error) {
			if blockName == "" {
				return nil, nil
			}
			key := penID + "|" + strings.ToLower(blockName)
			if cached, ok := blockUnderPen[key]; ok {
				return &cached, nil
			}
			var bid string
			err := q.QueryRow(ctx, `SELECT id FROM blocks WHERE farm_id = $1 AND pen_id = $2 AND lower(name) = lower($3)`, farmID, penID, blockName).Scan(&bid)
			if err != nil {
				if !db.IsNoRows(err) {
					return nil, err
				}
				bid = id.New()
				var penCode2 string
				_ = q.QueryRow(ctx, `SELECT code FROM pens WHERE id = $1`, penID).Scan(&penCode2)
				if commit {
					if _, err := q.Exec(ctx, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1,$2,$3,$4,$5,1)`,
						bid, farmID, penID, blockName, penCode2+"-"+strings.ToUpper(blockName)); err != nil {
						return nil, err
					}
				}
				rep.BlocksCreated = append(rep.BlocksCreated, blockName)
			}
			blockUnderPen[key] = bid
			return &bid, nil
		}

		for _, r := range rows {
			if r.Problems != "" {
				rep.SkippedProblem = append(rep.SkippedProblem, fmt.Sprintf("%s %s: %s", r.Row, r.EartagRaw, r.Problems))
				continue
			}

			var lid, penID string
			err := q.QueryRow(ctx, `SELECT id, pen_id FROM livestock WHERE farm_id = $1 AND eartag = $2`, farmID, r.Eartag).Scan(&lid, &penID)
			if err != nil {
				if db.IsNoRows(err) {
					rep.SkippedNoLivestock = append(rep.SkippedNoLivestock, fmt.Sprintf("%s %s", r.Row, r.EartagRaw))
					continue
				}
				return err
			}

			var alreadyExisting bool
			if err := q.QueryRow(ctx, `SELECT true FROM quarantines WHERE farm_id=$1 AND livestock_id=$2 AND start_date=$3`, farmID, lid, r.SickDate).Scan(&alreadyExisting); err == nil {
				rep.SkippedExisting++
				continue
			} else if !db.IsNoRows(err) {
				return err
			}

			if !r.Recovered {
				var hasActive bool
				if err := q.QueryRow(ctx, `SELECT true FROM quarantines WHERE farm_id=$1 AND livestock_id=$2 AND status='active'`, farmID, lid).Scan(&hasActive); err == nil {
					rep.SkippedActiveConflict = append(rep.SkippedActiveConflict, fmt.Sprintf("%s %s", r.Row, r.EartagRaw))
					continue
				} else if !db.IsNoRows(err) {
					return err
				}
			}

			ttID, err := func() (string, error) {
				if cached, ok := treatmentTypeID[strings.ToLower(r.TreatmentType)]; ok {
					return cached, nil
				}
				tid, err := getOrCreate("treatment_types", "name", r.TreatmentType, "", nil, &rep.TreatmentTypesCreated)
				if err != nil {
					return "", err
				}
				treatmentTypeID[strings.ToLower(r.TreatmentType)] = tid
				return tid, nil
			}()
			if err != nil {
				return err
			}

			// Resolusi blok HARUS terjadi dry-run maupun commit (getOrCreateByName/resolveBlockUnderPen sendiri
			// yang menahan INSERT sampai commit=true) — supaya laporan dry-run menunjukkan blok baru yang AKAN
			// dibuat, bukan 0 yang menyesatkan (bug yang sempat terjadi: lihat commit yg memperbaikinya).
			origBlockID, err := resolveBlockUnderPen(penID, r.BlokAwal)
			if err != nil {
				return fmt.Errorf("blok awal %s: %w", r.Eartag, err)
			}
			qBlockID, err := resolveBlockUnderPen(penID, r.BlokKarantina)
			if err != nil {
				return fmt.Errorf("blok karantina %s: %w", r.Eartag, err)
			}

			if !commit {
				rep.Inserted++
				continue
			}

			status := "active"
			var endDate *string
			var isHealthCleared *bool
			if r.Recovered {
				status = "cleared"
				ed := r.RecoveredDate
				endDate = &ed
				cleared := true
				isHealthCleared = &cleared
			}
			qID := id.New()
			notes := "Blok asumsi berada di kandang terkini ternak (sheet sumber tak sebut nama kandang). Diimpor dari data historis (sheet RIWAYAT SAKIT)."
			if _, err := q.Exec(ctx, `INSERT INTO quarantines
				(id, farm_id, livestock_id, status, source, quarantine_pen_id, quarantine_block_id,
				 origin_pen_id, origin_block_id, start_date, end_date, complaint, officer_name,
				 is_health_cleared, end_notes)
				VALUES ($1,$2,$3,$4,'health_record',$5,$6,$5,$7,$8,$9,$10,$11,$12,$13)`,
				qID, farmID, lid, status, penID, qBlockID, origBlockID, r.SickDate, endDate, r.Complaint,
				nullableOfficer(r.Officer), isHealthCleared, notes); err != nil {
				return fmt.Errorf("quarantine %s: %w", r.Eartag, err)
			}
			hrID := id.New()
			officerName := r.Officer
			if officerName == "" {
				officerName = importOfficerName
			}
			if _, err := q.Exec(ctx, `INSERT INTO health_records
				(id, farm_id, livestock_id, date, treatment_type_id, complaint, action, officer_name,
				 status_after, quarantine_id, is_recovered, recovered_at, recorded_by_name)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'quarantine',$9,$10,$11,$8)`,
				hrID, farmID, lid, r.SickDate, ttID, r.Complaint, r.Action, officerName, qID,
				r.Recovered, recoveredAtOrNil(r.Recovered, r.RecoveredDate)); err != nil {
				return fmt.Errorf("health_record %s: %w", r.Eartag, err)
			}
			if r.Recovered {
				if _, err := q.Exec(ctx, `UPDATE livestock SET is_quarantined = false WHERE id = $1`, lid); err != nil {
					return err
				}
			} else {
				if _, err := q.Exec(ctx, `UPDATE livestock SET is_quarantined = true, active_quarantine_id = $1 WHERE id = $2`, qID, lid); err != nil {
					return err
				}
			}
			rep.Inserted++
		}
		return nil
	}

	if commit {
		if err := d.InTx(ctx, func(ctx context.Context) error {
			if err := run(ctx); err != nil {
				return err
			}
			// Ternak yang sudah keluar tidak boleh tetap "dikarantina aktif" (alur keluar di aplikasi menutupnya).
			fx, err := closeExitedQuarantines(ctx, d.Q(ctx), farmID, true)
			rep.ClosedExited = fx.ToDead + fx.ToCleared
			return err
		}); err != nil {
			return rep, fmt.Errorf("import-real-health: %w", err)
		}
		rep.Committed = true
	} else if err := run(ctx); err != nil {
		return rep, fmt.Errorf("import-real-health (dry-run): %w", err)
	}
	return rep, nil
}

func nullableOfficer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func recoveredAtOrNil(recovered bool, dateISO string) *string {
	if !recovered || dateISO == "" {
		return nil
	}
	t := dateISO + "T00:00:00Z"
	return &t
}
