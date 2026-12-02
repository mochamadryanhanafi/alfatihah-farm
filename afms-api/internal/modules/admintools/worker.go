package admintools

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/id"
)

// Worker adalah pekerja latar sederhana: mengambil baris outbox topik OutboxTopic, menjalankan pekerjaan
// (ekspor daftar / ekspor laporan), dan menyapu pekerjaan macet/kedaluwarsa. Bisa dimatikan lewat Stop/ctx.
// Beberapa instans (proses) aman berjalan bersamaan (FOR UPDATE SKIP LOCKED).
type Worker struct {
	jobs    JobRepo
	files   FileStore
	reg     *Registry
	reports ReportExporter
	periods *PeriodStore // opsional: menyiapkan baris periode terbuka saat penyapuan
	poll    time.Duration
	sweep   time.Duration
	now     func() time.Time
}

// NewWorker membuat pekerja. periods boleh nil.
func NewWorker(jobs JobRepo, files FileStore, reg *Registry, reports ReportExporter, periods *PeriodStore) *Worker {
	return &Worker{jobs: jobs, files: files, reg: reg, reports: reports, periods: periods,
		poll: 2 * time.Second, sweep: time.Minute, now: time.Now}
}

// SetClock mengganti jam (uji). SetIntervals mengatur jeda polling dan penyapuan.
func (w *Worker) SetClock(now func() time.Time) { w.now = now }

// SetIntervals mengatur jeda polling antrean dan penyapuan.
func (w *Worker) SetIntervals(poll, sweep time.Duration) { w.poll, w.sweep = poll, sweep }

// Start menjalankan pekerja di goroutine; stop() menghentikan dan menunggu pekerjaan yang sedang berjalan selesai.
func (w *Worker) Start(ctx context.Context) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		w.Run(ctx)
	}()
	var once sync.Once
	return func() { once.Do(func() { cancel(); wg.Wait() }) }
}

// Run memproses sampai ctx dibatalkan.
func (w *Worker) Run(ctx context.Context) {
	w.Sweep(ctx)
	pollT := time.NewTicker(w.poll)
	sweepT := time.NewTicker(w.sweep)
	defer pollT.Stop()
	defer sweepT.Stop()
	for {
		// Kuras antrean sebelum tidur.
		for ctx.Err() == nil {
			found, err := w.RunOnce(ctx)
			if err != nil {
				slog.Error("admintools: pekerja gagal", "err", err)
				break
			}
			if !found {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-pollT.C:
		case <-sweepT.C:
			w.Sweep(ctx)
		}
	}
}

// RunOnce memproses paling banyak satu pekerjaan; found=false bila antrean kosong.
func (w *Worker) RunOnce(ctx context.Context) (found bool, err error) {
	job, found, err := w.jobs.Claim(ctx, w.now())
	if err != nil || !found {
		return found, err
	}
	if job == nil {
		return true, nil
	}
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), RunningLimit)
	defer cancel()
	res, runErr := w.execute(rctx, job)
	// Penyimpanan hasil tidak ikut dibatalkan oleh ctx pekerja (agar pekerjaan yang sudah jalan tuntas dicatat).
	now := w.now()
	if runErr != nil {
		code, msg := string(apperr.CodeInternal), msgJobFailed
		var ae *apperr.Error
		if errors.As(runErr, &ae) {
			code, msg = string(ae.Code), ae.Message
		} else {
			slog.Error("admintools: pekerjaan gagal", "job_id", job.ID, "kind", job.Kind, "err", runErr)
		}
		return true, w.jobs.Fail(rctx, job.ID, code, msg, now)
	}
	return true, w.jobs.Succeed(rctx, job.ID, *res, now.Add(FileTTL), now)
}

func (w *Worker) execute(ctx context.Context, j *Job) (*JobResult, error) {
	p := j.Payload.Owner.Principal()
	ctx = auth.WithPrincipal(ctx, p)
	switch j.Kind {
	case JobKindExport:
		req := j.Payload.Export
		if req == nil {
			return nil, errors.New("payload ekspor kosong")
		}
		exp := w.reg.Get(req.Resource)
		if exp == nil {
			return nil, fmt.Errorf("exporter %q tidak terdaftar", req.Resource)
		}
		if !p.Can(exp.ViewPermission()) {
			return nil, apperr.Forbidden()
		}
		src, err := exp.Open(ctx, p, *req)
		if err != nil {
			return nil, err
		}
		n, err := src.Count(ctx)
		if err != nil {
			return nil, err
		}
		if n > MaxExportRows {
			return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Data terlalu banyak (maks. 200.000 baris). Persempit saringan.")
		}
		data, rows, err := WriteFile(ctx, src, req.Format)
		if err != nil {
			return nil, err
		}
		return w.store(ctx, j, exportFilename(*req, w.now()), ContentType(req.Format), data, rows)
	case JobKindReportExport:
		rp := j.Payload.Report
		if rp == nil || w.reports == nil {
			return nil, errors.New("ekspor laporan tidak tersedia")
		}
		f, err := w.reports.Render(ctx, p, rp.ReportID, rp.Request)
		if err != nil {
			return nil, err
		}
		return w.store(ctx, j, f.Filename, f.ContentType, f.Data, f.RowCount)
	}
	return nil, fmt.Errorf("jenis pekerjaan %q tidak dikenal", j.Kind)
}

func (w *Worker) store(ctx context.Context, j *Job, filename, contentType string, data []byte, rows int) (*JobResult, error) {
	now := w.now()
	f := &StoredFile{Key: id.New(), FarmID: j.FarmID, UserID: j.UserID, Filename: filename, ContentType: contentType,
		Data: data, CreatedAt: now, ExpiresAt: now.Add(FileTTL)}
	if err := w.files.Put(ctx, f); err != nil {
		return nil, err
	}
	return &JobResult{FileKey: f.Key, Filename: filename, ContentType: contentType, Size: int64(len(data)), RowCount: rows}, nil
}

// Sweep: gagalkan pekerjaan running > 15 menit, tandai kedaluwarsa + hapus berkasnya, bersihkan berkas lewat
// masa simpan, dan siapkan baris periode terbuka (12 bulan terakhir) agar penutupan periode aman.
func (w *Worker) Sweep(ctx context.Context) {
	now := w.now()
	if n, err := w.jobs.SweepStale(ctx, now); err != nil {
		slog.Error("admintools: sapu pekerjaan macet gagal", "err", err)
	} else if n > 0 {
		slog.Warn("admintools: pekerjaan macet digagalkan", "jumlah", n)
	}
	keys, err := w.jobs.ExpireDone(ctx, now)
	if err != nil {
		slog.Error("admintools: tandai kedaluwarsa gagal", "err", err)
	}
	for _, k := range keys {
		if err := w.files.Delete(ctx, k); err != nil {
			slog.Error("admintools: hapus berkas gagal", "err", err)
		}
	}
	if _, err := w.files.Purge(ctx, now); err != nil {
		slog.Error("admintools: pembersihan berkas gagal", "err", err)
	}
	if w.periods != nil {
		if err := w.periods.EnsureOpenRowsAll(ctx, now, 12); err != nil {
			slog.Error("admintools: siapkan baris periode gagal", "err", err)
		}
	}
}
