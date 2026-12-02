package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/modules/selisih"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/modules/tim"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Dimiliki oleh agen integrasi "places": adaptor port lintas domain yang membaca tabel Kandang/Keuangan/Tim/Stok.
//
// Dipasang (init, lihat bawah) pada variabel port yang bisa ditimpa:
//   - ternakPorts  → Places, Transfers, Parties, Medicines (field lain dibiarkan dari pemasang sebelumnya)
//   - keuanganDeps → Pens (field lain dibiarkan)
//
// Port yang TIDAK bisa dipasang dari sini (diputuskan sekali di register<Modul>) — koordinator perlu menyambungkan:
//   - tim.Places         → wire_tim.go:     tim.NewService(w.DB, TimPlaces(w.DB), <files>)
//   - kandang.Variance   → wire_kandang.go: Variance: KandangVariance(d)
//   - kandang.Placements → wire_kandang.go: Placements: KandangPlacements(d)
//
// Semua adaptor: ikut transaksi permintaan (d.Q(ctx)), seluruh query berlingkup farm_id, ID bukan uuid = "tidak ada".
func adaptPlaces(wireDeps) {} // pemasangan dilakukan di init() agar uji modul lain tetap dapat menimpa variabel port (fake)

// Dipasang di init (bukan di adaptPlaces) supaya nilai bawaan produksi memuat adaptor nyata sedangkan uji yang
// menimpa ternakPorts/keuanganDeps dengan fake (ternak_test, keuangan_test) tetap mendapat fake-nya utuh.
// Field port lain tidak disentuh; pemasang lain (adaptTernak, adaptMisc) membungkus lagi di atasnya.
func init() {
	prevTernak := ternakPorts
	ternakPorts = func(d *db.DB) ternak.Ports {
		p := prevTernak(d)
		p.Places = aplTernakPlaces{d}
		p.Transfers = aplTernakTransfers{d}
		p.Parties = aplTernakParties{d}
		p.Medicines = aplTernakMedicines{d}
		return p
	}
	prevKeu := keuanganDeps
	keuanganDeps = func(d *db.DB) keuangan.Deps {
		x := prevKeu(d)
		x.Pens = aplKeuanganPens{d}
		return x
	}
}

// TimPlaces adalah adaptor tim.Places yang membaca tabel pens/blocks (menggantikan CachePlaces/tim_place_refs).
func TimPlaces(d *db.DB) tim.Places { return aplTimPlaces{d} }

// KandangVariance adalah adaptor kandang.Variance: dokumen SELISIH-… + notifikasi handover_variance.
func KandangVariance(d *db.DB) kandang.Variance { return aplKandangVariance{d} }

// KandangPlacements adalah adaptor kandang.Placements: penempatan ABK terbaru.
func KandangPlacements(d *db.DB) kandang.Placements { return aplKandangPlacements{d} }

// --- util -------------------------------------------------------------------------------------------

