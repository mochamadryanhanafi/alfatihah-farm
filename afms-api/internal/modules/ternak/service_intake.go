package ternak

import (
	"context"
	"fmt"
	"strings"

	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ListIntakes — GET /v1/livestock-intakes.
func (s *Service) ListIntakes(ctx context.Context, p *auth.Principal, f IntakeFilter, pg pageParams) (*ListResult, error) {
	var items []Intake
	var total int
	var sum IntakeSummary
	err := s.d.InReadTx(ctx, func(ctx context.Context) (err error) {
		if items, total, err = s.st.listIntakes(ctx, p.FarmID, f, pg); err != nil {
			return err
		}
		sum, err = s.st.intakeSummary(ctx, p.FarmID, f)
		return err
	})
	if err != nil {
		return nil, internal(err)
	}
	var ps []*Place
	for i := range items {
		ps = append(ps, &items[i].Placement, &items[i].Livestock.Loc)
	}
	if err := s.fillPlaces(ctx, p.FarmID, ps...); err != nil {
		return nil, err
	}
	out := make([]intakeView, 0, len(items))
	for i := range items {
		out = append(out, intakeV(&items[i]))
	}
	byDate := make([]map[string]any, 0, len(sum.ByDate))
	for _, d := range sum.ByDate {
		byDate = append(byDate, map[string]any{"date": dateStrV(d.Date), "count": d.Count})
	}
	var top any
	if sum.TopSupplier != nil {
		top = map[string]any{"id": sum.TopSupplier.ID, "name": sum.TopSupplier.Name, "count": sum.TopSupplier.Count}
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: map[string]any{
		"intake_count": sum.Count, "total_initial_weight_g": sum.TotalG, "avg_initial_weight_g": sum.AvgG, "top_supplier": top, "by_date": byDate}}, nil
}

// IntakeInput adalah isian POST /v1/livestock-intakes (string kosong = tidak dikirim).
type IntakeInput struct {
	Eartag         string
	Sex            string
	BreedID        string
	BirthDate      string
	EartagColor    string
	PhotoUploadID  string
	Origin         string
	SupplierID     string
	DamID          string
	PartnerID      string
	EntryDate      string
	InitialWeightG *int64
	PurchasePrice  *int64
	PenID          string
	BlockID        string
	Condition      string
	Notes          string
}

// CreateIntake — POST /v1/livestock-intakes (🔁). Satu permintaan = satu ekor.
func (s *Service) CreateIntake(ctx context.Context, p *auth.Principal, in IntakeInput) (any, error) {
	farm := p.FarmID
	today := s.today()
	cfg, err := s.cfg(ctx, farm)
	if err != nil {
		return nil, err
	}
	v := &vld{}
	l := &Livestock{FarmID: farm, Condition: "healthy", Version: 1}
	l.ID, l.Status = id.New(), StatusActive

	tag := NormEartag(in.Eartag)
	switch {
	case tag == "":
		v.add("eartag", apperr.FieldRequired, "Eartag wajib diisi.")
	case len([]rune(tag)) > 30:
		v.add("eartag", apperr.FieldTooLong, "Eartag maksimal 30 karakter.")
	default:
		l.Eartag = tag
	}
	if !sexes[in.Sex] {
		v.add("sex", apperr.FieldRequired, "Kelamin wajib dipilih.")
	}
	l.Sex = in.Sex
	if !origins[in.Origin] {
		v.add("origin", apperr.FieldRequired, "Asal ternak wajib dipilih.")
	}
	l.Origin = in.Origin

	entry, entryOK := parseDate(v, "entry_date", in.EntryDate, "Tanggal masuk wajib diisi.", today, msgFutureDate)
	l.EntryDate = entry
	if in.BreedID != "" {
		var b *breed
		if validID(in.BreedID) {
			if b, err = s.st.getBreed(ctx, farm, in.BreedID); err != nil {
				return nil, internal(err)
			}
		}
		if b == nil {
			v.add("breed_id", apperr.FieldNotFound, "Ras tidak ditemukan.")
		} else {
			l.BreedID, l.Breed = b.ID, b.Name
		}
	}
	if in.BirthDate != "" {
		if d, err := parseDay(in.BirthDate); err != nil {
			v.add("birth_date", apperr.FieldInvalid, "Tanggal lahir tidak valid.")
		} else {
			if entryOK && dayNum(d) > dayNum(entry) {
				v.add("birth_date", apperr.FieldTooLarge, "Tanggal lahir tidak boleh setelah tanggal masuk.")
			}
			l.BirthDate = &d
		}
	}
	in.EartagColor = strings.TrimSpace(in.EartagColor)
	maxLen(v, "eartag_color", in.EartagColor, 30, "Warna eartag terlalu panjang.")
	l.EartagColor = in.EartagColor
	if in.PhotoUploadID != "" {
		if !validID(in.PhotoUploadID) {
			v.add("photo_upload_id", apperr.FieldInvalid, "Foto tidak dapat dipakai. Unggah ulang.")
		} else if _, ok, err := s.validImage(ctx, farm, in.PhotoUploadID); err != nil {
			return nil, err
		} else if !ok {
			v.add("photo_upload_id", apperr.FieldInvalid, "Foto tidak dapat dipakai. Unggah ulang.")
		} else {
			l.PhotoUploadID = in.PhotoUploadID
		}
	}
	// sumber sesuai asal
	if in.SupplierID != "" {
		if in.Origin != "purchase" {
			v.add("supplier_id", apperr.FieldNotAllowed, "Supplier hanya untuk ternak asal Pembelian.")
		} else if r, err := s.lookupParty(ctx, s.ports.Parties.Supplier, farm, in.SupplierID); err != nil {
			return nil, err
		} else if r == nil {
			v.add("supplier_id", apperr.FieldNotFound, "Supplier tidak ditemukan.")
		} else {
			l.SupplierID, l.SupplierName = r.ID, r.Name
		}
	}
	if in.PartnerID != "" {
		if in.Origin != "partner_consignment" {
			v.add("partner_id", apperr.FieldNotAllowed, "Mitra hanya untuk ternak asal Titipan Mitra.")
		} else if r, err := s.lookupParty(ctx, s.ports.Parties.Partner, farm, in.PartnerID); err != nil {
			return nil, err
		} else if r == nil {
			v.add("partner_id", apperr.FieldNotFound, "Mitra tidak ditemukan.")
		} else {
			l.PartnerID, l.PartnerName = r.ID, r.Name
		}
	}
	if in.DamID != "" {
		if in.Origin != "born_on_farm" {
			v.add("dam_id", apperr.FieldNotAllowed, "Induk hanya untuk ternak lahir di farm.")
		} else if dam, err := s.damOf(ctx, farm, in.DamID, l.ID); err != nil {
			return nil, err
		} else if dam == nil {
			v.add("dam_id", apperr.FieldNotFound, "Induk harus ternak betina yang sudah terdaftar.")
		} else {
			l.DamID, l.DamEartag = dam.ID, dam.Eartag
		}
	}
	// bobot awal
	switch {
	case in.InitialWeightG == nil || *in.InitialWeightG <= 0:
		v.add("initial_weight_g", apperr.FieldRequired, "Bobot awal wajib diisi.")
	case *in.InitialWeightG > cfg.MaxWeightG:
		v.add("initial_weight_g", apperr.FieldOutOfRange, outOfRangeMsg(*in.InitialWeightG, tag, cfg.MaxWeightG))
	default:
		l.InitialWeightG = *in.InitialWeightG
	}
	if in.PurchasePrice != nil {
		switch {
		case *in.PurchasePrice < 0:
			v.add("purchase_price_amount", apperr.FieldTooSmall, "Harga beli tidak boleh negatif.")
		case in.Origin != "purchase":
			v.add("purchase_price_amount", apperr.FieldNotAllowed, "Harga beli hanya untuk ternak asal Pembelian.")
		default:
			pr := *in.PurchasePrice
			l.PurchasePrice = &pr
		}
	}
	// penempatan
	var block *BlockInfo
	if in.PenID == "" || !validID(in.PenID) {
		v.add("pen_id", apperr.FieldRequired, "Kandang wajib dipilih.")
	} else if pen, err := s.ports.Places.Pen(ctx, farm, in.PenID); err != nil {
		return nil, internal(err)
	} else if pen == nil {
		v.add("pen_id", apperr.FieldNotFound, "Kandang wajib dipilih.")
	} else {
		l.Loc.PenID = pen.ID
		if in.BlockID != "" {
			if validID(in.BlockID) {
				if block, err = s.ports.Places.Block(ctx, farm, in.BlockID); err != nil {
					return nil, internal(err)
				}
			}
			switch {
			case block == nil || block.PenID != pen.ID:
				v.add("block_id", apperr.FieldNotFound, "Blok tidak ditemukan di kandang ini.")
				block = nil
			case block.Free < 1:
				v.add("block_id", apperr.FieldNotAllowed, fmt.Sprintf("Blok %s sudah penuh. Pilih blok lain.", block.Code))
				block = nil
			default:
				l.Loc.BlockID, l.Loc.BlockCode, l.Loc.Quarantine = block.ID, block.Code, block.IsQuarantine
			}
		}
	}
	if in.Condition != "" {
		if !conditions[in.Condition] {
			v.add("condition", apperr.FieldRequired, "Kondisi wajib dipilih.")
		} else {
			l.Condition = in.Condition
		}
	}
	in.Notes = strings.TrimSpace(in.Notes)
	maxLen(v, "notes", in.Notes, 1000, "Catatan terlalu panjang.")
	l.Notes = in.Notes

	// eartag kembar: 409 sendirian, 422 (code duplicate) bila ada galat lain
	if l.Eartag != "" {
		taken, err := s.st.eartagTaken(ctx, farm, l.Eartag, "")
		if err != nil {
			return nil, internal(err)
		}
		if taken {
			if !v.failed() {
				return nil, dupEartagErr()
			}
			v.add("eartag", apperr.FieldDuplicate, "Eartag sudah ada sebelumnya.")
		}
	}
	if v.failed() {
		return nil, v.err(bannerInvalid, false)
	}
	hasPrice := l.PurchasePrice != nil && *l.PurchasePrice > 0
	if hasPrice {
		if err := s.checkPeriod(ctx, farm, l.EntryDate, "entry_date"); err != nil {
			return nil, err
		}
	}
	if in.PhotoUploadID != "" {
		if err := s.st.attachUpload(ctx, in.PhotoUploadID); err != nil {
			return nil, internal(err)
		}
	}

	officer, err := s.defaultOfficer(ctx, p)
	if err != nil {
		return nil, err
	}
	now := s.now()
	l.IsQuarantined = l.Loc.Quarantine
	if err := s.st.insertLivestock(ctx, l, p.UserID); err != nil {
		if db.IsUnique(err, "") {
			return nil, dupEartagErr()
		}
		return nil, internal(err)
	}
	if err := s.st.insertWeighing(ctx, farm, &Weighing{ID: id.New(), LivestockID: l.ID, Date: l.EntryDate, Type: "initial", WeightG: l.InitialWeightG,
		OfficerID: officer.ID, OfficerName: officer.Name, State: "none", CreatedAt: now}, now, p.UserID); err != nil {
		return nil, internal(err)
	}
	if err := s.st.addMovement(ctx, farm, l.ID, "intake", l.EntryDate, Place{}, l.Loc, Ref{}); err != nil {
		return nil, internal(err)
	}
	var quarantineID string
	if l.Loc.Quarantine {
		quarantineID = id.New()
		q := &Quarantine{ID: quarantineID, Livestock: LRef{ID: l.ID}, Source: "intake", QuarantineLoc: l.Loc, StartDate: l.EntryDate, Officer: officer}
		if err := s.st.insertQuarantine(ctx, farm, q, p.UserID); err != nil {
			return nil, internal(err)
		}
		if err := s.st.setQuarantineFlag(ctx, l.ID, quarantineID); err != nil {
			return nil, internal(err)
		}
	}
	srcName, err := s.sourceName(ctx, farm, l)
	if err != nil {
		return nil, err
	}
	intakeID := id.New()
	it := &Intake{EntryDate: l.EntryDate, InitialG: l.InitialWeightG, Origin: l.Origin, SourceName: srcName, Placement: l.Loc, QuarantineID: quarantineID, SupplierID: l.SupplierID}
	if err := s.st.insertIntake(ctx, farm, intakeID, l.ID, it, p.UserID); err != nil {
		return nil, internal(err)
	}
	if hasPrice {
		if _, _, err := expense.PostSystem(ctx, s.d.Q(ctx), expense.SystemInput{FarmID: farm, Date: l.EntryDate, Group: "purchase", Amount: *l.PurchasePrice,
			Description: "Pembelian ternak " + l.Eartag, SourceRef: purchaseRef(intakeID), SupplierID: l.SupplierID, LivestockID: l.ID}); err != nil {
			return nil, internal(err)
		}
	}
	if l.Loc.BlockID != "" {
		if err := s.ports.Places.Adjust(ctx, farm, []BlockDelta{{BlockID: l.Loc.BlockID, Heads: 1, WeightG: l.InitialWeightG}}); err != nil {
			return nil, internal(err)
		}
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "livestock.intake", EntityType: "livestock", EntityID: l.ID,
		Changes: map[string]any{"origin": l.Origin, "quarantined": quarantineID != ""}}); err != nil {
		return nil, internal(err)
	}

	if err := s.fillPlaces(ctx, farm, &l.Loc); err != nil {
		return nil, err
	}
	l.Loc.Quarantine = l.Loc.Quarantine || (block != nil && block.IsQuarantine)
	it.ID, it.Livestock, it.Placement = intakeID, l.LRef, l.Loc
	view := intakeCreatedView{intakeView: intakeV(it), QuarantineID: nilStr(quarantineID)}
	return view, nil
}
