package app

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ImportRealWeighingRow — satu baris data-real/staging/weighings.csv (sheet TIMBANG ULANG).
type ImportRealWeighingRow struct {
	Row       string
	EartagRaw string
	Eartag    string
	Date      string
	WeightG   int64
	Pen       string
	Note      string
	Problems  string
}

// ImportRealWeighingsReport — ringkasan satu jalanan.
type ImportRealWeighingsReport struct {
	TotalRows          int
	SkippedProblem     []string
	SkippedNoLivestock []string // eartag tak ketemu di livestock farm ini (mis. belum diimpor/dilewati tahap lain)
	SkippedExisting    int      // (eartag,tanggal,bobot) sudah ada — dihitung, tidak dirinci (bisa ratusan saat rerun)
	Inserted           int
	Committed          bool
}

// ParseImportRealWeighingsCSV membaca data-real/staging/weighings.csv.
func ParseImportRealWeighingsCSV(path string) ([]ImportRealWeighingRow, error) {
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
	var out []ImportRealWeighingRow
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
		kg, _ := strconv.ParseFloat(g("weight_kg"), 64)
		out = append(out, ImportRealWeighingRow{
			Row: g("row"), EartagRaw: g("eartag_raw"), Eartag: g("eartag"), Date: g("date"),
			WeightG: kgToG(kg), Pen: g("pen"), Note: g("note"), Problems: g("problems"),
		})
	}
	return out, nil
}

// ImportRealWeighingsActive menulis riwayat timbang ulang (sheet TIMBANG ULANG) sebagai catatan `routine` ke
// ternak yang SUDAH ADA di farm (hasil import-real-livestock/import-real-sales/import-real-mortality — tidak
// membuat ternak baru). Eartag yang belum ada di farm ini dilewati dan dilaporkan, tidak ditebak linknya.
// `livestock.last_weight_g`/`last_weighed_on` diperbarui ke bobot pada tanggal TERBARU yang benar-benar
// tersimpan (dibandingkan, bukan ditimpa buta per baris), supaya urutan baris tidak memengaruhi hasil akhir.
//
// commit=false (dry-run): hanya membaca. commit=true: satu transaksi.
func ImportRealWeighingsActive(ctx context.Context, d *db.DB, farmID string, rows []ImportRealWeighingRow, commit bool) (*ImportRealWeighingsReport, error) {
	rep := &ImportRealWeighingsReport{TotalRows: len(rows)}

	run := func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT true FROM farms WHERE id = $1`, farmID).Scan(&exists); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("farm_id %s tidak ditemukan — periksa AFMS_IMPORT_FARM_ID", farmID)
			}
			return err
		}

		livestockID := map[string]string{} // cache eartag -> id (hemat query utk sheet besar)

		for _, r := range rows {
			if r.Problems != "" {
				rep.SkippedProblem = append(rep.SkippedProblem, fmt.Sprintf("%s %s: %s", r.Row, r.EartagRaw, r.Problems))
				continue
			}

			lid, cached := livestockID[r.Eartag]
			if !cached {
				err := q.QueryRow(ctx, `SELECT id FROM livestock WHERE farm_id = $1 AND eartag = $2`, farmID, r.Eartag).Scan(&lid)
				if err != nil {
					if db.IsNoRows(err) {
						rep.SkippedNoLivestock = append(rep.SkippedNoLivestock, fmt.Sprintf("%s %s", r.Row, r.EartagRaw))
						livestockID[r.Eartag] = "" // cache negatif juga, hindari query ulang
						continue
					}
					return err
				}
				livestockID[r.Eartag] = lid
			}
			if lid == "" {
				rep.SkippedNoLivestock = append(rep.SkippedNoLivestock, fmt.Sprintf("%s %s", r.Row, r.EartagRaw))
				continue
			}

			var already bool
			if err := q.QueryRow(ctx, `SELECT true FROM weighings WHERE farm_id=$1 AND livestock_id=$2 AND date=$3 AND weight_g=$4 AND type='routine'`,
				farmID, lid, r.Date, r.WeightG).Scan(&already); err == nil {
				rep.SkippedExisting++
				continue
			} else if !db.IsNoRows(err) {
				return err
			}

			if !commit {
				rep.Inserted++
				continue
			}

			notes := r.Note
			if notes != "" {
				notes += " — "
			}
			notes += "Diimpor dari data historis (sheet TIMBANG ULANG)."
			if _, err := q.Exec(ctx, `INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_name, notes)
				VALUES ($1,$2,$3,$4,'routine',$5,$6,$7)`,
				id.New(), farmID, lid, r.Date, r.WeightG, importOfficerName, notes); err != nil {
				return fmt.Errorf("weighing %s %s: %w", r.Eartag, r.Date, err)
			}
			// Perbarui last_weight_g/last_weighed_on HANYA bila tanggal ini >= yang tersimpan saat ini (atau
			// belum ada) — aman dari urutan baris yang tak kronologis di sheet sumber.
			if _, err := q.Exec(ctx, `UPDATE livestock SET last_weight_g = $1, last_weighed_on = $2
				WHERE id = $3 AND (last_weighed_on IS NULL OR last_weighed_on <= $2::date)`,
				r.WeightG, r.Date, lid); err != nil {
				return fmt.Errorf("update last_weight %s: %w", r.Eartag, err)
			}
			rep.Inserted++
		}
		return nil
	}

	if commit {
		if err := d.InTx(ctx, run); err != nil {
			return rep, fmt.Errorf("import-real-weighings: %w", err)
		}
		rep.Committed = true
	} else if err := run(ctx); err != nil {
		return rep, fmt.Errorf("import-real-weighings (dry-run): %w", err)
	}
	return rep, nil
}
