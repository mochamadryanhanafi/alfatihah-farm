package admintools

import (
	"context"
	"encoding/json"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// Enum job_kind / job_status (§4).
const (
	JobKindExport       = "export"
	JobKindReportExport = "report_export"

	JobQueued    = "queued"
	JobRunning   = "running"
	JobSucceeded = "succeeded"
	JobFailed    = "failed"
	JobExpired   = "expired"

	// OutboxTopic adalah topik baris outbox milik modul ini; payload = {"job_id": "..."}.
	OutboxTopic = "admintools.job"

	// RunningLimit: pekerjaan running lebih lama dari ini dianggap gagal (§5.2).
	RunningLimit = 15 * time.Minute

	msgJobStale  = "Pekerjaan tidak selesai. Coba lagi."
	msgJobFailed = "Ekspor gagal diproses. Coba lagi beberapa saat lagi."
)

// JobOwner adalah snapshot pemilik pekerjaan agar pekerja latar menjalankan dengan izin yang sama persis
// seperti saat permintaan (tanpa rahasia: hanya id, nama, farm, daftar izin).
type JobOwner struct {
	UserID      string   `json:"user_id"`
	Name        string   `json:"name"`
	FarmID      string   `json:"farm_id"`
	Permissions []string `json:"permissions"`
}

// Principal memulihkan Principal pemilik.
func (o JobOwner) Principal() *auth.Principal {
	return &auth.Principal{UserID: o.UserID, Name: o.Name, FarmID: o.FarmID, Permissions: rbac.NewSet(o.Permissions...)}
}

func ownerOf(p *auth.Principal) JobOwner {
	return JobOwner{UserID: p.UserID, Name: p.Name, FarmID: p.FarmID, Permissions: p.Permissions.List()}
}

// ReportPayload adalah permintaan ekspor laporan di payload pekerjaan.
type ReportPayload struct {
	ReportID string              `json:"report_id"`
	Request  ReportExportRequest `json:"request"`
}

// JobPayload adalah isi kolom background_jobs.request.
type JobPayload struct {
	Owner  JobOwner       `json:"owner"`
	Export *ExportRequest `json:"export,omitempty"`
	Report *ReportPayload `json:"report,omitempty"`
}

// JobResult adalah hasil pekerjaan yang berhasil (berkas tersimpan di FileStore).
type JobResult struct {
	FileKey     string
	Filename    string
	ContentType string
	Size        int64
	RowCount    int
}

// Job adalah pekerjaan latar belakang (§5.2).
type Job struct {
	ID, FarmID, UserID string
	Kind, Status       string
	Progress           *int
	Payload            JobPayload
	Result             *JobResult
	ErrCode, ErrMsg    string
	CreatedAt          time.Time
	StartedAt          *time.Time
	FinishedAt         *time.Time
	ExpiresAt          *time.Time
}

// Effective menghitung status yang ditampilkan: succeeded yang masa simpannya lewat → expired; running yang
// melampaui RunningLimit → failed (internal).
func (j *Job) Effective(now time.Time) (status string, result *JobResult, errCode, errMsg string) {
	switch {
	case j.Status == JobSucceeded && j.ExpiresAt != nil && !now.Before(*j.ExpiresAt):
		return JobExpired, nil, "", ""
	case j.Status == JobRunning && j.StartedAt != nil && now.Sub(*j.StartedAt) > RunningLimit:
		return JobFailed, nil, string(apperr.CodeInternal), msgJobStale
	case j.Status == JobSucceeded:
		return JobSucceeded, j.Result, "", ""
	case j.Status == JobFailed:
		return JobFailed, nil, j.ErrCode, j.ErrMsg
	}
	return j.Status, nil, "", ""
}

// JobRepo adalah port penyimpanan pekerjaan. Antrean = tabel inti outbox.
type JobRepo interface {
	// Insert menyimpan pekerjaan (queued) DAN baris outbox dalam transaksi pemanggil.
	Insert(ctx context.Context, j *Job) error
	// Get hanya mengembalikan pekerjaan milik (farm, user); selain itu nil, nil.
	Get(ctx context.Context, farmID, userID, jobID string) (*Job, error)
	// Claim mengambil satu baris outbox topik OutboxTopic (FOR UPDATE SKIP LOCKED), menandainya diproses, dan
	// mengubah pekerjaannya queued → running. found=false: antrean kosong. found=true & job=nil: baris dilewati
	// (pekerjaan sudah tidak queued).
	Claim(ctx context.Context, now time.Time) (job *Job, found bool, err error)
	Succeed(ctx context.Context, jobID string, r JobResult, expires time.Time, now time.Time) error
	Fail(ctx context.Context, jobID, code, msg string, now time.Time) error
	// SweepStale menggagalkan pekerjaan running yang melewati batas; ExpireDone menandai succeeded kedaluwarsa
	// dan mengembalikan kunci berkasnya untuk dihapus.
	SweepStale(ctx context.Context, now time.Time) (int, error)
	ExpireDone(ctx context.Context, now time.Time) ([]string, error)
}

// JobService melayani GET /v1/jobs/{id}.
type JobService struct {
	repo JobRepo
	now  func() time.Time
}

// NewJobService membuat layanan.
func NewJobService(repo JobRepo) *JobService { return &JobService{repo: repo, now: time.Now} }

// SetClock mengganti jam (uji).
func (s *JobService) SetClock(now func() time.Time) { s.now = now }

// Get mengembalikan pekerjaan milik pemanggil; selain itu 404 (termasuk pemegang izin "*").
func (s *JobService) Get(ctx context.Context, p *auth.Principal, jobID string) (*Job, error) {
	if !id.Valid(jobID) {
		return nil, apperr.NotFound()
	}
	j, err := s.repo.Get(ctx, p.FarmID, p.UserID, jobID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if j == nil {
		return nil, apperr.NotFound()
	}
	return j, nil
}

// --- PostgreSQL -----------------------------------------------------------------

// JobStore memenuhi JobRepo di PostgreSQL.
type JobStore struct{ d *db.DB }

// NewJobStore membuat adaptor PostgreSQL untuk pekerjaan.
func NewJobStore(d *db.DB) *JobStore { return &JobStore{d: d} }

const selectJob = `SELECT id, farm_id, user_id, kind, status, progress_percent, request, result_file_key, result_filename,
	result_type, result_size, result_rows, error_code, error_message, created_at, started_at, finished_at, expires_at
	FROM background_jobs `

type rowScan interface{ Scan(...any) error }

func scanJob(r rowScan) (*Job, error) {
	var (
		j                               Job
		raw                             []byte
		fkey, fname, ftype, ecode, emsg *string
		fsize                           *int64
		frows                           *int
	)
	if err := r.Scan(&j.ID, &j.FarmID, &j.UserID, &j.Kind, &j.Status, &j.Progress, &raw, &fkey, &fname, &ftype, &fsize, &frows,
		&ecode, &emsg, &j.CreatedAt, &j.StartedAt, &j.FinishedAt, &j.ExpiresAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &j.Payload); err != nil {
		return nil, err
	}
	if fkey != nil {
		j.Result = &JobResult{FileKey: *fkey}
		if fname != nil {
			j.Result.Filename = *fname
		}
		if ftype != nil {
			j.Result.ContentType = *ftype
		}
		if fsize != nil {
			j.Result.Size = *fsize
		}
		if frows != nil {
			j.Result.RowCount = *frows
		}
	}
	if ecode != nil {
		j.ErrCode = *ecode
	}
	if emsg != nil {
		j.ErrMsg = *emsg
	}
	return &j, nil
}

func (s *JobStore) Insert(ctx context.Context, j *Job) error {
	q := s.d.Q(ctx)
	raw, err := json.Marshal(j.Payload)
	if err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `INSERT INTO background_jobs (id, farm_id, user_id, kind, status, request, created_at)
		VALUES ($1, $2, $3, $4, 'queued', $5, $6)`, j.ID, j.FarmID, j.UserID, j.Kind, raw, j.CreatedAt); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]string{"job_id": j.ID})
	_, err = q.Exec(ctx, `INSERT INTO outbox (id, farm_id, topic, payload) VALUES ($1, $2, $3, $4)`, id.New(), j.FarmID, OutboxTopic, payload)
	return err
}

