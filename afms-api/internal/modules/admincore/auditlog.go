package admincore

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// PermAuditView adalah izin Audit Trail.
const PermAuditView = "audit.view"

// Nilai enum audit_action.
var auditActions = []string{"create", "update", "delete", "void", "cancel", "approve", "reject", "close", "reopen", "export", "import", "login", "other"}

// moduleAlias memetakan awalan aksi/jenis catatan ke kunci domain (module) bila berbeda.
// Aksi `<awalan>.<verba>` di audit_log: module = alias[awalan] atau awalan itu sendiri.
var moduleAlias = map[string]string{
	"expense": "finance", "revenue": "finance", "payroll": "payroll",
	"sales_order": "sales", "weigh_note": "sales", "delivery_note": "sales", "customer": "sales",
	"invoice": "sales", "payment": "sales", "receipt": "sales", "shipment": "sales",
	"accounting_period": "period", "adjustment": "period",
	"pen": "master", "block": "master", "shift": "master", "breed": "master", "supplier": "master", "product": "master",
	"master_data": "master", "stock_item": "inventory",
}

func moduleOf(action, entityType string) string {
	prefix := action
	if i := strings.IndexByte(action, '.'); i > 0 {
		prefix = action[:i]
	} else if entityType != "" {
		prefix = entityType
	}
	if m, ok := moduleAlias[prefix]; ok {
		return m
	}
	return prefix
}

