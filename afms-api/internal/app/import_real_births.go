package app

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// Impor riwayat kelahiran dari data-real/staging/births.csv (diekstrak dari sheet "BREEDING  KELAHIRAN" oleh
// data-real/staging/tools/extract-births.cjs).
//
// Keputusan pengguna (17 Des 2026): TIDAK membuat ternak baru. Untuk cempe yang sudah ada di farm (hasil impor
// sebelumnya) hanya diisi field birth_date + induk (dam_id) bila kosong. entry_date, bobot awal, dan riwayat
// masuk tidak diubah — bobot awal cempe ditimbang saat pendataan, bukan saat lahir, jadi memundurkan
// entry_date akan merusak ADG. Cempe yang tidak ada di farm dilewati dan dilaporkan.
//
// Satu transaksi; SAVEPOINT per baris; pratinjau = jalankan lalu rollback. Penanda "[XLS-LAHIR #n]" di
// catatan ternak membuat impor aman diulang.

// ImportRealBirthRow = satu baris births.csv.
type ImportRealBirthRow struct {
	SrcNo, BirthDate         string
	KidRaw                   string
	KidCandidates            []string
	DamRaw                   string
	DamCandidates            []string
	Sex, Condition, Pen, PIC string
	Notes, Problems          string
}

// ImportRealBirthsReport adalah hasil import-real-births.
type ImportRealBirthsReport struct {
	Committed       bool
	Total           int
	Updated         int      // cempe yang diisi tanggal lahirnya
	DamLinked       int      // dari Updated: induk ikut ditautkan
	Existing        int      // sudah diimpor sebelumnya (penanda ada)
	DamNotFound     []string // tanggal lahir tetap diisi, induk tidak ditautkan
	DamConflicts    []string // induk ditemukan tapi tidak dipakai (jantan / dirinya sendiri / induk lain sudah tercatat)
	Skipped         []string // baris tidak diproses + alasan
	AliasUsed       []string // cempe/induk yang cocok lewat eartag lama
	ManualBirthDate int      // ternak di farm yang tanggal lahirnya sudah diisi bukan oleh impor ini (info)
}

var errBirthsDryRun = errors.New("pratinjau import-real-births: rollback")

// ParseImportRealBirthsCSV membaca births.csv.
func ParseImportRealBirthsCSV(path string) ([]ImportRealBirthRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimPrefix(h, "\ufeff")] = i
	}
	for _, k := range []string{"src_no", "birth_date", "kid_raw", "kid_candidates", "dam_raw", "dam_candidates", "sex", "condition", "pen", "pic", "notes", "problems"} {
		if _, ok := col[k]; !ok {
			return nil, fmt.Errorf("kolom %q tidak ada di %s", k, path)
		}
	}
	split := func(s string) []string {
		var out []string
		for _, p := range strings.Split(s, ";") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	var rows []ImportRealBirthRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		g := func(k string) string { return strings.TrimSpace(rec[col[k]]) }
		rows = append(rows, ImportRealBirthRow{
			SrcNo: g("src_no"), BirthDate: g("birth_date"), KidRaw: g("kid_raw"), KidCandidates: split(g("kid_candidates")),
			DamRaw: g("dam_raw"), DamCandidates: split(g("dam_candidates")), Sex: g("sex"), Condition: g("condition"),
			Pen: g("pen"), PIC: g("pic"), Notes: g("notes"), Problems: g("problems"),
		})
	}
	return rows, nil
}

type birthAnimal struct {
	id, eartag, sex, origin string
	entry                   time.Time
	birth                   *time.Time
	damID                   *string
	notes                   string
}

