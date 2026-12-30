package ternak

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// --- 5.1 daftar ---------------------------------------------------------------------------------

// ListLivestock — GET /v1/livestock.
func (s *Service) ListLivestock(ctx context.Context, p *auth.Principal, f LivestockFilter, pg pageParams) (*ListResult, error) {
	if f.PenID != "" && f.BlockID != "" {
		b, err := s.ports.Places.Block(ctx, p.FarmID, f.BlockID)
		if err != nil {
			return nil, internal(err)
		}
		if b == nil || b.PenID != f.PenID {
			return nil, apperr.BadRequest("Blok bukan milik kandang yang dipilih.")
		}
	}
	var items []Livestock
	var total int
	var sum LivestockSummary
	err := s.d.InReadTx(ctx, func(ctx context.Context) (err error) {
		if items, total, err = s.st.listLivestock(ctx, p.FarmID, f, pg); err != nil {
			return err
		}
		sum, err = s.st.livestockSummary(ctx, p.FarmID)
		return err
	})
	if err != nil {
		return nil, internal(err)
	}
	ps := make([]*Place, len(items))
	for i := range items {
		ps[i] = &items[i].Loc
	}
	if err := s.fillPlaces(ctx, p.FarmID, ps...); err != nil {
		return nil, err
	}
	out := make([]livestockItemView, 0, len(items))
	for i := range items {
		out = append(out, livestockItem(&items[i]))
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: map[string]any{
		"sick_count": sum.SickCount, "quarantined_count": sum.QuarantinedCount, "total_weight_g": sum.TotalWeightG}}, nil
}

// --- 5.2 resolve -----------------------------------------------------------------------------------

type resolveView struct {
	livestockRefView
	Condition     string  `json:"condition"`
	IsQuarantined bool    `json:"is_quarantined"`
	LastWeightG   *int64  `json:"last_weight_g"`
	LastWeighedOn *string `json:"last_weighed_on"`
}

// ResolveEartag — GET /v1/livestock/resolve.
func (s *Service) ResolveEartag(ctx context.Context, p *auth.Principal, eartag string) (any, error) {
	tag := NormEartag(eartag)
	if tag == "" {
		return nil, apperr.BadRequest("Parameter eartag wajib diisi.")
	}
	l, err := s.st.getLivestockByEartag(ctx, p.FarmID, tag, false)
	if err != nil {
		return nil, internal(err)
	}
	if l == nil {
		return nil, notFoundMsg("Ternak tidak ditemukan.")
	}
	if err := s.fillPlaces(ctx, p.FarmID, &l.Loc); err != nil {
		return nil, err
	}
	return resolveView{livestockRefView: lrefView(l.LRef), Condition: l.Condition, IsQuarantined: l.IsQuarantined,
		LastWeightG: l.LastWeightG, LastWeighedOn: dateStr(l.LastWeighedOn)}, nil
}

// --- 5.3 detail ----------------------------------------------------------------------------------------

func livestockActions(p *auth.Principal, l *Livestock) []string {
	actions := []string{}
	if l.Status != StatusActive {
		return actions
	}
	for _, a := range []struct{ name, perm string }{
		{"weigh", PermWeighingManage}, {"record_health", PermHealthManage}, {"transfer", PermTransferManage},
		{"edit", PermLivestockManage}, {"record_mortality", PermMortalityManage},
	} {
		if p.Can(a.perm) {
			actions = append(actions, a.name)
		}
	}
	return actions
}

