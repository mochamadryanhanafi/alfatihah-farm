package ternak

import (
	"math"
	"time"

	"afms-api/internal/platform/auth"
)

// Bentuk JSON respons (DTO), terpisah dari baris domain. Field uang bertipe *nullInt/pointer + omitempty
// dan hanya diisi bila peminta berhak (docs/API-CONVENTIONS.md §8).

// nullInt menulis angka atau null; dipakai field 💰 yang "null bila belum ada, hilang bila tak berizin".
type nullInt struct{ v *int64 }

func (n nullInt) MarshalJSON() ([]byte, error) {
	if n.v == nil {
		return []byte("null"), nil
	}
	return []byte(itoa(*n.v)), nil
}

func itoa(v int64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
		if v == 0 {
			break
		}
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

type locationView struct {
	PenID             string  `json:"pen_id"`
	PenName           string  `json:"pen_name"`
	BlockID           *string `json:"block_id"`
	BlockCode         *string `json:"block_code"`
	IsQuarantineBlock bool    `json:"is_quarantine_block"`
}

func placeView(p Place) *locationView {
	if p.IsZero() {
		return nil
	}
	return &locationView{PenID: p.PenID, PenName: p.PenName, BlockID: nilStr(p.BlockID), BlockCode: nilStr(p.BlockCode), IsQuarantineBlock: p.Quarantine}
}

type refView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func refV(r Ref) *refView {
	if r.ID == "" && r.Name == "" {
		return nil
	}
	return &refView{ID: r.ID, Name: r.Name}
}

func refVal(r Ref) refView { return refView{ID: r.ID, Name: r.Name} }

type livestockRefView struct {
	ID        string        `json:"id"`
	Eartag    string        `json:"eartag"`
	Sex       string        `json:"sex"`
	BreedName *string       `json:"breed_name"`
	Status    string        `json:"status"`
	Location  *locationView `json:"location"`
}

func lrefView(l LRef) livestockRefView {
	return livestockRefView{ID: l.ID, Eartag: l.Eartag, Sex: l.Sex, BreedName: nilStr(l.Breed), Status: l.Status, Location: placeView(l.Loc)}
}

func lrefPtr(l LRef) *livestockRefView { v := lrefView(l); return &v }

// --- ternak ----------------------------------------------------------------------------

type livestockItemView struct {
	livestockRefView
	Condition     string  `json:"condition"`
	IsQuarantined bool    `json:"is_quarantined"`
	LastWeightG   *int64  `json:"last_weight_g"`
	ExitDate      *string `json:"exit_date"`
}

func livestockItem(l *Livestock) livestockItemView {
	return livestockItemView{livestockRefView: lrefView(l.LRef), Condition: l.Condition, IsQuarantined: l.IsQuarantined,
		LastWeightG: l.LastWeightG, ExitDate: dateStr(l.ExitDate)}
}

type damView struct {
	ID     string `json:"id"`
	Eartag string `json:"eartag"`
}

type exitBriefView struct {
	ExitID      string  `json:"exit_id"`
	Category    string  `json:"category"`
	Date        *string `json:"date"`
	ExitWeightG *int64  `json:"exit_weight_g"`
	Cause       *string `json:"cause"`
}

type livestockDetailView struct {
	livestockItemView
	PhotoURL            *string        `json:"photo_url"`
	Breed               *refView       `json:"breed"`
	BirthDate           *string        `json:"birth_date"`
	EartagColor         *string        `json:"eartag_color"`
	Origin              string         `json:"origin"`
	Supplier            *refView       `json:"supplier"`
	Partner             *refView       `json:"partner"`
	Dam                 *damView       `json:"dam"`
	EntryDate           string         `json:"entry_date"`
	InitialWeightG      int64          `json:"initial_weight_g"`
	LastWeighedOn       *string        `json:"last_weighed_on"`
	WeightGainG         int64          `json:"weight_gain_g"`
	ADG                 *float64       `json:"adg_g_per_day"`
	LocatedSince        *string        `json:"located_since"`
	ActiveQuarantineID  *string        `json:"active_quarantine_id"`
	CurrentActivities   []activityView `json:"current_activities"`
	Notes               *string        `json:"notes"`
	PurchasePriceAmount *nullInt       `json:"purchase_price_amount,omitempty"`
	AccumulatedCostAmt  *nullInt       `json:"accumulated_cost_amount,omitempty"`
	Exit                *exitBriefView `json:"exit"`
	Version             int            `json:"version"`
	AllowedActions      []string       `json:"allowed_actions"`
}

// activityView adalah satu dokumen yang sedang memakai ternak.
type activityView struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Number string `json:"number"`
	Status string `json:"status"`
	Date   string `json:"date"`
}