// prefixesOfModule mengembalikan semua awalan aksi yang dipetakan ke `module`.
func prefixesOfModule(module string) []string {
	out := []string{module}
	for p, m := range moduleAlias {
		if m == module && p != module {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func actionOf(action string) string {
	i := strings.LastIndexByte(action, '.')
	verb := action
	if i >= 0 {
		verb = action[i+1:]
	}
	for _, a := range auditActions {
		if a == verb {
			return a
		}
	}
	return "other"
}

// Change adalah satu baris "nilai lama → nilai baru".
type Change struct {
	Field      string
	Label      string
	Old        any
	New        any
	IsRedacted bool
}

// MarshalJSON menghilangkan old/new bila disamarkan (label tetap).
func (c Change) MarshalJSON() ([]byte, error) {
	m := map[string]any{"field": c.Field, "label": c.Label, "is_redacted": c.IsRedacted}
	if !c.IsRedacted {
		m["old"], m["new"] = c.Old, c.New
	}
	return json.Marshal(m)
}

// AuditEntry adalah AuditLog (§5.6).
type AuditEntry struct {
	ID           string
	OccurredAt   time.Time
	ActorID      string
	ActorName    string
	Action       string
	Module       string
	RecordType   string
	RecordID     *string
	RecordLabel  *string
	Changes      []Change // daftar: dipotong 4
	Reason       *string
	IP           *string
	UserAgent    *string
	RequestID    string
	changesTotal int
}

// AuditFilter adalah saringan daftar audit.
type AuditFilter struct {
	Q            string
	From, To     time.Time // tanggal kalender farm, inklusif
	ActorID      string
	Module       string
	Actions      []string
	RecordType   string
	RecordID     string
	Limit        int
	moduleFilter []string
	Cursor       auditCursor
}

type auditCursor struct {
	T  time.Time `json:"t"`
	ID string    `json:"id"`
}

// ParseAuditCursor mendekode kursor; kosong = halaman pertama.
func ParseAuditCursor(s string) (auditCursor, error) {
	var c auditCursor
	return c, httpx.DecodeCursor(s, &c)
}

// EncodeAuditCursor membentuk kursor dari butir terakhir halaman.
func EncodeAuditCursor(e AuditEntry) string {
	return httpx.EncodeCursor(auditCursor{T: e.OccurredAt, ID: e.ID})
}

var fieldLabels = map[string]string{
	"name": "Nama", "email": "Email", "phone": "Telepon", "language": "Bahasa", "is_active": "Aktif", "status": "Status",
	"memberships": "Keanggotaan", "employee_id": "ABK", "password": "Kata Sandi", "description": "Deskripsi",
	"home_variant": "Tampilan Beranda", "can_manage_on_web": "Kelola di Web", "code": "Kode", "prefix": "Awalan",
	"permissions.added": "Izin Ditambah", "permissions.removed": "Izin Dicabut", "revoked": "Dicabut", "invitation": "Undangan",
	"company.name": "Nama Perusahaan", "company.tagline": "Tagline", "company.address": "Alamat", "company.phone": "Telepon",
	"company.email": "Email", "company.payment_info": "Info Rekening", "company.logo_upload_id": "Logo",
	"operations.animal_id_prefix": "Awalan Animal ID", "operations.max_weight_g": "Bobot Maksimum",
	"operations.weight_change_threshold_percent": "Batas Perubahan Bobot", "operations.near_expiry_days": "Hari Hampir Kedaluwarsa",
	"operations.pen_utilization_warning_percent": "Batas Utilisasi Kandang", "operations.default_block_capacity": "Kapasitas Blok Bawaan",
	"operations.enforce_block_capacity": "Tegakkan Kapasitas Blok", "operations.slaughter_ready_weight_g": "Bobot Siap Potong",
	"operations.require_task_proof": "Wajib Foto Bukti Tugas", "style": "Gaya Penomoran", "formal_fixed_code": "Kode Tetap",
	"prefixes.sales_order": "Awalan Sales Order", "prefixes.weigh_note": "Awalan Nota Timbang", "prefixes.invoice": "Awalan Invoice",
	"prefixes.receipt": "Awalan Kwitansi", "prefixes.delivery_note": "Awalan Surat Jalan", "default_language": "Bahasa Default",
	"default_tax_percent": "Pajak Default", "invoice_footer": "Catatan Kaki Invoice", "bank.name": "Nama Bank",
	"bank.account_number": "Nomor Rekening", "bank.account_holder": "Pemilik Rekening", "due_date": "Jatuh Tempo",
	"amount": "Nominal", "date": "Tanggal", "first_use": "Pemakaian Pertama",
}

func labelOf(field string) string {
	if l, ok := fieldLabels[field]; ok {
		return l
	}
	parts := strings.FieldsFunc(field, func(r rune) bool { return r == '_' || r == '.' })
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func isSecretField(field string) bool {
	f := strings.ToLower(field)
	for _, k := range []string{"password", "token", "secret", "hash"} {
		if strings.Contains(f, k) {
			return true
		}
	}
	return false
}

func isMoneyField(field string) bool {
	f := strings.ToLower(field)
	last := f
	if i := strings.LastIndexByte(f, '.'); i >= 0 {
		last = f[i+1:]
	}
	for _, suf := range []string{"_amount", "_price", "_cost", "_fee", "_salary", "_balance", "_hpp"} {
		if strings.HasSuffix(last, suf) {
			return true
		}
	}
	switch last {
	case "amount", "price", "cost", "fee", "salary", "balance", "hpp", "total", "nominal":
		return true
	}
	return false
}

// parseChanges mengubah kolom changes (jsonb) menjadi daftar Change dan metadata (_label, _reason).
// Kunci berawalan "_" adalah metadata; nilai bukan {old,new} diperlakukan sebagai nilai baru.
func parseChanges(raw []byte, canSeeMoney bool) (changes []Change, label, reason *string) {
	if len(raw) == 0 {
		return nil, nil, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, nil, nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := m[k]
		if strings.HasPrefix(k, "_") {
			var s string
			if json.Unmarshal(v, &s) == nil && s != "" {
				switch k {
				case "_label":
					label = &s
				case "_reason":
					reason = &s
				}
			}
			continue
		}
		c := Change{Field: k, Label: labelOf(k)}
		var pair map[string]any
		if err := json.Unmarshal(v, &pair); err == nil && pair != nil && hasKey(pair, "old", "new") {
			c.Old, c.New = pair["old"], pair["new"]
		} else {
			var anyV any
			_ = json.Unmarshal(v, &anyV)
			c.New = anyV
		}
		switch {
		case isSecretField(k):
			c.Old, c.New = "***", "***"
		case isMoneyField(k) && !canSeeMoney:
			c.Old, c.New, c.IsRedacted = nil, nil, true
		}
		changes = append(changes, c)
	}
	return changes, label, reason
}

func hasKey(m map[string]any, keys ...string) bool {
	for _, k := range keys {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

const previewMax = 4

func (s *Service) toEntry(p *auth.Principal, r auditRow, detail bool) AuditEntry {
	changes, label, reason := parseChanges(r.Changes, p.CanSeeMoney())
	e := AuditEntry{
		ID: r.ID, OccurredAt: r.At, ActorID: r.UserID, ActorName: r.UserName, Action: actionOf(r.Action),
		Module: moduleOf(r.Action, r.EntityType), RecordType: r.EntityType, RecordID: r.EntityID,
		RecordLabel: label, Reason: reason, RequestID: r.RequestID, changesTotal: len(changes),
	}
	if detail {
		e.Changes = changes
	} else if len(changes) > previewMax {
		e.Changes = changes[:previewMax]
	} else {
		e.Changes = changes
	}
	if e.Changes == nil {
		e.Changes = []Change{}
	}
	return e
}

// ListAudit — GET /v1/audit-logs. Mengembalikan butir, total (mengikuti saringan), dan apakah ada halaman berikutnya.
func (s *Service) ListAudit(ctx context.Context, p *auth.Principal, f AuditFilter) ([]AuditEntry, int, bool, error) {
	var v apperr.Validation
	if f.RecordID != "" && f.RecordType == "" {
		v.Add("record_type", apperr.FieldRequired, "Jenis catatan wajib diisi bersama ID catatan.")
	}
	for _, a := range f.Actions {
		if actionOf("x."+a) != a {
			return nil, 0, false, apperr.BadRequest("Parameter action tidak dikenal.")
		}
	}
	today := jakartaDate(s.now())
	switch {
	case f.From.IsZero() && f.To.IsZero():
		if f.RecordID == "" { // riwayat satu dokumen: tanpa batas bawah 7 hari
			f.To = today
			f.From = today.AddDate(0, 0, -6)
		}
	case f.To.IsZero():
		f.To = today
	case f.From.IsZero():
		f.From = f.To.AddDate(0, 0, -6)
	}
	if !f.From.IsZero() && !f.To.IsZero() {
		if f.To.Before(f.From) {
			v.Add("from", apperr.FieldInvalid, "Tanggal mulai tidak boleh setelah tanggal akhir.")
		} else if f.To.Sub(f.From) > 365*24*time.Hour {
			v.Add("to", apperr.FieldOutOfRange, "Rentang tanggal maksimal 1 tahun.")
		}
	}
	if err := v.Err(); err != nil {
		return nil, 0, false, err
	}
	if f.Module != "" {
		f.moduleFilter = prefixesOfModule(f.Module)
	}
	var (
		rows  []auditRow
		total int
	)
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		var err error
		rows, total, err = s.st.listAudit(ctx, p.FarmID, f)
		return err
	})
	if err != nil {
		return nil, 0, false, internal(err)
	}
	more := len(rows) > f.Limit
	if more {
		rows = rows[:f.Limit]
	}
	out := make([]AuditEntry, len(rows))
	for i, r := range rows {
		out[i] = s.toEntry(p, r, false)
	}
	return out, total, more, nil
}

// GetAudit — GET /v1/audit-logs/{id}: detail dengan seluruh perubahan.
func (s *Service) GetAudit(ctx context.Context, p *auth.Principal, auditID string) (*AuditEntry, error) {
	if !id.Valid(auditID) {
		return nil, apperr.NotFound()
	}
	r, err := s.st.auditRow(ctx, p.FarmID, auditID)
	if err != nil {
		return nil, internal(err)
	}
	if r == nil {
		return nil, apperr.NotFound()
	}
	e := s.toEntry(p, *r, true)
	return &e, nil
}