// enrich melengkapi nama posisi, foto bertanda tangan, nama sumber, dan biaya akumulasi (💰 hanya bila berhak).
func (s *Service) enrich(ctx context.Context, p *auth.Principal, l *Livestock) error {
	if err := s.fillPlaces(ctx, p.FarmID, &l.Loc); err != nil {
		return err
	}
	if l.PhotoUploadID != "" {
		key, err := s.st.uploadKey(ctx, l.PhotoUploadID)
		if err != nil {
			return internal(err)
		}
		if l.PhotoURL, err = s.signed(ctx, key); err != nil {
			return err
		}
	}
	if l.SupplierID != "" {
		r, err := s.ports.Parties.Supplier(ctx, p.FarmID, l.SupplierID)
		if err != nil {
			return internal(err)
		}
		if r != nil {
			l.SupplierName = r.Name
		}
	}
	if l.PartnerID != "" {
		r, err := s.ports.Parties.Partner(ctx, p.FarmID, l.PartnerID)
		if err != nil {
			return internal(err)
		}
		if r != nil {
			l.PartnerName = r.Name
		}
	}
	if p.CanSeeMoney() {
		c, err := s.ports.Costs.Accumulated(ctx, p.FarmID, l.ID)
		if err != nil {
			return internal(err)
		}
		l.AccumulatedCost = &c
	}
	acts, err := s.ports.Activities.Current(ctx, p.FarmID, l.ID)
	if err != nil {
		return internal(err)
	}
	for _, a := range acts {
		if perm, ok := activityPerm[a.Kind]; ok && p.Can(perm) {
			l.Activities = append(l.Activities, a)
		}
	}
	return nil
}

// activityPerm = izin untuk melihat dokumen tiap jenis; jenis tanpa entri tidak pernah dikirim.
var activityPerm = map[string]string{
	ActivitySalesOrder: PermSalesView,
	ActivityShipment:   PermShipmentView,
	ActivitySlaughter:  PermSlaughterView,
	ActivityTransfer:   PermTransferView,
}

// GetLivestock — GET /v1/livestock/{id}.
func (s *Service) GetLivestock(ctx context.Context, p *auth.Principal, id string) (any, error) {
	l, err := s.loadLivestock(ctx, p.FarmID, id, false)
	if err != nil {
		return nil, err
	}
	if err := s.enrich(ctx, p, l); err != nil {
		return nil, err
	}
	return livestockDetail(p, l, livestockActions(p, l)), nil
}

// --- 5.4 ubah ---------------------------------------------------------------------------------------------

// UpdateInput adalah isian PATCH /v1/livestock/{id}.
type UpdateInput struct {
	Version       int
	Eartag        Opt[string]
	Sex           Opt[string]
	BreedID       Opt[string]
	BirthDate     Opt[string]
	EartagColor   Opt[string]
	PhotoUploadID Opt[string]
	Origin        Opt[string]
	SupplierID    Opt[string]
	PartnerID     Opt[string]
	DamID         Opt[string]
	EntryDate     Opt[string]
	PurchasePrice Opt[int64]
	Notes         Opt[string]
}

func dupEartagErr() error {
	e := apperr.Duplicate("Eartag sudah ada sebelumnya.")
	e.Fields = []apperr.Field{{Field: "eartag", Code: apperr.FieldDuplicate, Message: "Eartag sudah ada sebelumnya."}}
	return e
}

