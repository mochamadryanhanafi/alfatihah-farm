package app

// Uji kontrak adaptor Ternak (adapters_ternak.go) pada skema produksi (testdb.NewIntegration: FK lintas domain utuh).
// Semua pengenal tingkat-paket berawalan "ate".

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/modules/penjualan"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

type ateEnv struct {
	t    *testing.T
	d    *db.DB
	h    *harness
	core *ateCore
	ctx  context.Context
}

var ateKeySeq atomic.Int64

func ateKey() map[string]string {
	return map[string]string{"Idempotency-Key": fmt.Sprintf("ate-%d-%d", time.Now().UnixNano(), ateKeySeq.Add(1))}
}

// newAteEnv merakit aplikasi penuh di atas basis data berskema produksi (FK utuh).
func newAteEnv(t *testing.T) *ateEnv {
	t.Helper()
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { penjualanPorts = nil })
	core := ateCoreOf(d)
	core.now = func() time.Time { return time.Date(2026, 11, 26, 12, 0, 0, 0, ateJakarta) }
	return &ateEnv{t: t, d: d, h: &harness{t: t, app: a}, core: core, ctx: context.Background()}
}

func (e *ateEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Pool().Exec(e.ctx, sql, args...); err != nil {
		e.t.Fatalf("exec: %v\n%s", err, sql)
	}
}

func (e *ateEnv) str(sql string, args ...any) string {
	e.t.Helper()
	var s *string
	if err := e.d.Pool().QueryRow(e.ctx, sql, args...).Scan(&s); err != nil {
		e.t.Fatalf("query: %v\n%s", err, sql)
	}
	if s == nil {
		return ""
	}
	return *s
}

func (e *ateEnv) n(sql string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.d.Pool().QueryRow(e.ctx, sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("query: %v\n%s", err, sql)
	}
	return n
}

// ls = id ternak seed menurut eartag.
func (e *ateEnv) ls(eartag string) string {
	e.t.Helper()
	return e.str(`SELECT id::text FROM livestock WHERE farm_id = $1 AND eartag = $2`, DevFarmID, eartag)
}

// tx menjalankan fn di satu transaksi (commit bila nil, rollback bila galat).
func (e *ateEnv) tx(fn func(ctx context.Context) error) error { return e.d.InTx(e.ctx, fn) }

func (e *ateEnv) mustTx(fn func(ctx context.Context) error) {
	e.t.Helper()
	if err := e.tx(fn); err != nil {
		e.t.Fatal(err)
	}
}

// lockInSO mengikat ternak ke Sales Order aktif (kunci ternak).
func (e *ateEnv) lockInSO(livestockID string) {
	e.t.Helper()
	cust, so := id.New(), id.New()
	e.exec(`INSERT INTO customers (id, farm_id, name) VALUES ($1, $2, 'Pelanggan Uji Kunci')`, cust, DevFarmID)
	e.exec(`INSERT INTO sales_orders (id, farm_id, number, status, customer_id, order_date, sale_type) VALUES ($1, $2, $3, 'draft', $4, CURRENT_DATE, 'live_animal')`,
		so, DevFarmID, "SO-UJI-"+so[len(so)-8:], cust)
	e.exec(`INSERT INTO sales_order_items (id, farm_id, sales_order_id, seq, item_type, title, livestock_id, qty, unit, price_unit, unit_price, price_source, subtotal_amount)
		VALUES ($1, $2, $3, 1, 'livestock', 'x', $4, 1, 'ekor', 'kg', 1000, 'item', 1000)`, id.New(), DevFarmID, so, livestockID)
}

// transferRow membuat dokumen mutasi minimal (untuk tautan riwayat lokasi) dan mengembalikan id + nomor.
func (e *ateEnv) transferRow() (string, string) {
	e.t.Helper()
	tid := id.New()
	num := "MUTASI-UJI-" + tid[len(tid)-6:]
	user := e.str(`SELECT id::text FROM users ORDER BY email LIMIT 1`)
	e.exec(`INSERT INTO transfers (id, farm_id, number, type, date, source_pen_id, dest_pen_id, livestock_count, reason, pic_id, created_by)
		VALUES ($1, $2, $3, 'animal', CURRENT_DATE, $4, $4, 1, 'other', $5, $5)`, tid, DevFarmID, num, devUUID(101), user)
	return tid, num
}

func ateIs(err error, code apperr.Code) bool {
	var ae *apperr.Error
	return errors.As(err, &ae) && ae.Code == code
}

// ---------------------------------------------------------------------------------------------------------
// pemasangan

func TestAteDipasangHanyaPadaSkemaProduksi(t *testing.T) {
	// testdb.New: FK dilepas → fake modul tetap dipakai (uji modul terisolasi tidak berubah).
	iso := testdb.New(t)
	if ateEnabled(iso) {
		t.Fatal("adaptor nyata tidak boleh aktif pada basis data tanpa FK lintas domain")
	}
	e := newAteEnv(t)
	if !ateEnabled(e.d) {
		t.Fatal("adaptor nyata harus aktif pada skema produksi")
	}
	if _, ok := GudangLivestockOf(e.d).(ateGudang); !ok {
		t.Fatalf("gudang harus memakai adaptor ternak: %T", GudangLivestockOf(e.d))
	}
	if _, ok := ateKeuanganDeps(e.d).Livestock.(ateKeuangan); !ok {
		t.Fatal("keuangan harus memakai adaptor ternak")
	}
	if p := atePenjualanPorts(); p.Livestock == nil {
		t.Fatal("penjualan harus memakai adaptor ternak")
	}
	if kandangLivestockAdapter(e.d) == nil {
		t.Fatal("kandang harus memakai adaptor ternak")
	}
}

// GudangLivestockOf membaca adaptor gudang yang terpasang pada aplikasi (uji).
func GudangLivestockOf(d *db.DB) gudang.Livestock {
	v, _ := gudangLivestock.Load(d)
	l, _ := v.(gudang.Livestock)
	return l
}

// ---------------------------------------------------------------------------------------------------------
// keuangan.Livestock

