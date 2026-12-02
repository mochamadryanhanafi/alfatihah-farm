package admintools

import (
	"context"
	"fmt"
	"sort"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// ExportService melayani POST /v1/exports dan POST /v1/reports/{id}/export-jobs.
type ExportService struct {
	d       *db.DB
	reg     *Registry
	jobs    JobRepo
	files   FileStore
	reports ReportExporter // boleh nil → export-jobs 501
	now     func() time.Time
}

// NewExportService membuat layanan. reports boleh nil sampai domain Laporan mengisinya.
func NewExportService(d *db.DB, reg *Registry, jobs JobRepo, files FileStore, reports ReportExporter) *ExportService {
	return &ExportService{d: d, reg: reg, jobs: jobs, files: files, reports: reports, now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *ExportService) SetClock(now func() time.Time) { s.now = now }

// SyncResult adalah berkas hasil ekspor sinkron.
type SyncResult struct {
	Key         string
	Filename    string
	ContentType string
	Size        int64
	RowCount    int
}

// ExportOutcome: tepat satu terisi — Sync → 201, Job → 202.
type ExportOutcome struct {
	Sync *SyncResult
	Job  *Job
}

// ExportInput adalah body POST /v1/exports; SelectionIDs nil = tidak dikirim.
type ExportInput struct {
	Resource     string
	Format       string
	Dataset      string
	Filters      map[string]any
	SelectionIDs []string
}

func (s *ExportService) validate(in ExportInput) error {
	var v apperr.Validation
	if !ExportResources[in.Resource] {
		v.Add("resource", apperr.FieldInvalid, "Jenis ekspor tidak dikenal.")
	}
	const msgFormat = "Format tidak didukung untuk data ini."
	switch in.Format {
	case FormatCSV, FormatXLSX:
	case FormatPDF:
		if in.Resource != "profitability" {
			v.Add("format", apperr.FieldNotAllowed, msgFormat)
		}
	default:
		v.Add("format", apperr.FieldInvalid, msgFormat)
	}
	if in.Resource == "master_data" {
		switch {
		case in.Dataset == "":
			v.Add("dataset", apperr.FieldRequired, "Dataset wajib dipilih.")
		case !DatasetKeys[in.Dataset]:
			v.Add("dataset", apperr.FieldInvalid, "Dataset tidak dikenal.")
		}
	}
	if in.SelectionIDs != nil {
		switch {
		case in.Resource != "livestock":
			v.Add("selection_ids", apperr.FieldNotAllowed, "Pilihan butir hanya untuk ekspor ternak.")
		case len(in.SelectionIDs) == 0:
			v.Add("selection_ids", apperr.FieldRequired, "Pilih ternak terlebih dahulu.")
		case len(in.SelectionIDs) > 500:
			v.Add("selection_ids", apperr.FieldOutOfRange, "Maksimal 500 ternak per aksi.")
		default:
			for i, sid := range in.SelectionIDs {
				if !id.Valid(sid) {
					v.Add(fmt.Sprintf("selection_ids.%d", i), apperr.FieldInvalid, "Pilih ternak terlebih dahulu.")
					break
				}
			}
		}
	}
	return v.Err()
}

// Create — POST /v1/exports.
func (s *ExportService) Create(ctx context.Context, p *auth.Principal, in ExportInput) (*ExportOutcome, error) {
	if err := s.validate(in); err != nil {
		return nil, err
	}
	exp := s.reg.Get(in.Resource)
	if exp == nil {
		return nil, apperr.NotImplemented() // exporter domain belum dipasang
	}
	if !p.Can(exp.ViewPermission()) {
		return nil, apperr.Forbidden()
	}
	req := ExportRequest{Resource: in.Resource, Format: in.Format, Dataset: in.Dataset, Filters: in.Filters, SelectionIDs: in.SelectionIDs}
	if in.SelectionIDs != nil {
		req.Filters = nil // Export Terpilih menggantikan saringan
	}
	if err := checkFilterNames(exp, req.Filters); err != nil {
		return nil, err
	}
	if in.Format == FormatPDF {
		return nil, apperr.NotImplemented() // pembuat PDF profitabilitas belum ada (seam Exporter hanya csv/xlsx)
	}

	src, err := exp.Open(ctx, p, req)
	if err != nil {
		return nil, err
	}
	n, err := src.Count(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if n > MaxExportRows {
		return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Data terlalu banyak (maks. 200.000 baris). Persempit saringan.",
			apperr.Field{Field: "filters", Code: apperr.FieldOutOfRange, Message: "Data terlalu banyak (maks. 200.000 baris). Persempit saringan."})
	}
	now := s.now()
	if n <= SyncRowLimit {
		data, rows, err := WriteFile(ctx, src, in.Format)
		if err != nil {
			return nil, asAppErr(err)
		}
		f := &StoredFile{Key: id.New(), FarmID: p.FarmID, UserID: p.UserID, Filename: exportFilename(req, now), ContentType: ContentType(in.Format),
			Data: data, CreatedAt: now, ExpiresAt: now.Add(FileTTL)}
		if err := s.files.Put(ctx, f); err != nil {
			return nil, apperr.Internal(err)
		}
		if err := s.audit(ctx, req, rows); err != nil {
			return nil, apperr.Internal(err)
		}
		return &ExportOutcome{Sync: &SyncResult{Key: f.Key, Filename: f.Filename, ContentType: f.ContentType, Size: int64(len(data)), RowCount: rows}}, nil
	}

	j := &Job{ID: id.New(), FarmID: p.FarmID, UserID: p.UserID, Kind: JobKindExport, Status: JobQueued, CreatedAt: now,
		Payload: JobPayload{Owner: ownerOf(p), Export: &req}}
	if err := s.jobs.Insert(ctx, j); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, req, n); err != nil {
		return nil, apperr.Internal(err)
	}
	return &ExportOutcome{Job: j}, nil
}

func checkFilterNames(exp Exporter, filters map[string]any) error {
	if len(filters) == 0 {
		return nil
	}
	known := map[string]bool{}
	for _, n := range exp.FilterNames() {
		known[n] = true
	}
	var bad []string
	for k := range filters {
		if !known[k] {
			bad = append(bad, k)
		}
	}
	sort.Strings(bad)
	var v apperr.Validation
	for _, k := range bad {
		v.Add("filters."+k, apperr.FieldInvalid, fmt.Sprintf("Saringan %q tidak dikenal.", k))
	}
	return v.Err()
}

// audit mencatat ekspor (action export; resource, filters, row_count — tanpa isi data).
func (s *ExportService) audit(ctx context.Context, req ExportRequest, rows int) error {
	ch := map[string]any{"resource": req.Resource, "format": req.Format, "row_count": rows}
	if len(req.Filters) > 0 {
		ch["filters"] = req.Filters
	}
	return audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "export.export", EntityType: "export", Changes: ch})
}

