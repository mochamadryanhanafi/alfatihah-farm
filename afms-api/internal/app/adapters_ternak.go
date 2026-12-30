package app

// Dimiliki oleh agen integrasi "ternak": adaptor port lintas domain yang dipenuhi domain Ternak.
//
// Empat port (semuanya memakai d.Q(ctx) sehingga ikut transaksi permintaan, dan setiap query berlingkup farm_id):
//   - keuangan.Livestock  (PartnerPositions, ListActive, ContractStats)      → ateKeuangan
//   - gudang.Livestock    (Candidates, Get, MarkSlaughtered, UpdateSlaughterWeight) → ateGudang
//   - penjualan.Livestock (Get, ListAvailable, CheckWeight, RecordSaleWeighing, MarkSold) → atePenjualan
//   - kandang.Livestock   (PenStats, BlockStats, BlockPreview, ActiveCount, Locate, Candidates, Relocate) → ateKandang
//
// Efek yang mengubah keadaan ternak keluar (MarkSold, MarkSlaughtered) memanggil *ternak.Service.RecordExit sehingga
// aturan ternak (status sold_alive/slaughtered, penutupan karantina, nomor KELUAR-…) satu-satunya sumber kebenaran.
// Bacaan dan Relocate memakai SQL langsung ke tabel livestock*/quarantines (adaptor boleh lintas tabel).
//
// Pemasangan (adaptTernak): adaptor NYATA dipasang hanya bila skema lintas-domain terpasang (FK migrasi 0900, yaitu
// skema produksi / testdb.NewIntegration). Basis data uji terisolasi (testdb.New, FK dilepas) tetap memakai fake
// modul masing-masing agar uji modul tidak berubah. ateForceReal memaksa adaptor nyata (uji).
//
// Variabel port yang sudah diganti pihak lain (uji memasang fake; agen adaptor lain membungkus) TIDAK ditimpa:
// konstruktor ateNew*(d) tersedia agar perakit akhir dapat memadukannya.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/modules/penjualan"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ateForceReal memaksa adaptor nyata walau FK lintas domain tidak terpasang (hanya uji).
var ateForceReal bool

// kandangLivestockAdapter dibaca wire_kandang.go (newKandangPorts): nil / mengembalikan nil = pakai fake.
// Diisi adaptTernak.
var kandangLivestockAdapter func(*db.DB) kandang.Livestock

// ateCurrentDB adalah basis data aplikasi yang sedang dirakit (penjualanPorts tidak membawa *db.DB).
var ateCurrentDB atomic.Pointer[db.DB]

var (
	ateKeuanganBase = keuanganDeps
	ateGudangBase   = newGudangLivestock
	ateOn           sync.Map // *db.DB → bool
	ateCores        sync.Map // *db.DB → *ateCore
	atePJMark       = reflect.ValueOf(atePenjualanPorts).Pointer()
	ateTernakBase   = ternakPorts
)

// init membungkus keuanganDeps dengan pola yang sama seperti adapters_places (rantai pembungkus di init, urutan
// berkas alfabetis → ini terluar). Penggantian berbasis identitas fungsi di adaptTernak tidak lagi bekerja sejak
// adaptor lain membungkus keuanganDeps lebih dulu, sehingga port keuangan.Livestock nyata tidak pernah terpasang.
// Uji yang menimpa keuanganDeps dengan fake menimpa seluruh rantai ini, jadi fake-nya tetap utuh.
func init() {
	prev := keuanganDeps
	keuanganDeps = func(d *db.DB) keuangan.Deps {
		dd := prev(d)
		if !ateEnabled(d) {
			return dd
		}
		switch dd.Livestock.(type) {
		case nil, keuangan.NoPorts:
			dd.Livestock = ateNewKeuangan(d)
		}
		return dd
	}
}

func adaptTernak(w wireDeps) {
	ateCurrentDB.Store(w.DB)
	if ateSame(newGudangLivestock, ateGudangBase) || ateSame(newGudangLivestock, ateGudangFactory) {
		newGudangLivestock = ateGudangFactory
	}
	if penjualanPorts == nil || reflect.ValueOf(penjualanPorts).Pointer() == atePJMark {
		penjualanPorts = atePenjualanPorts
	}
	if ateSame(ternakPorts, ateTernakBase) || ateSame(ternakPorts, ateTernakPorts) {
		ternakPorts = ateTernakPorts
	}
	kandangLivestockAdapter = ateKandangFactory
}