func TestAteKeuanganLivestock(t *testing.T) {
	e := newAteEnv(t)
	ad := ateNewKeuangan(e.d)
	yusuf, hasan := seedPartnerYusuf, seedPartnerHasan
	e.exec(`UPDATE livestock SET partner_id = $1 WHERE eartag = ANY($2)`, yusuf, []string{"DMB-0090", "DMB-0091", "DMB-0092"})
	e.exec(`UPDATE livestock SET partner_id = $1 WHERE eartag = 'DMB-0094'`, hasan)
	e.exec(`UPDATE livestock SET status = 'dead' WHERE eartag = 'DMB-0092'`)

	pos, err := ad.PartnerPositions(e.ctx, DevFarmID, []string{yusuf, hasan, "bukan-uuid", id.New()})
	if err != nil {
		t.Fatal(err)
	}
	y := pos[yusuf]
	if y.InStockCount != 2 || y.DeadCount != 1 || y.TotalWeightG != 26000+31000 || len(y.PenNames) != 1 || y.PenNames[0] != "Kandang 1" {
		t.Fatalf("posisi Yusuf: %+v", y)
	}
	h := pos[hasan]
	if h.InStockCount != 1 || h.DeadCount != 0 || h.TotalWeightG != 46000 || len(h.PenNames) != 1 || h.PenNames[0] != "Kandang 2" {
		t.Fatalf("posisi Hasan: %+v", h)
	}
	if len(pos) != 2 {
		t.Fatalf("mitra tanpa ternak tidak boleh muncul: %v", pos)
	}
	// farm lain = kosong.
	other, err := ad.PartnerPositions(e.ctx, id.New(), []string{yusuf})
	if err != nil || len(other) != 0 {
		t.Fatalf("farm lain: %v %v", other, err)
	}

	items, total, err := ad.ListActive(e.ctx, DevFarmID, yusuf, keuangan.LivestockQuery{Limit: 10})
	if err != nil || total != 2 || len(items) != 2 || items[0].Eartag != "DMB-0090" || items[1].Eartag != "DMB-0091" || items[0].PenName != "Kandang 1" {
		t.Fatalf("ListActive: %+v total=%d err=%v", items, total, err)
	}
	if items[0].LastWeightG == nil || *items[0].LastWeightG != 26000 || items[0].EntryDate.Format("2006-01-02") != "2026-09-03" {
		t.Fatalf("butir ternak: %+v", items[0])
	}
	items, total, _ = ad.ListActive(e.ctx, DevFarmID, yusuf, keuangan.LivestockQuery{Desc: true, Limit: 1})
	if total != 2 || len(items) != 1 || items[0].Eartag != "DMB-0091" {
		t.Fatalf("urut turun + limit: %+v total=%d", items, total)
	}
	items, _, _ = ad.ListActive(e.ctx, DevFarmID, yusuf, keuangan.LivestockQuery{Desc: true, After: "DMB-0091", Limit: 5})
	if len(items) != 1 || items[0].Eartag != "DMB-0090" {
		t.Fatalf("kursor turun: %+v", items)
	}
	items, total, _ = ad.ListActive(e.ctx, DevFarmID, yusuf, keuangan.LivestockQuery{After: "DMB-0090", Limit: 5})
	if total != 2 || len(items) != 1 || items[0].Eartag != "DMB-0091" {
		t.Fatalf("kursor naik: %+v", items)
	}
	if items, total, err := ad.ListActive(e.ctx, id.New(), yusuf, keuangan.LivestockQuery{Limit: 5}); err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("farm lain ListActive: %v %d %v", items, total, err)
	}

	// Kontrak aktif Yusuf (1 Sep–31 Des 2026) memuat tanggal masuk 3 Sep → 3 ternak (1 mati); kontrak Mar–Agu tidak.
	cs, err := ad.ContractStats(e.ctx, DevFarmID, []string{"01930000-0000-7000-8000-000000050351", "01930000-0000-7000-8000-000000050352",
		"01930000-0000-7000-8000-000000050353", "tidak-valid"})
	if err != nil {
		t.Fatal(err)
	}
	if c := cs["01930000-0000-7000-8000-000000050351"]; c.Total != 3 || c.Active != 2 || len(c.PenNames) != 1 || c.PenNames[0] != "Kandang 1" {
		t.Fatalf("kontrak Yusuf: %+v", c)
	}
	if c, ok := cs["01930000-0000-7000-8000-000000050352"]; ok && c.Total != 0 {
		t.Fatalf("kontrak lama tidak boleh memuat ternak: %+v", c)
	}
	if c := cs["01930000-0000-7000-8000-000000050353"]; c.Total != 1 || c.Active != 1 || c.PenNames[0] != "Kandang 2" {
		t.Fatalf("kontrak Hasan: %+v", c)
	}
	if cs2, _ := ad.ContractStats(e.ctx, id.New(), []string{"01930000-0000-7000-8000-000000050351"}); len(cs2) != 0 {
		t.Fatalf("farm lain ContractStats: %v", cs2)
	}
}

// ---------------------------------------------------------------------------------------------------------
// gudang.Livestock

