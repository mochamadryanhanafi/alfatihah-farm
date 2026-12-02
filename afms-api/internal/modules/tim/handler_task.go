package tim

import (
	"net/http"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/httpx"
)

type taskListDTO struct {
	ID             string   `json:"id"`
	Number         string   `json:"number"`
	Title          string   `json:"title"`
	Status         string   `json:"status"`
	Category       *refDTO  `json:"category"`
	Date           string   `json:"date"`
	Pen            *refDTO  `json:"pen"`
	Block          *refDTO  `json:"block"`
	PIC            refDTO   `json:"pic"`
	StartedAt      *string  `json:"started_at"`
	CompletedAt    *string  `json:"completed_at"`
	IsOnTime       *bool    `json:"is_on_time"`
	AllowedActions []string `json:"allowed_actions"`
}

func placeRef(id, name string) *refDTO {
	if id == "" {
		return nil
	}
	return &refDTO{ID: id, Name: name}
}

func toTaskListDTO(t *Task) taskListDTO {
	return taskListDTO{ID: t.ID, Number: t.Number, Title: t.Title, Status: t.Status, Category: refPtr(t.Category), Date: t.Date,
		Pen: placeRef(t.PenID, t.PenName), Block: placeRef(t.BlockID, t.BlockName), PIC: refDTO{ID: t.PIC.ID, Name: t.PIC.Name},
		StartedAt: stampPtr(t.StartedAt), CompletedAt: stampPtr(t.CompletedAt), IsOnTime: t.IsOnTime, AllowedActions: t.Actions}
}

type assigneeDTO struct {
	EmployeeID string  `json:"employee_id"`
	Name       string  `json:"name"`
	Shift      *string `json:"shift"`
	Role       string  `json:"role"`
}

type noteActionDTO struct {
	ByName string  `json:"by_name"`
	At     string  `json:"at"`
	Note   *string `json:"note"`
}

type reasonActionDTO struct {
	ByName string `json:"by_name"`
	At     string `json:"at"`
	Reason string `json:"reason"`
}

type historyDTO struct {
	Event     string  `json:"event"`
	At        string  `json:"at"`
	ActorName string  `json:"actor_name"`
	Note      *string `json:"note"`
}

type taskDetailDTO struct {
	taskListDTO
	Description    *string          `json:"description"`
	Source         string           `json:"source"`
	Template       *refDTO          `json:"template"`
	Assignees      []assigneeDTO    `json:"assignees"`
	CreatedBy      *refDTO          `json:"created_by"`
	CompletionNote *string          `json:"completion_note"`
	ProofPhotoURL  *string          `json:"proof_photo_url"`
	Verification   *noteActionDTO   `json:"verification"`
	Rejection      *noteActionDTO   `json:"rejection"`
	Cancellation   *reasonActionDTO `json:"cancellation"`
	History        []historyDTO     `json:"history"`
	Version        int              `json:"version"`
}

func toTaskDetailDTO(t *Task) taskDetailDTO {
	d := taskDetailDTO{
		taskListDTO: toTaskListDTO(t), Description: strPtr(t.Description), Source: t.Source, Template: refPtr(t.Template),
		CreatedBy: refPtr(t.CreatedBy), CompletionNote: strPtr(t.CompletionNote), ProofPhotoURL: strPtr(t.ProofURL), Version: t.Version,
		Assignees: make([]assigneeDTO, 0, len(t.Assignees)), History: make([]historyDTO, 0, len(t.History)),
	}
	for _, a := range t.Assignees {
		d.Assignees = append(d.Assignees, assigneeDTO{EmployeeID: a.EmployeeID, Name: a.Name, Shift: strPtr(a.Shift), Role: a.Role})
	}
	for _, e := range t.History {
		d.History = append(d.History, historyDTO{Event: e.Event, At: stamp(e.At), ActorName: e.ActorName, Note: strPtr(e.Note)})
	}
	noteAct := func(a *TaskAction) *noteActionDTO {
		if a == nil {
			return nil
		}
		return &noteActionDTO{ByName: a.ByName, At: stamp(a.At), Note: strPtr(a.Note)}
	}
	d.Verification, d.Rejection = noteAct(t.Verification), noteAct(t.Rejection)
	if c := t.Cancellation; c != nil {
		d.Cancellation = &reasonActionDTO{ByName: c.ByName, At: stamp(c.At), Reason: c.Note}
	}
	return d
}

