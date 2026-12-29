package app

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ImportRealBlockRow — satu blok dari data-real/staging/blocks.csv (sumber: "Data Blok Kandang Alfatihah Farm.pdf").
type ImportRealBlockRow struct {
	Pen      string
	Block    string
	Capacity int
}

// ImportRealBlocksReport — hasil import-real-blocks (pratinjau / commit).
type ImportRealBlocksReport struct {
	Committed     bool
	Total         int
	PensCreated   []string
	BlocksCreated []string
	Updated       []string // kapasitas diubah: "Kandang 2 / A1: 1 → 25"
	Unchanged     int
	Conflicts     []string // kapasitas baru < populasi aktif → tidak diubah
	Inactive      []string // blok ada tapi nonaktif → kapasitas tetap diperbarui, status tidak disentuh
	PenCapacity   map[string]int
}

var errBlocksDryRun = errors.New("pratinjau import-real-blocks: rollback")

// ParseImportRealBlocksCSV membaca CSV pen,block,capacity.
func ParseImportRealBlocksCSV(path string) ([]ImportRealBlockRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 1 || len(recs[0]) < 3 || strings.TrimPrefix(recs[0][0], "\ufeff") != "pen" {
		return nil, fmt.Errorf("%s: header harus pen,block,capacity", path)
	}
	var out []ImportRealBlockRow
	for i, r := range recs[1:] {
		capacity, err := strconv.Atoi(strings.TrimSpace(r[2]))
		if err != nil || capacity < 1 || capacity > 1000 {
			return nil, fmt.Errorf("%s baris %d: kapasitas %q harus 1–1000", path, i+2, r[2])
		}
		row := ImportRealBlockRow{Pen: strings.TrimSpace(r[0]), Block: strings.TrimSpace(r[1]), Capacity: capacity}
		if row.Pen == "" || row.Block == "" {
			return nil, fmt.Errorf("%s baris %d: kandang/blok kosong", path, i+2)
		}
		out = append(out, row)
	}
	return out, nil
}

// blockGrid — posisi denah (line_no = "Baris", row_no = "Deret"; konvensi contoh master data web: A2 → 1, 2).
// Huruf → baris (A=1, B=2, …), angka → deret. Kandang portable "P1…P21" satu baris: P7 → 1, 7.
// Satu huruf (Kandang Bondowoso "A…J") → baris huruf itu, deret 1. Pola lain → 1, 1 (bawaan skema).
func blockGrid(name string) (line, row int) {
	if name == "" {
		return 1, 1
	}
	if len(name) == 1 {
		name += "1"
	}
	c := strings.ToUpper(name[:1])[0]
	n, err := strconv.Atoi(name[1:])
	if c < 'A' || c > 'Z' || err != nil || n < 1 {
		return 1, 1
	}
	if c == 'P' {
		return 1, n
	}
	return int(c-'A') + 1, n
}

// ImportRealBlocks membuat kandang/blok yang belum ada dan menyelaraskan kapasitas blok dengan dokumen
// farm. Blok di luar CSV tidak disentuh. Kapasitas tidak diturunkan di
// bawah populasi aktif (aturan sama dengan master data web). Satu transaksi; aman diulang.
func ImportRealBlocks(ctx context.Context, d *db.DB, farmID string, rows []ImportRealBlockRow, commit bool) (*ImportRealBlocksReport, error) {
	rep := &ImportRealBlocksReport{Total: len(rows), PenCapacity: map[string]int{}}
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		var exists bool
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM farms WHERE id = $1)`, farmID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("farm %s tidak ditemukan", farmID)
		}

		type penInfo struct{ id, code string }
		pens := map[string]penInfo{}
		resolvePen := func(name string) (penInfo, error) {
			key := strings.ToLower(name)
			if p, ok := pens[key]; ok {
				return p, nil
			}
			var p penInfo
			err := q.QueryRow(ctx, `SELECT id::text, code FROM pens WHERE farm_id = $1 AND lower(name) = lower($2)
				ORDER BY is_active DESC, created_at LIMIT 1`, farmID, name).Scan(&p.id, &p.code)
			if err != nil && !db.IsNoRows(err) {
				return p, err
			}
			if db.IsNoRows(err) {
				p = penInfo{id: id.New(), code: penCode(name)}
				var taken string
				if err := q.QueryRow(ctx, `SELECT name FROM pens WHERE farm_id = $1 AND code = $2`, farmID, p.code).Scan(&taken); err == nil {
					return p, fmt.Errorf("kode kandang %s untuk %q sudah dipakai %q", p.code, name, taken)
				} else if !db.IsNoRows(err) {
					return p, err
				}
				if _, err := q.Exec(ctx, `INSERT INTO pens (id, farm_id, name, code) VALUES ($1,$2,$3,$4)`, p.id, farmID, name, p.code); err != nil {
					return p, err
				}
				rep.PensCreated = append(rep.PensCreated, fmt.Sprintf("%s (%s)", name, p.code))
			}
			pens[key] = p
			return p, nil
		}

		for _, r := range rows {
			label := r.Pen + " / " + r.Block
			rep.PenCapacity[r.Pen] += r.Capacity
			p, err := resolvePen(r.Pen)
			if err != nil {
				return err
			}
			var bid string
			var oldCap int
			var active bool
			err = q.QueryRow(ctx, `SELECT id::text, capacity, is_active FROM blocks WHERE pen_id = $1 AND lower(name) = lower($2)`,
				p.id, r.Block).Scan(&bid, &oldCap, &active)
			if err != nil && !db.IsNoRows(err) {
				return err
			}
			if db.IsNoRows(err) {
				code := blockCode(p.code, r.Block)
				var taken string
				if err := q.QueryRow(ctx, `SELECT name FROM blocks WHERE farm_id = $1 AND code = $2`, farmID, code).Scan(&taken); err == nil {
					return fmt.Errorf("kode blok %s untuk %s sudah dipakai blok %q", code, label, taken)
				} else if !db.IsNoRows(err) {
					return err
				}
				line, row := blockGrid(r.Block)
				if _, err := q.Exec(ctx, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity, line_no, row_no)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, id.New(), farmID, p.id, r.Block, code, r.Capacity, line, row); err != nil {
					return err
				}
				rep.BlocksCreated = append(rep.BlocksCreated, fmt.Sprintf("%s (%s) kapasitas %d", label, code, r.Capacity))
				continue
			}
			if !active {
				rep.Inactive = append(rep.Inactive, label)
			}
			if oldCap == r.Capacity {
				rep.Unchanged++
				continue
			}
			var pop int
			if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND block_id = $2 AND status = 'active'`,
				farmID, bid).Scan(&pop); err != nil {
				return err
			}
			if pop > r.Capacity {
				rep.Conflicts = append(rep.Conflicts, fmt.Sprintf("%s: kapasitas %d < %d ternak aktif — tetap %d", label, r.Capacity, pop, oldCap))
				continue
			}
			if _, err := q.Exec(ctx, `UPDATE blocks SET capacity = $2, version = version + 1, updated_at = now() WHERE id = $1`,
				bid, r.Capacity); err != nil {
				return err
			}
			rep.Updated = append(rep.Updated, fmt.Sprintf("%s: %d → %d", label, oldCap, r.Capacity))
		}
		if !commit {
			return errBlocksDryRun
		}
		return nil
	})
	if errors.Is(err, errBlocksDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}
