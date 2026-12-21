package dokumen

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRenderReport(t *testing.T) {
	in := ReportInput{Title: "Laporan Uji", Period: "Periode 1 Nov 2026 – 30 Nov 2026", Filters: []string{"Status: Belum dibayar"},
		KPIs:        []ReportKPI{{"Total Invoice", "Rp 3.850.000", "2 invoice"}},
		Columns:     []ReportColumn{{"No. Invoice", 120, false}, {"Customer", 200, false}, {"Total (Rp)", 100, true}},
		Totals:      []string{"", "", "3.850.000"},
		GeneratedAt: time.Date(2026, 11, 30, 10, 42, 0, 0, jakarta)}
	for i := 0; i < 70; i++ { // paksa > 1 halaman
		in.Rows = append(in.Rows, []string{fmt.Sprintf("INV-%04d", i), strings.Repeat("Customer panjang ", 8), "55.000"})
	}
	pdf := string(renderReport(letterhead{name: "Farm Uji", tagline: "Slogan Uji", address: "Jl. Uji"}, nil, in))
	if n := strings.Count(pdf, "/Type /Page "); n < 2 {
		t.Fatalf("mau > 1 halaman, dapat %d", n)
	}
	for _, w := range []string{"/MediaBox [0 0 841.89 595.28]", "FARM UJI", "Slogan Uji", "Laporan Uji", "Saringan: Status: Belum dibayar",
		"Total Invoice", "Rp 3.850.000", "INV-0069", "Total", "Dicetak 30 Nov 2026 10.42", "Halaman 2 dari "} {
		if !strings.Contains(pdf, w) {
			t.Errorf("PDF laporan tidak memuat %q", w)
		}
	}
	if strings.Contains(pdf, "/XObject") {
		t.Error("tanpa logo tidak boleh ada XObject")
	}
	// Tanpa baris: pesan kosong, tetap satu halaman.
	in.Rows, in.Totals = nil, nil
	if pdf := string(renderReport(letterhead{name: "Farm Uji"}, nil, in)); !strings.Contains(pdf, "Tidak ada data pada periode/filter ini.") {
		t.Error("pesan laporan kosong tidak ada")
	}
}