// UpdateLivestock — PATCH /v1/livestock/{id}.
func (s *Service) UpdateLivestock(ctx context.Context, p *auth.Principal, id string, in UpdateInput) (any, error) {
	l, err := s.loadLivestock(ctx, p.FarmID, id, true)
	if err != nil {
		return nil, err
	}
	if l.Status != StatusActive {
		return nil, apperr.StateConflict("Ternak sudah keluar dan tidak dapat diubah.")
	}
	if l.Version != in.Version {
		return nil, apperr.StaleVersion()
	}
	old := *l
	today := s.today()
	farm := p.FarmID
	v := &vld{}
	var changed []string
	mark := func(name string) { changed = append(changed, name) }

	if in.Eartag.Set {
		tag := NormEartag(in.Eartag.Value)
		switch {
		case in.Eartag.Null || tag == "":
			v.add("eartag", apperr.FieldRequired, "Eartag wajib diisi.")
		case len([]rune(tag)) > 30:
			v.add("eartag", apperr.FieldTooLong, "Eartag maksimal 30 karakter.")
		default:
			l.Eartag = tag
		}
	}
	if in.Sex.Set {
		if in.Sex.Null || !sexes[in.Sex.Value] {
			v.add("sex", apperr.FieldRequired, "Kelamin wajib dipilih.")
		} else {
			l.Sex = in.Sex.Value
		}
	}
	if in.BreedID.Set {
		if in.BreedID.Null || in.BreedID.Value == "" {
			l.BreedID, l.Breed = "", ""
		} else if !validID(in.BreedID.Value) {
			v.add("breed_id", apperr.FieldNotFound, "Ras tidak ditemukan.")
		} else if b, err := s.st.getBreed(ctx, farm, in.BreedID.Value); err != nil {
			return nil, internal(err)
		} else if b == nil {
			v.add("breed_id", apperr.FieldNotFound, "Ras tidak ditemukan.")
		} else {
			l.BreedID, l.Breed = b.ID, b.Name
		}
	}
	if in.BirthDate.Set {
		if in.BirthDate.Null || in.BirthDate.Value == "" {
			l.BirthDate = nil
		} else if d, ok := parseDate(v, "birth_date", in.BirthDate.Value, "Tanggal lahir tidak valid.", today, "Tanggal lahir tidak boleh melewati hari ini."); ok {
			l.BirthDate = &d
		}
	}
	if in.EartagColor.Set {
		c := strings.TrimSpace(in.EartagColor.Value)
		if in.EartagColor.Null {
			c = ""
		}
		maxLen(v, "eartag_color", c, 30, "Warna eartag terlalu panjang.")
		l.EartagColor = c
	}
	if in.PhotoUploadID.Set {
		if in.PhotoUploadID.Null || in.PhotoUploadID.Value == "" {
			l.PhotoUploadID = ""
		} else if !validID(in.PhotoUploadID.Value) {
			v.add("photo_upload_id", apperr.FieldInvalid, "Foto tidak dapat dipakai. Unggah ulang.")
		} else if _, ok, err := s.validImage(ctx, farm, in.PhotoUploadID.Value); err != nil {
			return nil, err
		} else if !ok {
			v.add("photo_upload_id", apperr.FieldInvalid, "Foto tidak dapat dipakai. Unggah ulang.")
		} else {
			l.PhotoUploadID = in.PhotoUploadID.Value
			if err := s.st.attachUpload(ctx, l.PhotoUploadID); err != nil {
				return nil, internal(err)
			}
		}
	}
	if in.Origin.Set {
		if in.Origin.Null || !origins[in.Origin.Value] {
			v.add("origin", apperr.FieldRequired, "Asal ternak wajib dipilih.")
		} else {
			l.Origin = in.Origin.Value
		}
	}
	// Sumber mengikuti asal akhir: yang tak sesuai dikosongkan; yang dikirim tak sesuai ditolak.
	if err := s.applySource(ctx, farm, v, l, in); err != nil {
		return nil, err
	}
	if in.EntryDate.Set {
		if in.EntryDate.Null || in.EntryDate.Value == "" {
			v.add("entry_date", apperr.FieldRequired, "Tanggal masuk wajib diisi.")
		} else if d, ok := parseDate(v, "entry_date", in.EntryDate.Value, "Tanggal masuk wajib diisi.", today, "Tanggal masuk tidak boleh melewati hari ini."); ok {
			first, err := s.st.firstRoutineDate(ctx, l.ID)
			if err != nil {
				return nil, internal(err)
			}
			if first != nil && dayNum(d) > dayNum(*first) {
				v.add("entry_date", apperr.FieldTooLarge, "Tanggal masuk tidak boleh melewati tanggal timbang pertama.")
			} else {
				l.EntryDate = d
			}
		}
	}
	if in.Notes.Set {
		n := strings.TrimSpace(in.Notes.Value)
		if in.Notes.Null {
			n = ""
		}
		maxLen(v, "notes", n, 1000, "Catatan terlalu panjang.")
		l.Notes = n
	}
	if in.PurchasePrice.Set {
		switch {
		case in.PurchasePrice.Null:
			l.PurchasePrice = nil
		case in.PurchasePrice.Value < 0:
			v.add("purchase_price_amount", apperr.FieldTooSmall, "Harga beli tidak boleh negatif.")
		case l.Origin != "purchase":
			v.add("purchase_price_amount", apperr.FieldNotAllowed, "Harga beli hanya untuk ternak asal Pembelian.")
		default:
			pr := in.PurchasePrice.Value
			l.PurchasePrice = &pr
		}
	}
	if l.Origin != "purchase" {
		l.PurchasePrice = nil // asal bukan Pembelian mengosongkan harga beli (hasil akhir)
	}
	if v.failed() {
		return nil, v.err(bannerInvalid, false)
	}

	if l.Eartag != old.Eartag {
		taken, err := s.st.eartagTaken(ctx, farm, l.Eartag, l.ID)
		if err != nil {
			return nil, internal(err)
		}
		if taken {
			return nil, dupEartagErr()
		}
		mark("eartag")
	}
	priceChanged := !eqPtr(old.PurchasePrice, l.PurchasePrice)
	dateChanged := !old.EntryDate.Equal(l.EntryDate) && dayNum(old.EntryDate) != dayNum(l.EntryDate)
	hadPrice := old.PurchasePrice != nil && *old.PurchasePrice > 0
	hasPrice := l.PurchasePrice != nil && *l.PurchasePrice > 0
	if priceChanged || (dateChanged && (hadPrice || hasPrice)) {
		if hadPrice {
			if err := s.checkPeriod(ctx, farm, old.EntryDate, "purchase_price_amount"); err != nil {
				return nil, err
			}
		}
		if hasPrice {
			if err := s.checkPeriod(ctx, farm, l.EntryDate, "purchase_price_amount"); err != nil {
				return nil, err
			}
		}
	}

	ok, err := s.st.updateLivestock(ctx, l, in.Version)
	if db.IsUnique(err, "") {
		return nil, dupEartagErr()
	}
	if err != nil {
		return nil, internal(err)
	}
	if !ok {
		return nil, apperr.StaleVersion()
	}
	if dateChanged {
		if err := s.st.setInitialWeighingDate(ctx, l.ID, l.EntryDate); err != nil {
			return nil, internal(err)
		}
		mark("entry_date")
	}
	if priceChanged {
		mark("purchase_price")
	}
	if intakeID, err := s.st.intakeIDOf(ctx, l.ID); err != nil {
		return nil, internal(err)
	} else if intakeID != "" {
		srcName, err := s.sourceName(ctx, farm, l)
		if err != nil {
			return nil, err
		}
		if err := s.st.updateIntakeSource(ctx, l.ID, l.SupplierID, srcName, l.Origin, l.EntryDate); err != nil {
			return nil, internal(err)
		}
		if priceChanged || dateChanged || l.Eartag != old.Eartag {
			if err := s.syncPurchaseExpense(ctx, l, intakeID); err != nil {
				return nil, err
			}
		}
	}
	for _, f := range []struct {
		name string
		diff bool
	}{
		{"sex", l.Sex != old.Sex}, {"breed", l.BreedID != old.BreedID}, {"birth_date", !sameDate(l.BirthDate, old.BirthDate)},
		{"eartag_color", l.EartagColor != old.EartagColor}, {"photo", l.PhotoUploadID != old.PhotoUploadID}, {"origin", l.Origin != old.Origin},
		{"supplier", l.SupplierID != old.SupplierID}, {"partner", l.PartnerID != old.PartnerID}, {"dam", l.DamID != old.DamID}, {"notes", l.Notes != old.Notes},
	} {
		if f.diff {
			mark(f.name)
		}
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "livestock.update", EntityType: "livestock", EntityID: l.ID,
		Changes: map[string]any{"fields": changed}}); err != nil {
		return nil, internal(err)
	}
	return s.GetLivestock(ctx, p, l.ID)
}

func sameDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return dayNum(*a) == dayNum(*b)
}

// applySource menerapkan supplier/mitra/induk sesuai asal akhir.
func (s *Service) applySource(ctx context.Context, farm string, v *vld, l *Livestock, in UpdateInput) error {
	// supplier
	switch {
	case in.SupplierID.Set && (in.SupplierID.Null || in.SupplierID.Value == ""):
		l.SupplierID = ""
	case in.SupplierID.Set:
		if l.Origin != "purchase" {
			v.add("supplier_id", apperr.FieldNotAllowed, "Supplier hanya untuk ternak asal Pembelian.")
		} else if r, err := s.lookupParty(ctx, s.ports.Parties.Supplier, farm, in.SupplierID.Value); err != nil {
			return err
		} else if r == nil {
			v.add("supplier_id", apperr.FieldNotFound, "Supplier tidak ditemukan.")
		} else {
			l.SupplierID = r.ID
		}
	case l.Origin != "purchase":
		l.SupplierID = ""
	}
	// mitra
	switch {
	case in.PartnerID.Set && (in.PartnerID.Null || in.PartnerID.Value == ""):
		l.PartnerID = ""
	case in.PartnerID.Set:
		if l.Origin != "partner_consignment" {
			v.add("partner_id", apperr.FieldNotAllowed, "Mitra hanya untuk ternak asal Titipan Mitra.")
		} else if r, err := s.lookupParty(ctx, s.ports.Parties.Partner, farm, in.PartnerID.Value); err != nil {
			return err
		} else if r == nil {
			v.add("partner_id", apperr.FieldNotFound, "Mitra tidak ditemukan.")
		} else {
			l.PartnerID = r.ID
		}
	case l.Origin != "partner_consignment":
		l.PartnerID = ""
	}
	// induk
	switch {
	case in.DamID.Set && (in.DamID.Null || in.DamID.Value == ""):
		l.DamID, l.DamEartag = "", ""
	case in.DamID.Set:
		if l.Origin != "born_on_farm" {
			v.add("dam_id", apperr.FieldNotAllowed, "Induk hanya untuk ternak lahir di farm.")
		} else if dam, err := s.damOf(ctx, farm, in.DamID.Value, l.ID); err != nil {
			return err
		} else if dam == nil {
			v.add("dam_id", apperr.FieldNotFound, "ID induk harus ternak betina yang sudah terdaftar.")
		} else {
			l.DamID, l.DamEartag = dam.ID, dam.Eartag
		}
	case l.Origin != "born_on_farm":
		l.DamID, l.DamEartag = "", ""
	}
	return nil
}

