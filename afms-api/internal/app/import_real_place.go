package app

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/rbac"
)

// Pembagian ternak yang belum punya blok ke blok kandangnya menurut JUMLAH saja (data-real/staging/placements-bondowoso.csv).
// Keputusan pengguna 31 Des 2026: daftar eartag per blok menyusul, jadi pemilihan eartag di sini sembarang (urut jenis kelamin
// lalu eartag) dan ditandai sementara di dokumen mutasinya. Lewat layanan mutasi yang sama dengan aplikasi (riwayat lokasi,
// audit, cek kapasitas). Ternak yang sudah punya blok tidak disentuh. Satu transaksi; pratinjau = dijalankan lalu dibatalkan.

// ImportRealPlaceRow — jumlah ternak yang seharusnya ada di satu blok.
type ImportRealPlaceRow struct {
	Pen, Block string
	Count      int
}

// ImportRealPlaceReport — hasil pratinjau / commit.
type ImportRealPlaceReport struct {
	Committed bool
	Date      string
	Placed    int
	Blocks    []string // "Kandang Bondowoso / A: +17 ekor → 17/30 (MUTASI-…)"
	Short     []string // ternak tanpa blok habis sebelum jumlahnya terpenuhi
	Held      []string // terkunci SO / dalam mutasi / dikarantina
	Unplaced  []string // sisa ternak tanpa blok setelah semua jumlah terpenuhi
}

var errPlaceDryRun = errors.New("pratinjau import-real-place: rollback")

const placeReasonNote = "Pembagian sementara; eartag belum dicocokkan"

// ParseImportRealPlaceCSV membaca CSV pen,block,count.
func ParseImportRealPlaceCSV(path string) ([]ImportRealPlaceRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 1 || strings.TrimPrefix(strings.Join(recs[0], ","), "\ufeff") != "pen,block,count" {
		return nil, fmt.Errorf("%s: header harus pen,block,count", path)
	}
	seen := map[string]bool{}
	var out []ImportRealPlaceRow
	for i, r := range recs[1:] {
		n, err := strconv.Atoi(strings.TrimSpace(r[2]))
		if err != nil || n < 1 {
			return nil, fmt.Errorf("%s baris %d: jumlah %q harus angka bulat lebih dari 0", path, i+2, r[2])
		}
		row := ImportRealPlaceRow{Pen: strings.TrimSpace(r[0]), Block: strings.TrimSpace(r[1]), Count: n}
		key := strings.ToLower(row.Pen + "|" + row.Block)
		if row.Pen == "" || row.Block == "" || seen[key] {
			return nil, fmt.Errorf("%s baris %d: kandang/blok kosong atau tertulis dua kali", path, i+2)
		}
		seen[key] = true
		out = append(out, row)
	}
	return out, nil
}