func (s *JobStore) Get(ctx context.Context, farmID, userID, jobID string) (*Job, error) {
	j, err := scanJob(s.d.Q(ctx).QueryRow(ctx, selectJob+`WHERE id = $1 AND farm_id = $2 AND user_id = $3`, jobID, farmID, userID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return j, nil
}

func (s *JobStore) Claim(ctx context.Context, now time.Time) (*Job, bool, error) {
	var out *Job
	found := false
	err := s.d.InTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		var outboxID string
		var payload []byte
		err := q.QueryRow(ctx, `SELECT id, payload FROM outbox WHERE topic = $1 AND processed_at IS NULL
			ORDER BY created_at, id FOR UPDATE SKIP LOCKED LIMIT 1`, OutboxTopic).Scan(&outboxID, &payload)
		if err != nil {
			if db.IsNoRows(err) {
				return nil
			}
			return err
		}
		found = true
		// At-most-once: baris ditandai diproses saat diambil; pekerjaan yang macet ditangani SweepStale.
		if _, err := q.Exec(ctx, `UPDATE outbox SET processed_at = $2, attempts = attempts + 1 WHERE id = $1`, outboxID, now); err != nil {
			return err
		}
		var p struct {
			JobID string `json:"job_id"`
		}
		if err := json.Unmarshal(payload, &p); err != nil || !id.Valid(p.JobID) {
			return nil // payload rusak: lewati
		}
		j, err := scanJob(q.QueryRow(ctx, `UPDATE background_jobs SET status = 'running', started_at = $2
			WHERE id = $1 AND status = 'queued'
			RETURNING id, farm_id, user_id, kind, status, progress_percent, request, result_file_key, result_filename,
			result_type, result_size, result_rows, error_code, error_message, created_at, started_at, finished_at, expires_at`, p.JobID, now))
		if err != nil {
			if db.IsNoRows(err) {
				return nil
			}
			return err
		}
		out = j
		return nil
	})
	return out, found, err
}