func (s *Service) lookupParty(ctx context.Context, f func(context.Context, string, string) (*Ref, error), farm, id string) (*Ref, error) {
	if !validID(id) {
		return nil, nil
	}
	r, err := f(ctx, farm, id)
	if err != nil {
		return nil, internal(err)
	}
	return r, nil
}

// damOf mengembalikan induk bila ternak betina terdaftar di farm dan bukan ternak itu sendiri.
func (s *Service) damOf(ctx context.Context, farm, damID, selfID string) (*Livestock, error) {
	if !validID(damID) || damID == selfID {
		return nil, nil
	}
	d, err := s.st.getLivestock(ctx, farm, damID, false)
	if err != nil {
		return nil, internal(err)
	}
	if d == nil || d.Sex != "female" {
		return nil, nil
	}
	return d, nil
}

// sourceName = nama sumber untuk daftar Ternak Masuk (supplier / mitra / eartag induk).
func (s *Service) sourceName(ctx context.Context, farm string, l *Livestock) (string, error) {
	switch l.Origin {
	case "purchase":
		if l.SupplierID != "" {
			if r, err := s.ports.Parties.Supplier(ctx, farm, l.SupplierID); err != nil {
				return "", internal(err)
			} else if r != nil {
				return r.Name, nil
			}
		}
	case "partner_consignment":
		if l.PartnerID != "" {
			if r, err := s.ports.Parties.Partner(ctx, farm, l.PartnerID); err != nil {
				return "", internal(err)
			} else if r != nil {
				return r.Name, nil
			}
		}
	case "born_on_farm":
		return l.DamEartag, nil
	}
	return "", nil
}

