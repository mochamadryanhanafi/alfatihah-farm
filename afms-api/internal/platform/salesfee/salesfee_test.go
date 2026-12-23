package salesfee

import "testing"

// Nama di kontrak 05 §3; mengubahnya berarti mengubah layar web/Android dan PDF sekaligus.
func TestLabelSesuaiKontrak(t *testing.T) {
	want := []struct{ kind, label string }{
		{"shipping", "Ongkir"}, {"chiller", "Biaya chiller"}, {"driver", "Biaya driver"},
		{"driver_overtime", "Biaya driver di luar jam kerja"}, {"other", "Biaya lainnya"},
	}
	for i, w := range want {
		if !Valid(w.kind) || Rank(w.kind) != i || Label(w.kind) != w.label {
			t.Errorf("%s: valid=%v rank=%d label=%q, mau rank %d label %q", w.kind, Valid(w.kind), Rank(w.kind), Label(w.kind), i, w.label)
		}
	}
	if Valid("lain") || Rank("lain") != len(want) {
		t.Error("kind tak dikenal harus tidak valid dan berurutan terakhir")
	}
	if g := LabelNote("other", " e-toll "); g != "Biaya lainnya (e-toll)" {
		t.Errorf("LabelNote = %q", g)
	}
	if g := LabelNote("other", "  "); g != "Biaya lainnya" {
		t.Errorf("LabelNote tanpa keterangan = %q", g)
	}
}

func TestLowWarning(t *testing.T) {
	for amt, want := range map[int64]bool{-1: false, 0: false, 1: true, 150: true, 999: true, 1000: false, 1248: false} {
		w, ok := LowWarning("shipping", amt, HintTyped)
		if ok != want {
			t.Errorf("LowWarning(%d) = %v, mau %v", amt, ok, want)
		}
		if ok && (w.Code != "extra_cost_low" || w.Message != "Ongkir di bawah Rp 1.000. Periksa lagi, mungkin kurang tiga angka nol.") {
			t.Errorf("isi peringatan: %+v", w)
		}
	}
}
