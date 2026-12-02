package ternak

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/rbac"
)

func TestKgText(t *testing.T) {
	for g, want := range map[int64]string{394000: "394", 38500: "38,5", 250000: "250", 26400: "26,4", 100: "0,1", 38540: "38,5", 38560: "38,6"} {
		if got := kgText(g); got != want {
			t.Errorf("kgText(%d) = %q, mau %q", g, got, want)
		}
	}
	if got := outOfRangeMsg(394000, "DMB-0142", 250000); got != "Bobot 394 kg untuk DMB-0142 tidak wajar (batas: 0–250 kg). Periksa kembali input." {
		t.Fatalf("pesan: %s", got)
	}
}

func TestNormEartag(t *testing.T) {
	if NormEartag("  dmb-0142 ") != "DMB-0142" {
		t.Fatal("normalisasi eartag")
	}
}

func TestUnusualOf(t *testing.T) {
	p := func(v int64) *int64 { return &v }
	cases := []struct {
		w    int64
		prev *int64
		want bool
	}{
		{18000, p(27000), true},  // -33,3 %
		{19000, p(27000), false}, // -29,6 %
		{35100, p(27000), true},  // +30,0 → lewat 30 %? 30,0 persis bukan "lebih dari"
		{35100 + 1, p(27000), true},
		{35100, nil, false},
	}
	// 27000 → 35100 = +30,0 % tepat: bukan "tidak wajar" (ambang |Δ%| > 30)
	cases[2].want = false
	for _, c := range cases {
		if got := unusualOf(c.w, c.prev, 30); got != c.want {
			t.Errorf("unusualOf(%d, %v) = %v, mau %v", c.w, c.prev, got, c.want)
		}
	}
}

func TestDeltaOf(t *testing.T) {
	w, prev := int64(39400), int64(38500)
	d, pc := deltaOf(&w, &prev)
	if *d != 900 || *pc != 2.3 {
		t.Fatalf("delta: %v %v", *d, *pc)
	}
	w2, prev2 := int64(18000), int64(27000)
	if d, pc := deltaOf(&w2, &prev2); *d != -9000 || *pc != -33.3 {
		t.Fatalf("delta negatif: %v %v", *d, *pc)
	}
	if d, pc := deltaOf(&w, nil); d != nil || pc != nil {
		t.Fatal("tanpa bobot sebelumnya → null")
	}
}

func TestAdgDanGain(t *testing.T) {
	last, on := int64(38500), time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	l := &Livestock{EntryDate: time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC), InitialWeightG: 28200, LastWeightG: &last, LastWeighedOn: &on}
	if g := gainOf(l); g != 10300 {
		t.Fatalf("gain: %d", g)
	}
	if a := adgOf(l); a == nil || *a != 151 {
		t.Fatalf("adg: %v", a)
	}
	same := l.EntryDate
	l.LastWeighedOn = &same
	if adgOf(l) != nil {
		t.Fatal("ADG null bila belum ada timbang setelah masuk")
	}
}

func TestDurasiKarantina(t *testing.T) {
	d := func(day int) time.Time { return time.Date(2026, 11, day, 0, 0, 0, 0, time.UTC) }
	q := &Quarantine{StartDate: d(11)}
	if got := durationOf(q, d(13)); got != 3 {
		t.Fatalf("berjalan hari ke-N: %d", got)
	}
	e := d(13)
	q.EndDate = &e
	if got := durationOf(q, d(20)); got != 2 {
		t.Fatalf("selesai = lama total: %d", got)
	}
}

func TestVldErrKode(t *testing.T) {
	var v vld
	if v.err("x", false) != nil {
		t.Fatal("tanpa galat → nil")
	}
	v.add("w", apperr.FieldOutOfRange, "terlalu besar")
	if e := apperr.From(v.err("banner", false)); e.Code != apperr.CodeOutOfRange || e.Message != "terlalu besar" || e.Status != 422 {
		t.Fatalf("out_of_range tunggal: %+v", e)
	}
	v.add("a", apperr.FieldRequired, "wajib")
	if e := apperr.From(v.err("banner", false)); e.Code != apperr.CodeValidationFailed || e.Message != "banner" || len(e.Fields) != 2 {
		t.Fatalf("campuran → validation_failed: %+v", e)
	}
	var r vld
	r.add("eartag", apperr.FieldNotFound, "Ternak tidak ditemukan.")
	if e := apperr.From(r.err("banner", true)); e.Code != apperr.CodeReferenceNotFound || e.Message != "Ternak tidak ditemukan." {
		t.Fatalf("reference_not_found: %+v", e)
	}
	if e := apperr.From(r.err("banner", false)); e.Code != apperr.CodeValidationFailed {
		t.Fatalf("tanpa refAware: %+v", e)
	}
}

func TestQB(t *testing.T) {
	b := &qb{}
	b.add(`a = $#`, 1)
	b.add(`b = ANY($#)`, []string{"x"})
	b.add(`c IS NOT NULL`)
	b.add(`d BETWEEN $# AND $#`, 2, 3)
	if b.where() != ` WHERE a = $1 AND b = ANY($2) AND c IS NOT NULL AND d BETWEEN $3 AND $4` || len(b.args) != 4 {
		t.Fatalf("where: %s %v", b.where(), b.args)
	}
	if b.next(9) != "$5" {
		t.Fatal("next")
	}
	if likeEscape(`a%b_c\d`) != `a\%b\_c\\d` {
		t.Fatal("likeEscape")
	}
}

