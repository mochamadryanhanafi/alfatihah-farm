package mitra

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
)

// Service memuat aturan bisnis penulisan Mitra. Semua metode berlingkup p.FarmID, ikut transaksi permintaan
// (ctx), dan mengunci baris mitra (FOR UPDATE) sebelum memeriksa/menulis agar saldo & status berurutan.
type Service struct {
	d        *db.DB
	kg       *keuangan.Service
	fallback keuangan.Livestock // statistik kontrak berbasis jendela tanggal (kontrak non-eksplisit)
	Now      func() time.Time
}

// NewService membuat Service. kg dipakai membaca Partner (posisi ternak lewat port keuangan); fallback boleh nil.
func NewService(d *db.DB, kg *keuangan.Service, fallback keuangan.Livestock) *Service {
	if fallback == nil {
		fallback = keuangan.NoPorts{}
	}
	return &Service{d: d, kg: kg, fallback: fallback, Now: time.Now}
}

func internal(err error) error { return apperr.Internal(err) }

func (s *Service) today() time.Time {
	t, _ := httpx.ParseDate(httpx.FormatDate(s.Now()))
	return t
}

var bulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// periodClosed mengembalikan galat period_closed bila bulan `date` sudah ditutup (kalimat baku 06 §5.9).
func (s *Service) periodClosed(ctx context.Context, farmID string, date time.Time, field string) error {
	closed, err := period.IsClosed(ctx, s.d.Q(ctx), farmID, date)
	if err != nil {
		return internal(err)
	}
	if !closed {
		return nil
	}
	msg := fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", bulan[date.Month()-1], date.Year())
	if field == "" {
		return apperr.Unprocessable(apperr.CodePeriodClosed, msg)
	}
	return apperr.Unprocessable(apperr.CodePeriodClosed, msg,
		apperr.Field{Field: field, Code: apperr.FieldNotAllowed, Message: "Harus berada di periode yang masih terbuka."})
}

func (s *Service) audit(ctx context.Context, action, entityType, entityID string, changes map[string]any) error {
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: action, EntityType: entityType, EntityID: entityID, Changes: changes}); err != nil {
		return internal(err)
	}
	return nil
}

func requireFinance(p *auth.Principal) error {
	if !p.Can(PermFinanceView) {
		return apperr.Forbidden()
	}
	return nil
}

func requireVersion(v *Validation, version *int) {
	if version == nil {
		v.Add("version", apperr.FieldRequired, "Field version wajib diisi.")
	}
}

// Validation = alias lokal agar tanda tangan fungsi ringkas.
type Validation = apperr.Validation

func runes(s string) int { return utf8.RuneCountInString(s) }

// lockPartner mengunci baris mitra milik farm dan mengembalikan skema, status, dan versi (404 bila tak ada).
func (s *Service) lockPartner(ctx context.Context, farmID, partnerID string) (scheme, status string, version int, err error) {
	if !id.Valid(partnerID) {
		return "", "", 0, apperr.NotFound()
	}
	err = s.d.Q(ctx).QueryRow(ctx, `SELECT scheme, status, version FROM partners WHERE id = $1 AND farm_id = $2 FOR UPDATE`, partnerID, farmID).
		Scan(&scheme, &status, &version)
	if err != nil {
		if db.IsNoRows(err) {
			return "", "", 0, apperr.NotFound()
		}
		return "", "", 0, internal(err)
	}
	return scheme, status, version, nil
}

