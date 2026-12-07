package app

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// ImportRealMortalityRow — satu baris data-real/staging/mortality.csv.
type ImportRealMortalityRow struct {
	Row             string
	EartagRaw       string
	Eartag          string
	DeathDate       string
	DeathDateSource string // hewan_mati|timbang_terakhir_fallback|tanggal_masuk_fallback
	Sex             string
	BreedName       string
	Origin          string
	SupplierName    string
	PenAwal         string
	BlokAwal        string
	PenTerkini      string
	BlokTerkini     string
	EntryDate       string
	InitialWeightG  int64
	DeathWeightG    int64
	DeathWeightSrc  string
	Cause           string
	Action          string
	CarcassWeightKg float64
	Problems        string
}

// ImportRealMortalityReport — ringkasan satu jalanan.
type ImportRealMortalityReport struct {
	TotalRows        int
	SkippedProblem   []string
	SkippedExisting  []string
	Inserted         int
	PricePerKgUsed   int64
	BreedsCreated    []string
	SuppliersCreated []string
	PensCreated      []string
	BlocksCreated    []string
	Committed        bool
}

// ParseImportRealMortalityCSV membaca data-real/staging/mortality.csv.
func ParseImportRealMortalityCSV(path string) ([]ImportRealMortalityRow, error) {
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
	var out []ImportRealMortalityRow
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
		initKg, _ := strconv.ParseFloat(g("initial_weight_kg"), 64)
		deathKg, _ := strconv.ParseFloat(g("death_weight_kg"), 64)
		carcassKg, _ := strconv.ParseFloat(g("carcass_weight_kg"), 64)
		out = append(out, ImportRealMortalityRow{
			Row: g("row"), EartagRaw: g("eartag_raw"), Eartag: g("eartag"), DeathDate: g("death_date"),
			DeathDateSource: g("death_date_source"), Sex: g("sex"), BreedName: g("breed_name"), Origin: g("origin"),
			SupplierName: g("supplier_name"), PenAwal: g("pen_awal"), BlokAwal: g("blok_awal"),
			PenTerkini: g("pen_terkini"), BlokTerkini: g("blok_terkini"), EntryDate: g("entry_date"),
			InitialWeightG: kgToG(initKg), DeathWeightG: kgToG(deathKg), DeathWeightSrc: g("death_weight_source"),
			Cause: g("cause"), Action: g("action"), CarcassWeightKg: carcassKg, Problems: g("problems"),
		})
	}
	return out, nil
}

