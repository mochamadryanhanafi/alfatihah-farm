package home

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// Sumber pemindaian (hanya memilih kalimat 404).
const (
	ScanCamera = "camera"
	ScanManual = "manual"
)

// BlockScanResult adalah isi `data` GET /v1/scan/resolve (docs/endpoints/01-inti-umum.md §4.10). Tanpa uang.
type BlockScanResult struct {
	ID             string   `json:"id"`
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Pen            refPair  `json:"pen"`
	Capacity       int      `json:"capacity"`
	OccupiedCount  int      `json:"occupied_count"`
	RemainingCount int      `json:"remaining_count"`
	IsFull         bool     `json:"is_full"`
	TotalWeightG   int64    `json:"total_weight_g"`
	WeighedCount   int      `json:"weighed_count"`
	AvgWeightG     *int64   `json:"avg_weight_g"`
	MaxWeightG     *int64   `json:"max_weight_g"`
	MinWeightG     *int64   `json:"min_weight_g"`
	LastWeighedOn  *string  `json:"last_weighed_on"`
	MaleCount      int      `json:"male_count"`
	FemaleCount    int      `json:"female_count"`
	SickCount      int      `json:"sick_count"`
	QuarantinedCnt int      `json:"quarantined_count"`
	AllowedActions []string `json:"allowed_actions"`
}

// ResolveBlock — GET /v1/scan/resolve. code di-trim + huruf besar; pencocokan hanya pada blok aktif farm aktif
// (blok farm lain → 404). Blok kosong tetap 200 (hitungan 0, bobot null).
func (s *Service) ResolveBlock(ctx context.Context, p *auth.Principal, code, source string) (*BlockScanResult, error) {
	switch source {
	case "", ScanCamera, ScanManual:
	default:
		return nil, apperr.BadRequest("Parameter source tidak valid.")
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	switch n := utf8.RuneCountInString(code); {
	case n < 1:
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Kode blok wajib diisi.",
			apperr.Field{Field: "code", Code: "required", Message: "Kode blok wajib diisi."})
	case n > 64:
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Kode blok maksimal 64 karakter.", // ⚠ copy usulan
			apperr.Field{Field: "code", Code: "too_large", Message: "Kode blok maksimal 64 karakter."})
	}
	var out BlockScanResult
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		var cap int
		err := q.QueryRow(ctx, `SELECT b.id::text, b.code, b.name, pe.id::text, pe.name, b.capacity
			FROM blocks b JOIN pens pe ON pe.id = b.pen_id AND pe.is_active
			WHERE b.farm_id = $1 AND b.is_active AND upper(b.code) = $2`, p.FarmID, code).
			Scan(&out.ID, &out.Code, &out.Name, &out.Pen.ID, &out.Pen.Name, &cap)
		if db.IsNoRows(err) {
			return scanNotFound(code, source)
		}
		if err != nil {
			return err
		}
		out.Capacity = cap
		var last *time.Time
		if err := q.QueryRow(ctx, `SELECT count(*), coalesce(sum(l.last_weight_g), 0)::bigint, count(l.last_weight_g),
				round(avg(l.last_weight_g))::bigint, max(l.last_weight_g), min(l.last_weight_g), max(l.last_weighed_on),
				count(*) FILTER (WHERE l.sex = 'male'), count(*) FILTER (WHERE l.sex = 'female'),
				count(*) FILTER (WHERE l.condition = 'sick'), count(*) FILTER (WHERE l.is_quarantined)
			FROM livestock l WHERE l.farm_id = $1 AND l.status = 'active' AND l.block_id = $2`, p.FarmID, out.ID).
			Scan(&out.OccupiedCount, &out.TotalWeightG, &out.WeighedCount, &out.AvgWeightG, &out.MaxWeightG, &out.MinWeightG, &last,
				&out.MaleCount, &out.FemaleCount, &out.SickCount, &out.QuarantinedCnt); err != nil {
			return err
		}
		if last != nil {
			d := httpx.FormatDate(*last)
			out.LastWeighedOn = &d
		}
		return nil
	})
	if err != nil {
		return nil, internal(err)
	}
	out.RemainingCount = max(out.Capacity-out.OccupiedCount, 0)
	out.IsFull = out.OccupiedCount > 0 && out.OccupiedCount >= out.Capacity
	out.AllowedActions = []string{}
	if p.Can("farm.view") {
		out.AllowedActions = append(out.AllowedActions, "view_block")
	}
	return &out, nil
}

func scanNotFound(code, source string) error {
	e := apperr.NotFound()
	if source == ScanManual {
		e.Message = "Blok “" + code + "” tidak ditemukan."
	} else {
		e.Message = "Kode “" + code + "” bukan QR blok kandang."
	}
	return e
}
