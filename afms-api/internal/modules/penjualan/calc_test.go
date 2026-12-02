package penjualan

import (
	"testing"
	"time"
)

func TestTerbilang(t *testing.T) {
	cases := map[int64]string{
		0:             "nol rupiah",
		1:             "satu rupiah",
		11:            "sebelas rupiah",
		12:            "dua belas rupiah",
		100:           "seratus rupiah",
		101:           "seratus satu rupiah",
		1000:          "seribu rupiah",
		1500:          "seribu lima ratus rupiah",
		2000:          "dua ribu rupiah",
		100000:        "seratus ribu rupiah",
		1000000:       "satu juta rupiah",
		5600000:       "lima juta enam ratus ribu rupiah",
		8600000:       "delapan juta enam ratus ribu rupiah",
		12345678:      "dua belas juta tiga ratus empat puluh lima ribu enam ratus tujuh puluh delapan rupiah",
		1000000000:    "satu miliar rupiah",
		2000001000:    "dua miliar seribu rupiah",
		1000000000000: "satu triliun rupiah",
	}
	for n, want := range cases {
		if got := Terbilang(n); got != want {
			t.Errorf("Terbilang(%d) = %q, mau %q", n, got, want)
		}
	}
}

func TestQty(t *testing.T) {
	for in, want := range map[string]int64{"1": 1000, "12.5": 12500, "0.25": 250, "3.000": 3000} {
		if got, ok := ParseQty(in); !ok || got != want {
			t.Errorf("ParseQty(%q) = %d,%v mau %d", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "0", "-1", "1.2345", "a", "1.", ".5", "+1"} {
		if _, ok := ParseQty(in); ok {
			t.Errorf("ParseQty(%q) seharusnya ditolak", in)
		}
	}
	for in, want := range map[int64]string{3000: "3", 12500: "12.5", 250: "0.25"} {
		if got := FormatQty(in); got != want {
			t.Errorf("FormatQty(%d) = %q mau %q", in, got, want)
		}
	}
	if q := qtyFromNumeric("12.500"); q != 12500 {
		t.Errorf("qtyFromNumeric = %d", q)
	}
	if z, ok := parseQtyZero("0.0"); !ok || z != 0 {
		t.Errorf("parseQtyZero(0.0)")
	}
	if _, ok := parseQtyZero("-1"); ok {
		t.Errorf("parseQtyZero(-1) harus ditolak")
	}
}

func TestPembulatan(t *testing.T) {
	// 38,5 kg × Rp 50.000 = 1.925.000 persis
	if got := byWeight(38500, 50000); got != 1925000 {
		t.Errorf("byWeight = %d", got)
	}
	// setengah ke atas: 333 g × 1.500 = 499,5 → 500
	if got := byWeight(333, 1500); got != 500 {
		t.Errorf("byWeight setengah ke atas = %d", got)
	}
	if got := byQty(2500, 150000); got != 375000 {
		t.Errorf("byQty = %d", got)
	}
}

func TestFormatTeks(t *testing.T) {
	if kgText(43200) != "43,2" || kgText(38960) != "39,0" {
		t.Errorf("kgText: %s %s", kgText(43200), kgText(38960))
	}
	if rupiahText(400000) != "Rp 400.000" || rupiahText(3850000) != "Rp 3.850.000" {
		t.Errorf("rupiahText salah")
	}
	if signedQty(-1000) != "−1" || signedKg(-39000) != "−39,0" || signedQty(0) != "0" {
		t.Errorf("signed salah")
	}
}

func TestStatusInvoiceTurunan(t *testing.T) {
	today := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	due := func(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }
	if effInvoiceStatus(InvUnpaid, due(12), today) != InvOverdue {
		t.Error("belum lunas lewat tempo harus overdue")
	}
	if effInvoiceStatus(InvUnpaid, due(13), today) != InvUnpaid {
		t.Error("jatuh tempo hari ini belum overdue")
	}
	if effInvoiceStatus(InvPaid, due(1), today) != InvPaid || effInvoiceStatus(InvCancelled, due(1), today) != InvCancelled {
		t.Error("paid/cancelled tidak pernah overdue")
	}
	if receiptStatus(false, InvPartiallyPaid, 100) != RcDownPayment || receiptStatus(false, InvPaid, 1) != RcPaid || receiptStatus(false, InvUnpaid, 0) != RcUnpaid || receiptStatus(true, InvPaid, 1) != RcCancelled {
		t.Error("status kwitansi turunan salah")
	}
}

func TestSaleTypeDanTotal(t *testing.T) {
	w := int64(38500)
	so := &SalesOrder{Items: []SOItem{
		{Type: ItemLivestock, QtyMilli: 1000, Unit: "ekor", WeightG: &w, Subtotal: 1925000},
		{Type: ItemLivestock, QtyMilli: 1000, Unit: "ekor", WeightG: &w, Subtotal: 1925000, WeightOverridden: true},
	}, Fees: []Fee{{Kind: "shipping", Amount: 150000}}}
	finalizeSO(so, true)
	if so.SaleType != "live_animal" || so.SubtotalAmount != 3850000 || so.TotalAmount != 4000000 || so.TotalWeightG != 77000 ||
		so.QtyUnit != "ekor" || so.TotalQtyMilli != 2000 || !so.HasWeightOverride {
		t.Errorf("finalize salah: %+v", so)
	}
	so.Items = append(so.Items, SOItem{Type: ItemService, ServiceKind: "aqiqah", QtyMilli: 1000, Unit: "ekor", Subtotal: 150000})
	finalizeSO(so, true)
	if so.SaleType != "mixed" {
		t.Errorf("campuran = %s", so.SaleType)
	}
	if deriveSaleType([]SOItem{{Type: ItemService, ServiceKind: "fertilizer"}}) != "fertilizer" {
		t.Error("pupuk")
	}
	if deriveSaleType([]SOItem{{Type: ItemProductWeight}}) != "meat_cut" || deriveSaleType([]SOItem{{Type: ItemCarcass}}) != "carcass" {
		t.Error("jenis daging/karkas")
	}
}

func TestPickPrice(t *testing.T) {
	u, b, d := int64(10), int64(20), int64(30)
	if p, s, _ := pickPrice(&u, &b, &d, true); p != 10 || s != "item" {
		t.Error("harga baris")
	}
	if p, s, _ := pickPrice(nil, &b, &d, true); p != 20 || s != "header" {
		t.Error("harga induk")
	}
	if p, s, _ := pickPrice(nil, &b, &d, false); p != 30 || s != "default" {
		t.Error("harga induk tak berlaku")
	}
	if _, _, ok := pickPrice(nil, nil, nil, true); ok {
		t.Error("tanpa harga")
	}
}
