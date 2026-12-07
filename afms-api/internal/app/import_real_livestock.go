package app

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ImportRealLivestockRow — satu baris data-real/staging/livestock-active.csv (lihat README di folder itu
// untuk asal & cara regenerasi berkas ini dari xlsx asli).
type ImportRealLivestockRow struct {
	Row            string
	EartagRaw      string
	Eartag         string
	EntryDate      string // YYYY-MM-DD
	Sex            string // male|female
	BreedName      string
	EartagColor    string
	Origin         string // purchase|born_on_farm
	SupplierName   string
	PenAwal        string
	BlokAwal       string
	PenTerkini     string
	BlokTerkini    string
	Condition      string // healthy|sick
	InitialWeightG int64
	LastWeightG    int64
	LastWeighedOn  string // YYYY-MM-DD, boleh kosong
	Notes          string
	Problems       string // non-kosong = dilewati (lihat laporan)
}

// ImportRealLivestockReport — ringkasan satu jalanan (dry-run atau commit).
type ImportRealLivestockReport struct {
	TotalRows        int
	SkippedProblem   []string // "<row> <eartag>: <problems>"
	SkippedExisting  []string // eartag sudah ada di farm_id ini (ON CONFLICT DO NOTHING)
	Inserted         int
	BreedsCreated    []string
	SuppliersCreated []string
	PensCreated      []string
	BlocksCreated    []string
	Committed        bool
}

func kgToG(kg float64) int64 { return int64(math.Round(kg * 1000)) }

// ParseImportRealLivestockCSV membaca berkas CSV hasil ekspor xlsx (lihat data-real/staging/README.md).
func ParseImportRealLivestockCSV(path string) ([]ImportRealLivestockRow, error) {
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
	need := []string{"row", "eartag_raw", "eartag", "entry_date", "sex", "breed_name", "eartag_color", "origin",
		"supplier_name", "pen_awal", "blok_awal", "pen_terkini", "blok_terkini", "condition",
		"initial_weight_kg", "last_weight_kg", "last_weighed_on", "notes", "problems"}
	for _, n := range need {
		if _, ok := idx[n]; !ok {
			return nil, fmt.Errorf("kolom %q tidak ada di CSV", n)
		}
	}
	var out []ImportRealLivestockRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		g := func(name string) string { return rec[idx[name]] }
		initKg, _ := strconv.ParseFloat(g("initial_weight_kg"), 64)
		lastKg, _ := strconv.ParseFloat(g("last_weight_kg"), 64)
		out = append(out, ImportRealLivestockRow{
			Row: g("row"), EartagRaw: g("eartag_raw"), Eartag: g("eartag"), EntryDate: g("entry_date"),
			Sex: g("sex"), BreedName: g("breed_name"), EartagColor: g("eartag_color"), Origin: g("origin"),
			SupplierName: g("supplier_name"), PenAwal: g("pen_awal"), BlokAwal: g("blok_awal"),
			PenTerkini: g("pen_terkini"), BlokTerkini: g("blok_terkini"), Condition: g("condition"),
			InitialWeightG: kgToG(initKg), LastWeightG: kgToG(lastKg), LastWeighedOn: g("last_weighed_on"),
			Notes: g("notes"), Problems: g("problems"),
		})
	}
	return out, nil
}

func penCode(name string) string {
	if n, ok := strings.CutPrefix(strings.ToLower(name), "kandang "); ok {
		n = strings.TrimSpace(n)
		if _, err := strconv.Atoi(n); err == nil {
			return "K" + n
		}
	}
	var b strings.Builder
	for _, w := range strings.Fields(name) {
		b.WriteString(strings.ToUpper(w[:1]))
	}
	if b.Len() == 0 {
		return "KX"
	}
	return b.String()
}

func blockCode(pCode, blockName string) string {
	return pCode + "-" + strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(blockName, " ", ""), "/", "-"))
}