// ImportRealPlace menjalankan pembagian; actorEmail = akun aktif farm itu (dicatat di audit).
func ImportRealPlace(ctx context.Context, d *db.DB, farmID, actorEmail string, rows []ImportRealPlaceRow, commit bool) (*ImportRealPlaceReport, error) {
	today := ateDay(time.Now().In(ateJakarta)).Format("2006-01-02")
	rep := &ImportRealPlaceReport{Date: today}
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		var actorID, actorName string
		if err := q.QueryRow(ctx, `SELECT u.id::text, u.display_name FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1 AND fm.is_active
			WHERE lower(u.email) = lower($2) AND u.is_active`, farmID, actorEmail).Scan(&actorID, &actorName); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("akun %q tidak ditemukan atau bukan anggota aktif farm ini", actorEmail)
			}
			return err
		}
		p := &auth.Principal{UserID: actorID, Name: actorName, FarmID: farmID, Permissions: rbac.NewSet("*")}
		ctx = auth.WithPrincipal(ctx, p)
		ports := newKandangPorts(d)
		svc := kandang.NewService(kandang.Deps{DB: d, Livestock: ports.Livestock, Variance: ports.Variance, Placements: ports.Placements})

		// Ternak tanpa blok per kandang, dimuat sekali.
		type animal struct{ id, tag string }
		free := map[string][]animal{}
		penNames := map[string]string{}
		var penOrder []string
		load := func(penID, penName string) error {
			if _, ok := penNames[penID]; ok {
				return nil
			}
			penNames[penID] = penName
			penOrder = append(penOrder, penID)
			lr, err := q.Query(ctx, `SELECT l.id::text, l.eartag, `+ateSOLock+` OR `+ateSlaughter+`,
					EXISTS (SELECT 1 FROM transfer_items ti JOIN transfers t ON t.id = ti.transfer_id
						WHERE t.farm_id = l.farm_id AND t.status = 'sent' AND ti.result = 'in_transit' AND ti.livestock_id = l.id), l.is_quarantined
				FROM livestock l WHERE l.farm_id = $1 AND l.pen_id = $2 AND l.block_id IS NULL AND l.status = 'active'
				ORDER BY l.sex, l.eartag`, farmID, penID)
			if err != nil {
				return err
			}
			defer lr.Close()
			for lr.Next() {
				var a animal
				var locked, transit, quarantined bool
				if err := lr.Scan(&a.id, &a.tag, &locked, &transit, &quarantined); err != nil {
					return err
				}
				switch {
				case locked:
					rep.Held = append(rep.Held, penName+": "+a.tag+" — terkunci Sales Order atau pemotongan")
				case transit:
					rep.Held = append(rep.Held, penName+": "+a.tag+" — sedang dalam mutasi yang belum diterima")
				case quarantined:
					rep.Held = append(rep.Held, penName+": "+a.tag+" — sedang dikarantina")
				default:
					free[penID] = append(free[penID], a)
				}
			}
			return lr.Err()
		}

		for _, r := range rows {
			var penID, blockID, penName, blockName string
			var capacity, pop int
			err := q.QueryRow(ctx, `SELECT p.id::text, p.name, b.id::text, b.name, b.capacity,
					(SELECT count(*) FROM livestock l WHERE l.farm_id = $1 AND l.block_id = b.id AND l.status = 'active')
				FROM blocks b JOIN pens p ON p.id = b.pen_id
				WHERE p.farm_id = $1 AND lower(p.name) = lower($2) AND lower(b.name) = lower($3) AND p.is_active AND b.is_active`,
				farmID, r.Pen, r.Block).Scan(&penID, &penName, &blockID, &blockName, &capacity, &pop)
			if db.IsNoRows(err) {
				return fmt.Errorf("blok %s / %s tidak ada atau nonaktif — jalankan import-real-blocks dulu", r.Pen, r.Block)
			}
			if err != nil {
				return err
			}
			if r.Count > capacity {
				return fmt.Errorf("blok %s / %s: jumlah %d melebihi kapasitas %d — perbarui kapasitasnya dengan import-real-blocks dulu", penName, blockName, r.Count, capacity)
			}
			if err := load(penID, penName); err != nil {
				return err
			}
			need := max(r.Count-pop, 0)
			n := min(need, len(free[penID]))
			if n < need {
				rep.Short = append(rep.Short, fmt.Sprintf("%s / %s: kurang %d ekor dari %d", penName, blockName, need-n, r.Count))
			}
			if n == 0 {
				rep.Blocks = append(rep.Blocks, fmt.Sprintf("%s / %s: tidak berubah, %d/%d", penName, blockName, pop, capacity))
				continue
			}
			ids := make([]string, n)
			for i, a := range free[penID][:n] {
				ids[i] = a.id
			}
			free[penID] = free[penID][n:]
			tv, err := svc.CreateTransfer(ctx, p, kandang.TransferInput{Type: kandang.TypeAnimal, Date: today, LivestockIDs: ids,
				DestPenID: penID, DestBlockID: blockID, Reason: kandang.ReasonOther, ReasonNote: placeReasonNote,
				Notes: fmt.Sprintf("[XLS-BLOK] %s / %s", penName, blockName)})
			if err != nil {
				var ae *apperr.Error
				if errors.As(err, &ae) {
					return fmt.Errorf("penempatan ke %s / %s gagal: %s", penName, blockName, describeAppErr(ae))
				}
				return err
			}
			rep.Placed += n
			rep.Blocks = append(rep.Blocks, fmt.Sprintf("%s / %s: +%d ekor → %d/%d (%s)", penName, blockName, n, pop+n, capacity, tv.Number))
		}
		for _, penID := range penOrder {
			for _, a := range free[penID] {
				rep.Unplaced = append(rep.Unplaced, penNames[penID]+": "+a.tag)
			}
		}
		if !commit {
			return errPlaceDryRun
		}
		return nil
	})
	if errors.Is(err, errPlaceDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}