func exportFilename(req ExportRequest, now time.Time) string {
	base := req.Resource
	if req.Resource == "master_data" {
		base = "master-data-" + req.Dataset
	}
	return fmt.Sprintf("%s-%s.%s", base, httpx.FormatDate(now), FileExt(req.Format))
}

func asAppErr(err error) error {
	if e, ok := err.(*apperr.Error); ok {
		return e
	}
	return apperr.Internal(err)
}

// ExportReportAsync — POST /v1/reports/{id}/export-jobs: selalu 202 + Job (kind=report_export).
func (s *ExportService) ExportReportAsync(ctx context.Context, p *auth.Principal, reportID string, req ReportExportRequest) (*Job, error) {
	if s.reports == nil {
		return nil, apperr.NotImplemented() // domain Laporan belum memasang ReportExporter
	}
	if err := s.reports.Prepare(ctx, p, reportID, req); err != nil {
		return nil, err
	}
	now := s.now()
	j := &Job{ID: id.New(), FarmID: p.FarmID, UserID: p.UserID, Kind: JobKindReportExport, Status: JobQueued, CreatedAt: now,
		Payload: JobPayload{Owner: ownerOf(p), Report: &ReportPayload{ReportID: reportID, Request: req}}}
	if err := s.jobs.Insert(ctx, j); err != nil {
		return nil, apperr.Internal(err)
	}
	ent := audit.Entry{Action: "export.export", EntityType: "report", Changes: map[string]any{"report_id": reportID, "format": req.Format, "async": true}}
	if id.Valid(reportID) {
		ent.EntityID = reportID
	}
	if err := audit.Write(ctx, s.d.Q(ctx), ent); err != nil {
		return nil, apperr.Internal(err)
	}
	return j, nil
}