// adgOf = (bobot terakhir − awal) / hari sejak masuk sampai timbang terakhir; null bila belum ada timbang rutin.
func adgOf(l *Livestock) *float64 {
	if l.LastWeightG == nil || l.LastWeighedOn == nil {
		return nil
	}
	days := ageDays(l.EntryDate, *l.LastWeighedOn)
	if days <= 0 {
		return nil
	}
	v := math.Round(float64(*l.LastWeightG-l.InitialWeightG) / float64(days))
	return &v
}

func gainOf(l *Livestock) int64 {
	if l.LastWeightG == nil {
		return 0
	}
	return *l.LastWeightG - l.InitialWeightG
}

func livestockDetail(p *auth.Principal, l *Livestock, actions []string) livestockDetailView {
	d := livestockDetailView{
		livestockItemView: livestockItem(l),
		PhotoURL:          nilStr(l.PhotoURL), Breed: refV(Ref{ID: l.BreedID, Name: l.Breed}), BirthDate: dateStr(l.BirthDate),
		EartagColor: nilStr(l.EartagColor), Origin: l.Origin, EntryDate: dateStrV(l.EntryDate), InitialWeightG: l.InitialWeightG,
		LastWeighedOn: dateStr(l.LastWeighedOn), WeightGainG: gainOf(l), ADG: adgOf(l), LocatedSince: dateStr(l.LocatedSince),
		ActiveQuarantineID: nilStr(l.ActiveQuarantineID), Notes: nilStr(l.Notes), Version: l.Version, AllowedActions: actions,
	}
	d.CurrentActivities = make([]activityView, 0, len(l.Activities))
	for _, a := range l.Activities {
		d.CurrentActivities = append(d.CurrentActivities, activityView{Kind: a.Kind, ID: a.ID, Number: a.Number, Status: a.Status, Date: dateStrV(a.Date)})
	}
	if l.SupplierID != "" {
		d.Supplier = &refView{ID: l.SupplierID, Name: l.SupplierName}
	}
	if l.PartnerID != "" {
		d.Partner = &refView{ID: l.PartnerID, Name: l.PartnerName}
	}
	if l.DamID != "" {
		d.Dam = &damView{ID: l.DamID, Eartag: l.DamEartag}
	}
	if l.ExitID != "" {
		d.Exit = &exitBriefView{ExitID: l.ExitID, Category: l.ExitCategory, Date: dateStr(l.ExitDate), ExitWeightG: l.ExitWeightG, Cause: nilStr(l.ExitCause)}
	}
	if p.CanSeeMoney() {
		d.PurchasePriceAmount = &nullInt{l.PurchasePrice}
		acc := int64(0)
		if l.AccumulatedCost != nil {
			acc = *l.AccumulatedCost
		}
		d.AccumulatedCostAmt = &nullInt{&acc}
	}
	return d
}

// --- penimbangan ------------------------------------------------------------------------

type correctionView struct {
	ReplacesID  string  `json:"replaces_id"`
	PreviousG   *int64  `json:"previous_weight_g"`
	Reason      string  `json:"reason"`
	CorrectedBy refView `json:"corrected_by"`
	CorrectedAt string  `json:"corrected_at"`
}