func purchaseRef(intakeID string) string { return "livestock-intake-" + intakeID }

// syncPurchaseExpense memposting/memperbarui biaya sistem Pembelian Ternak, atau membatalkannya bila harga hilang.
func (s *Service) syncPurchaseExpense(ctx context.Context, l *Livestock, intakeID string) error {
	q := s.d.Q(ctx)
	if l.Origin == "purchase" && l.PurchasePrice != nil && *l.PurchasePrice > 0 {
		_, _, err := expense.PostSystem(ctx, q, expense.SystemInput{FarmID: l.FarmID, Date: l.EntryDate, Group: "purchase", Amount: *l.PurchasePrice,
			Description: "Pembelian ternak " + l.Eartag, SourceRef: purchaseRef(intakeID), SupplierID: l.SupplierID, LivestockID: l.ID})
		if err != nil {
			return internal(err)
		}
		return nil
	}
	if err := expense.VoidSystem(ctx, q, l.FarmID, purchaseRef(intakeID), "Harga beli ternak dihapus."); err != nil {
		return internal(err)
	}
	return nil
}

// --- tab Bobot / Kesehatan / Mutasi / Dokumen ------------------------------------------------------------

// ListLivestockWeighings — GET /v1/livestock/{id}/weighings.
func (s *Service) ListLivestockWeighings(ctx context.Context, p *auth.Principal, id string, includeSuperseded bool, pg pageParams) (*ListResult, error) {
	l, err := s.loadLivestock(ctx, p.FarmID, id, false)
	if err != nil {
		return nil, err
	}
	var items []Weighing
	var total int
	if items, total, err = s.st.listWeighingsOf(ctx, p.FarmID, l.ID, includeSuperseded, pg); err != nil {
		return nil, internal(err)
	}
	canCorrect := p.Can(PermWeighingManage) && l.Status == StatusActive
	out := make([]weighingView, 0, len(items))
	for i := range items {
		w := &items[i]
		w.Livestock = nil // tab Bobot tidak mengulang kartu ternak
		actions := []string{}
		if canCorrect && w.State != "superseded" {
			actions = append(actions, "correct")
		}
		out = append(out, weighingV(w, actions))
	}
	sum := map[string]any{"initial_weight_g": l.InitialWeightG, "last_weight_g": l.LastWeightG, "total_gain_g": gainOf(l), "adg_g_per_day": adgOf(l)}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: sum}, nil
}

// ListLivestockHealth — GET /v1/livestock/{id}/health-records.
func (s *Service) ListLivestockHealth(ctx context.Context, p *auth.Principal, id string, pg pageParams) (*ListResult, error) {
	l, err := s.loadLivestock(ctx, p.FarmID, id, false)
	if err != nil {
		return nil, err
	}
	items, total, episodes, err := s.st.listHealthOf(ctx, p.FarmID, l.ID, pg)
	if err != nil {
		return nil, internal(err)
	}
	out := make([]healthItemView, 0, len(items))
	for i := range items {
		out = append(out, healthItem(&items[i], false))
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: map[string]any{"quarantine_episode_count": episodes}}, nil
}