// partnerExists memeriksa mitra tanpa mengunci (baca-saja / preview).
func (s *Service) partnerExists(ctx context.Context, farmID, partnerID string) error {
	if !id.Valid(partnerID) {
		return apperr.NotFound()
	}
	var ok bool
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partners WHERE id = $1 AND farm_id = $2)`, partnerID, farmID).Scan(&ok); err != nil {
		return internal(err)
	}
	if !ok {
		return apperr.NotFound()
	}
	return nil
}

// nextDoc menerbitkan nomor urut berikutnya (di transaksi pembuat). Nilai awal = nomor terbesar yang sudah ada
// (nomor seed/hasil impor) + 1. table/col adalah konstanta kode, bukan masukan pengguna.
func (s *Service) nextDoc(ctx context.Context, farmID, prefix string, year, month int, table, col, like string) (int, error) {
	var last int
	err := s.d.Q(ctx).QueryRow(ctx, `
		INSERT INTO partner_doc_sequences (farm_id, prefix, year, month, last)
		VALUES ($1, $2, $3, $4, coalesce((SELECT max(substring(`+col+` from '(\d+)$')::int) FROM `+table+` WHERE farm_id = $1 AND `+col+` LIKE $5), 0) + 1)
		ON CONFLICT (farm_id, prefix, year, month) DO UPDATE SET last = partner_doc_sequences.last + 1
		RETURNING last`, farmID, prefix, year, month, like).Scan(&last)
	if err != nil {
		return 0, err
	}
	return last, nil
}

// refreshPartnerStatus menghitung ulang status mitra: settled bila ada kontrak, semuanya completed, dan saldo
// kewajiban 0; selain itu active (⚠ WA-22). Status turunan: tidak menaikkan version.
func (s *Service) refreshPartnerStatus(ctx context.Context, farmID, partnerID string) error {
	var want string
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT CASE WHEN
			EXISTS (SELECT 1 FROM partner_contracts WHERE farm_id = $1 AND partner_id = $2)
			AND NOT EXISTS (SELECT 1 FROM partner_contracts WHERE farm_id = $1 AND partner_id = $2 AND status <> 'completed')
			AND coalesce((SELECT balance_after_amount FROM partner_ledger_entries WHERE farm_id = $1 AND partner_id = $2 ORDER BY seq DESC LIMIT 1), 0) = 0
		THEN 'settled' ELSE 'active' END`, farmID, partnerID).Scan(&want)
	if err != nil {
		return internal(err)
	}
	if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE partners SET status = $3, updated_at = now() WHERE id = $2 AND farm_id = $1 AND status <> $3`, farmID, partnerID, want); err != nil {
		return internal(err)
	}
	return nil
}

// ---- Mitra ---------------------------------------------------------------------------------------------

// PartnerView = bacaan keuangan (posisi ternak, saldo) + kolom tulis.
type PartnerView struct {
	Partner *keuangan.Partner
	Extra   PartnerExtra
}

type colVal struct {
	Col string
	Val any
}

var (
	reEmail = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	reAcct  = regexp.MustCompile(`^[0-9][0-9 \-]*$`)
)

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// validatePartner memeriksa badan POST (create) atau PATCH dan mengembalikan kolom yang ditulis.
func validatePartner(b PartnerBody, create bool, v *Validation) (cols []colVal, name, scheme string) {
	if b.Name.Set {
		n := strings.TrimSpace(b.Name.Val)
		switch {
		case b.Name.Null || n == "":
			v.Add("name", apperr.FieldRequired, "Nama mitra wajib diisi.")
		case runes(n) > 120:
			v.Add("name", apperr.FieldTooLong, "Nama mitra maksimal 120 karakter.")
		default:
			cols = append(cols, colVal{"name", n})
			name = n
		}
	} else if create {
		v.Add("name", apperr.FieldRequired, "Nama mitra wajib diisi.")
	}
	if b.Scheme.Set {
		if b.Scheme.Null || (b.Scheme.Val != SchemeProfitSharing && b.Scheme.Val != SchemeCustody) {
			v.Add("scheme", apperr.FieldRequired, "Skema pembayaran wajib dipilih.")
		} else {
			cols = append(cols, colVal{"scheme", b.Scheme.Val})
			scheme = b.Scheme.Val
		}
	} else if create {
		v.Add("scheme", apperr.FieldRequired, "Skema pembayaran wajib dipilih.")
	}
	text := func(o Opt[string], field, col string, max int, msg string) {
		if !o.Set {
			return
		}
		val := strings.TrimSpace(o.Val)
		if o.Null {
			val = ""
		}
		if runes(val) > max {
			v.Add(field, apperr.FieldTooLong, msg)
			return
		}
		cols = append(cols, colVal{col, nilIfEmpty(val)})
	}
	text(b.PicName, "pic_name", "pic_name", 100, "Nama PIC terlalu panjang.")
	text(b.Address, "address", "address", 300, "Alamat terlalu panjang.")
	text(b.Notes, "notes", "notes", 500, "Catatan terlalu panjang.")
	if b.Phone.Set {
		ph := strings.TrimSpace(b.Phone.Val)
		if b.Phone.Null {
			ph = ""
		}
		if ph == "" {
			cols = append(cols, colVal{"phone", nil})
		} else {
			digits := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", "+", "").Replace(ph)
			ok := len(digits) >= 8 && len(digits) <= 15 && len(ph) <= 30
			for _, c := range digits {
				if c < '0' || c > '9' {
					ok = false
				}
			}
			if ok {
				cols = append(cols, colVal{"phone", ph})
			} else {
				v.Add("phone", apperr.FieldInvalid, "Nomor telepon tidak valid.")
			}
		}
	}
	if b.Email.Set {
		em := strings.TrimSpace(b.Email.Val)
		if b.Email.Null {
			em = ""
		}
		if em != "" && (len(em) > 254 || !reEmail.MatchString(em)) {
			v.Add("email", apperr.FieldInvalid, "Format email tidak valid.")
		} else {
			cols = append(cols, colVal{"email", nilIfEmpty(em)})
		}
	}
	if b.BankAccount.Set {
		if b.BankAccount.Null {
			cols = append(cols, colVal{"bank_name", nil}, colVal{"bank_account_number", nil}, colVal{"bank_account_holder", nil})
		} else {
			ba := b.BankAccount.Val
			bn, an, ah := strings.TrimSpace(ba.BankName), strings.TrimSpace(ba.AccountNumber), strings.TrimSpace(ba.AccountHolder)
			if an == "" || len(an) > 40 || !reAcct.MatchString(an) {
				v.Add("bank_account.account_number", apperr.FieldInvalid, "Nomor rekening tidak valid.")
			}
			if runes(bn) > 60 {
				v.Add("bank_account.bank_name", apperr.FieldTooLong, "Nomor rekening tidak valid.")
			}
			if runes(ah) > 100 {
				v.Add("bank_account.account_holder", apperr.FieldTooLong, "Nomor rekening tidak valid.")
			}
			cols = append(cols, colVal{"bank_name", nilIfEmpty(bn)}, colVal{"bank_account_number", nilIfEmpty(an)}, colVal{"bank_account_holder", nilIfEmpty(ah)})
		}
	}
	return cols, name, scheme
}

func (s *Service) nameTaken(ctx context.Context, farmID, name, selfID string) (bool, error) {
	var taken bool
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partners WHERE farm_id = $1 AND lower(name) = lower($2) AND id <> $3)`,
		farmID, name, selfID).Scan(&taken)
	return taken, err
}

