package app

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/rbac"
)

// Pemindahan ternak antar-kandang sesuai padanan blok (data-real/staging/relocate.csv), mis. Kandang 3 →
// Kandang Portable (keputusan pengguna 18 Des 2026: blok urut nomor 1-2→P1 … 30-31→P21; isi yang melebihi
// kapasitas blok tujuan dipecah ke blok tujuan terdekat yang masih punya sisa). Dicatat sebagai dokumen MUTASI
// (kandang.Service.CreateTransfer, jenis "pen", alasan Lainnya) bertanggal hari ini — riwayat lokasi, audit,
// dan cek kapasitas sama persis dengan mutasi dari aplikasi. Aman diulang: ternak yang sudah pindah tidak
// lagi berada di blok asal.

// ImportRealRelocateRow — satu padanan blok asal → blok tujuan.
type ImportRealRelocateRow struct {
	FromPen, FromBlock, ToPen, ToBlock string
}

// ImportRealRelocateReport — hasil pratinjau / commit.
type ImportRealRelocateReport struct {
	Committed  bool
	Date       string
	Moved      int
	Transfers  []string // "1-2 → P1: 24 ekor (MUTASI-…)"
	Overflow   []string // pecahan ke blok lain
	NotMoved   []string // tidak muat / blok asal tidak ada
	Held       []string // ditahan di tempat: terkunci SO / dalam perjalanan / data kandang tak konsisten
	LeftInPen  []string // ternak aktif di kandang asal di luar padanan (tanpa blok / blok lain)
	DestTotals map[string]int
}

var errRelocateDryRun = errors.New("pratinjau import-real-relocate: rollback")

const relocateReasonNote = "Penataan ulang blok sesuai data blok kandang"

// ParseImportRealRelocateCSV membaca CSV from_pen,from_block,to_pen,to_block.
func ParseImportRealRelocateCSV(path string) ([]ImportRealRelocateRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 1 || len(recs[0]) < 4 || strings.TrimPrefix(recs[0][0], "\ufeff") != "from_pen" {
		return nil, fmt.Errorf("%s: header harus from_pen,from_block,to_pen,to_block", path)
	}
	var out []ImportRealRelocateRow
	for i, r := range recs[1:] {
		row := ImportRealRelocateRow{strings.TrimSpace(r[0]), strings.TrimSpace(r[1]), strings.TrimSpace(r[2]), strings.TrimSpace(r[3])}
		if row.FromPen == "" || row.FromBlock == "" || row.ToPen == "" || row.ToBlock == "" {
			return nil, fmt.Errorf("%s baris %d: isian kosong", path, i+2)
		}
		out = append(out, row)
	}
	return out, nil
}

type relocBlock struct {
	penID, penName, id, name string
	free                     int
}