type weighingView struct {
	ID             string            `json:"id"`
	Livestock      *livestockRefView `json:"livestock,omitempty"`
	Date           string            `json:"date"`
	Type           string            `json:"type"`
	WeightG        int64             `json:"weight_g"`
	PreviousG      *int64            `json:"previous_weight_g"`
	DeltaG         *int64            `json:"delta_weight_g"`
	DeltaPercent   *float64          `json:"delta_percent"`
	IsUnusual      bool              `json:"is_unusual"`
	State          string            `json:"correction_state"`
	Correction     *correctionView   `json:"correction"`
	Officer        refView           `json:"officer"`
	Notes          *string           `json:"notes"`
	CreatedAt      string            `json:"created_at"`
	AllowedActions []string          `json:"allowed_actions"`
}

// deltaOf menghitung selisih dan persen (1 desimal) terhadap bobot sebelumnya.
func deltaOf(w, prev *int64) (*int64, *float64) {
	if w == nil || prev == nil || *prev <= 0 {
		return nil, nil
	}
	d := *w - *prev
	pc := round1(float64(d) * 100 / float64(*prev))
	return &d, &pc
}

func weighingV(w *Weighing, actions []string) weighingView {
	wg := w.WeightG
	d, pc := deltaOf(&wg, w.PreviousG)
	v := weighingView{ID: w.ID, Date: dateStrV(w.Date), Type: w.Type, WeightG: w.WeightG, PreviousG: w.PreviousG, DeltaG: d, DeltaPercent: pc,
		IsUnusual: w.IsUnusual, State: w.State, Officer: refView{ID: w.OfficerID, Name: w.OfficerName}, Notes: nilStr(w.Notes),
		CreatedAt: stamp(w.CreatedAt), AllowedActions: actions}
	if w.Livestock != nil {
		v.Livestock = lrefPtr(*w.Livestock)
	}
	if w.CorrectsID != "" && w.State == "corrected" {
		v.Correction = &correctionView{ReplacesID: w.CorrectsID, PreviousG: w.CorrectsWeightG, Reason: w.Reason,
			CorrectedBy: refVal(w.CorrectedBy), CorrectedAt: stamp(w.CreatedAt)}
	}
	return v
}

type overdueView struct {
	Livestock     livestockRefView `json:"livestock"`
	LastWeightG   *int64           `json:"last_weight_g"`
	LastWeighedOn *string          `json:"last_weighed_on"`
	DaysSinceLast *int             `json:"days_since_last_weighing"`
}

// --- kesehatan --------------------------------------------------------------------------

type healthItemView struct {
	ID            string            `json:"id"`
	Date          string            `json:"date"`
	TreatmentType refView           `json:"treatment_type"`
	Complaint     *string           `json:"complaint"`
	Action        *string           `json:"action"`
	Medicine      *refView          `json:"medicine"`
	Dose          *string           `json:"dose"`
	ResultNotes   *string           `json:"result_notes"`
	Livestock     *livestockRefView `json:"livestock,omitempty"`
	Officer       refView           `json:"officer"`
	StatusAfter   string            `json:"status_after"`
	IsRecovered   bool              `json:"is_recovered"`
}

func healthItem(h *Health, withLivestock bool) healthItemView {
	v := healthItemView{ID: h.ID, Date: dateStrV(h.Date), TreatmentType: refVal(h.TreatmentType), Complaint: nilStr(h.Complaint),
		Action: nilStr(h.Action), Medicine: refV(h.Medicine), Dose: nilStr(h.Dose), ResultNotes: nilStr(h.ResultNotes),
		Officer: refVal(h.Officer), StatusAfter: h.StatusAfter, IsRecovered: h.IsRecovered}
	if withLivestock {
		v.Livestock = lrefPtr(h.Livestock)
	}
	return v
}

type quarantineLinkView struct {
	ID       string        `json:"id"`
	Location *locationView `json:"location"`
}