func TestAteGudangLivestock(t *testing.T) {
	e := newAteEnv(t)
	ad := ateNewGudang(e.d)
	a90, a91, a99, a101 := e.ls("DMB-0090"), e.ls("DMB-0091"), e.ls("DMB-0099"), e.ls("DMB-0101")

	// Get: farm ini saja, id tak valid diabaikan, ternak keluar tetap ada (Status exited).
	e.exec(`UPDATE livestock SET status = 'slaughtered' WHERE id = $1`, a99)
	cat := e.str(`SELECT id::text FROM expense_categories WHERE farm_id = $1 ORDER BY id LIMIT 1`, DevFarmID)
	e.exec(`INSERT INTO expenses (id, farm_id, number, date, status, source, category_id, amount, livestock_id) VALUES ($1, $2, 'BIAYA-UJI-1', CURRENT_DATE, 'posted', 'manual', $3, 1500000, $4)`,
		id.New(), DevFarmID, cat, a90)
	m, err := ad.Get(e.ctx, DevFarmID, []string{a90, a99, a101, "x", id.New()})
	if err != nil || len(m) != 3 {
		t.Fatalf("Get: %v %v", m, err)
	}
	if g := m[a90]; g.Eartag != "DMB-0090" || g.Status != gudang.LivestockActive || g.PenName != "Kandang 1" || g.BlockName != "A1" || g.LastWeightG != 26000 ||
		g.EntryWeightG != 18000 || g.CostAmount == nil || *g.CostAmount != 1500000 || g.BreedName == "" || g.SupplierName == "" || g.Sex != "female" {
		t.Fatalf("DMB-0090: %+v", g)
	}
	if g := m[a99]; g.Status != gudang.LivestockExited || g.CostAmount != nil {
		t.Fatalf("ternak keluar harus tetap terbaca: %+v", g)
	}
	if g := m[a101]; g.Status != gudang.LivestockQuarantine {
		t.Fatalf("karantina: %+v", g)
	}
	if o, _ := ad.Get(e.ctx, id.New(), []string{a90}); len(o) != 0 {
		t.Fatal("farm lain tidak boleh terbaca")
	}

	// Candidates: aktif saja (sakit/karantina hanya bila IncludeSick), tanpa ExcludeIDs, urut kandang → blok → eartag.
	items, total, err := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{Limit: 50})
	if err != nil || total != 8 || len(items) != 8 { // 12 − 0099 (keluar) − 0101 (karantina) − 0096, 0097 (batch potong terjadwal seed)
		t.Fatalf("Candidates: total=%d n=%d err=%v", total, len(items), err)
	}
	if items[0].Eartag != "DMB-0090" || items[7].Eartag != "DMB-0100" {
		t.Fatalf("urutan: %s … %s", items[0].Eartag, items[7].Eartag)
	}
	if _, total, _ := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{IncludeSick: true}); total != 9 {
		t.Fatalf("IncludeSick total=%d", total)
	}
	if it, total, _ := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{Limit: 0}); it != nil || total != 8 {
		t.Fatal("Limit 0 = hanya total")
	}
	if _, total, _ := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{Q: "0091", Limit: 5}); total != 1 {
		t.Fatalf("pencarian eartag total=%d", total)
	}
	if _, total, _ := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{PenID: devUUID(101), Limit: 5}); total != 4 {
		t.Fatalf("kandang total=%d", total)
	}
	if _, total, _ := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{ExcludeIDs: []string{a90, a91}, Limit: 5}); total != 6 {
		t.Fatalf("ExcludeIDs total=%d", total)
	}
	it, total, _ := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{Limit: 3, Offset: 3})
	if total != 8 || len(it) != 3 || it[0].Eartag != "DMB-0093" {
		t.Fatalf("paging: %+v total=%d", it, total)
	}
	// Ternak terkunci Sales Order tidak jadi kandidat potong.
	e.lockInSO(a91)
	if _, total, _ := ad.Candidates(e.ctx, DevFarmID, gudang.CandidateQuery{Limit: 5}); total != 7 {
		t.Fatalf("terkunci SO harus dikeluarkan: %d", total)
	}
	if o, total, _ := ad.Candidates(e.ctx, id.New(), gudang.CandidateQuery{Limit: 5}); len(o) != 0 || total != 0 {
		t.Fatal("farm lain")
	}

	// MarkSlaughtered: keluar dipotong + catatan KELUAR + timbang bobot hidup + karantina ditutup; idempoten per (ternak,batch).
	batch := id.New()
	date := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	in := gudang.SlaughterExit{LivestockID: a101, BatchID: batch, BatchNumber: "POTONG-2026-11-0001", Date: date, LiveWeightG: 50000, ActorID: e.str(`SELECT id::text FROM users ORDER BY email LIMIT 1`)}
	e.mustTx(func(ctx context.Context) error { return ad.MarkSlaughtered(ctx, DevFarmID, in) })
	if s := e.str(`SELECT status FROM livestock WHERE id = $1`, a101); s != "slaughtered" {
		t.Fatalf("status = %s", s)
	}
	if e.str(`SELECT is_quarantined::text FROM livestock WHERE id = $1`, a101) != "false" || e.str(`SELECT status FROM quarantines WHERE livestock_id = $1`, a101) != "cleared" {
		t.Fatal("karantina harus ditutup")
	}
	var num, cat2, src, srcID, srcNo string
	var w int64
	if err := e.d.Pool().QueryRow(e.ctx, `SELECT number, category, source_type, coalesce(source_id::text, ''), coalesce(source_number, ''), exit_weight_g FROM livestock_exits WHERE livestock_id = $1`, a101).
		Scan(&num, &cat2, &src, &srcID, &srcNo, &w); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(num, "KELUAR-2026-11-") || cat2 != "slaughtered" || src != "slaughter" || srcID != batch || srcNo != "POTONG-2026-11-0001" || w != 50000 {
		t.Fatalf("catatan keluar: %s %s %s %s %d", num, cat2, src, srcNo, w)
	}
	if e.str(`SELECT last_weight_g::text FROM livestock WHERE id = $1`, a101) != "50000" || e.n(`SELECT count(*) FROM weighings WHERE livestock_id = $1`, a101) != 3 {
		t.Fatal("bobot hidup harus tercatat sebagai penimbangan terakhir")
	}
	e.mustTx(func(ctx context.Context) error { return ad.MarkSlaughtered(ctx, DevFarmID, in) }) // idempoten
	if e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = $1`, a101) != 1 || e.n(`SELECT count(*) FROM weighings WHERE livestock_id = $1`, a101) != 3 {
		t.Fatal("pemanggilan ulang tidak boleh menggandakan efek")
	}
	other := in
	other.BatchID = id.New()
	if err := e.tx(func(ctx context.Context) error { return ad.MarkSlaughtered(ctx, DevFarmID, other) }); !ateIs(err, apperr.CodeStateConflict) {
		t.Fatalf("batch lain atas ternak yang sudah keluar harus state_conflict: %v", err)
	}
	if err := e.tx(func(ctx context.Context) error {
		return ad.MarkSlaughtered(ctx, DevFarmID, gudang.SlaughterExit{LivestockID: id.New(), BatchID: batch, Date: date, LiveWeightG: 1})
	}); !ateIs(err, apperr.CodeNotFound) {
		t.Fatalf("ternak tak ada: %v", err)
	}
	if err := e.tx(func(ctx context.Context) error {
		return ad.MarkSlaughtered(ctx, id.New(), gudang.SlaughterExit{LivestockID: a90, BatchID: batch, Date: date, LiveWeightG: 1})
	}); !ateIs(err, apperr.CodeNotFound) {
		t.Fatalf("farm lain harus not_found: %v", err)
	}

	// Rollback: galat setelah MarkSlaughtered membatalkan seluruh efeknya.
	rb := errors.New("batal")
	if err := e.tx(func(ctx context.Context) error {
		if err := ad.MarkSlaughtered(ctx, DevFarmID, gudang.SlaughterExit{LivestockID: a90, BatchID: id.New(), BatchNumber: "POTONG-2026-11-0002", Date: date, LiveWeightG: 30000}); err != nil {
			return err
		}
		return rb
	}); !errors.Is(err, rb) {
		t.Fatal(err)
	}
	if e.str(`SELECT status FROM livestock WHERE id = $1`, a90) != "active" || e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = $1`, a90) != 0 {
		t.Fatal("rollback harus mengembalikan ternak ke aktif")
	}

	// UpdateSlaughterWeight: koreksi bobot catatan keluar + bobot terakhir.
	e.mustTx(func(ctx context.Context) error { return ad.UpdateSlaughterWeight(ctx, DevFarmID, a101, batch, 52000) })
	if e.str(`SELECT exit_weight_g::text FROM livestock_exits WHERE livestock_id = $1`, a101) != "52000" || e.str(`SELECT last_weight_g::text FROM livestock WHERE id = $1`, a101) != "52000" {
		t.Fatal("bobot harus dikoreksi")
	}
	if err := e.tx(func(ctx context.Context) error { return ad.UpdateSlaughterWeight(ctx, DevFarmID, a101, id.New(), 1) }); !ateIs(err, apperr.CodeNotFound) {
		t.Fatalf("batch asing: %v", err)
	}
}

