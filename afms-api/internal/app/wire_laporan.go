package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"sync"
	"time"

	"afms-api/internal/modules/admintools"
	"afms-api/internal/modules/dokumen"
	"afms-api/internal/modules/laporan"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Dimiliki oleh agen modul "laporan" (agregat baca-saja: katalog 44 laporan, penampil generik, ekspor PDF/XLSX/CSV).
//
// Titik pemasangan ke admintools (tanpa menyunting wire_admintools.go): registerAdminTools membaca variabel global
// AdminToolsReports SEBELUM registerLaporan berjalan (urutan di registerAll), sehingga init() di berkas ini
// memasangnya lebih dulu berupa proxy (laporanReports). registerLaporan kemudian mengisi proxy itu dengan Service
// yang berpasangan dengan basis data App. Hasilnya `POST /v1/reports/{id}/export-jobs` hidup tanpa campur tangan koordinator.
//
// Kunci penanda tangan URL: Signer admintools membaca AFMS_FILE_SIGNING_KEY di registerAdminTools; bila kosong ia
// membuat kunci acak lokal yang tak bisa dibagi. init() di sini menetapkan kunci acak PROSES (ke env itu) bila kosong,
// sehingga URL unduhan yang dibuat laporan terverifikasi oleh AdminToolsFileHandler. Sama amannya dengan perilaku
// bawaan (kunci acak per proses; tidak ada rahasia di repo).
func init() {
	if os.Getenv("AFMS_FILE_SIGNING_KEY") == "" {
		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			panic("laporan: crypto/rand gagal: " + err.Error())
		}
		_ = os.Setenv("AFMS_FILE_SIGNING_KEY", hex.EncodeToString(b[:]))
	}
	AdminToolsReports = laporanReports
}

// laporanReports adalah proxy admintools.ReportExporter → laporan.Service (diisi registerLaporan).
var laporanReports = &laporanExporter{}

type laporanExporter struct {
	mu  sync.RWMutex
	svc *laporan.Service
}

func (e *laporanExporter) set(s *laporan.Service) {
	e.mu.Lock()
	e.svc = s
	e.mu.Unlock()
}

func (e *laporanExporter) get() *laporan.Service {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.svc
}

func laporanReq(r admintools.ReportExportRequest) laporan.ExportRequest {
	return laporan.ExportRequest{Format: r.Format, Period: r.Period, From: r.From, To: r.To, Filters: r.Filters}
}

// Prepare memvalidasi permintaan persis seperti POST /v1/reports/{id}/exports (admintools.ReportExporter).
func (e *laporanExporter) Prepare(ctx context.Context, p *auth.Principal, reportID string, req admintools.ReportExportRequest) error {
	s := e.get()
	if s == nil {
		return apperr.NotImplemented()
	}
	return s.Prepare(ctx, p, reportID, laporanReq(req))
}

// Render menghasilkan berkas (dipanggil pekerja latar admintools).
func (e *laporanExporter) Render(ctx context.Context, p *auth.Principal, reportID string, req admintools.ReportExportRequest) (*admintools.RenderedFile, error) {
	s := e.get()
	if s == nil {
		return nil, apperr.NotImplemented()
	}
	f, err := s.Render(ctx, p, reportID, laporanReq(req))
	if err != nil {
		return nil, err
	}
	return &admintools.RenderedFile{Filename: f.Filename, ContentType: f.ContentType, Data: f.Data, RowCount: f.RowCount}, nil
}

// laporanSink menyimpan berkas ekspor di job_files (penyimpanan admintools) dan menandatangani URL-nya.
type laporanSink struct {
	files  *admintools.FileDB
	signer *admintools.Signer
}

func (s laporanSink) Put(ctx context.Context, farmID, userID, filename, contentType string, data []byte) (string, time.Time, error) {
	now := time.Now()
	key := id.New()
	if err := s.files.Put(ctx, &admintools.StoredFile{Key: key, FarmID: farmID, UserID: userID, Filename: filename, ContentType: contentType,
		Data: data, CreatedAt: now, ExpiresAt: now.Add(admintools.FileTTL)}); err != nil {
		return "", time.Time{}, err
	}
	u, exp := s.signer.URL(key, admintools.URLTTL)
	return u, exp, nil
}

func registerLaporan(w wireDeps) {
	sink := laporanSink{
		files:  admintools.NewFileDB(w.DB),
		signer: admintools.NewSigner([]byte(os.Getenv("AFMS_FILE_SIGNING_KEY")), os.Getenv("AFMS_PUBLIC_BASE_URL")),
	}
	svc := laporan.NewService(w.DB, sink)
	if dokumenSvc != nil {
		svc.SetPDFRenderer(laporanPDF(dokumenSvc))
	}
	laporanReports.set(svc)
	h := laporan.NewHandler(svc)
	w.Handle("GET", "/v1/reports", h.List)
	w.Handle("GET", "/v1/reports/{id}", h.Run)
	w.Handle("POST", "/v1/reports/{id}/exports", h.Export)
}

// Laporan tidak punya data contoh sendiri: ia membaca tabel domain lain.
func seedLaporan(ctx context.Context, d *db.DB) error { return nil }

// laporanPDF menerjemahkan laporan.PDFReport → dokumen.ReportInput (PDF laporan berkop farm + logo).
func laporanPDF(d *dokumen.Service) laporan.PDFRenderer {
	return func(ctx context.Context, farmID string, r laporan.PDFReport) ([]byte, error) {
		in := dokumen.ReportInput{Title: r.Title, Period: r.Period, Filters: r.Filters, Rows: r.Rows, Totals: r.Totals, GeneratedAt: r.GeneratedAt}
		for _, k := range r.KPIs {
			in.KPIs = append(in.KPIs, dokumen.ReportKPI{Label: k.Label, Value: k.Value, Sub: k.Sub})
		}
		for _, c := range r.Columns {
			in.Columns = append(in.Columns, dokumen.ReportColumn{Label: c.Label, Width: c.Width, Right: c.Right})
		}
		return d.RenderReport(ctx, farmID, in)
	}
}
