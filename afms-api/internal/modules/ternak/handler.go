package ternak

import (
	"bytes"
	"encoding/json"
	"net/http"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service (tanpa aturan bisnis).
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Route adalah satu pasangan rute → handler. Method/Path HARUS sama dengan baris "Indeks endpoint"
// di docs/endpoints/02-ternak.md; metadata (izin, layar, 🔁) dipasang oleh app.wireDeps.Handle dari desain.
type Route struct {
	Method, Path string
	H            httpx.HandlerFunc
}

// Routes mengembalikan seluruh 33 rute modul ini.
func (h *Handler) Routes() []Route {
	return []Route{
		{"GET", "/v1/livestock", h.ListLivestock},
		{"GET", "/v1/livestock/resolve", h.Resolve},
		{"GET", "/v1/livestock/{id}", h.GetLivestock},
		{"PATCH", "/v1/livestock/{id}", h.UpdateLivestock},
		{"GET", "/v1/livestock/{id}/weighings", h.LivestockWeighings},
		{"GET", "/v1/livestock/{id}/health-records", h.LivestockHealth},
		{"GET", "/v1/livestock/{id}/movements", h.LivestockMovements},
		{"GET", "/v1/livestock/{id}/documents", h.LivestockDocuments},
		{"GET", "/v1/livestock-intakes", h.ListIntakes},
		{"POST", "/v1/livestock-intakes", h.CreateIntake},
		{"GET", "/v1/weighings", h.ListWeighings},
		{"GET", "/v1/weighings/overdue", h.ListOverdue},
		{"POST", "/v1/weighings", h.CreateWeighing},
		{"POST", "/v1/weighings/{id}/correct", h.CorrectWeighing},
		{"GET", "/v1/health-records", h.ListHealth},
		{"POST", "/v1/health-records", h.CreateHealth},
		{"GET", "/v1/health-records/{id}", h.GetHealth},
		{"POST", "/v1/health-records/{id}/mark-recovered", h.MarkRecovered},
		{"GET", "/v1/quarantines", h.ListQuarantines},
		{"GET", "/v1/quarantines/{id}", h.GetQuarantine},
		{"POST", "/v1/quarantines/{id}/end", h.EndQuarantine},
		{"GET", "/v1/livestock-exits", h.ListExits},
		{"POST", "/v1/livestock-exits", h.CreateExit},
		{"GET", "/v1/livestock-exits/{id}", h.GetExit},
		{"GET", "/v1/mortalities", h.ListMortalities},
		{"GET", "/v1/mortalities/defaults", h.MortalityDefaults},
		{"POST", "/v1/mortalities", h.CreateMortality},
		{"GET", "/v1/mortalities/{id}", h.GetMortality},
		{"POST", "/v1/mortalities/{id}/approve", h.ApproveMortality},
		{"GET", "/v1/lookups/livestock", h.LookupLivestock},
		{"GET", "/v1/lookups/breeds", h.LookupBreeds},
		{"GET", "/v1/lookups/treatment-types", h.LookupTreatmentTypes},
		{"GET", "/v1/lookups/health-complaints", h.LookupHealthComplaints},
		{"GET", "/v1/lookups/mortality-causes", h.LookupMortalityCauses},
	}
}

// --- util request -------------------------------------------------------------------

// jopt menangkap tiga keadaan field JSON: tidak dikirim, null, atau bernilai.
type jopt[T any] struct{ Opt[T] }

func (o *jopt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

func (o jopt[T]) opt() Opt[T] { return o.Opt }

// decodeOptional membaca body JSON bila ada; body kosong diterima (aksi tanpa body).
func decodeOptional(r *http.Request, dst any) error {
	if err := httpx.Decode(r, dst); err != nil {
		if e, ok := err.(*apperr.Error); ok && e.Message == "Body permintaan kosong." {
			return nil
		}
		return err
	}
	return nil
}

func writeList(w http.ResponseWriter, res *ListResult) error {
	return httpx.List(w, res.Data, res.Page, res.Summary)
}

func writeWrite(w http.ResponseWriter, status int, res *WriteResult) error {
	return httpx.JSONWithWarnings(w, status, res.Data, res.Warnings)
}

func principal(r *http.Request) *auth.Principal { return auth.From(r.Context()) }

func pathID(r *http.Request) string { return r.PathValue("id") }

// --- ternak --------------------------------------------------------------------------------

func (h *Handler) ListLivestock(w http.ResponseWriter, r *http.Request) error {
	var f LivestockFilter
	var err error
	if f.Status, err = qEnums(r, "status", statuses); err != nil {
		return err
	}
	f.Q = r.URL.Query().Get("q")
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if f.BlockID, err = qID(r, "block_id"); err != nil {
		return err
	}
	if f.Sex, err = qEnum(r, "sex", sexes); err != nil {
		return err
	}
	if f.BreedID, err = qID(r, "breed_id"); err != nil {
		return err
	}
	if f.SupplierID, err = qID(r, "supplier_id"); err != nil {
		return err
	}
	if f.Conditions, err = qEnums(r, "condition", conditions); err != nil {
		return err
	}
	if f.IsQuarantined, err = qBool(r, "is_quarantined"); err != nil {
		return err
	}
	if f.Sort, err = qEnum(r, "sort", map[string]bool{"eartag": true, "-last_weight_g": true, "-entry_date": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListLivestock(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

func (h *Handler) Resolve(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.ResolveEartag(r.Context(), principal(r), r.URL.Query().Get("eartag"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) GetLivestock(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetLivestock(r.Context(), principal(r), pathID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

type updateReq struct {
	Version       *int         `json:"version"`
	Eartag        jopt[string] `json:"eartag"`
	Sex           jopt[string] `json:"sex"`
	BreedID       jopt[string] `json:"breed_id"`
	BirthDate     jopt[string] `json:"birth_date"`
	EartagColor   jopt[string] `json:"eartag_color"`
	PhotoUploadID jopt[string] `json:"photo_upload_id"`
	Origin        jopt[string] `json:"origin"`
	SupplierID    jopt[string] `json:"supplier_id"`
	PartnerID     jopt[string] `json:"partner_id"`
	DamID         jopt[string] `json:"dam_id"`
	EntryDate     jopt[string] `json:"entry_date"`
	PurchasePrice jopt[int64]  `json:"purchase_price_amount"`
	Notes         jopt[string] `json:"notes"`
	// Dilarang diubah di endpoint ini: ditangkap agar pesannya khusus (400).
	PenID          jopt[any] `json:"pen_id"`
	BlockID        jopt[any] `json:"block_id"`
	Status         jopt[any] `json:"status"`
	Condition      jopt[any] `json:"condition"`
	InitialWeightG jopt[any] `json:"initial_weight_g"`
}

func (h *Handler) UpdateLivestock(w http.ResponseWriter, r *http.Request) error {
	var req updateReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if req.PenID.Set || req.BlockID.Set || req.Status.Set || req.Condition.Set || req.InitialWeightG.Set {
		return apperr.BadRequest("Kandang, blok, status, dan bobot tidak diubah di sini.")
	}
	if req.Version == nil {
		return apperr.Unprocessable(apperr.CodeValidationFailed, bannerInvalid,
			apperr.Field{Field: "version", Code: apperr.FieldRequired, Message: "Field version wajib diisi."})
	}
	d, err := h.svc.UpdateLivestock(r.Context(), principal(r), pathID(r), UpdateInput{Version: *req.Version,
		Eartag: req.Eartag.opt(), Sex: req.Sex.opt(), BreedID: req.BreedID.opt(), BirthDate: req.BirthDate.opt(), EartagColor: req.EartagColor.opt(),
		PhotoUploadID: req.PhotoUploadID.opt(), Origin: req.Origin.opt(), SupplierID: req.SupplierID.opt(), PartnerID: req.PartnerID.opt(),
		DamID: req.DamID.opt(), EntryDate: req.EntryDate.opt(), PurchasePrice: req.PurchasePrice.opt(), Notes: req.Notes.opt()})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) LivestockWeighings(w http.ResponseWriter, r *http.Request) error {
	inc, err := qBool(r, "include_superseded")
	if err != nil {
		return err
	}
	pg, err := parsePage(r, 50, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListLivestockWeighings(r.Context(), principal(r), pathID(r), inc != nil && *inc, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

func (h *Handler) LivestockHealth(w http.ResponseWriter, r *http.Request) error {
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListLivestockHealth(r.Context(), principal(r), pathID(r), pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

func (h *Handler) LivestockMovements(w http.ResponseWriter, r *http.Request) error {
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListLivestockMovements(r.Context(), principal(r), pathID(r), pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

func (h *Handler) LivestockDocuments(w http.ResponseWriter, r *http.Request) error {
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListLivestockDocuments(r.Context(), principal(r), pathID(r), pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

// --- ternak masuk ----------------------------------------------------------------------------

func (h *Handler) ListIntakes(w http.ResponseWriter, r *http.Request) error {
	var f IntakeFilter
	var err error
	if f.From, f.To, err = periodRange(r, h.svc.Now(), "this_month"); err != nil {
		return err
	}
	f.Q = r.URL.Query().Get("q")
	if f.SupplierID, err = qID(r, "supplier_id"); err != nil {
		return err
	}
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if f.Origin, err = qEnum(r, "origin", origins); err != nil {
		return err
	}
	if _, err = qEnum(r, "sort", map[string]bool{"-entry_date": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListIntakes(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

type intakeReq struct {
	Eartag         string `json:"eartag"`
	Sex            string `json:"sex"`
	BreedID        string `json:"breed_id"`
	BirthDate      string `json:"birth_date"`
	EartagColor    string `json:"eartag_color"`
	PhotoUploadID  string `json:"photo_upload_id"`
	Origin         string `json:"origin"`
	SupplierID     string `json:"supplier_id"`
	DamID          string `json:"dam_id"`
	PartnerID      string `json:"partner_id"`
	EntryDate      string `json:"entry_date"`
	InitialWeightG *int64 `json:"initial_weight_g"`
	PurchasePrice  *int64 `json:"purchase_price_amount"`
	PenID          string `json:"pen_id"`
	BlockID        string `json:"block_id"`
	Condition      string `json:"condition"`
	Notes          string `json:"notes"`
}

func (h *Handler) CreateIntake(w http.ResponseWriter, r *http.Request) error {
	var req intakeReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.CreateIntake(r.Context(), principal(r), IntakeInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, d)
}

// --- penimbangan --------------------------------------------------------------------------------

func (h *Handler) ListWeighings(w http.ResponseWriter, r *http.Request) error {
	var f WeighingFilter
	var err error
	today := h.svc.today()
	f.Date = today
	if s := r.URL.Query().Get("date"); s != "" {
		d, err := httpx.ParseDate(s)
		if err != nil || d.After(today) {
			return badParam("date")
		}
		f.Date = d
	}
	f.Q = r.URL.Query().Get("q")
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if f.BlockID, err = qID(r, "block_id"); err != nil {
		return err
	}
	if f.OfficerID, err = qID(r, "officer_id"); err != nil {
		return err
	}
	if f.IsUnusual, err = qBool(r, "is_unusual"); err != nil {
		return err
	}
	inc, err := qBool(r, "include_superseded")
	if err != nil {
		return err
	}
	f.IncludeSuperseded = inc != nil && *inc
	if _, err = qEnum(r, "sort", map[string]bool{"-created_at": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListWeighings(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

func (h *Handler) ListOverdue(w http.ResponseWriter, r *http.Request) error {
	var f OverdueFilter
	var err error
	f.Q = r.URL.Query().Get("q")
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if f.BlockID, err = qID(r, "block_id"); err != nil {
		return err
	}
	if f.Group, err = qEnum(r, "group", map[string]bool{"never": true, "late": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListOverdue(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

type weighingReq struct {
	Eartag    string `json:"eartag"`
	WeightG   *int64 `json:"weight_g"`
	Date      string `json:"date"`
	OfficerID string `json:"officer_id"`
	Notes     string `json:"notes"`
}

func (h *Handler) CreateWeighing(w http.ResponseWriter, r *http.Request) error {
	var req weighingReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, err := h.svc.CreateWeighing(r.Context(), principal(r), WeighingInput(req))
	if err != nil {
		return err
	}
	return writeWrite(w, http.StatusCreated, res)
}

type correctReq struct {
	NewWeightG *int64 `json:"new_weight_g"`
	Reason     string `json:"reason"`
}

func (h *Handler) CorrectWeighing(w http.ResponseWriter, r *http.Request) error {
	var req correctReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, err := h.svc.CorrectWeighing(r.Context(), principal(r), pathID(r), req.NewWeightG, req.Reason)
	if err != nil {
		return err
	}
	return writeWrite(w, http.StatusCreated, res)
}

// --- kesehatan & karantina -------------------------------------------------------------------------

func (h *Handler) ListHealth(w http.ResponseWriter, r *http.Request) error {
	var f HealthFilter
	var err error
	if f.From, f.To, err = periodRange(r, h.svc.Now(), "this_month"); err != nil {
		return err
	}
	f.Q = r.URL.Query().Get("q")
	if f.LivestockID, err = qID(r, "livestock_id"); err != nil {
		return err
	}
	if f.TreatmentTypeID, err = qID(r, "treatment_type_id"); err != nil {
		return err
	}
	if f.StatusAfter, err = qEnum(r, "status_after", hStatuses); err != nil {
		return err
	}
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if f.OfficerID, err = qID(r, "officer_id"); err != nil {
		return err
	}
	if _, err = qEnum(r, "sort", map[string]bool{"-date": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListHealth(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

type healthReq struct {
	Date              string   `json:"date"`
	Eartags           []string `json:"eartags"`
	TreatmentTypeID   string   `json:"treatment_type_id"`
	Complaint         string   `json:"complaint"`
	Action            string   `json:"action"`
	MedicineItemID    string   `json:"medicine_item_id"`
	Dose              string   `json:"dose"`
	OfficerID         string   `json:"officer_id"`
	StatusAfter       string   `json:"status_after"`
	QuarantinePenID   string   `json:"quarantine_pen_id"`
	QuarantineBlockID string   `json:"quarantine_block_id"`
	ResultNotes       string   `json:"result_notes"`
}

func (h *Handler) CreateHealth(w http.ResponseWriter, r *http.Request) error {
	var req healthReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.CreateHealth(r.Context(), principal(r), HealthInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, d)
}

func (h *Handler) GetHealth(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetHealth(r.Context(), principal(r), pathID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) MarkRecovered(w http.ResponseWriter, r *http.Request) error {
	if err := decodeOptional(r, &struct{}{}); err != nil {
		return err
	}
	d, err := h.svc.MarkRecovered(r.Context(), principal(r), pathID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) ListQuarantines(w http.ResponseWriter, r *http.Request) error {
	var f QuarantineFilter
	var err error
	if f.Status, err = qEnums(r, "status", qStatuses); err != nil {
		return err
	}
	if f.LivestockID, err = qID(r, "livestock_id"); err != nil {
		return err
	}
	f.Q = r.URL.Query().Get("q")
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if f.BlockID, err = qID(r, "block_id"); err != nil {
		return err
	}
	if _, err = qEnum(r, "sort", map[string]bool{"-start_date": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListQuarantines(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

func (h *Handler) GetQuarantine(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetQuarantine(r.Context(), principal(r), pathID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

type endReq struct {
	EndDate            string `json:"end_date"`
	IsHealthCleared    *bool  `json:"is_health_cleared"`
	Destination        string `json:"destination"`
	DestinationPenID   string `json:"destination_pen_id"`
	DestinationBlockID string `json:"destination_block_id"`
	Notes              string `json:"notes"`
}

func (h *Handler) EndQuarantine(w http.ResponseWriter, r *http.Request) error {
	var req endReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.EndQuarantine(r.Context(), principal(r), pathID(r), EndInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

// --- keluar & kematian -------------------------------------------------------------------------------

func (h *Handler) ListExits(w http.ResponseWriter, r *http.Request) error {
	var f ExitFilter
	var err error
	if f.From, f.To, err = periodRange(r, h.svc.Now(), "this_month"); err != nil {
		return err
	}
	f.Q = r.URL.Query().Get("q")
	if f.Categories, err = qEnums(r, "category", exitCats); err != nil {
		return err
	}
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if _, err = qEnum(r, "sort", map[string]bool{"-date": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListExits(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

type exitReq struct {
	LivestockID string `json:"livestock_id"`
	Category    string `json:"category"`
	ExitDate    string `json:"exit_date"`
	ExitWeightG *int64 `json:"exit_weight_g"`
	Destination string `json:"destination"`
	Notes       string `json:"notes"`
}

func (h *Handler) CreateExit(w http.ResponseWriter, r *http.Request) error {
	var req exitReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.CreateExit(r.Context(), principal(r), ExitInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, d)
}

func (h *Handler) GetExit(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetExit(r.Context(), principal(r), pathID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) ListMortalities(w http.ResponseWriter, r *http.Request) error {
	var f MortalityFilter
	var err error
	if f.From, f.To, err = periodRange(r, h.svc.Now(), "this_month"); err != nil {
		return err
	}
	if f.Status, err = qEnums(r, "status", mStatuses); err != nil {
		return err
	}
	f.Q = r.URL.Query().Get("q")
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if _, err = qEnum(r, "sort", map[string]bool{"-date": true}); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.ListMortalities(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}

func (h *Handler) MortalityDefaults(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.MortalityDefaults(r.Context(), principal(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

type mortalityReq struct {
	Date          string `json:"date"`
	Eartag        string `json:"eartag"`
	DeathWeightG  *int64 `json:"death_weight_g"`
	PricePerKg    *int64 `json:"price_per_kg_amount"`
	Cause         string `json:"cause"`
	OfficerID     string `json:"officer_id"`
	PhotoUploadID string `json:"photo_upload_id"`
	Notes         string `json:"notes"`
}

func (h *Handler) CreateMortality(w http.ResponseWriter, r *http.Request) error {
	var req mortalityReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.CreateMortality(r.Context(), principal(r), MortalityInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, d)
}

func (h *Handler) GetMortality(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetMortality(r.Context(), principal(r), pathID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) ApproveMortality(w http.ResponseWriter, r *http.Request) error {
	if err := decodeOptional(r, &struct{}{}); err != nil {
		return err
	}
	d, err := h.svc.ApproveMortality(r.Context(), principal(r), pathID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

// --- lookup ---------------------------------------------------------------------------------------------

func (h *Handler) lookupSimple(table string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		pg, err := parsePage(r, 20, 100)
		if err != nil {
			return err
		}
		res, err := h.svc.LookupSimple(r.Context(), principal(r), table, r.URL.Query().Get("q"), pg)
		if err != nil {
			return err
		}
		return writeList(w, res)
	}
}

func (h *Handler) LookupBreeds(w http.ResponseWriter, r *http.Request) error {
	return h.lookupSimple("breeds")(w, r)
}
func (h *Handler) LookupTreatmentTypes(w http.ResponseWriter, r *http.Request) error {
	return h.lookupSimple("treatment_types")(w, r)
}
func (h *Handler) LookupHealthComplaints(w http.ResponseWriter, r *http.Request) error {
	return h.lookupSimple("health_complaints")(w, r)
}

// LookupMortalityCauses — saran penyebab kematian (master Penyebab Kematian); form tetap mengirim teks bebas.
func (h *Handler) LookupMortalityCauses(w http.ResponseWriter, r *http.Request) error {
	return h.lookupSimple("mortality_causes")(w, r)
}

func (h *Handler) LookupLivestock(w http.ResponseWriter, r *http.Request) error {
	f := LivestockLookupFilter{Q: r.URL.Query().Get("q"), Status: StatusActive}
	var err error
	if s, err := qEnum(r, "status", statuses); err != nil {
		return err
	} else if s != "" {
		f.Status = s
	}
	if f.Sex, err = qEnum(r, "sex", sexes); err != nil {
		return err
	}
	if f.PenID, err = qID(r, "pen_id"); err != nil {
		return err
	}
	if f.ExcludeID, err = qID(r, "exclude_id"); err != nil {
		return err
	}
	if f.IsQuarantined, err = qBool(r, "is_quarantined"); err != nil {
		return err
	}
	pg, err := parsePage(r, 20, 100)
	if err != nil {
		return err
	}
	res, err := h.svc.LookupLivestock(r.Context(), principal(r), f, pg)
	if err != nil {
		return err
	}
	return writeList(w, res)
}