// ---------------------------------------------------------------------------------------------------------
// penjualan.Livestock

func TestAtePenjualanLivestock(t *testing.T) {
	e := newAteEnv(t)
	ad := ateNewPenjualan(e.d)
	a90, a91, a92, a101 := e.ls("DMB-0090"), e.ls("DMB-0091"), e.ls("DMB-0092"), e.ls("DMB-0101")

	g, err := ad.Get(e.ctx, DevFarmID, a90, "per_kg")
	if err != nil || g == nil {
		t.Fatalf("Get: %v %v", g, err)
	}
	if !g.Sellable || g.Eartag != "DMB-0090" || g.PenName != "Kandang 1" || g.BlockCode != "K1-A1" || g.LastWeightG == nil || *g.LastWeightG != 26000 ||
		g.LastWeighedOn == nil || g.LastWeighedOn.Format("2006-01-02") != "2026-11-10" || g.DefaultPriceOf != "kg" || g.DefaultPrice != nil || g.BreedName == "" {
		t.Fatalf("detail: %+v", g)
	}
	for basis, unit := range map[string]string{"per_head": "ekor", "package": "paket", "": "kg"} {
		if x, _ := ad.Get(e.ctx, DevFarmID, a90, basis); x.DefaultPriceOf != unit {
			t.Fatalf("basis %q → %q", basis, x.DefaultPriceOf)
		}
	}
	// Harga bawaan dari sumber harga (master Jenis Hewan & Harga, belum ada tabelnya → titik sambung).
	e.core.prices = func(_ context.Context, _ *db.DB, _, _, basis string) (*int64, error) {
		p := int64(50000)
		if basis == "per_head" {
			p = 1500000
		}
		return &p, nil
	}
	if x, _ := ad.Get(e.ctx, DevFarmID, a90, "per_head"); x.DefaultPrice == nil || *x.DefaultPrice != 1500000 {
		t.Fatalf("harga bawaan per ekor: %+v", x)
	}
	e.core.prices = atePriceSource

	if x, _ := ad.Get(e.ctx, DevFarmID, a101, "per_kg"); x == nil || x.Sellable {
		t.Fatalf("ternak karantina tidak boleh dijual: %+v", x)
	}
	for _, bad := range []string{id.New(), "bukan-uuid", ""} {
		if x, err := ad.Get(e.ctx, DevFarmID, bad, "per_kg"); x != nil || err != nil {
			t.Fatalf("%q → %v %v", bad, x, err)
		}
	}
	if x, _ := ad.Get(e.ctx, id.New(), a90, "per_kg"); x != nil {
		t.Fatal("farm lain")
	}
	// Terkunci SO: tetap Sellable di Get (penjualan memeriksa kuncinya sendiri), tetapi hilang dari ListAvailable.
	e.lockInSO(a91)
	if x, _ := ad.Get(e.ctx, DevFarmID, a91, "per_kg"); !x.Sellable {
		t.Fatal("Get tidak boleh menganggap kunci SO sendiri sebagai tak-bisa-dijual")
	}
	items, total, err := ad.ListAvailable(e.ctx, DevFarmID, penjualan.LivestockFilter{Limit: 50})
	if err != nil || total != 8 || len(items) != 8 { // 12 − karantina − 2 terjadwal potong (seed) − terkunci SO
		t.Fatalf("ListAvailable: total=%d n=%d err=%v", total, len(items), err)
	}
	for _, it := range items {
		if it.ID == a91 || it.ID == a101 || !it.Sellable || it.DefaultPriceOf != "kg" {
			t.Fatalf("butir tak semestinya: %+v", it)
		}
	}
	if _, total, _ := ad.ListAvailable(e.ctx, DevFarmID, penjualan.LivestockFilter{ExcludeIDs: []string{a90}, PriceBasis: "per_head", Limit: 1}); total != 7 {
		t.Fatalf("ExcludeIDs: %d", total)
	}
	if it, _, _ := ad.ListAvailable(e.ctx, DevFarmID, penjualan.LivestockFilter{PriceBasis: "per_head", Limit: 1}); it[0].DefaultPriceOf != "ekor" {
		t.Fatal("basis per ekor")
	}
	if _, total, _ := ad.ListAvailable(e.ctx, DevFarmID, penjualan.LivestockFilter{Q: "dmb-009", PenID: devUUID(101), Limit: 50}); total != 3 { // 0090,0092,0093 (0091 terkunci)
		t.Fatalf("saringan q+kandang: %d", total)
	}
	if it, total, _ := ad.ListAvailable(e.ctx, DevFarmID, penjualan.LivestockFilter{Limit: 2, Offset: 2}); total != 8 || len(it) != 2 || it[0].Eartag != "DMB-0093" {
		t.Fatalf("paging: %+v", it)
	}
	// Ternak terjadwal potong tidak dijual.
	user := e.str(`SELECT id::text FROM users ORDER BY email LIMIT 1`)
	bid := id.New()
	e.exec(`INSERT INTO slaughter_batches (id, farm_id, number, status, slaughter_date, reason, created_by) VALUES ($1, $2, 'POTONG-UJI-1', 'scheduled', CURRENT_DATE, 'sale', $3)`, bid, DevFarmID, user)
	e.exec(`INSERT INTO slaughter_batch_items (id, farm_id, batch_id, livestock_id, eartag) VALUES ($1, $2, $3, $4, 'DMB-0092')`, id.New(), DevFarmID, bid, a92)
	if x, _ := ad.Get(e.ctx, DevFarmID, a92, "per_kg"); x.Sellable {
		t.Fatal("ternak dalam batch potong aktif tidak boleh dijual")
	}
	if _, total, _ := ad.ListAvailable(e.ctx, DevFarmID, penjualan.LivestockFilter{Limit: 50}); total != 7 {
		t.Fatalf("batch potong aktif harus dikeluarkan: %d", total)
	}

	// CheckWeight: batas dari Pengaturan Farm (bawaan 250 kg).
	if err := ad.CheckWeight(e.ctx, DevFarmID, a90, 40000); err != nil {
		t.Fatal(err)
	}
	var we *penjualan.WeightRangeError
	if err := ad.CheckWeight(e.ctx, DevFarmID, a90, 300000); !errors.As(err, &we) || we.Message != "Bobot 300 kg untuk DMB-0090 tidak wajar (batas: 0–250 kg). Periksa kembali input." {
		t.Fatalf("di atas batas: %v", err)
	}
	e.exec(`INSERT INTO farm_settings (farm_id, key, value) VALUES ($1, 'general', '{"operations":{"max_weight_g":100000}}') ON CONFLICT (farm_id, key) DO UPDATE SET value = EXCLUDED.value`, DevFarmID)
	if err := ad.CheckWeight(e.ctx, DevFarmID, a90, 120000); !errors.As(err, &we) || !strings.Contains(we.Message, "batas: 0–100 kg") {
		t.Fatalf("batas pengaturan farm: %v", err)
	}
	if err := ad.CheckWeight(e.ctx, DevFarmID, a90, 99999); err != nil {
		t.Fatal(err)
	}

	// RecordSaleWeighing: riwayat lama tidak ditimpa, bobot terakhir = bobot jual, idempoten per (ternak, ref).
	on := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	e.mustTx(func(ctx context.Context) error {
		return ad.RecordSaleWeighing(ctx, DevFarmID, a90, 40000, on, "SO-2026-11-0001")
	})
	e.mustTx(func(ctx context.Context) error {
		return ad.RecordSaleWeighing(ctx, DevFarmID, a90, 40000, on, "SO-2026-11-0001")
	})
	if n := e.n(`SELECT count(*) FROM weighings WHERE livestock_id = $1`, a90); n != 3 {
		t.Fatalf("penimbangan = %d (harus 3: awal, rutin, jual)", n)
	}
	if e.str(`SELECT last_weight_g::text FROM livestock WHERE id = $1`, a90) != "40000" || e.str(`SELECT last_weighed_on::text FROM livestock WHERE id = $1`, a90) != "2026-11-25" ||
		e.n(`SELECT count(*) FROM weighings WHERE livestock_id = $1 AND weight_g = 26000`, a90) != 1 {
		t.Fatal("bobot terakhir / riwayat lama")
	}
	e.mustTx(func(ctx context.Context) error {
		return ad.RecordSaleWeighing(ctx, DevFarmID, a90, 41000, on, "SO-2026-11-0002")
	})
	if e.n(`SELECT count(*) FROM weighings WHERE livestock_id = $1`, a90) != 4 {
		t.Fatal("ref berbeda = penimbangan baru")
	}

	// MarkSold: sold_alive + catatan KELUAR; idempoten per (ternak, ref); ref lain atas ternak yang sudah keluar = konflik.
	ref := "KIRIM-2026-11-0001"
	e.mustTx(func(ctx context.Context) error { return ad.MarkSold(ctx, DevFarmID, a90, on, ref) })
	e.mustTx(func(ctx context.Context) error { return ad.MarkSold(ctx, DevFarmID, a90, on, ref) })
	if e.str(`SELECT status FROM livestock WHERE id = $1`, a90) != "sold_alive" || e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = $1 AND category = 'sold' AND number LIKE 'KELUAR-2026-11-%'`, a90) != 1 {
		t.Fatal("harus sold_alive dengan satu catatan KELUAR")
	}
	if e.str(`SELECT exit_weight_g::text FROM livestock_exits WHERE livestock_id = $1`, a90) != "41000" {
		t.Fatal("bobot keluar = bobot terakhir")
	}
	var ise *penjualan.InsufficientStockError
	if err := e.tx(func(ctx context.Context) error { return ad.MarkSold(ctx, DevFarmID, a90, on, "KIRIM-2026-11-0099") }); !errors.As(err, &ise) || ise.Name != "DMB-0090" {
		t.Fatalf("ternak sudah keluar: %v", err)
	}
	if err := e.tx(func(ctx context.Context) error { return ad.RecordSaleWeighing(ctx, DevFarmID, a90, 1000, on, "SO-X") }); !ateIs(err, apperr.CodeStateConflict) {
		t.Fatalf("timbang ternak keluar: %v", err)
	}
	if err := e.tx(func(ctx context.Context) error { return ad.MarkSold(ctx, id.New(), a91, on, ref) }); !ateIs(err, apperr.CodeNotFound) {
		t.Fatalf("farm lain: %v", err)
	}
	// Ternak keluar tidak lagi tersedia/terjual.
	if x, _ := ad.Get(e.ctx, DevFarmID, a90, "per_kg"); x == nil || x.Sellable {
		t.Fatalf("ternak keluar: %+v", x)
	}
	// Rollback.
	rb := errors.New("batal")
	if err := e.tx(func(ctx context.Context) error {
		if err := ad.MarkSold(ctx, DevFarmID, a91, on, "KIRIM-RB"); err != nil {
			return err
		}
		return rb
	}); !errors.Is(err, rb) || e.str(`SELECT status FROM livestock WHERE id = $1`, a91) != "active" {
		t.Fatalf("rollback: %v", err)
	}

	// Konkurensi: dua pengiriman paralel menandai ternak yang sama (ref sama) → satu catatan KELUAR, keduanya sukses.
	var wg sync.WaitGroup
	errs := make([]error, 4)
	target := e.ls("DMB-0093")
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = e.tx(func(ctx context.Context) error { return ad.MarkSold(ctx, DevFarmID, target, on, "KIRIM-PARALEL") })
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("goroutine %d: %v", i, err)
		}
	}
	if e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = $1`, target) != 1 {
		t.Fatal("konkurensi: tepat satu catatan keluar")
	}
}