// ImportRealBirths mengisi tanggal lahir & induk cempe yang sudah ada di farm.
func ImportRealBirths(ctx context.Context, d *db.DB, farmID string, rows []ImportRealBirthRow, commit bool) (*ImportRealBirthsReport, error) {
	rep := &ImportRealBirthsReport{Total: len(rows)}
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM farms WHERE id = $1)`, farmID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("farm %s tidak ditemukan", farmID)
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND birth_date IS NOT NULL
			AND coalesce(notes, '') NOT LIKE '%[XLS-LAHIR #%'`, farmID).Scan(&rep.ManualBirthDate); err != nil {
			return err
		}

		find := func(cands []string) (*birthAnimal, string, error) {
			for i, c := range cands {
				var a birthAnimal
				err := q.QueryRow(ctx, `SELECT id::text, eartag, sex, origin, entry_date, birth_date, dam_id::text, coalesce(notes, '')
					FROM livestock WHERE farm_id = $1 AND lower(eartag) = lower($2)`, farmID, c).
					Scan(&a.id, &a.eartag, &a.sex, &a.origin, &a.entry, &a.birth, &a.damID, &a.notes)
				if errors.Is(err, db.ErrNoRows) {
					continue
				}
				if err != nil {
					return nil, "", err
				}
				via := ""
				if i > 0 {
					via = c
				}
				return &a, via, nil
			}
			return nil, "", nil
		}

		for _, r := range rows {
			label := fmt.Sprintf("Kelahiran #%s (%s, cempe %s)", r.SrcNo, r.BirthDate, orDash(r.KidRaw))
			if r.Problems != "" {
				rep.Skipped = append(rep.Skipped, label+" — data Excel bermasalah: "+r.Problems)
				continue
			}
			birth, err := time.Parse("2006-01-02", r.BirthDate)
			if err != nil {
				rep.Skipped = append(rep.Skipped, label+" — tanggal lahir tidak valid")
				continue
			}
			kid, kidVia, err := find(r.KidCandidates)
			if err != nil {
				return err
			}
			if kid == nil {
				rep.Skipped = append(rep.Skipped, label+" — cempe tidak ada di aplikasi")
				continue
			}
			marker := "[XLS-LAHIR #" + r.SrcNo + "]"
			if strings.Contains(kid.notes, marker) {
				rep.Existing++
				continue
			}
			if kid.origin != "born_on_farm" {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s — di aplikasi %s tercatat asal %q, bukan lahir di farm", label, kid.eartag, kid.origin))
				continue
			}
			if kid.birth != nil && !kid.birth.Equal(birth) {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s — %s sudah punya tanggal lahir lain (%s)", label, kid.eartag, kid.birth.Format("2006-01-02")))
				continue
			}
			if birth.After(kid.entry) {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s — tanggal lahir setelah tanggal masuk %s di aplikasi", label, kid.entry.Format("2006-01-02")))
				continue
			}
			if kidVia != "" {
				rep.AliasUsed = append(rep.AliasUsed, fmt.Sprintf("cempe %s → %s", r.KidRaw, kid.eartag))
			}

			var damID, damTag *string
			if len(r.DamCandidates) > 0 {
				dam, damVia, err := find(r.DamCandidates)
				if err != nil {
					return err
				}
				switch {
				case dam == nil:
					rep.DamNotFound = append(rep.DamNotFound, fmt.Sprintf("%s — induk %s", label, r.DamRaw))
				case dam.id == kid.id:
					rep.DamConflicts = append(rep.DamConflicts, fmt.Sprintf("%s — induk %s sama dengan cempenya", label, r.DamRaw))
				case dam.sex != "female":
					rep.DamConflicts = append(rep.DamConflicts, fmt.Sprintf("%s — induk %s cocok ke %s yang tercatat jantan", label, r.DamRaw, dam.eartag))
				case kid.damID != nil && *kid.damID != dam.id:
					rep.DamConflicts = append(rep.DamConflicts, fmt.Sprintf("%s — %s sudah punya induk lain di aplikasi", label, kid.eartag))
				default:
					damID, damTag = &dam.id, &dam.eartag
					if damVia != "" {
						rep.AliasUsed = append(rep.AliasUsed, fmt.Sprintf("induk %s → %s", r.DamRaw, dam.eartag))
					}
				}
			}

			note := fmt.Sprintf("%s Kelahiran dari Excel (BREEDING KELAHIRAN): lahir %s, induk %s, kondisi %s, PJ %s.",
				marker, r.BirthDate, orDash(r.DamRaw), orDash(r.Condition), orDash(r.PIC))
			if r.Notes != "" {
				note += " " + r.Notes
			}
			if _, err := q.Exec(ctx, `SAVEPOINT birth_row`); err != nil {
				return err
			}
			_, err = q.Exec(ctx, `UPDATE livestock SET birth_date = $1, dam_id = coalesce(dam_id, $2::uuid),
				notes = CASE WHEN coalesce(notes, '') = '' THEN $3 ELSE notes || E'\n' || $3 END,
				version = version + 1, updated_at = now()
				WHERE id = $4 AND farm_id = $5`, birth, damID, note, kid.id, farmID)
			if err == nil && damTag != nil {
				_, err = q.Exec(ctx, `UPDATE livestock_intakes SET source_name = $1
					WHERE livestock_id = $2 AND farm_id = $3 AND origin = 'born_on_farm' AND coalesce(source_name, '') = ''`,
					*damTag, kid.id, farmID)
			}
			if err != nil {
				if _, rerr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT birth_row`); rerr != nil {
					return rerr
				}
				rep.Skipped = append(rep.Skipped, label+" — ditolak database: "+err.Error())
				continue
			}
			if _, err := q.Exec(ctx, `RELEASE SAVEPOINT birth_row`); err != nil {
				return err
			}
			rep.Updated++
			if damID != nil {
				rep.DamLinked++
			}
		}
		if !commit {
			return errBirthsDryRun
		}
		return nil
	})
	if errors.Is(err, errBirthsDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