func TestParsePageDanKursor(t *testing.T) {
	r := httptest.NewRequest("GET", "/x?limit=5", nil)
	p, err := parsePage(r, 20, 100)
	if err != nil || p.Limit != 5 || p.Offset != 0 {
		t.Fatalf("%+v %v", p, err)
	}
	pg := pageOf(p, 5, 12)
	if !pg.HasMore || pg.NextCursor == nil || pg.Total != 12 {
		t.Fatalf("page: %+v", pg)
	}
	r2 := httptest.NewRequest("GET", "/x?limit=5&cursor="+*pg.NextCursor, nil)
	p2, err := parsePage(r2, 20, 100)
	if err != nil || p2.Offset != 5 {
		t.Fatalf("kursor: %+v %v", p2, err)
	}
	if pg := pageOf(p2, 5, 10); pg.HasMore || pg.NextCursor != nil {
		t.Fatalf("halaman terakhir: %+v", pg)
	}
	for _, q := range []string{"limit=0", "limit=101", "limit=a", "cursor=!!!", "cursor=eyJvIjotMX0"} {
		if _, err := parsePage(httptest.NewRequest("GET", "/x?"+q, nil), 20, 100); err == nil {
			t.Errorf("%s harus galat", q)
		}
	}
}

func TestPeriodRangeBawaan(t *testing.T) {
	now := time.Date(2026, 11, 13, 10, 0, 0, 0, httpx.Jakarta)
	from, to, err := periodRange(httptest.NewRequest("GET", "/x", nil), now, "this_month")
	if err != nil || httpx.FormatDate(from) != "2026-11-01" || httpx.FormatDate(to) != "2026-11-30" {
		t.Fatalf("bawaan bulan ini: %v %v %v", from, to, err)
	}
	from, _, _ = periodRange(httptest.NewRequest("GET", "/x?period=all", nil), now, "this_month")
	if !from.IsZero() {
		t.Fatal("all = tanpa batas")
	}
}

func TestMortalityVisibilityDanLoss(t *testing.T) {
	abk := &auth.Principal{Permissions: rbac.NewSet("mortality.view", "mortality.manage")}
	mgr := &auth.Principal{Permissions: rbac.NewSet("mortality.*")}
	fin := &auth.Principal{Permissions: rbac.NewSet("finance.view")}
	if canSeeLoss(abk) || !canSeeLoss(mgr) || !canSeeLoss(fin) {
		t.Fatal("💰 kematian: finance.view atau mortality.approve; ABK tidak pernah")
	}
	m := &Mortality{Status: "reported", LossAmount: 2376000, PricePerKg: 90000}
	if v := mortalityDetail(abk, m); v.LossAmount != nil || v.PricePerKg != nil || len(v.AllowedActions) != 0 {
		t.Fatalf("abk: %+v", v)
	}
	if v := mortalityDetail(mgr, m); v.LossAmount == nil || *v.LossAmount != 2376000 || len(v.AllowedActions) != 1 {
		t.Fatalf("manager: %+v", v)
	}
	if (int64(26400)*90000+500)/1000 != 2376000 {
		t.Fatal("rumus kerugian")
	}
}

func TestLivestockActions(t *testing.T) {
	all := &auth.Principal{Permissions: rbac.NewSet("*")}
	l := &Livestock{LRef: LRef{Status: StatusActive}}
	if a := livestockActions(all, l); len(a) != 5 || a[0] != "weigh" || a[4] != "record_mortality" {
		t.Fatalf("aksi: %v", a)
	}
	l.Status = StatusExited
	if a := livestockActions(all, l); len(a) != 0 {
		t.Fatalf("ternak keluar: %v", a)
	}
	fin := &auth.Principal{Permissions: rbac.NewSet("livestock.view")}
	l.Status = StatusActive
	if a := livestockActions(fin, l); len(a) != 0 {
		t.Fatalf("finance: %v", a)
	}
}

func TestNullIntJSON(t *testing.T) {
	if b, _ := (nullInt{}).MarshalJSON(); string(b) != "null" {
		t.Fatal("null")
	}
	v := int64(-1850000)
	if b, _ := (nullInt{&v}).MarshalJSON(); string(b) != "-1850000" {
		t.Fatalf("angka: %s", b)
	}
}

func TestMemoryDirectoryLingkupFarm(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryDirectory()
	m.AddPen("f1", "p1", "Kandang 1")
	m.AddBlock("f1", "b1", "p1", "A1", false, 2)
	if p, _ := m.Pen(ctx, "f2", "p1"); p != nil {
		t.Fatal("farm lain → nil")
	}
	b, _ := m.Block(ctx, "f1", "b1")
	if b == nil || b.Free != 2 {
		t.Fatalf("kapasitas: %+v", b)
	}
	_ = m.Adjust(ctx, "f1", []BlockDelta{{BlockID: "b1", Heads: 2, WeightG: 50000}})
	if b, _ = m.Block(ctx, "f1", "b1"); b.Free != 0 || m.BlockWeight("b1") != 50000 {
		t.Fatal("isi blok")
	}
}
