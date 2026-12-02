package tim

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service untuk seluruh endpoint modul Tim Kandang.
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mendaftarkan semua rute modul. handle = wireDeps.Handle (metadata rute — izin, layar, 🔁 — diambil dari desain).
func (h *Handler) Register(handle func(method, path string, h httpx.HandlerFunc)) {
	handle("GET", "/v1/employees", h.ListEmployees)
	handle("POST", "/v1/employees", h.CreateEmployee)
	handle("GET", "/v1/employees/{id}", h.GetEmployee)
	handle("PATCH", "/v1/employees/{id}", h.UpdateEmployee)

	handle("GET", "/v1/tasks", h.ListTasks)
	handle("POST", "/v1/tasks", h.CreateTask)
	handle("GET", "/v1/tasks/{id}", h.GetTask)
	handle("PATCH", "/v1/tasks/{id}", h.UpdateTask)
	handle("POST", "/v1/tasks/{id}/start", h.StartTask)
	handle("POST", "/v1/tasks/{id}/complete", h.CompleteTask)
	handle("POST", "/v1/tasks/{id}/verify", h.VerifyTask)
	handle("POST", "/v1/tasks/{id}/reject", h.RejectTask)
	handle("POST", "/v1/tasks/{id}/cancel", h.CancelTask)
	handle("POST", "/v1/tasks/{id}/reopen", h.ReopenTask)

	handle("GET", "/v1/employee-transfers", h.ListTransfers)
	handle("POST", "/v1/employee-transfers", h.CreateTransfer)

	handle("GET", "/v1/performance", h.ListPerformance)
	handle("GET", "/v1/performance/{id}", h.GetPerformance)
	handle("POST", "/v1/performance/{id}/notes", h.CreatePerformanceNote)

	handle("GET", "/v1/payrolls", h.ListPayrolls)
	handle("GET", "/v1/payrolls/{id}", h.GetPayroll)
	handle("POST", "/v1/payrolls/{id}/approve", h.ApprovePayroll)
	handle("POST", "/v1/payrolls/{id}/pay", h.PayPayroll)

	handle("GET", "/v1/lookups/employees", h.LookupEmployees)
	handle("GET", "/v1/lookups/positions", h.LookupPositions)
	handle("GET", "/v1/lookups/task-templates", h.LookupTaskTemplates)
	handle("GET", "/v1/lookups/task-categories", h.LookupTaskCategories)
}

// --- util DTO & request -------------------------------------------------------------------

type refDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func refPtr(r *Ref) *refDTO {
	if r == nil {
		return nil
	}
	return &refDTO{ID: r.ID, Name: r.Name}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func stampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := stamp(*t)
	return &s
}

// paginate memotong hasil limit+1 menjadi satu halaman dan membuat kursor dari butir terakhir.
func paginate[T any](items []T, limit, total int, cur func(T) any) ([]T, httpx.Page) {
	pg := httpx.Page{Total: total}
	if len(items) > limit {
		items = items[:limit]
		next := httpx.EncodeCursor(cur(items[limit-1]))
		pg.NextCursor, pg.HasMore = &next, true
	}
	if items == nil {
		items = []T{}
	}
	return items, pg
}

// opt menangkap tiga keadaan field JSON: tidak dikirim, null, atau bernilai.
type opt[T any] struct{ Opt[T] }

func (o *opt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

// decodeOptional membaca body JSON bila ada (aksi dengan body `{}` boleh tanpa body).
func decodeOptional(r *http.Request, dst any) error {
	if r.Body == nil || r.ContentLength == 0 {
		return nil
	}
	return httpx.Decode(r, dst)
}

func requireVersion(v *int) (int, error) {
	if v == nil {
		return 0, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "version", Code: apperr.FieldRequired, Message: "Field version wajib diisi."})
	}
	return *v, nil
}

func principal(r *http.Request) *auth.Principal { return auth.From(r.Context()) }

func datePtr(s string) *string { return strPtr(s) }

func lower(s string) string { return strings.ToLower(s) }
