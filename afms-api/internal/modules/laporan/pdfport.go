package laporan

import (
	"context"
	"strings"
	"time"

	"afms-api/internal/platform/auth"
)

// PDFRenderer adalah PORT pembuat PDF laporan bergaya kop farm (logo, nama, alamat). Diimplementasikan modul
// dokumen dan dirakit di internal/app (modul tidak saling mengimpor). nil = penulis PDF polos bawaan (writePDF).
type PDFRenderer func(ctx context.Context, farmID string, r PDFReport) ([]byte, error)

// PDFReport adalah isi laporan yang sudah siap cetak: semua sel sudah berupa teks berformat Indonesia dan
// kolom/KPI 💰 yang tak boleh dilihat pemanggil sudah dibuang oleh exec.
type PDFReport struct {
	Title       string
	Period      string   // "Periode 1 Nov 2026 – 13 Nov 2026"
	Filters     []string // "Label: nilai" saringan aktif
	KPIs        []PDFKPI
	Columns     []PDFColumn
	Rows        [][]string
	Totals      []string // nil = tanpa baris Total
	GeneratedAt time.Time
}

// PDFKPI adalah satu kartu ringkasan.
type PDFKPI struct{ Label, Value, Sub string }

// PDFColumn adalah satu kolom tabel; Width relatif (dari definisi laporan).
type PDFColumn struct {
	Label string
	Width float64
	Right bool
}

// SetPDFRenderer memasang port PDF bergaya kop.
func (s *Service) SetPDFRenderer(r PDFRenderer) { s.pdf = r }

// pdfReport menyusun PDFReport dari dataset (teks sel sama dengan penulis PDF polos).
func (s *Service) pdfReport(ctx context.Context, p *auth.Principal, ds *dataset) PDFReport {
	r := PDFReport{Title: ds.def.Title, Period: periodLabel(ds), GeneratedAt: s.now()}
	if ds.def != nil && len(ds.def.Filters) > 0 {
		_, active := s.describeFilters(ctx, p, ds.def, ds.filters)
		for _, a := range active {
			r.Filters = append(r.Filters, a.Label+": "+a.ValueLabel)
		}
	}
	for _, k := range ds.kpis {
		v := displayCell(Column{Type: k.Type}, k.Value)
		if k.Type == TMoney && v != "" {
			v = "Rp " + v
		} else if k.Type == TWeight && v != "" {
			v += " kg"
		}
		sub := ""
		if k.Sub != nil {
			sub = *k.Sub
		}
		r.KPIs = append(r.KPIs, PDFKPI{Label: k.Label, Value: v, Sub: sub})
	}
	for _, c := range ds.cols {
		label := c.Label
		switch {
		case c.Type == TMoney && !strings.Contains(label, "(Rp"):
			label += " (Rp)"
		case c.Type == TWeight && !strings.Contains(label, "(kg"):
			label += " (kg)"
		}
		r.Columns = append(r.Columns, PDFColumn{Label: label, Width: float64(c.Width), Right: isNumeric(c)})
	}
	for _, row := range ds.rows {
		cells := make([]string, len(ds.cols))
		for i, c := range ds.cols {
			cells[i] = displayCell(c, row[i])
		}
		r.Rows = append(r.Rows, cells)
	}
	if ds.totals != nil {
		r.Totals = make([]string, len(ds.cols))
		for i, c := range ds.cols {
			if ds.totals[i] != nil {
				r.Totals[i] = displayCell(c, ds.totals[i])
			}
		}
	}
	return r
}

func isNumeric(c Column) bool {
	switch c.Type {
	case TInteger, TNumber, TPercent, TMoney, TWeight:
		return true
	}
	return false
}