// ListTasks — GET /v1/tasks
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f := TaskFilter{Limit: lq.Limit, CategoryID: q.Get("category_id"), PenID: q.Get("pen_id"), EmployeeID: q.Get("employee_id"), Scope: q.Get("scope")}
	if f.Scope != "" && f.Scope != "mine" && f.Scope != "all" {
		return apperr.BadRequest("Parameter scope tidak dikenal.")
	}
	status, group := q.Get("status"), q.Get("status_group")
	if status != "" && group != "" {
		return apperr.BadRequest("Gunakan status atau status_group, tidak keduanya.")
	}
	switch {
	case status != "":
		for _, s := range strings.Split(status, ",") {
			if !taskStatuses[s] {
				return apperr.BadRequest("Parameter status tidak dikenal.")
			}
			f.Statuses = append(f.Statuses, s)
		}
		f.Desc = true
	case group == "" || group == "open":
		f.StatusGroup = "open"
	case group == "overdue" || group == "done" || group == "all":
		f.StatusGroup = group
	default:
		return apperr.BadRequest("Parameter status_group tidak dikenal.")
	}
	if f.StatusGroup == "done" || f.StatusGroup == "all" {
		f.Desc = true
	}
	switch lq.Sort {
	case "":
	case "date":
		f.Desc = false
	case "-date":
		f.Desc = true
	default:
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	if !lq.From.IsZero() {
		f.From, f.To = httpx.FormatDate(lq.From), httpx.FormatDate(lq.To)
	}
	var cur TaskCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	if lq.Cursor != "" {
		f.After = &cur
	}
	items, total, sum, err := h.svc.ListTasks(r.Context(), p, f)
	if err != nil {
		return err
	}
	items, pg := paginate(items, lq.Limit, total, func(t Task) any { return TaskCursor{D: t.Date, ID: t.ID} })
	if err := h.svc.FillTaskList(r.Context(), p, items); err != nil {
		return internal(err)
	}
	out := make([]taskListDTO, 0, len(items))
	for i := range items {
		out = append(out, toTaskListDTO(&items[i]))
	}
	return httpx.List(w, out, pg, map[string]int{"total_count": sum.Total, "done_count": sum.Done, "overdue_count": sum.Overdue,
		"not_done_count": sum.NotDone, "mine_open_count": sum.MineOpen})
}

// GetTask — GET /v1/tasks/{id}
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) error {
	t, err := h.svc.GetTask(r.Context(), principal(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toTaskDetailDTO(t))
}

type taskCreateReq struct {
	Source     opt[string]   `json:"source"`
	TemplateID opt[string]   `json:"template_id"`
	Title      opt[string]   `json:"title"`
	CategoryID opt[string]   `json:"category_id"`
	Date       opt[string]   `json:"date"`
	PIC        opt[string]   `json:"pic_employee_id"`
	Assistants opt[[]string] `json:"assistant_employee_ids"`
	PenID      opt[string]   `json:"pen_id"`
	BlockID    opt[string]   `json:"block_id"`
	Notes      opt[string]   `json:"notes"`
}

func (q taskCreateReq) input() TaskInput {
	return TaskInput{Source: q.Source.Opt, TemplateID: q.TemplateID.Opt, Title: q.Title.Opt, CategoryID: q.CategoryID.Opt, Date: q.Date.Opt,
		PICEmployeeID: q.PIC.Opt, AssistantIDs: q.Assistants.Opt, PenID: q.PenID.Opt, BlockID: q.BlockID.Opt, Notes: q.Notes.Opt}
}

type taskPatchReq struct {
	Version *int `json:"version"`
	taskCreateReq
}

// CreateTask — POST /v1/tasks (🔁)
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) error {
	var req taskCreateReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	t, err := h.svc.CreateTask(r.Context(), principal(r), req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toTaskDetailDTO(t))
}

// UpdateTask — PATCH /v1/tasks/{id}
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) error {
	var req taskPatchReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	version, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	t, err := h.svc.UpdateTask(r.Context(), principal(r), r.PathValue("id"), version, req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toTaskDetailDTO(t))
}

func (h *Handler) taskResult(w http.ResponseWriter, t *Task, err error) error {
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toTaskDetailDTO(t))
}

// StartTask — POST /v1/tasks/{id}/start (🔁)
func (h *Handler) StartTask(w http.ResponseWriter, r *http.Request) error {
	var body struct{}
	if err := decodeOptional(r, &body); err != nil {
		return err
	}
	t, err := h.svc.StartTask(r.Context(), principal(r), r.PathValue("id"))
	return h.taskResult(w, t, err)
}

// CompleteTask — POST /v1/tasks/{id}/complete (🔁)
func (h *Handler) CompleteTask(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		PhotoUploadID opt[string] `json:"photo_upload_id"`
		Note          opt[string] `json:"note"`
	}
	if err := decodeOptional(r, &req); err != nil {
		return err
	}
	t, err := h.svc.CompleteTask(r.Context(), principal(r), r.PathValue("id"), CompleteInput{PhotoUploadID: req.PhotoUploadID.Opt, Note: req.Note.Opt})
	return h.taskResult(w, t, err)
}

// VerifyTask — POST /v1/tasks/{id}/verify (🔁)
func (h *Handler) VerifyTask(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Note opt[string] `json:"note"`
	}
	if err := decodeOptional(r, &req); err != nil {
		return err
	}
	t, err := h.svc.VerifyTask(r.Context(), principal(r), r.PathValue("id"), req.Note.Opt)
	return h.taskResult(w, t, err)
}

// RejectTask — POST /v1/tasks/{id}/reject (🔁)
func (h *Handler) RejectTask(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Note string `json:"note"`
	}
	if err := decodeOptional(r, &req); err != nil {
		return err
	}
	t, err := h.svc.RejectTask(r.Context(), principal(r), r.PathValue("id"), req.Note)
	return h.taskResult(w, t, err)
}

// CancelTask — POST /v1/tasks/{id}/cancel (🔁)
func (h *Handler) CancelTask(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeOptional(r, &req); err != nil {
		return err
	}
	t, err := h.svc.CancelTask(r.Context(), principal(r), r.PathValue("id"), req.Reason)
	return h.taskResult(w, t, err)
}

// ReopenTask — POST /v1/tasks/{id}/reopen (🔁)
func (h *Handler) ReopenTask(w http.ResponseWriter, r *http.Request) error {
	var body struct{}
	if err := decodeOptional(r, &body); err != nil {
		return err
	}
	t, err := h.svc.ReopenTask(r.Context(), principal(r), r.PathValue("id"))
	return h.taskResult(w, t, err)
}