// ImportRealRelocate menjalankan pemindahan. Seluruhnya satu transaksi; pratinjau = dijalankan lalu dibatalkan.
func ImportRealRelocate(ctx context.Context, d *db.DB, farmID, actorEmail string, rows []ImportRealRelocateRow, commit bool) (*ImportRealRelocateReport, error) {
	today := ateDay(time.Now().In(ateJakarta)).Format("2006-01-02")
	rep := &ImportRealRelocateReport{Date: today, DestTotals: map[string]int{}}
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

		findBlock := func(pen, block string) (*relocBlock, error) {
			b := relocBlock{penName: pen, name: block}
			var capacity int
			err := q.QueryRow(ctx, `SELECT p.id::text, b.id::text, b.capacity FROM blocks b JOIN pens p ON p.id = b.pen_id
				WHERE p.farm_id = $1 AND lower(p.name) = lower($2) AND lower(b.name) = lower($3) AND b.is_active
				ORDER BY p.is_active DESC LIMIT 1`, farmID, pen, block).Scan(&b.penID, &b.id, &capacity)
			if db.IsNoRows(err) {
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			var pop int
			if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND block_id = $2 AND status = 'active'`,
				farmID, b.id).Scan(&pop); err != nil {
				return nil, err
			}
			b.free = max(capacity-pop, 0)
			return &b, nil
		}

		// Blok tujuan (urutan CSV = urutan "terdekat").
		dests := make([]*relocBlock, len(rows))
		srcs := make([]*relocBlock, len(rows))
		srcPens := map[string]string{} // penID → nama
		for i, r := range rows {
			dst, err := findBlock(r.ToPen, r.ToBlock)
			if err != nil {
				return err
			}
			if dst == nil {
				return fmt.Errorf("blok tujuan %s / %s tidak ada — jalankan import-real-blocks dulu", r.ToPen, r.ToBlock)
			}
			for _, prev := range dests[:i] {
				if prev.id == dst.id {
					dst = prev // tujuan sama dipakai dua baris: satu penghitung sisa
				}
			}
			dests[i] = dst
			src, err := findBlock(r.FromPen, r.FromBlock)
			if err != nil {
				return err
			}
			srcs[i] = src
			if src != nil {
				srcPens[src.penID] = src.penName
			} else {
				rep.NotMoved = append(rep.NotMoved, fmt.Sprintf("%s / %s: blok asal tidak ada", r.FromPen, r.FromBlock))
			}
		}

		// Ternak per blok asal: jenis kelamin lalu eartag, agar pecahan cenderung satu jenis kelamin.
		animals := make([][]string, len(rows))
		tags := map[string]string{}
		held := map[string]bool{}
		for i, src := range srcs {
			if src == nil {
				continue
			}
			// Ternak yang tidak boleh dimutasi (aturan sama dengan layanan mutasi) ditahan di tempat & dilaporkan.
			lr, err := q.Query(ctx, `SELECT l.id::text, l.eartag, `+ateSOLock+`,
					EXISTS (SELECT 1 FROM transfer_items ti JOIN transfers t ON t.id = ti.transfer_id
						WHERE t.farm_id = l.farm_id AND t.status = 'sent' AND ti.result = 'in_transit' AND ti.livestock_id = l.id),
					l.pen_id IS NOT DISTINCT FROM $3::uuid
				FROM livestock l WHERE l.farm_id = $1 AND l.block_id = $2 AND l.status = 'active'
				ORDER BY l.sex, l.eartag`, farmID, src.id, src.penID)
			if err != nil {
				return err
			}
			for lr.Next() {
				var lid, tag string
				var soLocked, inTransit, samePen bool
				if err := lr.Scan(&lid, &tag, &soLocked, &inTransit, &samePen); err != nil {
					lr.Close()
					return err
				}
				why := ""
				switch {
				case soLocked:
					why = "terkunci Sales Order (surat jalan belum berangkat)"
				case inTransit:
					why = "sedang dalam mutasi yang belum diterima"
				case !samePen:
					why = "kandang tercatat tidak sama dengan kandang bloknya"
				}
				if why != "" {
					held[lid] = true
					rep.Held = append(rep.Held, fmt.Sprintf("%s / %s: %s — %s", src.penName, src.name, tag, why))
					continue
				}
				animals[i] = append(animals[i], lid)
				tags[lid] = tag
			}
			lr.Close()
			if err := lr.Err(); err != nil {
				return err
			}
		}

		// Rencana: blok utama dulu untuk semua baris, lalu sisa ke tujuan terdekat yang masih kosong.
		type move struct {
			row  int
			dest *relocBlock
			ids  []string
		}
		var plan []move
		rest := make([][]string, len(rows))
		for i, ids := range animals {
			n := min(len(ids), dests[i].free)
			if n > 0 {
				plan = append(plan, move{i, dests[i], ids[:n]})
				dests[i].free -= n
			}
			rest[i] = ids[n:]
		}
		for i, ids := range rest {
			order := make([]int, len(rows))
			for j := range order {
				order[j] = j
			}
			sort.SliceStable(order, func(a, b int) bool {
				x, y := order[a]-i, order[b]-i
				return x*x < y*y
			})
			for _, j := range order {
				if len(ids) == 0 {
					break
				}
				n := min(len(ids), dests[j].free)
				if n == 0 {
					continue
				}
				plan = append(plan, move{i, dests[j], ids[:n]})
				dests[j].free -= n
				rep.Overflow = append(rep.Overflow, fmt.Sprintf("%s / %s → %s: %d ekor (melebihi kapasitas %s)",
					rows[i].FromPen, rows[i].FromBlock, dests[j].name, n, rows[i].ToBlock))
				ids = ids[n:]
			}
			if len(ids) > 0 {
				names := make([]string, len(ids))
				for k, x := range ids {
					names[k] = tags[x]
				}
				rep.NotMoved = append(rep.NotMoved, fmt.Sprintf("%s / %s: %d ekor tidak muat di blok tujuan mana pun (%s)",
					rows[i].FromPen, rows[i].FromBlock, len(ids), strings.Join(names, ", ")))
			}
		}

		// Eksekusi lewat layanan mutasi (≤200 ekor per dokumen).
		for _, m := range plan {
			src := srcs[m.row]
			for start := 0; start < len(m.ids); start += 200 {
				chunk := m.ids[start:min(start+200, len(m.ids))]
				tv, err := svc.CreateTransfer(ctx, p, kandang.TransferInput{
					Type: kandang.TypePen, Date: today, SourcePenID: src.penID, LivestockIDs: chunk,
					DestPenID: m.dest.penID, DestBlockID: m.dest.id, Reason: kandang.ReasonOther,
					ReasonNote: relocateReasonNote, Notes: fmt.Sprintf("[XLS-PINDAH] %s / %s → %s / %s", src.penName, src.name, m.dest.penName, m.dest.name),
				})
				if err != nil {
					var ae *apperr.Error
					if errors.As(err, &ae) {
						return fmt.Errorf("mutasi %s / %s → %s gagal: %s", src.penName, src.name, m.dest.name, describeAppErr(ae))
					}
					return err
				}
				rep.Moved += len(chunk)
				rep.DestTotals[m.dest.name] += len(chunk)
				rep.Transfers = append(rep.Transfers, fmt.Sprintf("%s / %s → %s / %s: %d ekor (%s)",
					src.penName, src.name, m.dest.penName, m.dest.name, len(chunk), tv.Number))
			}
		}

		// Ternak yang masih tersisa di kandang asal (tanpa blok / blok di luar padanan).
		for penID, penName := range srcPens {
			lr, err := q.Query(ctx, `SELECT l.id::text, l.eartag, coalesce(b.name, '(tanpa blok)') FROM livestock l LEFT JOIN blocks b ON b.id = l.block_id
				WHERE l.farm_id = $1 AND l.pen_id = $2 AND l.status = 'active' ORDER BY 3, 2`, farmID, penID)
			if err != nil {
				return err
			}
			for lr.Next() {
				var lid, tag, blk string
				if err := lr.Scan(&lid, &tag, &blk); err != nil {
					lr.Close()
					return err
				}
				if held[lid] {
					continue
				}
				rep.LeftInPen = append(rep.LeftInPen, fmt.Sprintf("%s / %s: %s", penName, blk, tag))
			}
			lr.Close()
			if err := lr.Err(); err != nil {
				return err
			}
		}
		if !commit {
			return errRelocateDryRun
		}
		return nil
	})
	if errors.Is(err, errRelocateDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}