func ateSame(a, b any) bool {
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

// ateEnabled: adaptor nyata aktif bila FK lintas domain (…_xfk) terpasang. Galat membaca katalog → aktif (aman produksi).
func ateEnabled(d *db.DB) bool {
	if ateForceReal {
		return true
	}
	if v, ok := ateOn.Load(d); ok {
		return v.(bool)
	}
	var n int
	err := d.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM pg_constraint WHERE contype = 'f' AND conname LIKE '%\_xfk' ESCAPE '\'`).Scan(&n)
	on := err != nil || n > 0
	ateOn.Store(d, on)
	return on
}

func ateKeuanganDeps(d *db.DB) keuangan.Deps {
	dd := ateKeuanganBase(d)
	if !ateEnabled(d) {
		return dd
	}
	switch dd.Livestock.(type) {
	case nil, keuangan.NoPorts:
		dd.Livestock = ateNewKeuangan(d)
	}
	return dd
}

func ateGudangFactory(d *db.DB) gudang.Livestock {
	if ateEnabled(d) {
		return ateNewGudang(d)
	}
	return ateGudangBase(d)
}

func ateKandangFactory(d *db.DB) kandang.Livestock {
	if ateEnabled(d) {
		return ateNewKandang(d)
	}
	return nil
}

// atePenjualanPorts mengisi HANYA field Livestock (Products/Carcasses/Revenue/Notifier/Files dikerjakan agen lain).
func atePenjualanPorts() penjualan.Ports {
	d := ateCurrentDB.Load()
	if d == nil || !ateEnabled(d) {
		return penjualan.Ports{}
	}
	return penjualan.Ports{Livestock: ateNewPenjualan(d)}
}

// --- inti bersama ------------------------------------------------------------------------------------------

type ateCore struct {
	d      *db.DB
	now    func() time.Time
	svcMu  sync.Mutex
	svc    *ternak.Service
	prices func(ctx context.Context, d *db.DB, farmID, livestockID, basis string) (*int64, error)
}

func ateCoreOf(d *db.DB) *ateCore {
	if v, ok := ateCores.Load(d); ok {
		return v.(*ateCore)
	}
	v, _ := ateCores.LoadOrStore(d, &ateCore{d: d, now: time.Now, prices: atePriceSource})
	return v.(*ateCore)
}

// atePriceSource = sumber harga bawaan ternak per basis harga. Master "Jenis Hewan & Harga" (07 §6.2 animal-types)
// belum punya tabel (agen masterdata) dan ternak belum punya animal_type; selama itu nil (= "belum ada harga bawaan",
// baris SO wajib mengisi harga). Ganti fungsi ini begitu tabelnya ada.
var atePriceSource = func(context.Context, *db.DB, string, string, string) (*int64, error) { return nil, nil }

// service memberi *ternak.Service untuk efek (RecordExit). Places = SQL nyata; Adjust no-op karena populasi blok
// dihitung langsung dari tabel livestock.
func (c *ateCore) service() *ternak.Service {
	c.svcMu.Lock()
	defer c.svcMu.Unlock()
	if c.svc == nil {
		c.svc = ternak.NewService(c.d, ternak.Ports{Places: atePlaces{d: c.d}})
	}
	return c.svc
}

func (c *ateCore) today() time.Time { return ateDay(c.now().In(ateJakarta)) }

var ateJakarta = func() *time.Location {
	l, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return l
}()

// ateDay menormalkan ke tanggal sipil (tengah malam UTC) agar aman untuk kolom date dan selisih hari.
func ateDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func ateDayNum(t time.Time) int { return int(ateDay(t).Unix() / 86400) }

var ateUUIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func ateValid(s string) bool { return ateUUIDRe.MatchString(s) }

// ateIDs menyaring id valid & unik (id tak valid = "tidak ada", bukan galat basis data).
func ateIDs(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if ateValid(s) && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func ateNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

var ateLikeEsc = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func ateLike(q string) string { return "%" + ateLikeEsc.Replace(strings.TrimSpace(q)) + "%" }

func ateKg(g int64) string {
	v := math.Round(float64(g)/100) / 10
	s := strconv.FormatFloat(v, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	return strings.Replace(s, ".", ",", 1)
}

// ateLocks = ternak yang terkunci transaksi lain: butir Sales Order aktif atau batch potong aktif.
const (
	ateSOLock    = `EXISTS (SELECT 1 FROM sales_order_items i WHERE i.farm_id = l.farm_id AND i.livestock_id = l.id AND i.is_active)`
	ateSlaughter = `EXISTS (SELECT 1 FROM slaughter_batch_items bi WHERE bi.livestock_id = l.id AND bi.active)`
)

// --- ternak.Places (SQL) untuk service efek ------------------------------------------------------------------

type atePlaces struct{ d *db.DB }

func (p atePlaces) Pen(ctx context.Context, farmID, penID string) (*ternak.Ref, error) {
	if !ateValid(penID) {
		return nil, nil
	}
	var r ternak.Ref
	err := p.d.Q(ctx).QueryRow(ctx, `SELECT id::text, name FROM pens WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, penID).Scan(&r.ID, &r.Name)
	if db.IsNoRows(err) {
		return nil, nil
	}
	return &r, err
}

func (p atePlaces) Block(ctx context.Context, farmID, blockID string) (*ternak.BlockInfo, error) {
	if !ateValid(blockID) {
		return nil, nil
	}
	var b ternak.BlockInfo
	err := p.d.Q(ctx).QueryRow(ctx, `SELECT b.id::text, b.pen_id::text, b.name, b.is_quarantine,
			b.capacity - (SELECT count(*) FROM livestock l WHERE l.block_id = b.id AND l.status = 'active')::int
		FROM blocks b WHERE b.farm_id = $1 AND b.id = $2 AND b.is_active`, farmID, blockID).Scan(&b.ID, &b.PenID, &b.Code, &b.IsQuarantine, &b.Free)
	if db.IsNoRows(err) {
		return nil, nil
	}
	return &b, err
}

func (p atePlaces) Resolve(ctx context.Context, farmID string, keys []ternak.PlaceKey) (map[ternak.PlaceKey]ternak.Place, error) {
	out := map[ternak.PlaceKey]ternak.Place{}
	for _, k := range keys {
		if !ateValid(k.PenID) || (k.BlockID != "" && !ateValid(k.BlockID)) {
			continue
		}
		var pl ternak.Place
		var code *string
		var quar *bool
		err := p.d.Q(ctx).QueryRow(ctx, `SELECT p.id::text, p.name, coalesce(b.id::text, ''), b.name, b.is_quarantine
			FROM pens p LEFT JOIN blocks b ON b.id = nullif($3, '')::uuid AND b.farm_id = p.farm_id
			WHERE p.farm_id = $1 AND p.id = $2`, farmID, k.PenID, k.BlockID).Scan(&pl.PenID, &pl.PenName, &pl.BlockID, &code, &quar)
		if db.IsNoRows(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if code != nil {
			pl.BlockCode = *code
		}
		if quar != nil {
			pl.Quarantine = *quar
		}
		out[k] = pl
	}
	return out, nil
}

// Adjust no-op: isi/bobot blok dihitung dari tabel livestock (tidak ada penghitung terpisah).
func (atePlaces) Adjust(context.Context, string, []ternak.BlockDelta) error { return nil }

// =============================================================================================================
// keuangan.Livestock
// =============================================================================================================

type ateKeuangan struct{ c *ateCore }

func ateNewKeuangan(d *db.DB) keuangan.Livestock { return ateKeuangan{c: ateCoreOf(d)} }

func (a ateKeuangan) PartnerPositions(ctx context.Context, farmID string, partnerIDs []string) (map[string]keuangan.LivestockPosition, error) {
	ids := ateIDs(partnerIDs)
	out := map[string]keuangan.LivestockPosition{}
	if len(ids) == 0 {
		return out, nil
	}
	q := a.c.d.Q(ctx)
	rows, err := q.Query(ctx, `SELECT partner_id::text,
			count(*) FILTER (WHERE status = 'active'),
			count(*) FILTER (WHERE status = 'dead'),
			coalesce(sum(last_weight_g) FILTER (WHERE status = 'active'), 0)::bigint
		FROM livestock WHERE farm_id = $1 AND partner_id = ANY($2::uuid[]) GROUP BY partner_id`, farmID, ids)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pid string
		var p keuangan.LivestockPosition
		if err := rows.Scan(&pid, &p.InStockCount, &p.DeadCount, &p.TotalWeightG); err != nil {
			rows.Close()
			return nil, err
		}
		out[pid] = p
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	names, err := a.penNames(ctx, `l.partner_id = ANY($2::uuid[])`, farmID, ids, "l.partner_id::text")
	if err != nil {
		return nil, err
	}
	for pid, ns := range names {
		p := out[pid]
		p.PenNames = ns
		out[pid] = p
	}
	return out, nil
}

// penNames: nama kandang unik (urut nama) tempat ternak AKTIF yang memenuhi cond, per kunci keyExpr.
func (a ateKeuangan) penNames(ctx context.Context, cond, farmID string, ids []string, keyExpr string) (map[string][]string, error) {
	rows, err := a.c.d.Q(ctx).Query(ctx, `SELECT `+keyExpr+`, p.name FROM livestock l JOIN pens p ON p.id = l.pen_id
		WHERE l.farm_id = $1 AND `+cond+` AND l.status = 'active' GROUP BY 1, p.name ORDER BY 1, p.name`, farmID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var k, n string
		if err := rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		out[k] = append(out[k], n)
	}
	return out, rows.Err()
}

func (a ateKeuangan) ListActive(ctx context.Context, farmID, partnerID string, q keuangan.LivestockQuery) ([]keuangan.PartnerLivestock, int, error) {
	if !ateValid(partnerID) {
		return nil, 0, nil
	}
	var total int
	if err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND partner_id = $2 AND status = 'active'`,
		farmID, partnerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	sql := `SELECT l.id::text, l.eartag, coalesce(p.name, ''), l.entry_date, l.last_weight_g FROM livestock l LEFT JOIN pens p ON p.id = l.pen_id
		WHERE l.farm_id = $1 AND l.partner_id = $2 AND l.status = 'active'`
	args := []any{farmID, partnerID}
	if q.After != "" {
		op := ">"
		if q.Desc {
			op = "<"
		}
		args = append(args, q.After)
		sql += ` AND l.eartag ` + op + ` $3`
	}
	if q.Desc {
		sql += ` ORDER BY l.eartag DESC`
	} else {
		sql += ` ORDER BY l.eartag`
	}
	if q.Limit > 0 {
		args = append(args, q.Limit)
		sql += ` LIMIT $` + strconv.Itoa(len(args))
	}
	rows, err := a.c.d.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []keuangan.PartnerLivestock
	for rows.Next() {
		var it keuangan.PartnerLivestock
		if err := rows.Scan(&it.LivestockID, &it.Eartag, &it.PenName, &it.EntryDate, &it.LastWeightG); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

// ContractStats: tabel livestock belum punya kolom kontrak. Ternak milik mitra dikaitkan ke kontrak mitra itu yang
// jendela [start_date, end_date]-nya memuat tanggal masuk ternak (bila beberapa: yang start_date terbaru).
// TODO(keputusan produk): tambahkan livestock.contract_id bila keterkaitan harus eksplisit.
func (a ateKeuangan) ContractStats(ctx context.Context, farmID string, contractIDs []string) (map[string]keuangan.ContractLivestock, error) {
	ids := ateIDs(contractIDs)
	out := map[string]keuangan.ContractLivestock{}
	if len(ids) == 0 {
		return out, nil
	}
	const assigned = `WITH a AS (
		SELECT DISTINCT ON (l.id) c.id AS cid, l.status, l.pen_id
		FROM partner_contracts c JOIN livestock l ON l.farm_id = c.farm_id AND l.partner_id = c.partner_id
			AND l.entry_date BETWEEN c.start_date AND c.end_date
		WHERE c.farm_id = $1 AND c.partner_id IN (SELECT partner_id FROM partner_contracts WHERE id = ANY($2::uuid[]))
		ORDER BY l.id, c.start_date DESC, c.id)
	`
	rows, err := a.c.d.Q(ctx).Query(ctx, assigned+`SELECT cid::text, count(*), count(*) FILTER (WHERE status = 'active') FROM a WHERE cid = ANY($2::uuid[]) GROUP BY cid`, farmID, ids)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var cid string
		var s keuangan.ContractLivestock
		if err := rows.Scan(&cid, &s.Total, &s.Active); err != nil {
			rows.Close()
			return nil, err
		}
		out[cid] = s
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = a.c.d.Q(ctx).Query(ctx, assigned+`SELECT a.cid::text, p.name FROM a JOIN pens p ON p.id = a.pen_id
		WHERE a.cid = ANY($2::uuid[]) AND a.status = 'active' GROUP BY a.cid, p.name ORDER BY a.cid, p.name`, farmID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, n string
		if err := rows.Scan(&cid, &n); err != nil {
			return nil, err
		}
		s := out[cid]
		s.PenNames = append(s.PenNames, n)
		out[cid] = s
	}
	return out, rows.Err()
}

// =============================================================================================================
// gudang.Livestock
// =============================================================================================================

type ateGudang struct{ c *ateCore }

func ateNewGudang(d *db.DB) gudang.Livestock { return ateGudang{c: ateCoreOf(d)} }

const ateGudangSelect = `SELECT l.id::text, l.eartag, l.sex, coalesce(b.name, ''), coalesce(s.name, ''), l.entry_date, l.pen_id::text, coalesce(p.name, ''),
		coalesce(l.block_id::text, ''), coalesce(bl.name, ''), coalesce(l.last_weight_g, 0), l.initial_weight_g, l.status, l.condition, l.is_quarantined,
		(SELECT sum(e.amount)::bigint FROM expenses e WHERE e.farm_id = l.farm_id AND e.livestock_id = l.id AND e.status = 'posted')
	FROM livestock l
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN suppliers s ON s.id = l.supplier_id
	LEFT JOIN pens p ON p.id = l.pen_id
	LEFT JOIN blocks bl ON bl.id = l.block_id`

func ateGudangScan(r interface{ Scan(...any) error }) (gudang.LivestockInfo, error) {
	var i gudang.LivestockInfo
	var status, cond string
	var quar bool
	if err := r.Scan(&i.ID, &i.Eartag, &i.Sex, &i.BreedName, &i.SupplierName, &i.EntryDate, &i.PenID, &i.PenName, &i.BlockID, &i.BlockName,
		&i.LastWeightG, &i.EntryWeightG, &status, &cond, &quar, &i.CostAmount); err != nil {
		return i, err
	}
	switch {
	case status != "active":
		i.Status = gudang.LivestockExited
	case quar:
		i.Status = gudang.LivestockQuarantine
	case cond == "sick":
		i.Status = gudang.LivestockSick
	default:
		i.Status = gudang.LivestockActive
	}
	return i, nil
}

func (a ateGudang) Candidates(ctx context.Context, farmID string, q gudang.CandidateQuery) ([]gudang.LivestockInfo, int, error) {
	where := `l.farm_id = $1 AND l.status = 'active' AND NOT ` + ateSOLock + ` AND NOT ` + ateSlaughter
	args := []any{farmID}
	add := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	if !q.IncludeSick {
		where += ` AND NOT l.is_quarantined AND l.condition <> 'sick'`
	}
	if strings.TrimSpace(q.Q) != "" {
		where += ` AND l.eartag ILIKE ` + add(ateLike(q.Q)) + ` ESCAPE '\'`
	}
	if ateValid(q.PenID) {
		where += ` AND l.pen_id = ` + add(q.PenID)
	} else if q.PenID != "" {
		return nil, 0, nil
	}
	if ex := ateIDs(q.ExcludeIDs); len(ex) > 0 {
		where += ` AND l.id <> ALL(` + add(ex) + `::uuid[])`
	}
	var total int
	if err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock l WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if q.Limit <= 0 {
		return nil, total, nil
	}
	sql := ateGudangSelect + ` WHERE ` + where + ` ORDER BY p.name, bl.name NULLS FIRST, l.eartag LIMIT ` + add(q.Limit)
	if q.Offset > 0 {
		sql += ` OFFSET ` + add(q.Offset)
	}
	rows, err := a.c.d.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []gudang.LivestockInfo
	for rows.Next() {
		i, err := ateGudangScan(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, i)
	}
	return out, total, rows.Err()
}

func (a ateGudang) Get(ctx context.Context, farmID string, ids []string) (map[string]gudang.LivestockInfo, error) {
	valid := ateIDs(ids)
	out := map[string]gudang.LivestockInfo{}
	if len(valid) == 0 {
		return out, nil
	}
	rows, err := a.c.d.Q(ctx).Query(ctx, ateGudangSelect+` WHERE l.farm_id = $1 AND l.id = ANY($2::uuid[])`, farmID, valid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		i, err := ateGudangScan(rows)
		if err != nil {
			return nil, err
		}
		out[i.ID] = i
	}
	return out, rows.Err()
}

func (a ateGudang) MarkSlaughtered(ctx context.Context, farmID string, in gudang.SlaughterExit) error {
	if !ateValid(in.LivestockID) {
		return apperr.NotFound()
	}
	st, err := a.c.service().LockLivestock(ctx, farmID, in.LivestockID)
	if err != nil {
		return err
	}
	q := a.c.d.Q(ctx)
	if in.BatchID != "" && ateValid(in.BatchID) {
		var n int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock_exits WHERE livestock_id = $1 AND category = 'slaughtered' AND source_type = 'slaughter' AND source_id = $2`,
			in.LivestockID, in.BatchID).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return nil // idempoten per (ternak, batch)
		}
	}
	if st[0].Status != ternak.StatusActive {
		return apperr.StateConflict("Ternak sudah keluar dari farm.")
	}
	if in.LiveWeightG > 0 && (st[0].LastWeightG == nil || *st[0].LastWeightG != in.LiveWeightG) {
		by := "Sistem (Pemotongan)"
		if ateValid(in.ActorID) {
			var n string
			if err := q.QueryRow(ctx, `SELECT coalesce(nullif(display_name, ''), name) FROM users WHERE id = $1`, in.ActorID).Scan(&n); err == nil && n != "" {
				by = n
			}
		}
		if err := a.c.insertWeighing(ctx, farmID, in.LivestockID, in.LiveWeightG, in.Date, by, ateSlaughterNote(in.BatchNumber)); err != nil {
			return err
		}
	}
	req := ternak.ExitRequest{FarmID: farmID, LivestockID: in.LivestockID, Category: ternak.ExitSlaughtered, Date: ateDay(in.Date),
		Source: ternak.ExitSource{Type: ternak.SourceSlaughter, ID: in.BatchID, Number: in.BatchNumber}, RecordedBy: in.ActorID}
	if in.LiveWeightG > 0 {
		w := in.LiveWeightG
		req.ExitWeightG = &w
	}
	_, err = a.c.service().RecordExit(ctx, req)
	return err
}

func ateSlaughterNote(batchNumber string) string { return "Bobot hidup pemotongan " + batchNumber }

func (a ateGudang) UpdateSlaughterWeight(ctx context.Context, farmID, livestockID, batchID string, liveWeightG int64) error {
	if !ateValid(livestockID) || !ateValid(batchID) {
		return apperr.NotFound()
	}
	if _, err := a.c.service().LockLivestock(ctx, farmID, livestockID); err != nil {
		return err
	}
	q := a.c.d.Q(ctx)
	tag, err := q.Exec(ctx, `UPDATE livestock_exits SET exit_weight_g = $4 WHERE farm_id = $1 AND livestock_id = $2 AND source_type = 'slaughter' AND source_id = $3`,
		farmID, livestockID, batchID, liveWeightG)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound()
	}
	// Koreksi pada catatan timbang otomatis milik batch (bila ada) agar bobot terakhir ternak ikut benar.
	var wid string
	var batchNumber string
	_ = q.QueryRow(ctx, `SELECT coalesce(source_number, '') FROM livestock_exits WHERE livestock_id = $1`, livestockID).Scan(&batchNumber)
	err = q.QueryRow(ctx, `SELECT id::text FROM weighings WHERE livestock_id = $1 AND notes = $2 AND correction_state <> 'superseded'`,
		livestockID, ateSlaughterNote(batchNumber)).Scan(&wid)
	if err == nil {
		if _, err := q.Exec(ctx, `UPDATE weighings SET weight_g = $2 WHERE id = $1`, wid, liveWeightG); err != nil {
			return err
		}
		return a.c.refreshWeights(ctx, livestockID)
	}
	if db.IsNoRows(err) {
		return nil
	}
	return err
}

// insertWeighing menulis penimbangan rutin otomatis (Timbang Jual / bobot pemotongan) lalu menghitung ulang bobot terakhir.
func (c *ateCore) insertWeighing(ctx context.Context, farmID, livestockID string, weightG int64, on time.Time, officer, notes string) error {
	q := c.d.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, notes, officer_name, is_unusual, correction_state, seq_at)
		VALUES ($1, $2, $3, $4, 'routine', $5, $6, $7, false, 'none', now())`,
		id.New(), farmID, livestockID, ateDay(on), weightG, notes, officer); err != nil {
		return err
	}
	return c.refreshWeights(ctx, livestockID)
}

// refreshWeights = bobot terakhir & tanggalnya dari catatan timbang berlaku (sama dengan logika modul Ternak).
func (c *ateCore) refreshWeights(ctx context.Context, livestockID string) error {
	_, err := c.d.Q(ctx).Exec(ctx, `UPDATE livestock l SET last_weight_g = w.weight_g, last_weighed_on = w.date, updated_at = now()
		FROM (SELECT weight_g, date FROM weighings WHERE livestock_id = $1 AND correction_state <> 'superseded'
			ORDER BY date DESC, seq_at DESC, created_at DESC LIMIT 1) w WHERE l.id = $1`, livestockID)
	return err
}

// =============================================================================================================
// penjualan.Livestock
// =============================================================================================================

type atePenjualan struct{ c *ateCore }

func ateNewPenjualan(d *db.DB) penjualan.Livestock { return atePenjualan{c: ateCoreOf(d)} }

const atePJSelect = `SELECT l.id::text, l.eartag, l.sex, coalesce(b.name, ''), coalesce(p.name, ''), coalesce(bl.code, ''),
		(l.status = 'active' AND NOT l.is_quarantined AND l.condition <> 'sick' AND NOT ` + ateSlaughter + `), l.last_weight_g, l.last_weighed_on
	FROM livestock l
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN pens p ON p.id = l.pen_id
	LEFT JOIN blocks bl ON bl.id = l.block_id`

func atePJScan(r interface{ Scan(...any) error }) (penjualan.LivestockInfo, error) {
	var i penjualan.LivestockInfo
	var sex string
	if err := r.Scan(&i.ID, &i.Eartag, &sex, &i.BreedName, &i.PenName, &i.BlockCode, &i.Sellable, &i.LastWeightG, &i.LastWeighedOn); err != nil {
		return i, err
	}
	// Kategori tampil. TODO(masterdata): "Jenis Hewan" (animal-types) belum ada; sementara dari jenis kelamin.
	if sex == "male" {
		i.CategoryName = "Jantan"
	} else {
		i.CategoryName = "Betina"
	}
	return i, nil
}

func atePriceUnit(basis string) string {
	switch basis {
	case "per_head":
		return "ekor"
	case "package":
		return "paket"
	}
	return "kg"
}

func (a atePenjualan) Get(ctx context.Context, farmID, livestockID, priceBasis string) (*penjualan.LivestockInfo, error) {
	if !ateValid(livestockID) {
		return nil, nil
	}
	i, err := atePJScan(a.c.d.Q(ctx).QueryRow(ctx, atePJSelect+` WHERE l.farm_id = $1 AND l.id = $2`, farmID, livestockID))
	if db.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if priceBasis == "" {
		priceBasis = "per_kg"
	}
	i.DefaultPriceOf = atePriceUnit(priceBasis)
	if a.c.prices != nil {
		if i.DefaultPrice, err = a.c.prices(ctx, a.c.d, farmID, livestockID, priceBasis); err != nil {
			return nil, err
		}
	}
	return &i, nil
}

func (a atePenjualan) ListAvailable(ctx context.Context, farmID string, f penjualan.LivestockFilter) ([]penjualan.LivestockInfo, int, error) {
	where := `l.farm_id = $1 AND l.status = 'active' AND NOT l.is_quarantined AND l.condition <> 'sick' AND NOT ` + ateSlaughter + ` AND NOT ` + ateSOLock
	args := []any{farmID}
	add := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	if strings.TrimSpace(f.Q) != "" {
		where += ` AND l.eartag ILIKE ` + add(ateLike(f.Q)) + ` ESCAPE '\'`
	}
	if f.PenID != "" {
		if !ateValid(f.PenID) {
			return nil, 0, nil
		}
		where += ` AND l.pen_id = ` + add(f.PenID)
	}
	if ex := ateIDs(f.ExcludeIDs); len(ex) > 0 {
		where += ` AND l.id <> ALL(` + add(ex) + `::uuid[])`
	}
	var total int
	if err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock l WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if f.Limit <= 0 {
		return nil, total, nil
	}
	sql := atePJSelect + ` WHERE ` + where + ` ORDER BY l.eartag LIMIT ` + add(f.Limit)
	if f.Offset > 0 {
		sql += ` OFFSET ` + add(f.Offset)
	}
	rows, err := a.c.d.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	var items []penjualan.LivestockInfo
	for rows.Next() {
		i, err := atePJScan(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		items = append(items, i)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	basis := f.PriceBasis
	if basis == "" {
		basis = "per_kg"
	}
	for k := range items {
		items[k].DefaultPriceOf = atePriceUnit(basis)
		if a.c.prices != nil {
			if items[k].DefaultPrice, err = a.c.prices(ctx, a.c.d, farmID, items[k].ID, basis); err != nil {
				return nil, 0, err
			}
		}
	}
	return items, total, nil
}

// maxWeightG membaca batas bobot dari Pengaturan Farm (operations.max_weight_g); bawaan ternak.DefaultConfig.
func (c *ateCore) maxWeightG(ctx context.Context, farmID string) (int64, error) {
	var v *int64
	err := c.d.Q(ctx).QueryRow(ctx, `SELECT (value #>> '{operations,max_weight_g}')::bigint FROM farm_settings WHERE farm_id = $1 AND key = 'general'`, farmID).Scan(&v)
	if err != nil && !db.IsNoRows(err) {
		return 0, err
	}
	if v == nil || *v <= 0 {
		return ternak.DefaultConfig.MaxWeightG, nil
	}
	return *v, nil
}

func (a atePenjualan) CheckWeight(ctx context.Context, farmID, livestockID string, weightG int64) error {
	max, err := a.c.maxWeightG(ctx, farmID)
	if err != nil {
		return err
	}
	if weightG > 0 && weightG <= max {
		return nil
	}
	var eartag string
	if ateValid(livestockID) {
		if err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT eartag FROM livestock WHERE farm_id = $1 AND id = $2`, farmID, livestockID).Scan(&eartag); err != nil && !db.IsNoRows(err) {
			return err
		}
	}
	return &penjualan.WeightRangeError{Message: fmt.Sprintf("Bobot %s kg untuk %s tidak wajar (batas: 0–%s kg). Periksa kembali input.", ateKg(weightG), eartag, ateKg(max))}
}

func ateSaleNote(ref string) string { return "Timbang Jual " + ref }

func (a atePenjualan) RecordSaleWeighing(ctx context.Context, farmID, livestockID string, weightG int64, on time.Time, ref string) error {
	if !ateValid(livestockID) {
		return apperr.NotFound()
	}
	st, err := a.c.service().LockLivestock(ctx, farmID, livestockID)
	if err != nil {
		return err
	}
	var n int
	if err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM weighings WHERE livestock_id = $1 AND notes = $2`, livestockID, ateSaleNote(ref)).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil // idempoten per (ternak, ref)
	}
	if st[0].Status != ternak.StatusActive {
		return apperr.StateConflict("Ternak sudah keluar dari farm.")
	}
	return a.c.insertWeighing(ctx, farmID, livestockID, weightG, on, "Penjualan", ateSaleNote(ref))
}

func ateSoldNote(ref string) string { return "Pengiriman " + ref }

func (a atePenjualan) MarkSold(ctx context.Context, farmID, livestockID string, on time.Time, ref string) error {
	if !ateValid(livestockID) {
		return apperr.NotFound()
	}
	st, err := a.c.service().LockLivestock(ctx, farmID, livestockID)
	if err != nil {
		return err
	}
	q := a.c.d.Q(ctx)
	var n int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock_exits WHERE livestock_id = $1 AND category = 'sold' AND notes = $2`, livestockID, ateSoldNote(ref)).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil // idempoten per (ternak, ref)
	}
	if st[0].Status != ternak.StatusActive {
		// Dipetakan penjualan menjadi 422 insufficient_stock ("Stok … tidak cukup untuk dikirim.") — pola sama dengan karkas terjual.
		return &penjualan.InsufficientStockError{Name: st[0].Eartag}
	}
	req := ternak.ExitRequest{FarmID: farmID, LivestockID: livestockID, Category: ternak.ExitSold, Date: ateDay(on), Notes: ateSoldNote(ref),
		Source: ternak.ExitSource{Type: ternak.SourceInvoice, Number: ref}}
	if st[0].LastWeightG != nil {
		w := *st[0].LastWeightG
		req.ExitWeightG = &w
	}
	// Invoice & customer dari butir invoice terbaru ternak ini (bila ada).
	var invID, invNo, custID, custName string
	err = q.QueryRow(ctx, `SELECT inv.id::text, inv.number, c.id::text, c.name
		FROM invoice_items ii JOIN invoices inv ON inv.id = ii.invoice_id JOIN customers c ON c.id = inv.customer_id
		WHERE inv.farm_id = $1 AND ii.livestock_id = $2 AND inv.status <> 'cancelled' ORDER BY inv.issued_at DESC LIMIT 1`, farmID, livestockID).
		Scan(&invID, &invNo, &custID, &custName)
	if err != nil && !db.IsNoRows(err) {
		return err
	}
	if err == nil {
		req.Source = ternak.ExitSource{Type: ternak.SourceInvoice, ID: invID, Number: invNo}
		req.CustomerID, req.CustomerName = custID, custName
	}
	_, err = a.c.service().RecordExit(ctx, req)
	return err
}

// =============================================================================================================
// kandang.Livestock
// =============================================================================================================

type ateKandang struct{ c *ateCore }

func ateNewKandang(d *db.DB) kandang.Livestock { return ateKandang{c: ateCoreOf(d)} }

const ateStatsSelect = `count(*), count(*) FILTER (WHERE sex = 'male'), count(*) FILTER (WHERE sex = 'female'),
		count(*) FILTER (WHERE condition = 'sick'), count(*) FILTER (WHERE is_quarantined), count(last_weight_g),
		count(*) FILTER (WHERE block_id IS NULL), coalesce(sum(last_weight_g), 0)::bigint, round(avg(last_weight_g))::bigint,
		max(last_weight_g), min(last_weight_g), max(last_weighed_on), max(updated_at)`

func ateScanStats(r interface{ Scan(...any) error }, key *string) (kandang.Stats, error) {
	var s kandang.Stats
	err := r.Scan(key, &s.Population, &s.Male, &s.Female, &s.Sick, &s.Quarantined, &s.Weighed, &s.Unassigned, &s.TotalWeightG,
		&s.AvgWeightG, &s.MaxWeightG, &s.MinWeightG, &s.LastWeighingDate, &s.UpdatedAt)
	return s, err
}

func (a ateKandang) PenStats(ctx context.Context, farmID string) (map[string]kandang.Stats, error) {
	rows, err := a.c.d.Q(ctx).Query(ctx, `SELECT pen_id::text, `+ateStatsSelect+` FROM livestock WHERE farm_id = $1 AND status = 'active' GROUP BY pen_id`, farmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]kandang.Stats{}
	for rows.Next() {
		var k string
		s, err := ateScanStats(rows, &k)
		if err != nil {
			return nil, err
		}
		out[k] = s
	}
	return out, rows.Err()
}

func (a ateKandang) BlockStats(ctx context.Context, farmID, penID string) (map[string]kandang.Stats, error) {
	if penID != "" && !ateValid(penID) {
		return map[string]kandang.Stats{}, nil
	}
	rows, err := a.c.d.Q(ctx).Query(ctx, `SELECT block_id::text, `+ateStatsSelect+` FROM livestock
		WHERE farm_id = $1 AND status = 'active' AND block_id IS NOT NULL AND ($2::text = '' OR pen_id::text = $2) GROUP BY block_id`, farmID, penID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]kandang.Stats{}
	for rows.Next() {
		var k string
		s, err := ateScanStats(rows, &k)
		if err != nil {
			return nil, err
		}
		s.Unassigned = 0 // hanya agregat kandang
		out[k] = s
	}
	return out, rows.Err()
}

func ateHealth(cond string) string {
	if cond == "sick" {
		return "sick"
	}
	return "healthy"
}

func (a ateKandang) BlockPreview(ctx context.Context, farmID, blockID string, limit int) ([]kandang.AnimalPreview, error) {
	if !ateValid(blockID) || limit <= 0 {
		return nil, nil
	}
	rows, err := a.c.d.Q(ctx).Query(ctx, `SELECT l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.condition, l.last_weight_g
		FROM livestock l LEFT JOIN breeds b ON b.id = l.breed_id
		WHERE l.farm_id = $1 AND l.block_id = $2 AND l.status = 'active' ORDER BY l.eartag LIMIT $3`, farmID, blockID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []kandang.AnimalPreview
	for rows.Next() {
		var p kandang.AnimalPreview
		var cond string
		if err := rows.Scan(&p.ID, &p.Eartag, &p.Sex, &p.Breed, &cond, &p.WeightG); err != nil {
			return nil, err
		}
		p.HealthStatus = ateHealth(cond)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (a ateKandang) ActiveCount(ctx context.Context, farmID, penID, blockID string) (int, error) {
	if !ateValid(penID) || (blockID != "" && !ateValid(blockID)) {
		return 0, nil
	}
	var n int
	err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND pen_id = $2 AND status = 'active' AND ($3::text = '' OR block_id::text = $3)`,
		farmID, penID, blockID).Scan(&n)
	return n, err
}

// Kolom terakhir (so_locked): ternak terikat SO aktif. Dipakai scanAnimal agar Active = false, sehingga service
// kandang menolak mutasi dengan galat biasa (bukan ditolak pemicu database dengan 500).
const ateAnimalSelect = `SELECT l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, ''), l.last_weight_g,
		l.condition, l.is_quarantined, q.start_date, ` + ateSOLock + `
	FROM livestock l
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN quarantines q ON q.id = l.active_quarantine_id AND q.status = 'active'`

func (c *ateCore) scanAnimal(r interface{ Scan(...any) error }) (kandang.Animal, error) {
	var an kandang.Animal
	var status, cond string
	var start *time.Time
	var soLocked bool
	if err := r.Scan(&an.ID, &an.Eartag, &an.Sex, &an.Breed, &status, &an.PenID, &an.BlockID, &an.WeightG, &cond, &an.Quarantined, &start, &soLocked); err != nil {
		return an, err
	}
	an.Active = status == "active" && !soLocked
	an.HealthStatus = ateHealth(cond)
	if an.Quarantined && start != nil {
		an.QuarantineDay = ateDayNum(c.today()) - ateDayNum(*start) + 1
	}
	return an, nil
}

func (a ateKandang) Locate(ctx context.Context, farmID string, ids []string, lock bool) ([]kandang.Animal, error) {
	valid := ateIDs(ids)
	if len(valid) == 0 {
		return nil, nil
	}
	// Urut id agar dua mutasi paralel mengunci dalam urutan sama (bebas deadlock).
	sql := ateAnimalSelect + ` WHERE l.farm_id = $1 AND l.id = ANY($2::uuid[]) ORDER BY l.id`
	if lock {
		sql += ` FOR UPDATE OF l`
	}
	rows, err := a.c.d.Q(ctx).Query(ctx, sql, farmID, valid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []kandang.Animal
	for rows.Next() {
		an, err := a.c.scanAnimal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, an)
	}
	return out, rows.Err()
}

func (a ateKandang) Candidates(ctx context.Context, farmID string, q kandang.CandidateQuery) (kandang.CandidatePage, error) {
	scope := `l.farm_id = $1 AND l.status = 'active'`
	args := []any{farmID}
	add := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	if q.PenID != "" {
		if !ateValid(q.PenID) {
			return kandang.CandidatePage{}, nil
		}
		scope += ` AND l.pen_id = ` + add(q.PenID)
	}
	if q.BlockID != "" {
		if !ateValid(q.BlockID) {
			return kandang.CandidatePage{}, nil
		}
		scope += ` AND l.block_id = ` + add(q.BlockID)
	}
	var page kandang.CandidatePage
	if err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE l.is_quarantined) FROM livestock l WHERE `+scope, args...).
		Scan(&page.SourcePopulation, &page.QuarantinedCount); err != nil {
		return page, err
	}
	match := scope
	if q.OnlyQuarantined {
		match += ` AND l.is_quarantined`
	}
	if strings.TrimSpace(q.Q) != "" {
		match += ` AND l.eartag ILIKE ` + add(ateLike(q.Q)) + ` ESCAPE '\'`
	}
	if ex := ateIDs(q.ExcludeIDs); len(ex) > 0 {
		match += ` AND l.id <> ALL(` + add(ex) + `::uuid[])`
	}
	if err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock l WHERE `+match, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	if q.Limit <= 0 {
		return page, nil
	}
	sql := ateAnimalSelect + ` WHERE ` + match
	if q.AfterEartag != "" {
		sql += ` AND l.eartag > ` + add(q.AfterEartag)
	}
	sql += ` ORDER BY l.eartag LIMIT ` + add(q.Limit)
	rows, err := a.c.d.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		an, err := a.c.scanAnimal(rows)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, an)
	}
	return page, rows.Err()
}

// Relocate memindahkan ternak (lokasi + riwayat lokasi + siklus karantina) dalam transaksi pemanggil.
// Ternak yang sudah keluar tidak boleh dimutasi (StateConflict). Quarantine "start" membuka episode (source=transfer;
// bila sudah ada episode aktif, lokasinya diperbarui), "end" menutup episode (cleared, tujuan other_pen, tertaut
// mutasi) dan hasilnya lama karantina dalam hari (selisih tanggal akhir − mulai, sama dengan halaman Karantina).
func (a ateKandang) Relocate(ctx context.Context, farmID string, in kandang.Relocation) (map[string]int, error) {
	days := map[string]int{}
	moves := append([]kandang.AnimalMove(nil), in.Moves...)
	sort.Slice(moves, func(i, j int) bool { return moves[i].LivestockID < moves[j].LivestockID })
	date := ateDay(in.Date)
	q := a.c.d.Q(ctx)
	for _, mv := range moves {
		if !ateValid(mv.LivestockID) || !ateValid(mv.ToPenID) || (mv.ToBlockID != "" && !ateValid(mv.ToBlockID)) {
			return nil, apperr.NotFound()
		}
		var status, fromPen, fromBlock string
		err := q.QueryRow(ctx, `SELECT status, pen_id::text, coalesce(block_id::text, '') FROM livestock WHERE farm_id = $1 AND id = $2 FOR UPDATE`,
			farmID, mv.LivestockID).Scan(&status, &fromPen, &fromBlock)
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		if err != nil {
			return nil, err
		}
		if status != "active" {
			return nil, apperr.StateConflict("Ternak sudah keluar dari farm.")
		}
		var toQuar bool
		if mv.ToBlockID != "" {
			if err := q.QueryRow(ctx, `SELECT is_quarantine FROM blocks WHERE farm_id = $1 AND id = $2`, farmID, mv.ToBlockID).Scan(&toQuar); err != nil {
				if db.IsNoRows(err) {
					return nil, apperr.NotFound()
				}
				return nil, err
			}
		}
		var epID string
		var epStart time.Time
		err = q.QueryRow(ctx, `SELECT id::text, start_date FROM quarantines WHERE livestock_id = $1 AND status = 'active' FOR UPDATE`, mv.LivestockID).Scan(&epID, &epStart)
		hasEp := err == nil
		if err != nil && !db.IsNoRows(err) {
			return nil, err
		}
		movType := "transfer_in"
		if mv.Quarantine == "end" && hasEp {
			movType = "transfer_out"
		}
		if _, err := q.Exec(ctx, `UPDATE livestock SET pen_id = $2, block_id = $3, located_since = $4, updated_at = now() WHERE id = $1`,
			mv.LivestockID, mv.ToPenID, ateNil(mv.ToBlockID), date); err != nil {
			return nil, err
		}
		if _, err := q.Exec(ctx, `INSERT INTO livestock_movements (id, farm_id, livestock_id, type, date, from_pen_id, from_block_id, to_pen_id, to_block_id, transfer_id, transfer_number)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			id.New(), farmID, mv.LivestockID, movType, date, fromPen, ateNil(fromBlock), mv.ToPenID, ateNil(mv.ToBlockID),
			ateNil(in.TransferID), ateNil(in.TransferNumber)); err != nil {
			return nil, err
		}
		switch {
		case mv.Quarantine == "start" && !hasEp:
			eid := id.New()
			if _, err := q.Exec(ctx, `INSERT INTO quarantines (id, farm_id, livestock_id, status, source, quarantine_pen_id, quarantine_block_id, origin_pen_id, origin_block_id, start_date, created_by)
				VALUES ($1, $2, $3, 'active', 'transfer', $4, $5, $6, $7, $8, $9)`,
				eid, farmID, mv.LivestockID, mv.ToPenID, ateNil(mv.ToBlockID), fromPen, ateNil(fromBlock), date, ateNil(in.ActorID)); err != nil {
				return nil, err
			}
			if _, err := q.Exec(ctx, `UPDATE livestock SET is_quarantined = true, active_quarantine_id = $2 WHERE id = $1`, mv.LivestockID, eid); err != nil {
				return nil, err
			}
		case mv.Quarantine == "end" && hasEp:
			end := date
			if ateDayNum(end) < ateDayNum(epStart) {
				end = ateDay(epStart)
			}
			if _, err := q.Exec(ctx, `UPDATE quarantines SET status = 'cleared', end_date = $2, destination = 'other_pen', end_transfer_id = $3, end_transfer_number = $4, updated_at = now() WHERE id = $1`,
				epID, end, ateNil(in.TransferID), ateNil(in.TransferNumber)); err != nil {
				return nil, err
			}
			if _, err := q.Exec(ctx, `UPDATE livestock SET is_quarantined = false, active_quarantine_id = NULL WHERE id = $1`, mv.LivestockID); err != nil {
				return nil, err
			}
			days[mv.LivestockID] = ateDayNum(end) - ateDayNum(epStart)
		case hasEp && toQuar:
			// Pindah antar blok karantina: episode tetap, lokasi karantinanya ikut.
			if _, err := q.Exec(ctx, `UPDATE quarantines SET quarantine_pen_id = $2, quarantine_block_id = $3, updated_at = now() WHERE id = $1`,
				epID, mv.ToPenID, ateNil(mv.ToBlockID)); err != nil {
				return nil, err
			}
		}
	}
	return days, nil
}

var _ = errors.New

// =============================================================================================================
// ternak.Commitments (kebalikan: Ternak bertanya ke Penjualan/Pemotongan)
// =============================================================================================================

// ateTernakPorts memasang Commitments nyata pada ternak.Ports bawaan (selebihnya tetap seperti dasarnya).
func ateTernakPorts(d *db.DB) ternak.Ports {
	p := ateTernakBase(d)
	if ateEnabled(d) {
		p.Commitments = ateNewCommitments(d)
	}
	return p
}

// ateActivities = ternak.Activities: dokumen Penjualan, Pemotongan, dan Mutasi yang sedang memakai satu ternak.
type ateActivities struct{ d *db.DB }

func (a ateActivities) Current(ctx context.Context, farmID, livestockID string) ([]ternak.Activity, error) {
	if !ateValid(livestockID) {
		return nil, nil
	}
	rows, err := a.d.Q(ctx).Query(ctx, `
		SELECT 1 AS ord, 'sales_order' AS kind, so.id::text, so.number, so.status, so.order_date AS date
		FROM sales_orders so
		WHERE so.farm_id = $1 AND so.status <> 'cancelled'
		  AND EXISTS (SELECT 1 FROM sales_order_items i WHERE i.sales_order_id = so.id AND i.farm_id = $1 AND i.livestock_id = $2 AND i.is_active)
		UNION ALL
		SELECT 2, 'shipment', sh.id::text, dn.number, sh.status, dn.date
		FROM delivery_notes dn JOIN shipments sh ON sh.delivery_note_id = dn.id
		WHERE dn.farm_id = $1 AND dn.status = 'issued' AND sh.status <> 'cancelled'
		  AND EXISTS (SELECT 1 FROM delivery_note_items di WHERE di.delivery_note_id = dn.id AND di.farm_id = $1 AND di.livestock_id = $2)
		UNION ALL
		SELECT 3, 'slaughter_batch', b.id::text, b.number, b.status, b.slaughter_date
		FROM slaughter_batch_items bi JOIN slaughter_batches b ON b.id = bi.batch_id
		WHERE bi.farm_id = $1 AND bi.livestock_id = $2 AND bi.active
		UNION ALL
		SELECT 4, 'transfer', t.id::text, t.number, t.status, t.date
		FROM transfer_items ti JOIN transfers t ON t.id = ti.transfer_id
		WHERE t.farm_id = $1 AND ti.livestock_id = $2 AND t.status = 'sent' AND ti.result = 'in_transit'
		ORDER BY ord, date DESC, number DESC`, farmID, livestockID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ternak.Activity
	for rows.Next() {
		var ord int
		var x ternak.Activity
		if err := rows.Scan(&ord, &x.Kind, &x.ID, &x.Number, &x.Status, &x.Date); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

type ateCommitments struct{ c *ateCore }

func ateNewCommitments(d *db.DB) ternak.Commitments { return ateCommitments{c: ateCoreOf(d)} }

// InUse = true bila ternak terikat Sales Order aktif atau batch potong aktif: tidak boleh dicatat keluar/mati manual.
func (a ateCommitments) InUse(ctx context.Context, farmID, livestockID string) (bool, error) {
	if !ateValid(livestockID) {
		return false, nil
	}
	var busy bool
	err := a.c.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sales_order_items i WHERE i.farm_id = $1 AND i.livestock_id = $2 AND i.is_active)
		OR EXISTS (SELECT 1 FROM slaughter_batch_items bi WHERE bi.farm_id = $1 AND bi.livestock_id = $2 AND bi.active)`, farmID, livestockID).Scan(&busy)
	return busy, err
}