// getOrCreateByName — ambil id baris master data (farm_id, lower(nameCol)=lower(name)); buat baru bila belum
// ada (hanya saat commit=true; dry-run tetap melaporkan "akan dibuat" tanpa menulis). Dipakai untuk master
// data generik yang unik per (farm_id, nama): ras, supplier, customer, dll.
func getOrCreateByName(ctx context.Context, q db.Querier, farmID string, commit bool, table, nameCol, name string, extraCols string, extraVals []any, created *[]string) (string, error) {
	var rid string
	err := q.QueryRow(ctx, fmt.Sprintf(`SELECT id FROM %s WHERE farm_id = $1 AND lower(%s) = lower($2)`, table, nameCol), farmID, name).Scan(&rid)
	if err == nil {
		return rid, nil
	}
	if !db.IsNoRows(err) {
		return "", err
	}
	rid = id.New()
	cols := []string{"id", "farm_id", nameCol}
	vals := []any{rid, farmID, name}
	if extraCols != "" {
		cols = append(cols, strings.Split(extraCols, ",")...)
		vals = append(vals, extraVals...)
	}
	if commit {
		placeholders := make([]string, len(vals))
		for i := range vals {
			placeholders[i] = fmt.Sprintf("$%d", i+1)
		}
		sqlStr := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, table, strings.Join(cols, ", "), strings.Join(placeholders, ", "))
		if _, err := q.Exec(ctx, sqlStr, vals...); err != nil {
			return "", err
		}
	}
	*created = append(*created, name)
	return rid, nil
}