type healthDetailView struct {
	healthItemView
	Quarantine     *quarantineLinkView `json:"quarantine"`
	RecoveredAt    *string             `json:"recovered_at"`
	RecoveredBy    *refView            `json:"recovered_by"`
	RecordedBy     refView             `json:"recorded_by"`
	CreatedAt      string              `json:"created_at"`
	AllowedActions []string            `json:"allowed_actions"`
}

func healthDetail(h *Health, actions []string) healthDetailView {
	d := healthDetailView{healthItemView: healthItem(h, true), RecordedBy: refVal(h.RecordedBy), CreatedAt: stamp(h.CreatedAt), RecoveredBy: refV(h.RecoveredBy), AllowedActions: actions}
	if h.QuarantineID != "" {
		d.Quarantine = &quarantineLinkView{ID: h.QuarantineID, Location: placeView(h.QuarantineLoc)}
	}
	if h.RecoveredAt != nil {
		s := stamp(*h.RecoveredAt)
		d.RecoveredAt = &s
	}
	return d
}

type healthCreatedView struct {
	ID            string              `json:"id"`
	Date          string              `json:"date"`
	Livestock     livestockRefView    `json:"livestock"`
	TreatmentType refView             `json:"treatment_type"`
	StatusAfter   string              `json:"status_after"`
	IsRecovered   bool                `json:"is_recovered"`
	Quarantine    *quarantineLinkView `json:"quarantine"`
}

type numberRef struct {
	ID     string `json:"id"`
	Number string `json:"number"`
}

// --- karantina --------------------------------------------------------------------------

type lastHealthView struct {
	ID            string   `json:"id"`
	Date          string   `json:"date"`
	TreatmentType refView  `json:"treatment_type"`
	Action        *string  `json:"action"`
	Medicine      *refView `json:"medicine"`
	Dose          *string  `json:"dose"`
	ResultNotes   *string  `json:"result_notes"`
}

type quarantineView struct {
	ID                 string           `json:"id"`
	Status             string           `json:"status"`
	Source             string           `json:"source"`
	Livestock          livestockRefView `json:"livestock"`
	QuarantineLocation *locationView    `json:"quarantine_location"`
	OriginLocation     *locationView    `json:"origin_location"`
	StartDate          string           `json:"start_date"`
	EndDate            *string          `json:"end_date"`
	DurationDays       int              `json:"duration_days"`
	Complaint          *string          `json:"complaint"`
	LastHealthRecord   *lastHealthView  `json:"last_health_record"`
	Officer            *refView         `json:"officer"`
}

type quarantineDetailView struct {
	quarantineView
	IsHealthCleared *bool            `json:"is_health_cleared"`
	Destination     *string          `json:"destination"`
	EndTransfer     *numberRef       `json:"end_transfer"`
	EndNotes        *string          `json:"end_notes"`
	HealthRecords   []healthItemView `json:"health_records"`
	AllowedActions  []string         `json:"allowed_actions"`
}

// durationOf: berjalan = hari ke-N (mulai = hari ke-1); selesai = lama total.
func durationOf(q *Quarantine, today time.Time) int {
	if q.EndDate != nil {
		return ageDays(q.StartDate, *q.EndDate)
	}
	return ageDays(q.StartDate, today) + 1
}

func quarantineV(q *Quarantine, today time.Time) quarantineView {
	v := quarantineView{ID: q.ID, Status: q.Status, Source: q.Source, Livestock: lrefView(q.Livestock),
		QuarantineLocation: placeView(q.QuarantineLoc), OriginLocation: placeView(q.OriginLoc), StartDate: dateStrV(q.StartDate),
		EndDate: dateStr(q.EndDate), DurationDays: durationOf(q, today), Complaint: nilStr(q.Complaint), Officer: refV(q.Officer)}
	if h := q.LastHealth; h != nil {
		v.LastHealthRecord = &lastHealthView{ID: h.ID, Date: dateStrV(h.Date), TreatmentType: refVal(h.TreatmentType), Action: nilStr(h.Action),
			Medicine: refV(h.Medicine), Dose: nilStr(h.Dose), ResultNotes: nilStr(h.ResultNotes)}
	}
	return v
}

