package kandang

import (
	"testing"
	"time"
)

func TestParseQtyDanFormat(t *testing.T) {
	ok := map[string]Qty{"0": 0, "12": 12000, "12.5": 12500, "0.250": 250, "420": 420000, "5.5": 5500, "99999999.999": 99_999_999_999}
	for in, want := range ok {
		got, valid := ParseQty(in)
		if !valid || got != want {
			t.Errorf("ParseQty(%q) = %d,%v; mau %d", in, got, valid, want)
		}
	}
	for _, in := range []string{"", " ", "-1", "1.2345", "1.", ".5", "abc", "1e3", "1,5", "100000000"} {
		if _, valid := ParseQty(in); valid {
			t.Errorf("ParseQty(%q) harus ditolak", in)
		}
	}
	for q, want := range map[Qty]string{0: "0", 420000: "420", 2500: "2.5", -2500: "-2.5", 87500: "87.5", 1: "0.001", -1500: "-1.5", 250: "0.25"} {
		if q.String() != want {
			t.Errorf("Qty(%d).String() = %q; mau %q", q, q.String(), want)
		}
	}
}

func TestHitunganUang(t *testing.T) {
	// 500 kg × Rp 6.200 = Rp 3.100.000; 5,5 kg × Rp 1.500 = Rp 8.250; pembulatan setengah ke atas
	if v := value(500_000, 6200); v != 3_100_000 {
		t.Errorf("value = %d", v)
	}
	if v := value(5_500, 1500); v != 8250 {
		t.Errorf("value = %d", v)
	}
	if v := value(1, 500); v != 1 { // 0,001 × 500 = 0,5 → 1
		t.Errorf("value pembulatan = %d", v)
	}
	if v := value(-2_500, 6000); v != 15000 { // nilai mutlak
		t.Errorf("value negatif = %d", v)
	}
	if a, ok := weightedAvg(420_000, 6000, 500_000, 6200); !ok || a != 6109 {
		t.Errorf("weightedAvg = %d,%v", a, ok)
	}
	if a, _ := weightedAvg(0, 0, 10_000, 900); a != 900 {
		t.Errorf("weightedAvg stok kosong = %d", a)
	}
	if a, _ := weightedAvg(-5_000, 100, 10_000, 900); a != 900 {
		t.Errorf("weightedAvg stok minus dianggap 0 = %d", a)
	}
	if _, ok := mulDivRound(1<<62, 1<<62, 1); ok {
		t.Error("luapan harus terdeteksi")
	}
	if pct1(49, 120) != 40.8 || pct1(0, 0) != 0 || pct1(19, 128) != 14.8 {
		t.Errorf("pct1: %v %v", pct1(49, 120), pct1(19, 128))
	}
}

func TestStatusBlokDanStok(t *testing.T) {
	for _, c := range []struct {
		pop, cap int
		want     string
	}{{0, 30, FillEmpty}, {24, 30, FillFilled}, {28, 30, FillFilled}, {29, 30, FillAlmostFull}, {30, 30, FillFull}, {31, 30, FillFull}, {19, 20, FillAlmostFull}} {
		if got := fillState(c.pop, c.cap); got != c.want {
			t.Errorf("fillState(%d,%d) = %s; mau %s", c.pop, c.cap, got, c.want)
		}
	}
	if remaining(35, 30) != 0 || remaining(24, 30) != 6 {
		t.Error("remaining")
	}
	for _, c := range []struct {
		on, min Qty
		want    string
	}{{0, 100, StockOut}, {35, 50, StockLow}, {50, 50, StockSafe}, {420, 100, StockSafe}, {5, 0, StockSafe}, {0, 0, StockOut}} {
		if got := stockStatus(c.on, c.min); got != c.want {
			t.Errorf("stockStatus(%d,%d) = %s; mau %s", c.on, c.min, got, c.want)
		}
	}
	if groupForKind(KindFeed) != "feed" || groupForKind(KindMedicine) != "medical" || groupForKind(KindVitamin) != "medical" || groupForKind(KindSupplement) != "operational" {
		t.Error("groupForKind")
	}
}

func TestWaktuPemberianBawaan(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 11, 13, h, m, 0, 0, time.UTC) }
	for _, c := range []struct {
		t    time.Time
		want string
	}{{at(3, 59), "night"}, {at(4, 0), "morning"}, {at(10, 59), "morning"}, {at(11, 0), "midday"}, {at(14, 59), "midday"}, {at(15, 0), "evening"}, {at(18, 59), "evening"}, {at(19, 0), "night"}, {at(23, 30), "night"}} {
		if got := timeSlotAt(c.t); got != c.want {
			t.Errorf("timeSlotAt(%s) = %s; mau %s", c.t.Format("15:04"), got, c.want)
		}
	}
}