// ImportRealLivestockActive menulis ternak Aktif dari data-real (xlsx DATABASE HEWAN, sheet MASTER DATA,
// difilter Status Hewan = Aktif) ke farm PRODUKSI (farmID, bukan Farm Contoh). Baris ber-`Problems` atau
// eartag yang sudah ada di farm ini (ON CONFLICT DO NOTHING) dilewati dan dilaporkan, tidak ditebak.
//
// commit=false (dry-run): hanya membaca (SELECT), tidak menulis apa pun — aman dijalankan berkali-kali untuk
// memeriksa laporan. commit=true: menulis dalam SATU transaksi; gagal di tengah = seluruhnya batal.
func ImportRealLivestockActive(ctx context.Context, d *db.DB, farmID string, rows []ImportRealLivestockRow, commit bool) (*ImportRealLivestockReport, error) {
	rep := &ImportRealLivestockReport{TotalRows: len(rows)}

	run := func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT true FROM farms WHERE id = $1`, farmID).Scan(&exists); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("farm_id %s tidak ditemukan — periksa AFMS_IMPORT_FARM_ID", farmID)
			}
			return err
		}

		breedID := map[string]string{}
		supplierID := map[string]string{}
		penID := map[string]string{}
		penCodeOf := map[string]string{}
		blockID := map[string]string{} // key: "<pen>|<block>"

		getOrCreate := func(table, nameCol, name string, extraCols string, extraVals []any, created *[]string) (string, error) {
			return getOrCreateByName(ctx, q, farmID, commit, table, nameCol, name, extraCols, extraVals, created)
		}

		for _, r := range rows {
			if r.Problems != "" {
				rep.SkippedProblem = append(rep.SkippedProblem, fmt.Sprintf("%s %s: %s", r.Row, r.EartagRaw, r.Problems))
				continue
			}

			var already bool
			if err := q.QueryRow(ctx, `SELECT true FROM livestock WHERE farm_id = $1 AND eartag = $2`, farmID, r.Eartag).Scan(&already); err == nil {
				rep.SkippedExisting = append(rep.SkippedExisting, r.Eartag)
				continue
			} else if !db.IsNoRows(err) {
				return err
			}

			var bID *string
			if r.BreedName != "" {
				if cached, ok := breedID[strings.ToLower(r.BreedName)]; ok {
					bID = &cached
				} else {
					bid, err := getOrCreate("breeds", "name", r.BreedName, "", nil, &rep.BreedsCreated)
					if err != nil {
						return err
					}
					breedID[strings.ToLower(r.BreedName)] = bid
					bID = &bid
				}
			}
			var sID *string
			if r.Origin == "purchase" && r.SupplierName != "" {
				if cached, ok := supplierID[strings.ToLower(r.SupplierName)]; ok {
					sID = &cached
				} else {
					sid, err := getOrCreate("suppliers", "name", r.SupplierName, "", nil, &rep.SuppliersCreated)
					if err != nil {
						return err
					}
					supplierID[strings.ToLower(r.SupplierName)] = sid
					sID = &sid
				}
			}

			resolvePen := func(name string) (string, error) {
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
					// Kapasitas provisional = 1 (akan dihitung ulang/dikoreksi oleh farm manager di web setelah impor; lihat laporan).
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

			terkiniPenID, err := resolvePen(r.PenTerkini)
			if err != nil {
				return err
			}
			terkiniBlockID, err := resolveBlock(r.PenTerkini, r.BlokTerkini)
			if err != nil {
				return err
			}
			awalPenName := r.PenAwal
			if awalPenName == "" {
				awalPenName = r.PenTerkini
			}
			awalPenID, err := resolvePen(awalPenName)
			if err != nil {
				return err
			}
			awalBlockID, err := resolveBlock(awalPenName, r.BlokAwal)
			if err != nil {
				return err
			}

			if !commit {
				rep.Inserted++
				continue
			}

			// located_since: hanya diisi bila ternak tidak pernah pindah kandang/blok sejak masuk (sesuai data
			// yang kita punya); bila sempat pindah, tanggal pindah sebenarnya tidak terekam di xlsx — biarkan NULL
			// daripada ditebak.
			var locatedSince *string
			samePen := awalPenID == terkiniPenID
			sameBlock := (awalBlockID == nil) == (terkiniBlockID == nil) && (awalBlockID == nil || *awalBlockID == *terkiniBlockID)
			if samePen && sameBlock {
				ed := r.EntryDate
				locatedSince = &ed
			}

			lid := id.New()
			if _, err := q.Exec(ctx, `INSERT INTO livestock
				(id, farm_id, eartag, sex, breed_id, status, condition, origin, supplier_id,
				 entry_date, initial_weight_g, last_weight_g, last_weighed_on, pen_id, block_id, located_since, notes, version)
				VALUES ($1,$2,$3,$4,$5,'active',$6,$7,$8,$9,$10,$11,NULLIF($12,'')::date,$13,$14,$15,NULLIF($16,''),1)`,
				lid, farmID, r.Eartag, r.Sex, bID, r.Condition, r.Origin, sID,
				r.EntryDate, r.InitialWeightG, r.LastWeightG, r.LastWeighedOn, terkiniPenID, terkiniBlockID, locatedSince, r.Notes); err != nil {
				return fmt.Errorf("livestock %s: %w", r.Eartag, err)
			}
			if _, err := q.Exec(ctx, `INSERT INTO livestock_intakes
				(id, farm_id, livestock_id, entry_date, initial_weight_g, origin, supplier_id, source_name, placement_pen_id, placement_block_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8,''),$9,$10)`,
				id.New(), farmID, lid, r.EntryDate, r.InitialWeightG, r.Origin, sID, r.SupplierName, awalPenID, awalBlockID); err != nil {
				return fmt.Errorf("intake %s: %w", r.Eartag, err)
			}
			if _, err := q.Exec(ctx, `INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_name, notes)
				VALUES ($1,$2,$3,$4,'initial',$5,$6,$7)`,
				id.New(), farmID, lid, r.EntryDate, r.InitialWeightG, importOfficerName, importWeighingNote); err != nil {
				return fmt.Errorf("weighing awal %s: %w", r.Eartag, err)
			}
			if r.LastWeighedOn != "" && r.LastWeighedOn != r.EntryDate && r.LastWeightG != r.InitialWeightG {
				if _, err := q.Exec(ctx, `INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_name, notes)
					VALUES ($1,$2,$3,$4,'routine',$5,$6,$7)`,
					id.New(), farmID, lid, r.LastWeighedOn, r.LastWeightG, importOfficerName, importWeighingNote); err != nil {
					return fmt.Errorf("weighing terkini %s: %w", r.Eartag, err)
				}
			}
			rep.Inserted++
		}
		return nil
	}

	if commit {
		if err := d.InTx(ctx, run); err != nil {
			return rep, fmt.Errorf("import-real-livestock: %w", err)
		}
		rep.Committed = true
	} else if err := run(ctx); err != nil {
		return rep, fmt.Errorf("import-real-livestock (dry-run): %w", err)
	}
	return rep, nil
}

const (
	importOfficerName  = "Impor Data Lama"
	importWeighingNote = "Diimpor dari data historis farm (xlsx MASTER DATA); tanpa petugas pencatat asli."
)