// CreatePartner — POST /v1/partners.
func (s *Service) CreatePartner(ctx context.Context, p *auth.Principal, b PartnerBody) (*PartnerView, error) {
	v := &Validation{}
	if b.Version != nil {
		v.Add("version", apperr.FieldNotAllowed, "Field version hanya untuk perubahan.")
	}
	cols, name, _ := validatePartner(b, true, v)
	if v.Failed() {
		return nil, v.Err()
	}
	taken, err := s.nameTaken(ctx, p.FarmID, name, id.New())
	if err != nil {
		return nil, internal(err)
	}
	if taken {
		return nil, apperr.Duplicate("Nama mitra sudah dipakai.")
	}
	n, err := s.nextDoc(ctx, p.FarmID, "MTR", 0, 0, "partners", "code", "MTR-%")
	if err != nil {
		return nil, internal(err)
	}
	pid := id.New()
	names := []string{"id", "farm_id", "code"}
	args := []any{pid, p.FarmID, fmt.Sprintf("MTR-%03d", n)}
	for _, c := range cols {
		names = append(names, c.Col)
		args = append(args, c.Val)
	}
	ph := make([]string, len(names))
	for i := range ph {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	if _, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO partners (`+strings.Join(names, ", ")+`) VALUES (`+strings.Join(ph, ", ")+`)`, args...); err != nil {
		if db.IsUnique(err, "partners_farm_name_key") {
			return nil, apperr.Duplicate("Nama mitra sudah dipakai.")
		}
		return nil, internal(err)
	}
	var scheme string
	for _, c := range cols {
		if c.Col == "scheme" {
			scheme, _ = c.Val.(string)
		}
	}
	if err := s.audit(ctx, "partner.create", "partner", pid, map[string]any{"name": map[string]any{"old": nil, "new": name}, "scheme": map[string]any{"old": nil, "new": scheme}}); err != nil {
		return nil, err
	}
	return s.partnerView(ctx, p, pid)
}

// UpdatePartner — PATCH /v1/partners/{id}.
func (s *Service) UpdatePartner(ctx context.Context, p *auth.Principal, partnerID string, b PartnerBody) (*PartnerView, error) {
	v := &Validation{}
	requireVersion(v, b.Version)
	cols, name, scheme := validatePartner(b, false, v)
	if v.Failed() {
		return nil, v.Err()
	}
	curScheme, _, curVersion, err := s.lockPartner(ctx, p.FarmID, partnerID)
	if err != nil {
		return nil, err
	}
	if *b.Version != curVersion {
		return nil, apperr.StaleVersion()
	}
	if scheme != "" && scheme != curScheme {
		var active bool
		if err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partner_contracts WHERE farm_id = $1 AND partner_id = $2 AND status = 'active')`,
			p.FarmID, partnerID).Scan(&active); err != nil {
			return nil, internal(err)
		}
		if active {
			return nil, apperr.StateConflict("Skema tidak dapat diubah selama ada kontrak aktif.")
		}
	}
	if name != "" {
		taken, err := s.nameTaken(ctx, p.FarmID, name, partnerID)
		if err != nil {
			return nil, internal(err)
		}
		if taken {
			return nil, apperr.Duplicate("Nama mitra sudah dipakai.")
		}
	}
	if len(cols) > 0 {
		sets := make([]string, 0, len(cols)+2)
		args := []any{partnerID, p.FarmID, curVersion}
		changed := make([]string, 0, len(cols))
		for _, c := range cols {
			args = append(args, c.Val)
			sets = append(sets, fmt.Sprintf("%s = $%d", c.Col, len(args)))
			changed = append(changed, c.Col)
		}
		sets = append(sets, "version = version + 1", "updated_at = now()")
		tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partners SET `+strings.Join(sets, ", ")+` WHERE id = $1 AND farm_id = $2 AND version = $3`, args...)
		if err != nil {
			if db.IsUnique(err, "partners_farm_name_key") {
				return nil, apperr.Duplicate("Nama mitra sudah dipakai.")
			}
			return nil, internal(err)
		}
		if tag.RowsAffected() == 0 {
			return nil, apperr.StaleVersion()
		}
		if err := s.audit(ctx, "partner.update", "partner", partnerID, map[string]any{"fields": changed}); err != nil {
			return nil, err
		}
	}
	return s.partnerView(ctx, p, partnerID)
}

// partnerView membaca mitra lewat keuangan.Service (konsisten dengan GET /v1/partners/{id}) + kolom tulis.
func (s *Service) partnerView(ctx context.Context, p *auth.Principal, partnerID string) (*PartnerView, error) {
	pt, err := s.kg.GetPartner(ctx, p, partnerID)
	if err != nil {
		return nil, err
	}
	var x PartnerExtra
	var code, phone, email, address, notes, bn, an, ah *string
	err = s.d.Q(ctx).QueryRow(ctx, `SELECT code, phone, email, address, notes, bank_name, bank_account_number, bank_account_holder, version
		FROM partners WHERE id = $1 AND farm_id = $2`, partnerID, p.FarmID).Scan(&code, &phone, &email, &address, &notes, &bn, &an, &ah, &x.Version)
	if err != nil {
		return nil, internal(err)
	}
	str := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	x.Code, x.Phone, x.Email, x.Address, x.Notes = str(code), str(phone), str(email), str(address), str(notes)
	if bn != nil || an != nil || ah != nil {
		x.Bank = &BankAccount{BankName: str(bn), AccountNumber: str(an), AccountHolder: str(ah)}
	}
	return &PartnerView{Partner: pt, Extra: x}, nil
}
