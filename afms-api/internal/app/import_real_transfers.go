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

// ImportRealTransferRow — satu baris data-real/staging/transfers.csv (sheet PERPINDAHAN HEWAN).
type ImportRealTransferRow struct {
	Row       string
	EartagRaw string
	Eartag    string
	Date      string
	FromPen   string
	FromBlock string
	ToPen     string
	ToBlock   string
	Reason    string
	Officer   string
	Note      string
	Problems  string
}

// ImportRealTransfersReport — ringkasan satu jalanan.
type ImportRealTransfersReport struct {
	TotalRows          int
	SkippedProblem     []string
	SkippedNoLivestock []string
	SkippedExisting    int
	Inserted           int
	PensCreated        []string
	BlocksCreated      []string
	Committed          bool
}

// ParseImportRealTransfersCSV membaca data-real/staging/transfers.csv.
func ParseImportRealTransfersCSV(path string) ([]ImportRealTransferRow, error) {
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
	var out []ImportRealTransferRow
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
		out = append(out, ImportRealTransferRow{
			Row: g("row"), EartagRaw: g("eartag_raw"), Eartag: g("eartag"), Date: g("date"),
			FromPen: g("from_pen"), FromBlock: g("from_block"), ToPen: g("to_pen"), ToBlock: g("to_block"),
			Reason: g("reason"), Officer: g("officer"), Note: g("note"), Problems: g("problems"),
		})
	}
	return out, nil
}

// ImportRealTransfersActive menulis riwayat mutasi kandang/blok (sheet PERPINDAHAN HEWAN) sebagai
// livestock_movements (type=transfer_in) ke ternak yang SUDAH ADA di farm — tidak membuat ternak baru.
// Tidak membuat dokumen `transfers` header (nomor MUTASI-…): tabel itu mewajibkan pic_id/created_by berupa
// akun pengguna NYATA, yang tidak bisa diisi jujur untuk data historis tanpa pengguna sungguhan di baliknya —
// movement tetap tercatat lengkap (dari/ke kandang+blok, tanggal, alasan, petugas sbg teks di notes) tanpa
// dokumen MUTASI itu.
//
// `livestock.pen_id`/`block_id` diperbarui ke lokasi pada mutasi TERBARU yang benar-benar tersimpan
// (dibandingkan per baris, bukan ditimpa buta), jadi urutan baris di sheet tidak memengaruhi hasil akhir.
//
// commit=false (dry-run): hanya membaca. commit=true: satu transaksi.
func ImportRealTransfersActive(ctx context.Context, d *db.DB, farmID string, rows []ImportRealTransferRow, commit bool) (*ImportRealTransfersReport, error) {
	rep := &ImportRealTransfersReport{TotalRows: len(rows)}

	run := func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT true FROM farms WHERE id = $1`, farmID).Scan(&exists); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("farm_id %s tidak ditemukan — periksa AFMS_IMPORT_FARM_ID", farmID)
			}
			return err
		}

		penID := map[string]string{}
		penCodeOf := map[string]string{}
		blockID := map[string]string{}
		livestockID := map[string]string{}

		getOrCreate := func(table, nameCol, name string, extraCols string, extraVals []any, created *[]string) (string, error) {
			return getOrCreateByName(ctx, q, farmID, commit, table, nameCol, name, extraCols, extraVals, created)
		}
		resolvePen := func(name string) (string, error) {
			if name == "" {
				return "", fmt.Errorf("nama kandang kosong")
			}
			if cached, ok := penID[strings.ToLower(name)]; ok {
				return cached, nil
			}
			pid, err := getOrCreate("pens", "name", name, "code", []any{penCode(name)}, &rep.PensCreated)
			if err != nil {
				return "", err
			}
			penID[strings.ToLower(name)] = pid
			penCodeOf[strings.ToLower(name)] = penCode(name)
			return pid, nil
		}
		resolveBlock := func(penName, blockName string) (*string, error) {
			if blockName == "" {
				return nil, nil
			}
			key := strings.ToLower(penName) + "|" + strings.ToLower(blockName)
			if cached, ok := blockID[key]; ok {
				return &cached, nil
			}
			pid, err := resolvePen(penName)
			if err != nil {
				return nil, err
			}
			var bid string
			err = q.QueryRow(ctx, `SELECT id FROM blocks WHERE farm_id = $1 AND pen_id = $2 AND lower(name) = lower($3)`, farmID, pid, blockName).Scan(&bid)
			if err != nil {
				if !db.IsNoRows(err) {
					return nil, err
				}
				bid = id.New()
				if commit {
					if _, err := q.Exec(ctx, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1,$2,$3,$4,$5,1)`,
						bid, farmID, pid, blockName, blockCode(penCodeOf[strings.ToLower(penName)], blockName)); err != nil {
						return nil, err
					}
				}
				rep.BlocksCreated = append(rep.BlocksCreated, penName+" / "+blockName)
			}
			blockID[key] = bid
			return &bid, nil
		}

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
						livestockID[r.Eartag] = ""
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

			fromPenID, err := resolvePen(r.FromPen)
			if err != nil {
				return fmt.Errorf("kandang asal %s: %w", r.Eartag, err)
			}
			fromBlockID, err := resolveBlock(r.FromPen, r.FromBlock)
			if err != nil {
				return err
			}
			toPenID, err := resolvePen(r.ToPen)
			if err != nil {
				return fmt.Errorf("kandang tujuan %s: %w", r.Eartag, err)
			}
			toBlockID, err := resolveBlock(r.ToPen, r.ToBlock)
			if err != nil {
				return err
			}

			var already bool
			if err := q.QueryRow(ctx, `SELECT true FROM livestock_movements WHERE farm_id=$1 AND livestock_id=$2 AND date=$3 AND to_pen_id=$4
				AND from_pen_id IS NOT DISTINCT FROM $5`, farmID, lid, r.Date, toPenID, fromPenID).Scan(&already); err == nil {
				rep.SkippedExisting++
				continue
			} else if !db.IsNoRows(err) {
				return err
			}

			if !commit {
				rep.Inserted++
				continue
			}

			if _, err := q.Exec(ctx, `INSERT INTO livestock_movements
				(id, farm_id, livestock_id, type, date, from_pen_id, from_block_id, to_pen_id, to_block_id)
				VALUES ($1,$2,$3,'transfer_in',$4,$5,$6,$7,$8)`,
				id.New(), farmID, lid, r.Date, fromPenID, fromBlockID, toPenID, toBlockID); err != nil {
				return fmt.Errorf("movement %s: %w", r.Eartag, err)
			}
			// Perbarui lokasi saat ini HANYA bila tanggal mutasi ini >= yang tersimpan (urutan baris tak harus
			// kronologis). located_since memakai tanggal mutasi ini bila memang yang terbaru.
			if _, err := q.Exec(ctx, `UPDATE livestock SET pen_id = $1, block_id = $2, located_since = $3
				WHERE id = $4 AND (located_since IS NULL OR located_since <= $3::date)`,
				toPenID, toBlockID, r.Date, lid); err != nil {
				return fmt.Errorf("update lokasi %s: %w", r.Eartag, err)
			}
			rep.Inserted++
		}
		return nil
	}

	if commit {
		if err := d.InTx(ctx, run); err != nil {
			return rep, fmt.Errorf("import-real-transfers: %w", err)
		}
		rep.Committed = true
	} else if err := run(ctx); err != nil {
		return rep, fmt.Errorf("import-real-transfers (dry-run): %w", err)
	}
	return rep, nil
}