func aplIDs(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, s := range in {
		if s != "" && !seen[s] && id.Valid(s) {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func aplRef(ctx context.Context, d *db.DB, sql, farmID, refID string) (*ternak.Ref, error) {
	if !id.Valid(refID) {
		return nil, nil
	}
	var r ternak.Ref
	if err := d.Q(ctx).QueryRow(ctx, sql, farmID, refID).Scan(&r.ID, &r.Name); err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

func aplNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// --- ternak.Places ----------------------------------------------------------------------------------

type aplTernakPlaces struct{ d *db.DB }

func (a aplTernakPlaces) Pen(ctx context.Context, farmID, penID string) (*ternak.Ref, error) {
	return aplRef(ctx, a.d, `SELECT id::text, name FROM pens WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, penID)
}

// Block menghitung sisa kapasitas dari ternak aktif di blok (tabel livestock) — satu sumber kebenaran,
// sehingga Adjust tidak perlu menyimpan penghitung. Code = nama blok ("A1"), bukan kode QR.
func (a aplTernakPlaces) Block(ctx context.Context, farmID, blockID string) (*ternak.BlockInfo, error) {
	if !id.Valid(blockID) {
		return nil, nil
	}
	var (
		b        ternak.BlockInfo
		capacity int
		used     int
	)
	err := a.d.Q(ctx).QueryRow(ctx, `
		SELECT b.id::text, b.pen_id::text, b.name, b.is_quarantine, b.capacity,
		       (SELECT count(*) FROM livestock l WHERE l.farm_id = b.farm_id AND l.block_id = b.id AND l.status = 'active')::int
		FROM blocks b JOIN pens p ON p.id = b.pen_id AND p.is_active
		WHERE b.farm_id = $1 AND b.id = $2 AND b.is_active`, farmID, blockID).
		Scan(&b.ID, &b.PenID, &b.Code, &b.IsQuarantine, &capacity, &used)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if b.Free = capacity - used; b.Free < 0 {
		b.Free = 0
	}
	return &b, nil
}

func (a aplTernakPlaces) Resolve(ctx context.Context, farmID string, keys []ternak.PlaceKey) (map[ternak.PlaceKey]ternak.Place, error) {
	out := map[ternak.PlaceKey]ternak.Place{}
	var penIDs, blockIDs []string
	for _, k := range keys {
		penIDs = append(penIDs, k.PenID)
		blockIDs = append(blockIDs, k.BlockID)
	}
	penIDs, blockIDs = aplIDs(penIDs), aplIDs(blockIDs)
	if len(penIDs) == 0 {
		return out, nil
	}
	q := a.d.Q(ctx)
	pens := map[string]string{}
	rows, err := q.Query(ctx, `SELECT id::text, name FROM pens WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farmID, penIDs)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pid, name string
		if err := rows.Scan(&pid, &name); err != nil {
			rows.Close()
			return nil, err
		}
		pens[pid] = name
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	type blk struct {
		code string
		quar bool
	}
	blocks := map[string]blk{}
	if len(blockIDs) > 0 {
		rows, err = q.Query(ctx, `SELECT id::text, name, is_quarantine FROM blocks WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farmID, blockIDs)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var bid string
			var b blk
			if err := rows.Scan(&bid, &b.code, &b.quar); err != nil {
				rows.Close()
				return nil, err
			}
			blocks[bid] = b
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	for _, k := range keys {
		name, ok := pens[k.PenID]
		if !ok {
			continue
		}
		pl := ternak.Place{PenID: k.PenID, PenName: name, BlockID: k.BlockID}
		if b, ok := blocks[k.BlockID]; ok {
			pl.BlockCode, pl.Quarantine = b.code, b.quar
		}
		out[k] = pl
	}
	return out, nil
}

// Adjust: isi blok dihitung langsung dari tabel livestock (lihat Block), jadi tidak ada yang disimpan.
func (aplTernakPlaces) Adjust(context.Context, string, []ternak.BlockDelta) error { return nil }

// --- ternak.Transfers -------------------------------------------------------------------------------

type aplTernakTransfers struct{ d *db.DB }

// CreateAuto menulis dokumen MUTASI-… langsung ke transfers/transfer_items (status recorded, selesai seketika)
// dengan nomor docseq yang sama dengan mutasi manual Kandang. TIDAK memanggil balik modul Ternak: lokasi ternak
// diubah oleh Ternak sendiri. Aktor = pengguna permintaan (atau anggota farm pertama bila tanpa principal).
func (a aplTernakTransfers) CreateAuto(ctx context.Context, t ternak.AutoTransfer) (ternak.Ref, error) {
	if len(t.Moves) == 0 {
		return ternak.Ref{}, fmt.Errorf("mutasi otomatis: tanpa perpindahan")
	}
	if t.Kind != "quarantine_in" && t.Kind != "quarantine_out" {
		return ternak.Ref{}, fmt.Errorf("mutasi otomatis: jenis %q tidak dikenal", t.Kind)
	}
	q := a.d.Q(ctx)
	actor := ""
	if p := auth.From(ctx); p != nil {
		actor = p.UserID
	}
	if actor == "" {
		if err := q.QueryRow(ctx, `SELECT user_id::text FROM farm_members WHERE farm_id = $1 AND is_active ORDER BY user_id LIMIT 1`, t.FarmID).Scan(&actor); err != nil {
			return ternak.Ref{}, fmt.Errorf("mutasi otomatis: aktor tidak ditemukan: %w", err)
		}
	}
	date := time.Date(t.Date.Year(), t.Date.Month(), t.Date.Day(), 0, 0, 0, 0, time.UTC)
	first := t.Moves[0]
	srcPen, srcBlock := first.From.PenID, first.From.BlockID
	if srcPen == "" { // ternak belum bertempat: asal dianggap kandang tujuan
		srcPen, srcBlock = first.To.PenID, ""
	}
	reason, qreason, effect := "other", any(nil), "ended"
	if t.Kind == "quarantine_in" {
		reason, effect = "quarantine", "started"
		qreason = "sick"
		if strings.Contains(strings.ToLower(t.Reason), "lahir") {
			qreason = "birth"
		}
	}
	number, err := docseq.Next(ctx, q, t.FarmID, "MUTASI", date)
	if err != nil {
		return ternak.Ref{}, err
	}
	tid := id.New()
	if _, err := q.Exec(ctx, `INSERT INTO transfers (id, farm_id, number, type, status, date, source_pen_id, source_block_id, dest_pen_id, dest_block_id,
			livestock_count, reason, quarantine_reason, reason_note, quarantine_effect, quarantine_count, pic_id, created_by)
		VALUES ($1,$2,$3,'animal','recorded',$4,$5,$6,$7,$8,$9,$10,$11,NULLIF($12,''),$13,$9,$14,$14)`,
		tid, t.FarmID, number, date, srcPen, aplNull(srcBlock), first.To.PenID, aplNull(first.To.BlockID),
		len(t.Moves), reason, qreason, t.Reason, effect, actor); err != nil {
		return ternak.Ref{}, err
	}
	health := "healthy"
	if t.Kind == "quarantine_in" {
		health = "sick"
	}
	for _, m := range t.Moves {
		if _, err := q.Exec(ctx, `INSERT INTO transfer_items (id, transfer_id, farm_id, livestock_id, eartag, from_pen_id, from_block_id, to_pen_id, to_block_id,
				health_status, result, quarantine_changed)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'moved',true)`,
			id.New(), tid, t.FarmID, m.LivestockID, m.Eartag, aplNull(m.From.PenID), aplNull(m.From.BlockID),
			m.To.PenID, aplNull(m.To.BlockID), health); err != nil {
			return ternak.Ref{}, err
		}
	}
	return ternak.Ref{ID: tid, Name: number}, nil
}

// --- ternak.Parties / Medicines ---------------------------------------------------------------------

type aplTernakParties struct{ d *db.DB }

func (a aplTernakParties) Supplier(ctx context.Context, farmID, refID string) (*ternak.Ref, error) {
	return aplRef(ctx, a.d, `SELECT id::text, name FROM suppliers WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, refID)
}

// Partner: mitra aktif (mitra yang sudah selesai tidak menerima ternak baru).
func (a aplTernakParties) Partner(ctx context.Context, farmID, refID string) (*ternak.Ref, error) {
	return aplRef(ctx, a.d, `SELECT id::text, name FROM partners WHERE farm_id = $1 AND id = $2 AND status = 'active'`, farmID, refID)
}

func (a aplTernakParties) Employee(ctx context.Context, farmID, refID string) (*ternak.Ref, error) {
	return aplRef(ctx, a.d, `SELECT id::text, name FROM employees WHERE farm_id = $1 AND id = $2 AND status = 'active'`, farmID, refID)
}

type aplTernakMedicines struct{ d *db.DB }

// Medicine: item stok aktif milik farm yang kategorinya berjenis obat (stock_categories.kind = 'medicine').
func (a aplTernakMedicines) Medicine(ctx context.Context, farmID, refID string) (*ternak.Ref, error) {
	return aplRef(ctx, a.d, `SELECT i.id::text, i.name FROM stock_items i JOIN stock_categories c ON c.id = i.category_id
		WHERE i.farm_id = $1 AND i.id = $2 AND i.status = 'active' AND c.kind = 'medicine'`, farmID, refID)
}

// --- tim.Places -------------------------------------------------------------------------------------

type aplTimPlaces struct{ d *db.DB }

func (a aplTimPlaces) Pen(ctx context.Context, farmID, penID string) (*tim.Ref, error) {
	r, err := aplRef(ctx, a.d, `SELECT id::text, name FROM pens WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, penID)
	if r == nil || err != nil {
		return nil, err
	}
	return &tim.Ref{ID: r.ID, Name: r.Name}, nil
}

func (a aplTimPlaces) Block(ctx context.Context, farmID, penID, blockID string) (*tim.Ref, error) {
	if !id.Valid(blockID) || !id.Valid(penID) {
		return nil, nil
	}
	var r tim.Ref
	err := a.d.Q(ctx).QueryRow(ctx, `SELECT id::text, name FROM blocks WHERE farm_id = $1 AND id = $2 AND pen_id = $3 AND is_active`,
		farmID, blockID, penID).Scan(&r.ID, &r.Name)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

// Names mengembalikan nama kandang dan blok (id → nama), termasuk yang sudah nonaktif (riwayat tetap terbaca).
func (a aplTimPlaces) Names(ctx context.Context, farmID string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	ids = aplIDs(ids)
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := a.d.Q(ctx).Query(ctx, `SELECT id::text, name FROM pens WHERE farm_id = $1 AND id = ANY($2::uuid[])
		UNION ALL SELECT id::text, name FROM blocks WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farmID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pid, name string
		if err := rows.Scan(&pid, &name); err != nil {
			return nil, err
		}
		out[pid] = name
	}
	return out, rows.Err()
}

func (a aplTimPlaces) Search(ctx context.Context, farmID, q string) ([]string, error) {
	pat := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q) + "%"
	rows, err := a.d.Q(ctx).Query(ctx, `SELECT id::text FROM pens WHERE farm_id = $1 AND name ILIKE $2
		UNION ALL SELECT id::text FROM blocks WHERE farm_id = $1 AND name ILIKE $2`, farmID, pat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// --- keuangan.Pens ----------------------------------------------------------------------------------

type aplKeuanganPens struct{ d *db.DB }

// PenInfos: nama kandang + jumlah ternak aktif di kandang itu.
func (a aplKeuanganPens) PenInfos(ctx context.Context, farmID string, penIDs []string) (map[string]keuangan.PenInfo, error) {
	out := map[string]keuangan.PenInfo{}
	penIDs = aplIDs(penIDs)
	if len(penIDs) == 0 {
		return out, nil
	}
	rows, err := a.d.Q(ctx).Query(ctx, `SELECT p.id::text, p.name,
			(SELECT count(*) FROM livestock l WHERE l.farm_id = p.farm_id AND l.pen_id = p.id AND l.status = 'active')::int
		FROM pens p WHERE p.farm_id = $1 AND p.id = ANY($2::uuid[])`, farmID, penIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pid string
		var pi keuangan.PenInfo
		if err := rows.Scan(&pid, &pi.Name, &pi.HeadCount); err != nil {
			return nil, err
		}
		out[pid] = pi
	}
	return out, rows.Err()
}

// --- kandang.Placements -----------------------------------------------------------------------------

type aplKandangPlacements struct{ d *db.DB }

// DefaultPen: kandang pada penempatan berlaku ABK milik pengguna (farm_members.employee_id) — baris terbaru dengan
// effective_date ≤ hari ini (zona farm). "" bila pengguna tak punya ABK/penempatan, atau kandangnya nonaktif.
func (a aplKandangPlacements) DefaultPen(ctx context.Context, farmID, userID string) (string, error) {
	if !id.Valid(userID) {
		return "", nil
	}
	var pen string
	err := a.d.Q(ctx).QueryRow(ctx, `
		SELECT l.pen_id::text FROM (
			SELECT ep.pen_id, ep.farm_id
			FROM farm_members fm
			JOIN employee_placements ep ON ep.employee_id = fm.employee_id AND ep.farm_id = fm.farm_id
			WHERE fm.farm_id = $1 AND fm.user_id = $2 AND ep.effective_date <= $3::date
			ORDER BY ep.effective_date DESC, ep.created_at DESC LIMIT 1
		) l JOIN pens p ON p.id = l.pen_id AND p.farm_id = l.farm_id AND p.is_active`,
		farmID, userID, time.Now().In(httpx.Jakarta).Format("2006-01-02")).Scan(&pen)
	if err != nil {
		if db.IsNoRows(err) {
			return "", nil
		}
		return "", err
	}
	return pen, nil
}

// --- kandang.Variance -------------------------------------------------------------------------------

type aplKandangVariance struct{ d *db.DB }

// CreateFromHandover membuat dokumen SELISIH-… (paket selisih) dan notifikasi "handover_variance" bagi pemegang
// variance.view, dalam transaksi pemanggil. Idempoten per serah terima (dokumen: per sumber; notifikasi: DedupKey).
func (a aplKandangVariance) CreateFromHandover(ctx context.Context, farmID string, in kandang.HandoverVariance) (string, string, error) {
	q := a.d.Q(ctx)
	var penName, blockName string
	if err := q.QueryRow(ctx, `SELECT name FROM pens WHERE farm_id = $1 AND id = $2`, farmID, in.PenID).Scan(&penName); err != nil {
		return "", "", fmt.Errorf("selisih serah terima: kandang: %w", err)
	}
	label := "Seluruh kandang"
	if in.BlockID != "" {
		if err := q.QueryRow(ctx, `SELECT name FROM blocks WHERE farm_id = $1 AND id = $2`, farmID, in.BlockID).Scan(&blockName); err != nil {
			return "", "", fmt.Errorf("selisih serah terima: blok: %w", err)
		}
		label = "Blok " + blockName
	}
	doc, err := selisih.Create(ctx, q, selisih.Input{
		FarmID: farmID, Source: selisih.SourceHandover, SourceID: in.HandoverID, SourceNumber: in.HandoverNumber, Date: in.Date,
		ActorID: in.ActorID, PenID: in.PenID, BlockID: in.BlockID, SystemCount: in.SystemCount, PhysicalCount: in.PhysicalCount,
		Summary: fmt.Sprintf("Serah terima %s: sistem %d ekor, fisik %d ekor", penName, in.SystemCount, in.PhysicalCount),
		Lines:   []selisih.Line{{Label: label, Unit: "ekor", Expected: float64(in.SystemCount), Actual: float64(in.PhysicalCount)}},
	})
	if err != nil {
		return "", "", err
	}
	if doc.Created {
		diff := in.PhysicalCount - in.SystemCount
		if diff < 0 {
			diff = -diff
		}
		n, err := umum.StandardNotification(farmID, "handover_variance", umum.NotificationVars{EntityID: in.HandoverID, Pen: penName, Variance: diff})
		if err != nil {
			return "", "", err
		}
		n.DedupKey = "handover_variance:" + in.HandoverID
		if _, _, err := umum.Notify(ctx, q, n); err != nil {
			return "", "", err
		}
	}
	return doc.ID, doc.Number, nil
}