func quarantineDetail(q *Quarantine, today time.Time, actions []string) quarantineDetailView {
	d := quarantineDetailView{quarantineView: quarantineV(q, today), IsHealthCleared: q.IsHealthCleared, EndNotes: nilStr(q.EndNotes),
		HealthRecords: []healthItemView{}, AllowedActions: actions}
	d.Destination = nilStr(q.Destination)
	if q.EndTransfer.ID != "" {
		d.EndTransfer = &numberRef{ID: q.EndTransfer.ID, Number: q.EndTransfer.Name}
	}
	for i := range q.Health {
		d.HealthRecords = append(d.HealthRecords, healthItem(&q.Health[i], false))
	}
	return d
}

// --- keluar & kematian ----------------------------------------------------------------------

type exitSourceView struct {
	Type         string  `json:"type"`
	ID           *string `json:"id"`
	Number       *string `json:"number"`
	CustomerName *string `json:"customer_name"`
	CanOpen      bool    `json:"can_open"`
}

type exitItemView struct {
	ID          string           `json:"id"`
	Number      string           `json:"number"`
	Category    string           `json:"category"`
	Date        string           `json:"date"`
	ExitWeightG *int64           `json:"exit_weight_g"`
	Livestock   livestockRefView `json:"livestock"`
	OriginLoc   *locationView    `json:"origin_location"`
	Source      exitSourceView   `json:"source"`
}

type exitDetailView struct {
	exitItemView
	LastWeightG    *int64   `json:"last_weight_g"`
	Customer       *refView `json:"customer"`
	PIC            *refView `json:"pic"`
	Cause          *string  `json:"cause"`
	Destination    *string  `json:"destination"`
	Notes          *string  `json:"notes"`
	RecordedAt     string   `json:"recorded_at"`
	AllowedActions []string `json:"allowed_actions"`
}

func canOpenSource(p *auth.Principal, e *Exit) bool {
	switch e.SourceType {
	case SourceInvoice:
		return p.Can(PermInvoiceView)
	case SourceSlaughter:
		return p.Can(PermSlaughterView)
	case SourceMortality:
		return p.Can(PermMortalityView)
	}
	return false
}

func exitItem(p *auth.Principal, e *Exit) exitItemView {
	return exitItemView{ID: e.ID, Number: e.Number, Category: e.Category, Date: dateStrV(e.Date), ExitWeightG: e.ExitWeightG,
		Livestock: lrefView(e.Livestock), OriginLoc: placeView(e.OriginLoc),
		Source: exitSourceView{Type: e.SourceType, ID: nilStr(e.SourceID), Number: nilStr(e.SourceNumber),
			CustomerName: nilStr(e.CustomerName), CanOpen: canOpenSource(p, e)}}
}

func exitDetail(p *auth.Principal, e *Exit) exitDetailView {
	return exitDetailView{exitItemView: exitItem(p, e), LastWeightG: e.LastWeightG, Customer: refV(Ref{ID: e.CustomerID, Name: e.CustomerName}),
		PIC: refV(e.PIC), Cause: nilStr(e.Cause), Destination: nilStr(e.Destination), Notes: nilStr(e.Notes),
		RecordedAt: stamp(e.RecordedAt), AllowedActions: []string{}}
}

type mortalityItemView struct {
	ID           string           `json:"id"`
	Number       string           `json:"number"`
	Date         string           `json:"date"`
	DeathWeightG int64            `json:"death_weight_g"`
	Cause        string           `json:"cause"`
	Livestock    livestockRefView `json:"livestock"`
	Officer      refView          `json:"officer"`
	Status       string           `json:"status"`
	LossAmount   *int64           `json:"loss_amount,omitempty"`
}