// ImportRealMortalityActive menulis kematian lama (data-real/staging/mortality.csv) ke farm PRODUKSI: ternak
// baru berstatus dead, catatan Ternak Keluar (category=dead, source=mortality), dan catatan Mortality
// (status=reported — perlu disetujui manual di web, tidak diasumsikan disetujui).
//
// Harga per kg dibaca dari pengaturan farm (operations.mortality_default_price_per_kg_amount); bila belum
// diisi, pakai bawaan modul (Rp 90.000/kg, sama seperti form Catat Kematian). Harga TIDAK bisa diberikan lewat
// argumen — selalu dari pengaturan, supaya satu sumber kebenaran dengan form di aplikasi (keputusan pengguna
// 2026-12-07).
//
// commit=false (dry-run): hanya membaca. commit=true: satu transaksi.
func ImportRealMortalityActive(ctx context.Context, d *db.DB, farmID string, rows []ImportRealMortalityRow, commit bool) (*ImportRealMortalityReport, error) {
	rep := &ImportRealMortalityReport{TotalRows: len(rows)}

	run := func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT true FROM farms WHERE id = $1`, farmID).Scan(&exists); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("farm_id %s tidak ditemukan — periksa AFMS_IMPORT_FARM_ID", farmID)
			}
			return err
		}

		op, err := ReadFarmOperations(ctx, q, farmID)
		if err != nil {
			return err
		}
		price := int64(90_000)
		if op.MortalityDefaultPricePerKgAmount != nil && *op.MortalityDefaultPricePerKgAmount >= 0 {
			price = *op.MortalityDefaultPricePerKgAmount
		}
		rep.PricePerKgUsed = price

		breedID := map[string]string{}
		supplierID := map[string]string{}
		penID := map[string]string{}
		penCodeOf := map[string]string{}
		blockID := map[string]string{}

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

			terkiniPenID, err := resolvePen(r.PenTerkini)
			if err != nil {
				return fmt.Errorf("kandang %s: %w", r.Eartag, err)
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

			notesParts := []string{}
			if r.EartagRaw != r.Eartag {
				notesParts = append(notesParts, fmt.Sprintf("Eartag lama: %s.", r.EartagRaw))
			}
			switch r.DeathDateSource {
			case "tanggal_masuk_fallback":
				notesParts = append(notesParts, "Tanggal mati asli tidak tercatat; tanggal diisi dari tanggal masuk (perkiraan konservatif).")
			case "timbang_terakhir_fallback":
				notesParts = append(notesParts, "Tanggal mati asli tidak tercatat; tanggal diisi dari tanggal timbang terakhir (kontak terakhir yang diketahui).")
			}
			switch r.DeathWeightSrc {
			case "bobot_masuk_fallback":
				notesParts = append(notesParts, "Bobot saat mati tidak tercatat; dipakai bobot masuk.")
			case "placeholder_1g":
				notesParts = append(notesParts, "PENTING: bobot tidak tercatat sama sekali (mati sebelum sempat ditimbang) — diisi placeholder 1 gram, BUKAN bobot sebenarnya. Kerugian finansial di catatan ini praktis Rp 0 karena placeholder ini, bukan perhitungan nyata.")
			}
			if r.Action != "" {
				notesParts = append(notesParts, "Tindakan: "+r.Action+".")
			}
			if r.CarcassWeightKg > 0 {
				notesParts = append(notesParts, fmt.Sprintf("Bobot karkas (dari sheet HEWAN MATI): %s kg.", strconv.FormatFloat(r.CarcassWeightKg, 'f', -1, 64)))
			}
			notesParts = append(notesParts, "Diimpor dari data historis farm (xlsx MASTER DATA + HEWAN MATI).")
			notes := strings.Join(notesParts, " ")

			lid := id.New()
			if _, err := q.Exec(ctx, `INSERT INTO livestock
				(id, farm_id, eartag, sex, breed_id, status, condition, origin, supplier_id,
				 entry_date, initial_weight_g, last_weight_g, last_weighed_on, pen_id, block_id, notes, version)
				VALUES ($1,$2,$3,$4,$5,'dead','healthy',$6,$7,$8,$9,$10,$11,$12,$13,$14,1)`,
				lid, farmID, r.Eartag, r.Sex, bID, r.Origin, sID,
				r.EntryDate, r.InitialWeightG, r.DeathWeightG, r.DeathDate, terkiniPenID, terkiniBlockID, notes); err != nil {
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
				return fmt.Errorf("weighing %s: %w", r.Eartag, err)
			}

			deathDate, err := time.Parse("2006-01-02", r.DeathDate)
			if err != nil {
				return fmt.Errorf("tanggal mati %s: %w", r.Eartag, err)
			}
			exitNumber, err := docseq.Next(ctx, q, farmID, "KELUAR", deathDate)
			if err != nil {
				return fmt.Errorf("nomor keluar %s: %w", r.Eartag, err)
			}
			mortID := id.New()
			exitID := id.New()
			if _, err := q.Exec(ctx, `INSERT INTO livestock_exits
				(id, farm_id, number, livestock_id, category, source_type, source_id, date, origin_pen_id,
				 exit_weight_g, last_weight_g, cause, notes, recorded_at)
				VALUES ($1,$2,$3,$4,'dead','mortality',$5,$6,$7,$8,$8,$9,$10,now())`,
				exitID, farmID, exitNumber, lid, mortID, r.DeathDate, terkiniPenID, r.DeathWeightG, r.Cause, notes); err != nil {
				return fmt.Errorf("exit %s: %w", r.Eartag, err)
			}
			mortNumber, err := docseq.Next(ctx, q, farmID, "MATI", deathDate)
			if err != nil {
				return fmt.Errorf("nomor mati %s: %w", r.Eartag, err)
			}
			lossAmount := (r.DeathWeightG*price + 500) / 1000
			if _, err := q.Exec(ctx, `INSERT INTO mortalities
				(id, farm_id, number, livestock_id, exit_id, date, death_weight_g, cause, officer_name,
				 price_per_kg_amount, loss_amount, notes, status, reported_by_name)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'reported',$9)`,
				mortID, farmID, mortNumber, lid, exitID, r.DeathDate, r.DeathWeightG, r.Cause, importOfficerName,
				price, lossAmount, notes); err != nil {
				return fmt.Errorf("mortality %s: %w", r.Eartag, err)
			}
			rep.Inserted++
		}
		return nil
	}

	if commit {
		if err := d.InTx(ctx, run); err != nil {
			return rep, fmt.Errorf("import-real-mortality: %w", err)
		}
		rep.Committed = true
	} else if err := run(ctx); err != nil {
		return rep, fmt.Errorf("import-real-mortality (dry-run): %w", err)
	}
	return rep, nil
}