// ---------------------------------------------------------------------------------------------------------
// kandang.Livestock

func TestAteKandangLivestock(t *testing.T) {
	e := newAteEnv(t)
	ad := ateNewKandang(e.d)
	a90, a91, a99, a101 := e.ls("DMB-0090"), e.ls("DMB-0091"), e.ls("DMB-0099"), e.ls("DMB-0101")

	ps, err := ad.PenStats(e.ctx, DevFarmID)
	if err != nil || len(ps) != 3 {
		t.Fatalf("PenStats: %v %v", ps, err)
	}
	k1 := ps[devUUID(101)]
	if k1.Population != 4 || k1.Male != 2 || k1.Female != 2 || k1.Sick != 0 || k1.Quarantined != 0 || k1.Weighed != 4 || k1.Unassigned != 0 ||
		k1.TotalWeightG != 134000 || k1.AvgWeightG == nil || *k1.AvgWeightG != 33500 || *k1.MaxWeightG != 41000 || *k1.MinWeightG != 26000 ||
		k1.LastWeighingDate == nil || k1.LastWeighingDate.Format("2006-01-02") != "2026-11-10" || k1.UpdatedAt == nil {
		t.Fatalf("K1: %+v", k1)
	}
	if k3 := ps[devUUID(103)]; k3.Population != 4 || k3.Sick != 1 || k3.Quarantined != 1 {
		t.Fatalf("K3: %+v", k3)
	}
	// Ternak di kandang tanpa blok → Unassigned; ternak keluar tidak dihitung.
	e.exec(`UPDATE livestock SET block_id = NULL WHERE id = $1`, a90)
	e.exec(`UPDATE livestock SET status = 'dead' WHERE id = $1`, a99)
	ps, _ = ad.PenStats(e.ctx, DevFarmID)
	if ps[devUUID(101)].Unassigned != 1 || ps[devUUID(103)].Population != 3 {
		t.Fatalf("Unassigned/keluar: %+v %+v", ps[devUUID(101)], ps[devUUID(103)])
	}
	if o, _ := ad.PenStats(e.ctx, id.New()); len(o) != 0 {
		t.Fatal("farm lain")
	}
	bs, err := ad.BlockStats(e.ctx, DevFarmID, devUUID(101))
	if err != nil || len(bs) != 3 || bs[devUUID(202)].Population != 1 || bs[devUUID(202)].Unassigned != 0 || bs[devUUID(201)].Population != 0 {
		t.Fatalf("BlockStats K1: %v %v", bs, err)
	}
	if all, _ := ad.BlockStats(e.ctx, DevFarmID, ""); len(all) != 10 { // 12 − (0090 tanpa blok) − (0099 keluar)
		t.Fatalf("BlockStats semua: %d", len(all))
	}
	if o, _ := ad.BlockStats(e.ctx, DevFarmID, "bukan-uuid"); len(o) != 0 {
		t.Fatal("id tak valid")
	}
	pv, err := ad.BlockPreview(e.ctx, DevFarmID, devUUID(202), 5)
	if err != nil || len(pv) != 1 || pv[0].Eartag != "DMB-0091" || pv[0].Sex != "male" || pv[0].WeightG == nil || *pv[0].WeightG != 31000 || pv[0].HealthStatus != "healthy" || pv[0].Breed == "" {
		t.Fatalf("BlockPreview: %+v %v", pv, err)
	}
	if pv, _ := ad.BlockPreview(e.ctx, DevFarmID, devUUID(202), 0); len(pv) != 0 {
		t.Fatal("limit 0")
	}
	if n, _ := ad.ActiveCount(e.ctx, DevFarmID, devUUID(101), ""); n != 4 {
		t.Fatalf("ActiveCount kandang: %d", n)
	}
	if n, _ := ad.ActiveCount(e.ctx, DevFarmID, devUUID(101), devUUID(202)); n != 1 {
		t.Fatalf("ActiveCount blok: %d", n)
	}
	if n, _ := ad.ActiveCount(e.ctx, DevFarmID, devUUID(103), ""); n != 3 {
		t.Fatalf("ActiveCount tanpa yang keluar: %d", n)
	}

	// Locate: yang tidak ada diabaikan; ternak keluar tetap dikembalikan (Active=false); hari karantina ke-N.
	an, err := ad.Locate(e.ctx, DevFarmID, []string{a90, a99, a101, "x", id.New()}, false)
	if err != nil || len(an) != 3 {
		t.Fatalf("Locate: %v %v", an, err)
	}
	byTag := map[string]kandang.Animal{}
	for _, a := range an {
		byTag[a.Eartag] = a
	}
	if a := byTag["DMB-0099"]; a.Active {
		t.Fatalf("ternak keluar harus Active=false: %+v", a)
	}
	if a := byTag["DMB-0101"]; !a.Active || !a.Quarantined || a.QuarantineDay != 18 || a.HealthStatus != "sick" { // mulai 9 Nov → hari ke-18 pada 26 Nov
		t.Fatalf("DMB-0101: %+v", a)
	}
	if a := byTag["DMB-0090"]; a.PenID != devUUID(101) || a.BlockID != "" || a.WeightG == nil || *a.WeightG != 26000 || a.Sex != "female" || a.Quarantined {
		t.Fatalf("DMB-0090: %+v", a)
	}
	if o, _ := ad.Locate(e.ctx, id.New(), []string{a90}, true); len(o) != 0 {
		t.Fatal("farm lain")
	}

	// Locate(lock=true) = FOR UPDATE: transaksi kedua menunggu sampai yang pertama selesai.
	holding, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- e.tx(func(ctx context.Context) error {
			if _, err := ad.Locate(ctx, DevFarmID, []string{a91}, true); err != nil {
				return err
			}
			close(holding)
			<-release
			return nil
		})
	}()
	<-holding
	second := make(chan time.Time, 1)
	go func() {
		_ = e.tx(func(ctx context.Context) error {
			_, err := ad.Locate(ctx, DevFarmID, []string{a91}, true)
			second <- time.Now()
			return err
		})
	}()
	select {
	case <-second:
		t.Fatal("Locate(lock) kedua tidak boleh lolos selama kunci ditahan")
	case <-time.After(400 * time.Millisecond):
	}
	released := time.Now()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if at := <-second; at.Before(released) {
		t.Fatal("Locate kedua harus selesai setelah kunci dilepas")
	}

	// Candidates.
	pg, err := ad.Candidates(e.ctx, DevFarmID, kandang.CandidateQuery{PenID: devUUID(101), Limit: 2})
	if err != nil || pg.SourcePopulation != 4 || pg.QuarantinedCount != 0 || pg.Total != 4 || len(pg.Items) != 2 || pg.Items[0].Eartag != "DMB-0090" {
		t.Fatalf("Candidates: %+v %v", pg, err)
	}
	pg, _ = ad.Candidates(e.ctx, DevFarmID, kandang.CandidateQuery{PenID: devUUID(101), Limit: 5, AfterEartag: "DMB-0091"})
	if len(pg.Items) != 2 || pg.Items[0].Eartag != "DMB-0092" || pg.Total != 4 {
		t.Fatalf("kursor: %+v", pg)
	}
	pg, _ = ad.Candidates(e.ctx, DevFarmID, kandang.CandidateQuery{PenID: devUUID(103), OnlyQuarantined: true, Limit: 5})
	if pg.Total != 1 || pg.SourcePopulation != 3 || pg.QuarantinedCount != 1 || pg.Items[0].Eartag != "DMB-0101" || pg.Items[0].QuarantineDay != 18 {
		t.Fatalf("hanya karantina: %+v", pg)
	}
	pg, _ = ad.Candidates(e.ctx, DevFarmID, kandang.CandidateQuery{PenID: devUUID(101), BlockID: devUUID(202), Q: "0091", ExcludeIDs: []string{a90}, Limit: 5})
	if pg.Total != 1 || pg.SourcePopulation != 1 || len(pg.Items) != 1 {
		t.Fatalf("blok+q: %+v", pg)
	}
	pg, _ = ad.Candidates(e.ctx, DevFarmID, kandang.CandidateQuery{ExcludeIDs: []string{a91}, Limit: 50})
	if pg.SourcePopulation != 11 || pg.Total != 10 { // seluruh farm: 12 − keluar; ExcludeIDs tak memengaruhi SourcePopulation
		t.Fatalf("seluruh farm: %+v", pg)
	}
	if pg, _ := ad.Candidates(e.ctx, DevFarmID, kandang.CandidateQuery{PenID: "x", Limit: 5}); pg.Total != 0 {
		t.Fatal("id tak valid")
	}
}

