package admintools

import (
	"context"
	"time"

	"afms-api/internal/platform/auth"
)

// WarningSource memberi peringatan nasihat untuk modal Tutup Periode (WA-14). Satu implementasi per domain
// (penjualan, gudang/timbang, tim/gaji, ternak/kematian); adaptor SQL ditulis koordinator di internal/app.
type WarningSource interface {
	// Warnings melaporkan butir yang masih menggantung pada rentang [from, to] (tanggal kalender farm, inklusif).
	// Hanya baca (dipanggil dalam transaksi permintaan; kirim ctx apa adanya). Kode yang dikenal:
	// draft_sales_orders, draft_weigh_notes, draft_payrolls, unapproved_mortalities. Butir bernilai 0 boleh dihilangkan.
	Warnings(ctx context.Context, farmID string, from, to time.Time) ([]WarningCount, error)
}

// WarningCount adalah satu jenis butir menggantung.
type WarningCount struct {
	Code  string
	Count int
}

// SourceDoc adalah dokumen yang dikoreksi Adjustment (Biaya atau Pendapatan).
type SourceDoc struct {
	Type         string // "expense" | "revenue"
	ID           string
	Number       string
	Date         time.Time
	Void         bool // sudah dibatalkan; tidak dapat dikoreksi
	CategoryID   string
	CategoryName string
}

// RevenueCorrection adalah port ke domain Keuangan untuk koreksi Pendapatan (Adjustment kind revenue_correction).
// Diisi domain Keuangan nanti; selama belum, pengajuan revenue_correction dijawab 501 not_implemented.
type RevenueCorrection interface {
	// Source mencari pendapatan di farm; nil, nil bila tidak ada (→ 404). Hanya baca.
	Source(ctx context.Context, farmID, revenueID string) (*SourceDoc, error)
	// Category mencari kategori pendapatan di farm; nil, nil bila tidak ada.
	Category(ctx context.Context, farmID, categoryID string) (*Ref, error)
	// Post membuat entri pendapatan koreksi bertanda (source = system) di dalam transaksi pemanggil (ctx apa adanya).
	// Idempoten per SourceRef. Mengembalikan id dan nomor entri baru. Periode Tanggal sudah diperiksa pemanggil.
	Post(ctx context.Context, in RevenueCorrectionInput) (Ref, error)
}

// RevenueCorrectionInput adalah entri pendapatan koreksi.
type RevenueCorrectionInput struct {
	FarmID      string
	Date        time.Time
	CategoryID  string
	AmountDelta int64 // rupiah bertanda, != 0
	Description string
	SourceRef   string // "adjustment-<nomor>" — unik per Adjustment
}

// ReportExporter adalah port ke domain Laporan (06) untuk POST /v1/reports/{id}/export-jobs.
type ReportExporter interface {
	// Prepare memvalidasi permintaan persis seperti POST /v1/reports/{id}/exports (06): izin laporan, format,
	// periode/saringan, dan format=pdf melebihi max_rows → 422 out_of_range SAAT PERMINTAAN. Hanya baca.
	Prepare(ctx context.Context, p *auth.Principal, reportID string, req ReportExportRequest) error
	// Render menghasilkan berkas laporan (dipanggil pekerja latar; ctx membawa Principal pemilik pekerjaan).
	Render(ctx context.Context, p *auth.Principal, reportID string, req ReportExportRequest) (*RenderedFile, error)
}

// ReportExportRequest adalah body permintaan ekspor laporan (06).
type ReportExportRequest struct {
	Format  string         `json:"format"`
	Period  string         `json:"period,omitempty"`
	From    string         `json:"from,omitempty"`
	To      string         `json:"to,omitempty"`
	Filters map[string]any `json:"filters,omitempty"`
}

// RenderedFile adalah berkas jadi.
type RenderedFile struct {
	Filename    string
	ContentType string
	Data        []byte
	RowCount    int
}