type mortalityDetailView struct {
	mortalityItemView
	PricePerKg     *int64   `json:"price_per_kg_amount,omitempty"`
	Notes          *string  `json:"notes"`
	PhotoURL       *string  `json:"photo_url"`
	ExitID         string   `json:"exit_id"`
	ReportedBy     refView  `json:"reported_by"`
	CreatedAt      string   `json:"created_at"`
	ApprovedBy     *refView `json:"approved_by"`
	ApprovedAt     *string  `json:"approved_at"`
	AllowedActions []string `json:"allowed_actions"`
}

// canSeeLoss: 💰 kematian dibuka oleh finance.view ATAU mortality.approve (Q-02). ABK tidak pernah.
func canSeeLoss(p *auth.Principal) bool { return p.CanSeeMoney() || p.Can(PermMortalityAppr) }

func mortalityItem(p *auth.Principal, m *Mortality) mortalityItemView {
	v := mortalityItemView{ID: m.ID, Number: m.Number, Date: dateStrV(m.Date), DeathWeightG: m.DeathWeightG, Cause: m.Cause,
		Livestock: lrefView(m.Livestock), Officer: refVal(m.Officer), Status: m.Status}
	if canSeeLoss(p) {
		l := m.LossAmount
		v.LossAmount = &l
	}
	return v
}

func mortalityDetail(p *auth.Principal, m *Mortality) mortalityDetailView {
	actions := []string{}
	if p.Can(PermMortalityAppr) && m.Status == "reported" {
		actions = append(actions, "approve")
	}
	d := mortalityDetailView{mortalityItemView: mortalityItem(p, m), Notes: nilStr(m.Notes), PhotoURL: nilStr(m.PhotoURL), ExitID: m.ExitID,
		ReportedBy: refVal(m.ReportedBy), CreatedAt: stamp(m.CreatedAt), ApprovedBy: refV(m.ApprovedBy), AllowedActions: actions}
	if canSeeLoss(p) {
		pk := m.PricePerKg
		d.PricePerKg = &pk
	}
	if m.ApprovedAt != nil {
		s := stamp(*m.ApprovedAt)
		d.ApprovedAt = &s
	}
	return d
}

// --- masuk, mutasi, dokumen, lookup ---------------------------------------------------------

type intakeView struct {
	ID         string           `json:"id"`
	EntryDate  string           `json:"entry_date"`
	InitialG   int64            `json:"initial_weight_g"`
	Origin     string           `json:"origin"`
	SourceName *string          `json:"source_name"`
	Livestock  livestockRefView `json:"livestock"`
	Placement  *locationView    `json:"placement"`
}

type intakeCreatedView struct {
	intakeView
	QuarantineID *string `json:"quarantine_id"`
}

func intakeV(i *Intake) intakeView {
	return intakeView{ID: i.ID, EntryDate: dateStrV(i.EntryDate), InitialG: i.InitialG, Origin: i.Origin, SourceName: nilStr(i.SourceName),
		Livestock: lrefView(i.Livestock), Placement: placeView(i.Placement)}
}

type movementView struct {
	ID       string        `json:"id"`
	Type     string        `json:"type"`
	Date     string        `json:"date"`
	From     *locationView `json:"from"`
	To       *locationView `json:"to"`
	Transfer *numberRef    `json:"transfer"`
}

type documentView struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	ContentType string  `json:"content_type"`
	Size        int64   `json:"size"`
	UploadedAt  string  `json:"uploaded_at"`
	UploadedBy  refView `json:"uploaded_by"`
	FileURL     string  `json:"file_url"`
}

type lookupView struct {
	ID       string  `json:"id"`
	Label    string  `json:"label"`
	Sublabel *string `json:"sublabel"`
	Disabled bool    `json:"disabled"`
	WeightG  *int64  `json:"last_weight_g,omitempty"`
	PenName  *string `json:"pen_name,omitempty"`
}