func TestAteKandangRelocate(t *testing.T) {
	e := newAteEnv(t)
	ad := ateNewKandang(e.d)
	a90, a91, a92, a99 := e.ls("DMB-0090"), e.ls("DMB-0091"), e.ls("DMB-0092"), e.ls("DMB-0099")
	date := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	qblock := devUUID(9901)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, is_quarantine, capacity) VALUES ($1, $2, $3, 'KRN', 'K1-KRN', true, 5)`, qblock, DevFarmID, devUUID(101))
	tid, tnum := e.transferRow()

	// Mutasi biasa A1 → A2: lokasi, riwayat (tautan mutasi), populasi blok.
	e.mustTx(func(ctx context.Context) error {
		days, err := ad.Relocate(ctx, DevFarmID, kandang.Relocation{TransferID: tid, TransferNumber: tnum, Date: date, Moves: []kandang.AnimalMove{
			{LivestockID: a90, ToPenID: devUUID(101), ToBlockID: devUUID(202)}}})
		if len(days) != 0 {
			t.Fatalf("tanpa karantina tidak ada hari: %v", days)
		}
		return err
	})
	if e.str(`SELECT block_id::text FROM livestock WHERE id = $1`, a90) != devUUID(202) || e.str(`SELECT located_since::text FROM livestock WHERE id = $1`, a90) != "2026-11-20" {
		t.Fatal("lokasi ternak")
	}
	var typ, from, to, mnum string
	if err := e.d.Pool().QueryRow(e.ctx, `SELECT type, from_block_id::text, to_block_id::text, transfer_number FROM livestock_movements WHERE livestock_id = $1 ORDER BY created_at DESC LIMIT 1`, a90).
		Scan(&typ, &from, &to, &mnum); err != nil {
		t.Fatal(err)
	}
	if typ != "transfer_in" || from != devUUID(201) || to != devUUID(202) || mnum != tnum {
		t.Fatalf("riwayat: %s %s→%s %s", typ, from, to, mnum)
	}
	if bs, _ := ad.BlockStats(e.ctx, DevFarmID, devUUID(101)); bs[devUUID(202)].Population != 2 || bs[devUUID(201)].Population != 0 {
		t.Fatalf("populasi blok: %+v", bs)
	}

	// Masuk karantina → episode terbuka (source=transfer), ternak bertanda karantina; ulang "start" tidak menggandakan.
	start := kandang.Relocation{TransferID: tid, TransferNumber: tnum, Date: date, ActorID: e.str(`SELECT id::text FROM users ORDER BY email LIMIT 1`), Moves: []kandang.AnimalMove{
		{LivestockID: a91, FromPenID: devUUID(101), FromBlockID: devUUID(202), ToPenID: devUUID(101), ToBlockID: qblock, Quarantine: "start", QuarantineReason: "sick"}}}
	e.mustTx(func(ctx context.Context) error { _, err := ad.Relocate(ctx, DevFarmID, start); return err })
	e.mustTx(func(ctx context.Context) error { _, err := ad.Relocate(ctx, DevFarmID, start); return err })
	if e.n(`SELECT count(*) FROM quarantines WHERE livestock_id = $1 AND status = 'active' AND source = 'transfer' AND quarantine_block_id = $2 AND origin_block_id = $3 AND start_date = '2026-11-20'`,
		a91, qblock, devUUID(202)) != 1 || e.n(`SELECT count(*) FROM quarantines WHERE livestock_id = $1`, a91) != 1 {
		t.Fatal("episode karantina")
	}
	if e.str(`SELECT is_quarantined::text FROM livestock WHERE id = $1`, a91) != "true" || e.str(`SELECT active_quarantine_id::text FROM livestock WHERE id = $1`, a91) == "" {
		t.Fatal("penanda karantina ternak")
	}
	if an, _ := ad.Locate(e.ctx, DevFarmID, []string{a91}, false); !an[0].Quarantined || an[0].QuarantineDay != 7 || an[0].BlockID != qblock { // 20 → 26 Nov = hari ke-7
		t.Fatalf("Locate setelah karantina: %+v", an)
	}
	if st, _ := ad.BlockStats(e.ctx, DevFarmID, devUUID(101)); st[qblock].Quarantined != 1 || st[qblock].Population != 1 {
		t.Fatalf("blok karantina: %+v", st[qblock])
	}

	// Keluar karantina → episode ditutup, lama karantina dihitung, riwayat transfer_out.
	end := kandang.Relocation{TransferID: tid, TransferNumber: tnum, Date: date.AddDate(0, 0, 5), Moves: []kandang.AnimalMove{
		{LivestockID: a91, ToPenID: devUUID(101), ToBlockID: devUUID(203), Quarantine: "end"}}}
	var days map[string]int
	e.mustTx(func(ctx context.Context) (err error) { days, err = ad.Relocate(ctx, DevFarmID, end); return })
	if days[a91] != 5 {
		t.Fatalf("lama karantina: %v", days)
	}
	if e.str(`SELECT status FROM quarantines WHERE livestock_id = $1`, a91) != "cleared" || e.str(`SELECT end_date::text FROM quarantines WHERE livestock_id = $1`, a91) != "2026-11-25" ||
		e.str(`SELECT end_transfer_number FROM quarantines WHERE livestock_id = $1`, a91) != tnum || e.str(`SELECT destination FROM quarantines WHERE livestock_id = $1`, a91) != "other_pen" {
		t.Fatal("episode harus ditutup")
	}
	if e.str(`SELECT is_quarantined::text FROM livestock WHERE id = $1`, a91) != "false" || e.str(`SELECT active_quarantine_id::text FROM livestock WHERE id = $1`, a91) != "" {
		t.Fatal("penanda karantina harus hilang")
	}
	if e.str(`SELECT type FROM livestock_movements WHERE livestock_id = $1 ORDER BY created_at DESC LIMIT 1`, a91) != "transfer_out" {
		t.Fatal("riwayat keluar karantina")
	}
	// "end" tanpa episode aktif tidak melempar galat dan tidak menghasilkan hari.
	e.mustTx(func(ctx context.Context) (err error) { days, err = ad.Relocate(ctx, DevFarmID, end); return })
	if len(days) != 0 {
		t.Fatalf("tanpa episode: %v", days)
	}

	// Pindah antar blok karantina: episode tetap satu, lokasinya ikut.
	q2 := devUUID(9902)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, is_quarantine, capacity) VALUES ($1, $2, $3, 'KRN2', 'K1-KRN2', true, 5)`, q2, DevFarmID, devUUID(101))
	e.mustTx(func(ctx context.Context) error {
		_, err := ad.Relocate(ctx, DevFarmID, kandang.Relocation{Date: date, Moves: []kandang.AnimalMove{{LivestockID: a92, ToPenID: devUUID(101), ToBlockID: qblock, Quarantine: "start"}}})
		return err
	})
	e.mustTx(func(ctx context.Context) error {
		_, err := ad.Relocate(ctx, DevFarmID, kandang.Relocation{Date: date, Moves: []kandang.AnimalMove{{LivestockID: a92, ToPenID: devUUID(101), ToBlockID: q2}}})
		return err
	})
	if e.n(`SELECT count(*) FROM quarantines WHERE livestock_id = $1`, a92) != 1 || e.str(`SELECT quarantine_block_id::text FROM quarantines WHERE livestock_id = $1`, a92) != q2 {
		t.Fatal("pindah antar blok karantina")
	}

	// Ternak keluar tidak boleh dimutasi; tidak ada yang berubah (atomik). Ternak/blok tak dikenal = not_found.
	e.exec(`UPDATE livestock SET status = 'sold_alive' WHERE id = $1`, a99)
	err := e.tx(func(ctx context.Context) error {
		_, err := ad.Relocate(ctx, DevFarmID, kandang.Relocation{Date: date, Moves: []kandang.AnimalMove{
			{LivestockID: a99, ToPenID: devUUID(101), ToBlockID: devUUID(201)}}})
		return err
	})
	if !ateIs(err, apperr.CodeStateConflict) || e.str(`SELECT block_id::text FROM livestock WHERE id = $1`, a99) == devUUID(201) {
		t.Fatalf("ternak keluar: %v", err)
	}
	err = e.tx(func(ctx context.Context) error {
		// satu valid + satu keluar: yang valid ikut dibatalkan.
		_, err := ad.Relocate(ctx, DevFarmID, kandang.Relocation{Date: date, Moves: []kandang.AnimalMove{
			{LivestockID: a90, ToPenID: devUUID(101), ToBlockID: devUUID(204)}, {LivestockID: a99, ToPenID: devUUID(101), ToBlockID: devUUID(204)}}})
		return err
	})
	if err == nil || e.str(`SELECT block_id::text FROM livestock WHERE id = $1`, a90) != devUUID(202) {
		t.Fatalf("atomik: %v", err)
	}
	if err := e.tx(func(ctx context.Context) error {
		_, err := ad.Relocate(ctx, DevFarmID, kandang.Relocation{Date: date, Moves: []kandang.AnimalMove{{LivestockID: id.New(), ToPenID: devUUID(101)}}})
		return err
	}); !ateIs(err, apperr.CodeNotFound) {
		t.Fatalf("ternak tak dikenal: %v", err)
	}
	if err := e.tx(func(ctx context.Context) error {
		_, err := ad.Relocate(ctx, id.New(), kandang.Relocation{Date: date, Moves: []kandang.AnimalMove{{LivestockID: a90, ToPenID: devUUID(101)}}})
		return err
	}); !ateIs(err, apperr.CodeNotFound) {
		t.Fatalf("farm lain: %v", err)
	}
}