// ListLivestockMovements — GET /v1/livestock/{id}/movements.
func (s *Service) ListLivestockMovements(ctx context.Context, p *auth.Principal, id string, pg pageParams) (*ListResult, error) {
	l, err := s.loadLivestock(ctx, p.FarmID, id, false)
	if err != nil {
		return nil, err
	}
	items, total, err := s.st.listMovements(ctx, p.FarmID, l.ID, pg)
	if err != nil {
		return nil, internal(err)
	}
	var ps []*Place
	for i := range items {
		ps = append(ps, &items[i].From, &items[i].To)
	}
	if err := s.fillPlaces(ctx, p.FarmID, ps...); err != nil {
		return nil, err
	}
	out := make([]movementView, 0, len(items))
	for i := range items {
		m := &items[i]
		mv := movementView{ID: m.ID, Type: m.Type, Date: dateStrV(m.Date), From: placeView(m.From), To: placeView(m.To)}
		if m.TransferID != "" {
			mv.Transfer = &numberRef{ID: m.TransferID, Number: m.TransferNumber}
		}
		out = append(out, mv)
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total)}, nil
}

// ListLivestockDocuments — GET /v1/livestock/{id}/documents.
func (s *Service) ListLivestockDocuments(ctx context.Context, p *auth.Principal, id string, pg pageParams) (*ListResult, error) {
	l, err := s.loadLivestock(ctx, p.FarmID, id, false)
	if err != nil {
		return nil, err
	}
	items, total, err := s.st.listDocuments(ctx, p.FarmID, l.ID, pg)
	if err != nil {
		return nil, internal(err)
	}
	out := make([]documentView, 0, len(items))
	for _, d := range items {
		u, err := s.signed(ctx, d.StorageKey)
		if err != nil {
			return nil, err
		}
		out = append(out, documentView{ID: d.ID, Name: d.Name, ContentType: d.ContentType, Size: d.Size, UploadedAt: stamp(d.UploadedAt),
			UploadedBy: refVal(d.UploadedBy), FileURL: u})
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total)}, nil
}

// --- lookup ------------------------------------------------------------------------------------------------

func lookupViews(items []LookupItem) []lookupView {
	out := make([]lookupView, 0, len(items))
	for _, it := range items {
		out = append(out, lookupView{ID: it.ID, Label: it.Label, Sublabel: nilStr(it.Sublabel), WeightG: it.WeightG, PenName: nilStr(it.PenName)})
	}
	return out
}

// LookupBreeds / LookupTreatmentTypes / LookupHealthComplaints — GET /v1/lookups/{breeds,treatment-types,health-complaints}.
func (s *Service) LookupSimple(ctx context.Context, p *auth.Principal, table, q string, pg pageParams) (*ListResult, error) {
	items, total, err := s.st.lookupSimple(ctx, table, p.FarmID, q, pg)
	if err != nil {
		return nil, internal(err)
	}
	return &ListResult{Data: lookupViews(items), Page: pageOf(pg, len(items), total)}, nil
}

var sexLabel = map[string]string{"male": "Jantan", "female": "Betina"}

// LookupLivestock — GET /v1/lookups/livestock.
func (s *Service) LookupLivestock(ctx context.Context, p *auth.Principal, f LivestockLookupFilter, pg pageParams) (*ListResult, error) {
	ls, total, err := s.st.lookupLivestock(ctx, p.FarmID, f, pg)
	if err != nil {
		return nil, internal(err)
	}
	ps := make([]*Place, len(ls))
	for i := range ls {
		ps[i] = &ls[i].Loc
	}
	if err := s.fillPlaces(ctx, p.FarmID, ps...); err != nil {
		return nil, err
	}
	items := make([]LookupItem, 0, len(ls))
	for i := range ls {
		l := &ls[i]
		parts := []string{sexLabel[l.Sex]}
		if l.Breed != "" {
			parts = append(parts, l.Breed)
		}
		if l.Loc.PenName != "" {
			parts = append(parts, l.Loc.PenName)
		}
		items = append(items, LookupItem{ID: l.ID, Label: l.Eartag, Sublabel: strings.Join(parts, " · "), WeightG: l.LastWeightG, PenName: l.Loc.PenName})
	}
	return &ListResult{Data: lookupViews(items), Page: pageOf(pg, len(items), total)}, nil
}

var _ = httpx.Jakarta
var _ = fmt.Sprintf