func (s *JobStore) Succeed(ctx context.Context, jobID string, r JobResult, expires, now time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE background_jobs SET status = 'succeeded', progress_percent = 100, finished_at = $2, expires_at = $3,
			result_file_key = $4, result_filename = $5, result_type = $6, result_size = $7, result_rows = $8
		WHERE id = $1 AND status = 'running'`, jobID, now, expires, r.FileKey, r.Filename, r.ContentType, r.Size, r.RowCount)
	return err
}

func (s *JobStore) Fail(ctx context.Context, jobID, code, msg string, now time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE background_jobs SET status = 'failed', finished_at = $2, error_code = $3, error_message = $4
		WHERE id = $1 AND status IN ('running', 'queued')`, jobID, now, code, msg)
	return err
}

func (s *JobStore) SweepStale(ctx context.Context, now time.Time) (int, error) {
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE background_jobs SET status = 'failed', finished_at = $1, error_code = 'internal', error_message = $2
		WHERE status = 'running' AND started_at < $3`, now, msgJobStale, now.Add(-RunningLimit))
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (s *JobStore) ExpireDone(ctx context.Context, now time.Time) ([]string, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `UPDATE background_jobs SET status = 'expired'
		WHERE status = 'succeeded' AND expires_at <= $1 RETURNING coalesce(result_file_key, '')`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		if k != "" {
			keys = append(keys, k)
		}
	}
	return keys, rows.Err()
}
