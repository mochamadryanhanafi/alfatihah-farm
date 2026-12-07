package admincore

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/httpx"
)

// Izin pengaturan & sistem.
const (
	PermSettingsView   = "settings.view"
	PermSettingsManage = "settings.manage"
	PermSystemView     = "system.view"
)

// Kunci kelompok pengaturan di tabel farm_settings.
const (
	keyGeneral   = "general"
	keyNumbering = "numbering"
	keyTemplates = "document_templates"
	keyLanguage  = "language"
)

// SettingMeta adalah versi dan waktu ubah terakhir satu kelompok pengaturan.
type SettingMeta struct {
	Version   int
	UpdatedAt time.Time
}

// loadSetting membaca satu kelompok pengaturan; baris belum ada = nilai bawaan `def` (version 1).
func loadSetting[T any](ctx context.Context, q db.Querier, farmID, key string, def T) (T, SettingMeta, error) {
	var (
		raw []byte
		m   SettingMeta
	)
	err := q.QueryRow(ctx, `SELECT value, version, updated_at FROM farm_settings WHERE farm_id = $1 AND key = $2`, farmID, key).
		Scan(&raw, &m.Version, &m.UpdatedAt)
	if err != nil {
		if db.IsNoRows(err) {
			return def, SettingMeta{Version: 1}, nil
		}
		return def, m, err
	}
	v := def // nilai bawaan dulu agar kunci yang belum tersimpan tetap berisi bawaan
	if err := json.Unmarshal(raw, &v); err != nil {
		return def, m, fmt.Errorf("admincore: pengaturan %s rusak: %w", key, err)
	}
	return v, m, nil
}

// saveSetting menyimpan dengan penguncian optimistik; ok=false → versi basi.
func saveSetting(ctx context.Context, q db.Querier, farmID, key string, v any, expect int, userID string) (newVersion int, ok bool, err error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return 0, false, err
	}
	var uid any
	if userID != "" {
		uid = userID
	}
	if expect == 1 {
		// Baris belum ada: simpan pertama = version 2. Bila sudah ada (balapan), lanjut ke UPDATE bergaris versi.
		tag, err := q.Exec(ctx, `INSERT INTO farm_settings (farm_id, key, value, version, updated_by) VALUES ($1, $2, $3, 2, $4)
			ON CONFLICT (farm_id, key) DO NOTHING`, farmID, key, raw, uid)
		if err != nil {
			return 0, false, err
		}
		if tag.RowsAffected() == 1 {
			return 2, true, nil
		}
	}
	err = q.QueryRow(ctx, `UPDATE farm_settings SET value = $3, version = version + 1, updated_by = $4, updated_at = now()
		WHERE farm_id = $1 AND key = $2 AND version = $5 RETURNING version`, farmID, key, raw, uid, expect).Scan(&newVersion)
	if err != nil {
		if db.IsNoRows(err) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return newVersion, true, nil
}

// diffFlat membandingkan dua nilai (lewat JSON) dan mengembalikan {path: {"old","new"}} untuk daun yang berubah.
func diffFlat(oldV, newV any) map[string]any {
	flat := func(v any) map[string]any {
		b, _ := json.Marshal(v)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		out := map[string]any{}
		var walk func(prefix string, x any)
		walk = func(prefix string, x any) {
			if mm, ok := x.(map[string]any); ok {
				for k, vv := range mm {
					p := k
					if prefix != "" {
						p = prefix + "." + k
					}
					walk(p, vv)
				}
				return
			}
			out[prefix] = x
		}
		walk("", m)
		return out
	}
	a, b := flat(oldV), flat(newV)
	changes := map[string]any{}
	for k, nv := range b {
		if ov, ok := a[k]; !ok || !reflect.DeepEqual(ov, nv) {
			changes[k] = map[string]any{"old": a[k], "new": nv}
		}
	}
	for k, ov := range a {
		if _, ok := b[k]; !ok {
			changes[k] = map[string]any{"old": ov, "new": nil}
		}
	}
	return changes
}

func (s *Service) writeAudit(ctx context.Context, action, entityType, entityID, label, reason string, changes map[string]any) error {
	if changes == nil {
		changes = map[string]any{}
	}
	if label != "" {
		changes["_label"] = label
	}
	if reason != "" {
		changes["_reason"] = reason
	}
	return audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: action, EntityType: entityType, EntityID: entityID, Changes: changes})
}

func (s *Service) auditSettings(ctx context.Context, p *auth.Principal, group, label string, oldV, newV any) error {
	changes := diffFlat(oldV, newV)
	if len(changes) == 0 {
		return nil
	}
	return s.writeAudit(ctx, "settings.update", "settings_"+group, p.FarmID, label, "", changes)
}

// --- validasi bantu --------------------------------------------------------------------------

func textField(v *apperr.Validation, o Opt[string], field string, max int, tooLongMsg string, dst **string) {
	if !o.Set {
		return
	}
	if o.Null {
		*dst = nil
		return
	}
	t := strings.TrimSpace(o.Value)
	if runes(t) > max {
		v.Add(field, apperr.FieldTooLong, tooLongMsg)
		return
	}
	*dst = nilIfEmpty(t)
}

func intField(v *apperr.Validation, o Opt[int64], field string, lo, hi int64, msg string, dst *int64) {
	if !o.Set {
		return
	}
	if o.Null || o.Value < lo || o.Value > hi {
		v.Add(field, apperr.FieldOutOfRange, msg)
		return
	}
	*dst = o.Value
}

func phoneOK(s string) bool { return len(s) <= 30 && phoneRe.MatchString(s) }

// ===============================================================================================
// 6.1.1 Umum
// ===============================================================================================

// GeneralSettings adalah isi tersimpan kelompok Umum (bentuk JSON = bentuk API, tanpa field turunan).
type GeneralSettings struct {
	Company    CompanySettings    `json:"company"`
	Operations OperationsSettings `json:"operations"`
}

// CompanySettings adalah identitas perusahaan.
type CompanySettings struct {
	Name         string  `json:"name"`
	Tagline      *string `json:"tagline"`
	Address      *string `json:"address"`
	Phone        *string `json:"phone"`
	Email        *string `json:"email"`
	PaymentInfo  *string `json:"payment_info"`
	LogoUploadID *string `json:"logo_upload_id"`
}

// OperationsSettings adalah ambang dan bawaan operasional.
type OperationsSettings struct {
	AnimalIDPrefix               string  `json:"animal_id_prefix"`
	WeightChangeThresholdPercent float64 `json:"weight_change_threshold_percent"`
	MaxWeightG                   int64   `json:"max_weight_g"`
	PenUtilizationWarningPercent int64   `json:"pen_utilization_warning_percent"`
	DefaultBlockCapacity         int64   `json:"default_block_capacity"`
	EnforceBlockCapacity         bool    `json:"enforce_block_capacity"`
	NearExpiryDays               int64   `json:"near_expiry_days"`
	SlaughterReadyWeightG        *int64  `json:"slaughter_ready_weight_g"`
	RequireTaskProof             bool    `json:"require_task_proof"`
	// MortalityDefaultPricePerKgAmount 💰 — nil = pakai bawaan modul ternak (Rp 90.000/kg). Hanya boleh
	// dilihat/diisi oleh finance.view/settings.manage (lihat canSeeGeneralMoney); dipakai sebagai sumber
	// GET /v1/mortalities/defaults dan harga bawaan POST /v1/mortalities (02 §4.9/§5.26/§5.27).
	MortalityDefaultPricePerKgAmount *int64 `json:"mortality_default_price_per_kg_amount"`
}

// GeneralPatch adalah isian PATCH /v1/settings/general.
type GeneralPatch struct {
	Version    *int             `json:"version"`
	Company    *CompanyPatch    `json:"company"`
	Operations *OperationsPatch `json:"operations"`
}

// CompanyPatch adalah bagian company.
type CompanyPatch struct {
	Name         Opt[string] `json:"name"`
	Tagline      Opt[string] `json:"tagline"`
	Address      Opt[string] `json:"address"`
	Phone        Opt[string] `json:"phone"`
	Email        Opt[string] `json:"email"`
	PaymentInfo  Opt[string] `json:"payment_info"`
	LogoUploadID Opt[string] `json:"logo_upload_id"`
}

// OperationsPatch adalah bagian operations.
type OperationsPatch struct {
	AnimalIDPrefix                   Opt[string]  `json:"animal_id_prefix"`
	WeightChangeThresholdPercent     Opt[float64] `json:"weight_change_threshold_percent"`
	MaxWeightG                       Opt[int64]   `json:"max_weight_g"`
	PenUtilizationWarningPercent     Opt[int64]   `json:"pen_utilization_warning_percent"`
	DefaultBlockCapacity             Opt[int64]   `json:"default_block_capacity"`
	EnforceBlockCapacity             Opt[bool]    `json:"enforce_block_capacity"`
	NearExpiryDays                   Opt[int64]   `json:"near_expiry_days"`
	SlaughterReadyWeightG            Opt[int64]   `json:"slaughter_ready_weight_g"`
	RequireTaskProof                 Opt[bool]    `json:"require_task_proof"`
	MortalityDefaultPricePerKgAmount Opt[int64]   `json:"mortality_default_price_per_kg_amount"`
}

// FileView adalah berkas unggahan pada respons (url hanya bila penanda tangan URL terpasang).
type FileView struct {
	URL         *string
	ContentType string
	Size        int64
}

var animalPrefixRe = regexp.MustCompile(`^[A-Z0-9-]{2,12}$`)

func defaultGeneral(farmName string) GeneralSettings {
	return GeneralSettings{
		Company: CompanySettings{Name: farmName},
		Operations: OperationsSettings{
			AnimalIDPrefix: "DMB", WeightChangeThresholdPercent: 30, MaxWeightG: 250_000,
			PenUtilizationWarningPercent: 90, DefaultBlockCapacity: 20, NearExpiryDays: 7,
		},
	}
}

func (s *Service) loadGeneral(ctx context.Context, farmID string) (GeneralSettings, SettingMeta, error) {
	name, err := s.st.farmName(ctx, farmID)
	if err != nil {
		return GeneralSettings{}, SettingMeta{}, err
	}
	return loadSetting(ctx, s.d.Q(ctx), farmID, keyGeneral, defaultGeneral(name))
}

// GetGeneral — GET /v1/settings/general.
func (s *Service) GetGeneral(ctx context.Context, p *auth.Principal) (GeneralSettings, SettingMeta, *FileView, error) {
	g, m, err := s.loadGeneral(ctx, p.FarmID)
	if err != nil {
		return g, m, nil, internal(err)
	}
	logo, err := s.fileView(ctx, p.FarmID, g.Company.LogoUploadID)
	return g, m, logo, internal(err)
}

// fileView memuat info berkas unggahan (+ URL bertanda tangan bila penanda tangan terpasang).
func (s *Service) fileView(ctx context.Context, farmID string, uploadID *string) (*FileView, error) {
	if uploadID == nil {
		return nil, nil
	}
	u, err := s.st.upload(ctx, farmID, *uploadID)
	if err != nil || u == nil {
		return nil, err
	}
	fv := &FileView{ContentType: u.ContentType, Size: u.Size}
	if s.signer != nil {
		url, err := s.signer.Sign(ctx, u.StorageKey, 5*time.Minute)
		if err != nil {
			return nil, err
		}
		fv.URL = &url
	}
	return fv, nil
}

// checkUpload memeriksa unggahan berkas pengaturan (purpose, jenis, ukuran); false → "tidak ditemukan".
func (s *Service) checkUpload(ctx context.Context, farmID string, id *string, purpose string, maxSize int64) (bool, error) {
	if id == nil {
		return true, nil
	}
	u, err := s.st.upload(ctx, farmID, *id)
	if err != nil {
		return false, err
	}
	if u == nil || u.Purpose != purpose || u.Size > maxSize {
		return false, nil
	}
	switch u.ContentType {
	case "image/png", "image/jpeg", "image/webp":
		return true, nil
	}
	return false, nil
}

const (
	logoMaxSize      = 2 << 20
	signatureMaxSize = 1 << 20
)

// UpdateGeneral — PATCH /v1/settings/general.
func (s *Service) UpdateGeneral(ctx context.Context, p *auth.Principal, in GeneralPatch) (GeneralSettings, SettingMeta, *FileView, error) {
	if err := requireVersion(in.Version); err != nil {
		return GeneralSettings{}, SettingMeta{}, nil, err
	}
	old, meta, err := s.loadGeneral(ctx, p.FarmID)
	if err != nil {
		return old, meta, nil, internal(err)
	}
	if meta.Version != *in.Version {
		return old, meta, nil, apperr.StaleVersion()
	}
	cur := old
	var v apperr.Validation
	if c := in.Company; c != nil {
		if c.Name.Set {
			n := strings.TrimSpace(c.Name.Value)
			if c.Name.Null || n == "" || runes(n) > 120 {
				v.Add("company.name", apperr.FieldRequired, "Nama perusahaan wajib diisi.")
			} else {
				cur.Company.Name = n
			}
		}
		textField(&v, c.Tagline, "company.tagline", 200, "Tagline terlalu panjang.", &cur.Company.Tagline)
		textField(&v, c.Address, "company.address", 300, "Alamat terlalu panjang.", &cur.Company.Address)
		textField(&v, c.PaymentInfo, "company.payment_info", 500, "Info rekening terlalu panjang.", &cur.Company.PaymentInfo)
		if c.Phone.Set {
			t := strings.TrimSpace(c.Phone.Value)
			switch {
			case c.Phone.Null || t == "":
				cur.Company.Phone = nil
			case !phoneOK(t):
				v.Add("company.phone", apperr.FieldInvalid, "Nomor telepon tidak valid.")
			default:
				cur.Company.Phone = &t
			}
		}
		if c.Email.Set {
			t := strings.TrimSpace(c.Email.Value)
			switch {
			case c.Email.Null || t == "":
				cur.Company.Email = nil
			case !validEmail(t):
				v.Add("company.email", apperr.FieldInvalid, "Format email tidak valid.")
			default:
				cur.Company.Email = &t
			}
		}
		if c.LogoUploadID.Set {
			if c.LogoUploadID.Null || strings.TrimSpace(c.LogoUploadID.Value) == "" {
				cur.Company.LogoUploadID = nil
			} else {
				id := strings.TrimSpace(c.LogoUploadID.Value)
				ok, err := s.checkUpload(ctx, p.FarmID, &id, "company_logo", logoMaxSize)
				if err != nil {
					return old, meta, nil, internal(err)
				}
				if !ok {
					v.Add("company.logo_upload_id", apperr.FieldNotFound, "Logo tidak ditemukan. Unggah ulang logo.")
				} else {
					cur.Company.LogoUploadID = &id
				}
			}
		}
	}
	if o := in.Operations; o != nil {
		op := &cur.Operations
		if o.AnimalIDPrefix.Set {
			t := strings.ToUpper(strings.TrimSpace(o.AnimalIDPrefix.Value))
			if o.AnimalIDPrefix.Null || !animalPrefixRe.MatchString(t) {
				v.Add("operations.animal_id_prefix", apperr.FieldInvalid, "Awalan Animal ID tidak valid.")
			} else {
				op.AnimalIDPrefix = t
			}
		}
		if o.WeightChangeThresholdPercent.Set {
			f := o.WeightChangeThresholdPercent.Value
			if o.WeightChangeThresholdPercent.Null || math.IsNaN(f) || f < 1 || f > 100 {
				v.Add("operations.weight_change_threshold_percent", apperr.FieldOutOfRange, "Batas perubahan bobot harus 1–100 %.")
			} else {
				op.WeightChangeThresholdPercent = f
			}
		}
		intField(&v, o.MaxWeightG, "operations.max_weight_g", 1_000, 1_000_000, "Bobot maksimum harus 1–1.000 kg.", &op.MaxWeightG)
		intField(&v, o.PenUtilizationWarningPercent, "operations.pen_utilization_warning_percent", 1, 100, "Batas utilisasi harus 1–100 %.", &op.PenUtilizationWarningPercent)
		intField(&v, o.DefaultBlockCapacity, "operations.default_block_capacity", 1, 1_000, "Kapasitas blok harus 1–1.000.", &op.DefaultBlockCapacity)
		intField(&v, o.NearExpiryDays, "operations.near_expiry_days", 1, 365, "Hari hampir kedaluwarsa harus 1–365.", &op.NearExpiryDays)
		if o.EnforceBlockCapacity.Set && !o.EnforceBlockCapacity.Null {
			op.EnforceBlockCapacity = o.EnforceBlockCapacity.Value
		}
		if o.RequireTaskProof.Set && !o.RequireTaskProof.Null {
			op.RequireTaskProof = o.RequireTaskProof.Value
		}
		if o.SlaughterReadyWeightG.Set {
			switch {
			case o.SlaughterReadyWeightG.Null:
				op.SlaughterReadyWeightG = nil
			case o.SlaughterReadyWeightG.Value < 1 || o.SlaughterReadyWeightG.Value > 1_000_000:
				v.Add("operations.slaughter_ready_weight_g", apperr.FieldOutOfRange, "Bobot siap potong tidak valid.")
			default:
				x := o.SlaughterReadyWeightG.Value
				op.SlaughterReadyWeightG = &x
			}
		}
		if o.MortalityDefaultPricePerKgAmount.Set {
			switch {
			case !s.CanSeeGeneralMoney(p):
				v.Add("operations.mortality_default_price_per_kg_amount", apperr.FieldNotAllowed, "Harga per kg tidak dapat diisi oleh akun ini.")
			case o.MortalityDefaultPricePerKgAmount.Null:
				op.MortalityDefaultPricePerKgAmount = nil
			case o.MortalityDefaultPricePerKgAmount.Value < 0:
				v.Add("operations.mortality_default_price_per_kg_amount", apperr.FieldOutOfRange, "Harga per kg tidak valid.")
			default:
				x := o.MortalityDefaultPricePerKgAmount.Value
				op.MortalityDefaultPricePerKgAmount = &x
			}
		}
	}
	if err := v.Err(); err != nil {
		return old, meta, nil, err
	}
	nv, ok, err := saveSetting(ctx, s.d.Q(ctx), p.FarmID, keyGeneral, cur, *in.Version, p.UserID)
	if err != nil {
		return old, meta, nil, internal(err)
	}
	if !ok {
		return old, meta, nil, apperr.StaleVersion()
	}
	if cur.Company.LogoUploadID != nil {
		if err := s.st.attachUpload(ctx, p.FarmID, *cur.Company.LogoUploadID); err != nil {
			return old, meta, nil, internal(err)
		}
	}
	if err := s.auditSettings(ctx, p, "general", "Pengaturan Umum", old, cur); err != nil {
		return old, meta, nil, internal(err)
	}
	logo, err := s.fileView(ctx, p.FarmID, cur.Company.LogoUploadID)
	if err != nil {
		return old, meta, nil, internal(err)
	}
	return cur, SettingMeta{Version: nv, UpdatedAt: s.now()}, logo, nil
}

// ===============================================================================================
// 6.1.2 Nomor dokumen
// ===============================================================================================

// Dokumen yang penomorannya dapat dikonfigurasi (enum numbering_doc).
const (
	DocSalesOrder   = "sales_order"
	DocWeighNote    = "weigh_note"
	DocInvoice      = "invoice"
	DocReceipt      = "receipt"
	DocDeliveryNote = "delivery_note"

	StyleSimple = "simple"
	StyleFormal = "formal"
)

// NumberingDocs adalah urutan dokumen pada pengaturan.
var NumberingDocs = []string{DocSalesOrder, DocWeighNote, DocInvoice, DocReceipt, DocDeliveryNote}

// NumberingPrefixes adalah awalan per dokumen.
type NumberingPrefixes struct {
	SalesOrder   string `json:"sales_order"`
	WeighNote    string `json:"weigh_note"`
	Invoice      string `json:"invoice"`
	Receipt      string `json:"receipt"`
	DeliveryNote string `json:"delivery_note"`
}

func (p NumberingPrefixes) get(doc string) string {
	switch doc {
	case DocSalesOrder:
		return p.SalesOrder
	case DocWeighNote:
		return p.WeighNote
	case DocInvoice:
		return p.Invoice
	case DocReceipt:
		return p.Receipt
	case DocDeliveryNote:
		return p.DeliveryNote
	}
	return ""
}

func (p *NumberingPrefixes) ptr(doc string) *string {
	switch doc {
	case DocSalesOrder:
		return &p.SalesOrder
	case DocWeighNote:
		return &p.WeighNote
	case DocInvoice:
		return &p.Invoice
	case DocReceipt:
		return &p.Receipt
	case DocDeliveryNote:
		return &p.DeliveryNote
	}
	return nil
}

// NumberingSettings adalah isi tersimpan kelompok Nomor Dokumen.
type NumberingSettings struct {
	Style           string            `json:"style"`
	FormalFixedCode *string           `json:"formal_fixed_code"`
	Prefixes        NumberingPrefixes `json:"prefixes"`
}

// NumberingPatch adalah isian PATCH dan preview (Version diabaikan pada preview).
type NumberingPatch struct {
	Version         *int           `json:"version"`
	Style           Opt[string]    `json:"style"`
	FormalFixedCode Opt[string]    `json:"formal_fixed_code"`
	Prefixes        *PrefixesPatch `json:"prefixes"`
}

// PrefixesPatch adalah bagian prefixes.
type PrefixesPatch struct {
	SalesOrder   Opt[string] `json:"sales_order"`
	WeighNote    Opt[string] `json:"weigh_note"`
	Invoice      Opt[string] `json:"invoice"`
	Receipt      Opt[string] `json:"receipt"`
	DeliveryNote Opt[string] `json:"delivery_note"`
}

func (p *PrefixesPatch) get(doc string) Opt[string] {
	switch doc {
	case DocSalesOrder:
		return p.SalesOrder
	case DocWeighNote:
		return p.WeighNote
	case DocInvoice:
		return p.Invoice
	case DocReceipt:
		return p.Receipt
	case DocDeliveryNote:
		return p.DeliveryNote
	}
	return Opt[string]{}
}

func defaultNumbering() NumberingSettings {
	return NumberingSettings{Style: StyleSimple, Prefixes: NumberingPrefixes{SalesOrder: "SO", WeighNote: "NT", Invoice: "INV", Receipt: "KW", DeliveryNote: "SJ"}}
}

var (
	prefixRe     = regexp.MustCompile(`^[A-Z0-9]{1,10}$`)
	fixedCodeRe  = regexp.MustCompile(`^[A-Z0-9/]{1,30}$`)
	romanMonths  = [...]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}
	numberingMsg = "Awalan tidak boleh sama dengan dokumen lain."
)

// FormatNumber membentuk nomor dari konfigurasi: sederhana PREFIX-YYYY-MM-NNNN; formal PREFIX-NNNN/KODE/ROMAWI/YYYY.
func FormatNumber(cfg NumberingSettings, doc string, date time.Time, seq int) string {
	prefix := cfg.Prefixes.get(doc)
	if cfg.Style == StyleFormal {
		return fmt.Sprintf("%s-%04d/%s/%s/%d", prefix, seq, deref(cfg.FormalFixedCode), romanMonths[int(date.Month())-1], date.Year())
	}
	return fmt.Sprintf("%s-%04d-%02d-%04d", prefix, date.Year(), int(date.Month()), seq)
}

func (s *Service) loadNumbering(ctx context.Context, farmID string) (NumberingSettings, SettingMeta, error) {
	return loadSetting(ctx, s.d.Q(ctx), farmID, keyNumbering, defaultNumbering())
}

// applyNumbering menerapkan patch ke cur dan memvalidasi hasil akhirnya (semua galat sekaligus).
func applyNumbering(cur NumberingSettings, in NumberingPatch) (NumberingSettings, error) {
	var v apperr.Validation
	if in.Style.Set {
		if in.Style.Null || (in.Style.Value != StyleSimple && in.Style.Value != StyleFormal) {
			v.Add("style", apperr.FieldInvalid, "Gaya penomoran tidak dikenal.")
		} else {
			cur.Style = in.Style.Value
		}
	}
	fixedBad := false
	if in.FormalFixedCode.Set {
		t := strings.ToUpper(strings.TrimSpace(in.FormalFixedCode.Value))
		switch {
		case in.FormalFixedCode.Null || t == "":
			cur.FormalFixedCode = nil
		case !fixedCodeRe.MatchString(t):
			v.Add("formal_fixed_code", apperr.FieldInvalid, "Kode tetap hanya boleh huruf besar, angka, dan garis miring (maksimal 30 karakter).")
			fixedBad = true
		default:
			cur.FormalFixedCode = &t
		}
	}
	if cur.Style == StyleFormal && !fixedBad && deref(cur.FormalFixedCode) == "" {
		v.Add("formal_fixed_code", apperr.FieldRequired, "Kode tetap wajib diisi untuk gaya formal.")
	}
	badDoc := map[string]bool{}
	if in.Prefixes != nil {
		for _, doc := range NumberingDocs {
			o := in.Prefixes.get(doc)
			if !o.Set {
				continue
			}
			t := strings.ToUpper(strings.TrimSpace(o.Value))
			switch {
			case o.Null || t == "":
				v.Add("prefixes."+doc, apperr.FieldRequired, "Awalan wajib diisi.")
				badDoc[doc] = true
			case !prefixRe.MatchString(t):
				v.Add("prefixes."+doc, apperr.FieldInvalid, "Awalan harus 1–10 karakter huruf besar atau angka.")
				badDoc[doc] = true
			default:
				*cur.Prefixes.ptr(doc) = t
			}
		}
	}
	seen := map[string]bool{}
	for _, doc := range NumberingDocs {
		if badDoc[doc] {
			continue
		}
		pf := cur.Prefixes.get(doc)
		if seen[pf] {
			v.Add("prefixes."+doc, apperr.FieldDuplicate, numberingMsg)
		}
		seen[pf] = true
	}
	return cur, v.Err()
}

// nextSeq membaca urutan terakhir yang terbit untuk konfigurasi tertentu (0 bila belum ada).
func lastSeq(ctx context.Context, q db.Querier, farmID string, cfg NumberingSettings, doc string, date time.Time) (int, error) {
	var last int
	var err error
	if cfg.Style == StyleFormal {
		err = q.QueryRow(ctx, `SELECT last FROM numbering_year_sequences WHERE farm_id = $1 AND prefix = $2 AND year = $3`,
			farmID, cfg.Prefixes.get(doc), date.Year()).Scan(&last)
	} else {
		err = q.QueryRow(ctx, `SELECT last FROM document_sequences WHERE farm_id = $1 AND prefix = $2 AND year = $3 AND month = $4`,
			farmID, cfg.Prefixes.get(doc), date.Year(), int(date.Month())).Scan(&last)
	}
	if err != nil {
		if db.IsNoRows(err) {
			return 0, nil
		}
		return 0, err
	}
	return last, nil
}

// examples menghitung nomor BERIKUTNYA per dokumen untuk konfigurasi cfg (tanpa menaikkan urutan).
func (s *Service) examples(ctx context.Context, farmID string, cfg NumberingSettings) (map[string]string, error) {
	date := jakartaDate(s.now())
	out := make(map[string]string, len(NumberingDocs))
	for _, doc := range NumberingDocs {
		last, err := lastSeq(ctx, s.d.Q(ctx), farmID, cfg, doc, date)
		if err != nil {
			return nil, err
		}
		out[doc] = FormatNumber(cfg, doc, date, last+1)
	}
	return out, nil
}

// GetNumbering — GET /v1/settings/numbering.
func (s *Service) GetNumbering(ctx context.Context, p *auth.Principal) (NumberingSettings, SettingMeta, map[string]string, error) {
	cfg, m, err := s.loadNumbering(ctx, p.FarmID)
	if err != nil {
		return cfg, m, nil, internal(err)
	}
	ex, err := s.examples(ctx, p.FarmID, cfg)
	return cfg, m, ex, internal(err)
}

// PreviewNumbering — POST /v1/settings/numbering/preview (tanpa efek tulis).
func (s *Service) PreviewNumbering(ctx context.Context, p *auth.Principal, in NumberingPatch) (map[string]string, error) {
	cur, _, err := s.loadNumbering(ctx, p.FarmID)
	if err != nil {
		return nil, internal(err)
	}
	next, err := applyNumbering(cur, in)
	if err != nil {
		return nil, err
	}
	ex, err := s.examples(ctx, p.FarmID, next)
	return ex, internal(err)
}

// UpdateNumbering — PATCH /v1/settings/numbering.
func (s *Service) UpdateNumbering(ctx context.Context, p *auth.Principal, in NumberingPatch) (NumberingSettings, SettingMeta, map[string]string, error) {
	if err := requireVersion(in.Version); err != nil {
		return NumberingSettings{}, SettingMeta{}, nil, err
	}
	old, meta, err := s.loadNumbering(ctx, p.FarmID)
	if err != nil {
		return old, meta, nil, internal(err)
	}
	if meta.Version != *in.Version {
		return old, meta, nil, apperr.StaleVersion()
	}
	cur, err := applyNumbering(old, in)
	if err != nil {
		return old, meta, nil, err
	}
	// Nomor berikutnya menurut konfigurasi baru tidak boleh sudah pernah terbit.
	if s.registry != nil {
		date := jakartaDate(s.now())
		for _, doc := range NumberingDocs {
			if cur.Style == old.Style && cur.Prefixes.get(doc) == old.Prefixes.get(doc) && deref(cur.FormalFixedCode) == deref(old.FormalFixedCode) {
				continue
			}
			last, err := lastSeq(ctx, s.d.Q(ctx), p.FarmID, cur, doc, date)
			if err != nil {
				return old, meta, nil, internal(err)
			}
			exists, err := s.registry.Exists(ctx, p.FarmID, doc, FormatNumber(cur, doc, date, last+1))
			if err != nil {
				return old, meta, nil, internal(err)
			}
			if exists {
				e := apperr.Duplicate("Nomor berikutnya sudah pernah terbit. Ubah awalan.")
				e.Fields = []apperr.Field{{Field: "prefixes." + doc, Code: apperr.FieldDuplicate, Message: "Nomor berikutnya sudah pernah terbit. Ubah awalan."}}
				return old, meta, nil, e
			}
		}
	}
	nv, ok, err := saveSetting(ctx, s.d.Q(ctx), p.FarmID, keyNumbering, cur, *in.Version, p.UserID)
	if err != nil {
		return old, meta, nil, internal(err)
	}
	if !ok {
		return old, meta, nil, apperr.StaleVersion()
	}
	if err := s.auditSettings(ctx, p, "numbering", "Nomor Dokumen", old, cur); err != nil {
		return old, meta, nil, internal(err)
	}
	ex, err := s.examples(ctx, p.FarmID, cur)
	if err != nil {
		return old, meta, nil, internal(err)
	}
	return cur, SettingMeta{Version: nv, UpdatedAt: s.now()}, ex, nil
}

// NextNumber menerbitkan nomor dokumen berikutnya sesuai pengaturan penomoran farm. Dipakai adaptor
// docseq modul penjualan (belum menggantikan platform/docseq): gaya sederhana mendelegasikan ke docseq.Next
// (urutan per bulan); gaya formal memakai urutan per tahun. WAJIB dipanggil di transaksi pembuat dokumen
// (upsert mengunci baris urutan sampai commit). doc = salah satu Doc*; date = tanggal dokumen (zona farm).
func NextNumber(ctx context.Context, q db.Querier, farmID, doc string, date time.Time) (string, error) {
	cfg, _, err := loadSetting(ctx, q, farmID, keyNumbering, defaultNumbering())
	if err != nil {
		return "", err
	}
	prefix := cfg.Prefixes.get(doc)
	if prefix == "" {
		return "", fmt.Errorf("admincore: dokumen %q tidak dikenal untuk penomoran", doc)
	}
	date = date.In(httpx.Jakarta)
	if cfg.Style != StyleFormal {
		return docseq.Next(ctx, q, farmID, prefix, date)
	}
	var last int
	if err := q.QueryRow(ctx, `INSERT INTO numbering_year_sequences (farm_id, prefix, year, last) VALUES ($1, $2, $3, 1)
		ON CONFLICT (farm_id, prefix, year) DO UPDATE SET last = numbering_year_sequences.last + 1 RETURNING last`,
		farmID, prefix, date.Year()).Scan(&last); err != nil {
		return "", fmt.Errorf("admincore: urutan nomor formal: %w", err)
	}
	return FormatNumber(cfg, doc, date, last), nil
}

// ===============================================================================================
// 6.1.3 Template dokumen
// ===============================================================================================

// DocumentTemplates adalah isi tersimpan kelompok Template Dokumen.
type DocumentTemplates struct {
	Bank              BankInfo    `json:"bank"`
	Signatory         PersonTitle `json:"signatory"`
	DefaultTaxPercent float64     `json:"default_tax_percent"`
	InvoiceFooter     *string     `json:"invoice_footer"`
	Receipt           ReceiptInfo `json:"receipt"`
	Chiller           ChillerInfo `json:"chiller"`
}

// BankInfo adalah rekening pada dokumen.
type BankInfo struct {
	Name          *string `json:"name"`
	AccountNumber *string `json:"account_number"`
	AccountHolder *string `json:"account_holder"`
}

// PersonTitle adalah nama + jabatan penandatangan.
type PersonTitle struct {
	Name  *string `json:"name"`
	Title *string `json:"title"`
}

// SignerInfo adalah penerima/penyetuju kwitansi.
type SignerInfo struct {
	Name              *string `json:"name"`
	Title             *string `json:"title"`
	SignatureUploadID *string `json:"signature_upload_id"`
}

// ReceiptInfo adalah kop/catatan kwitansi.
type ReceiptInfo struct {
	Instagram  *string    `json:"instagram"`
	AdminPhone *string    `json:"admin_phone"`
	Note       *string    `json:"note"`
	Receiver   SignerInfo `json:"receiver"`
	Approver   SignerInfo `json:"approver"`
}

// ChillerInfo adalah tarif lampiran chiller 💰.
type ChillerInfo struct {
	RatePerKmAmount                 int64  `json:"rate_per_km_amount"`
	DriverOvertimeRatePerHourAmount int64  `json:"driver_overtime_rate_per_hour_amount"`
	WorkStartTime                   string `json:"work_start_time"`
	WorkEndTime                     string `json:"work_end_time"`
}

// TemplatesPatch adalah isian PATCH /v1/settings/document-templates.
type TemplatesPatch struct {
	Version           *int          `json:"version"`
	Bank              *BankPatch    `json:"bank"`
	Signatory         *PersonPatch  `json:"signatory"`
	DefaultTaxPercent Opt[float64]  `json:"default_tax_percent"`
	InvoiceFooter     Opt[string]   `json:"invoice_footer"`
	Receipt           *ReceiptPatch `json:"receipt"`
	Chiller           *ChillerPatch `json:"chiller"`
}

// BankPatch dst. adalah bagian-bagian TemplatesPatch.
type BankPatch struct {
	Name          Opt[string] `json:"name"`
	AccountNumber Opt[string] `json:"account_number"`
	AccountHolder Opt[string] `json:"account_holder"`
}

// PersonPatch adalah nama + jabatan.
type PersonPatch struct {
	Name  Opt[string] `json:"name"`
	Title Opt[string] `json:"title"`
}

// SignerPatch adalah penerima/penyetuju.
type SignerPatch struct {
	Name              Opt[string] `json:"name"`
	Title             Opt[string] `json:"title"`
	SignatureUploadID Opt[string] `json:"signature_upload_id"`
}

// ReceiptPatch adalah bagian receipt.
type ReceiptPatch struct {
	Instagram  Opt[string]  `json:"instagram"`
	AdminPhone Opt[string]  `json:"admin_phone"`
	Note       Opt[string]  `json:"note"`
	Receiver   *SignerPatch `json:"receiver"`
	Approver   *SignerPatch `json:"approver"`
}

// ChillerPatch adalah bagian chiller.
type ChillerPatch struct {
	RatePerKmAmount                 Opt[int64]  `json:"rate_per_km_amount"`
	DriverOvertimeRatePerHourAmount Opt[int64]  `json:"driver_overtime_rate_per_hour_amount"`
	WorkStartTime                   Opt[string] `json:"work_start_time"`
	WorkEndTime                     Opt[string] `json:"work_end_time"`
}

var (
	accountNumberRe = regexp.MustCompile(`^[0-9 \-]+$`)
	hhmmRe          = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

func defaultTemplates() DocumentTemplates {
	return DocumentTemplates{Chiller: ChillerInfo{WorkStartTime: "08:00", WorkEndTime: "17:00"}}
}

// TemplatesView adalah template + info berkas tanda tangan untuk respons.
type TemplatesView struct {
	DocumentTemplates
	ReceiverSignature *FileView
	ApproverSignature *FileView
	ShowMoney         bool
}

func (s *Service) canSeeTemplateMoney(p *auth.Principal) bool {
	return p.CanSeeMoney() || p.Can(PermSettingsManage)
}

// CanSeeGeneralMoney melaporkan izin untuk melihat/mengisi operations.mortality_default_price_per_kg_amount
// (satu-satunya field 💰 di GeneralSettings). Dipakai handler untuk menghilangkan field di GET.
func (s *Service) CanSeeGeneralMoney(p *auth.Principal) bool {
	return p.CanSeeMoney() || p.Can(PermSettingsManage)
}

func (s *Service) templatesView(ctx context.Context, p *auth.Principal, t DocumentTemplates) (*TemplatesView, error) {
	rs, err := s.fileView(ctx, p.FarmID, t.Receipt.Receiver.SignatureUploadID)
	if err != nil {
		return nil, err
	}
	as, err := s.fileView(ctx, p.FarmID, t.Receipt.Approver.SignatureUploadID)
	if err != nil {
		return nil, err
	}
	return &TemplatesView{DocumentTemplates: t, ReceiverSignature: rs, ApproverSignature: as, ShowMoney: s.canSeeTemplateMoney(p)}, nil
}

// GetTemplates — GET /v1/settings/document-templates.
func (s *Service) GetTemplates(ctx context.Context, p *auth.Principal) (*TemplatesView, SettingMeta, error) {
	t, m, err := loadSetting(ctx, s.d.Q(ctx), p.FarmID, keyTemplates, defaultTemplates())
	if err != nil {
		return nil, m, internal(err)
	}
	tv, err := s.templatesView(ctx, p, t)
	return tv, m, internal(err)
}

func personFields(v *apperr.Validation, prefix string, name, title Opt[string], dstName, dstTitle **string) {
	textField(v, name, prefix+".name", 100, "Nama terlalu panjang (maksimal 100 karakter).", dstName)
	textField(v, title, prefix+".title", 100, "Jabatan terlalu panjang (maksimal 100 karakter).", dstTitle)
}

// UpdateTemplates — PATCH /v1/settings/document-templates.
func (s *Service) UpdateTemplates(ctx context.Context, p *auth.Principal, in TemplatesPatch) (*TemplatesView, SettingMeta, error) {
	if err := requireVersion(in.Version); err != nil {
		return nil, SettingMeta{}, err
	}
	old, meta, err := loadSetting(ctx, s.d.Q(ctx), p.FarmID, keyTemplates, defaultTemplates())
	if err != nil {
		return nil, meta, internal(err)
	}
	if meta.Version != *in.Version {
		return nil, meta, apperr.StaleVersion()
	}
	cur := old
	var v apperr.Validation
	if b := in.Bank; b != nil {
		textField(&v, b.Name, "bank.name", 60, "Nama bank terlalu panjang.", &cur.Bank.Name)
		textField(&v, b.AccountHolder, "bank.account_holder", 100, "Nama pemilik rekening terlalu panjang.", &cur.Bank.AccountHolder)
		if b.AccountNumber.Set {
			t := strings.TrimSpace(b.AccountNumber.Value)
			switch {
			case b.AccountNumber.Null || t == "":
				cur.Bank.AccountNumber = nil
			case len(t) > 40 || !accountNumberRe.MatchString(t):
				v.Add("bank.account_number", apperr.FieldInvalid, "Nomor rekening tidak valid.")
			default:
				cur.Bank.AccountNumber = &t
			}
		}
	}
	if sg := in.Signatory; sg != nil {
		personFields(&v, "signatory", sg.Name, sg.Title, &cur.Signatory.Name, &cur.Signatory.Title)
	}
	if in.DefaultTaxPercent.Set {
		f := in.DefaultTaxPercent.Value
		if in.DefaultTaxPercent.Null || math.IsNaN(f) || f < 0 || f > 100 || math.Abs(f*10-math.Round(f*10)) > 1e-9 {
			v.Add("default_tax_percent", apperr.FieldOutOfRange, "Pajak harus 0–100 %.")
		} else {
			cur.DefaultTaxPercent = f
		}
	}
	textField(&v, in.InvoiceFooter, "invoice_footer", 500, "Catatan kaki terlalu panjang.", &cur.InvoiceFooter)
	var attach []string
	if r := in.Receipt; r != nil {
		textField(&v, r.Instagram, "receipt.instagram", 60, "Akun Instagram terlalu panjang.", &cur.Receipt.Instagram)
		textField(&v, r.Note, "receipt.note", 300, "Catatan terlalu panjang.", &cur.Receipt.Note)
		if r.AdminPhone.Set {
			t := strings.TrimSpace(r.AdminPhone.Value)
			switch {
			case r.AdminPhone.Null || t == "":
				cur.Receipt.AdminPhone = nil
			case !phoneOK(t):
				v.Add("receipt.admin_phone", apperr.FieldInvalid, "Nomor telepon tidak valid.")
			default:
				cur.Receipt.AdminPhone = &t
			}
		}
		for _, side := range []struct {
			name  string
			patch *SignerPatch
			dst   *SignerInfo
		}{{"receiver", r.Receiver, &cur.Receipt.Receiver}, {"approver", r.Approver, &cur.Receipt.Approver}} {
			if side.patch == nil {
				continue
			}
			prefix := "receipt." + side.name
			personFields(&v, prefix, side.patch.Name, side.patch.Title, &side.dst.Name, &side.dst.Title)
			if o := side.patch.SignatureUploadID; o.Set {
				if o.Null || strings.TrimSpace(o.Value) == "" {
					side.dst.SignatureUploadID = nil
				} else {
					id := strings.TrimSpace(o.Value)
					ok, err := s.checkUpload(ctx, p.FarmID, &id, "signature", signatureMaxSize)
					if err != nil {
						return nil, meta, internal(err)
					}
					if !ok {
						v.Add(prefix+".signature_upload_id", apperr.FieldNotFound, "Tanda tangan tidak ditemukan. Unggah ulang.")
					} else {
						side.dst.SignatureUploadID = &id
						attach = append(attach, id)
					}
				}
			}
		}
	}
	if c := in.Chiller; c != nil {
		for _, f := range []struct {
			o     Opt[int64]
			field string
			dst   *int64
		}{{c.RatePerKmAmount, "chiller.rate_per_km_amount", &cur.Chiller.RatePerKmAmount},
			{c.DriverOvertimeRatePerHourAmount, "chiller.driver_overtime_rate_per_hour_amount", &cur.Chiller.DriverOvertimeRatePerHourAmount}} {
			if !f.o.Set {
				continue
			}
			if f.o.Null || f.o.Value < 0 {
				v.Add(f.field, apperr.FieldOutOfRange, "Tarif harus 0 atau lebih.")
			} else {
				*f.dst = f.o.Value
			}
		}
		for _, f := range []struct {
			o     Opt[string]
			field string
			dst   *string
		}{{c.WorkStartTime, "chiller.work_start_time", &cur.Chiller.WorkStartTime}, {c.WorkEndTime, "chiller.work_end_time", &cur.Chiller.WorkEndTime}} {
			if !f.o.Set {
				continue
			}
			if f.o.Null || !hhmmRe.MatchString(f.o.Value) {
				v.Add(f.field, apperr.FieldInvalid, "Jam harus berformat HH:MM.")
			} else {
				*f.dst = f.o.Value
			}
		}
	}
	if cur.Chiller.WorkStartTime >= cur.Chiller.WorkEndTime {
		v.Add("chiller.work_start_time", apperr.FieldInvalid, "Jam kerja mulai harus sebelum jam selesai.")
	}
	if err := v.Err(); err != nil {
		return nil, meta, err
	}
	nv, ok, err := saveSetting(ctx, s.d.Q(ctx), p.FarmID, keyTemplates, cur, *in.Version, p.UserID)
	if err != nil {
		return nil, meta, internal(err)
	}
	if !ok {
		return nil, meta, apperr.StaleVersion()
	}
	for _, id := range attach {
		if err := s.st.attachUpload(ctx, p.FarmID, id); err != nil {
			return nil, meta, internal(err)
		}
	}
	if err := s.auditSettings(ctx, p, "templates", "Template Dokumen", old, cur); err != nil {
		return nil, meta, internal(err)
	}
	tv, err := s.templatesView(ctx, p, cur)
	return tv, SettingMeta{Version: nv, UpdatedAt: s.now()}, internal(err)
}

// ===============================================================================================
// 6.1.4 Bahasa default
// ===============================================================================================

// LanguageSettings adalah bahasa bawaan sistem.
type LanguageSettings struct {
	DefaultLanguage string `json:"default_language"`
}

// SupportedLanguages adalah bahasa yang didukung.
var SupportedLanguages = []string{"id", "en"}

// GetLanguage — GET /v1/settings/language.
func (s *Service) GetLanguage(ctx context.Context, p *auth.Principal) (LanguageSettings, SettingMeta, error) {
	l, m, err := loadSetting(ctx, s.d.Q(ctx), p.FarmID, keyLanguage, LanguageSettings{DefaultLanguage: "id"})
	return l, m, internal(err)
}

// UpdateLanguage — PATCH /v1/settings/language.
func (s *Service) UpdateLanguage(ctx context.Context, p *auth.Principal, version *int, lang Opt[string]) (LanguageSettings, SettingMeta, error) {
	if err := requireVersion(version); err != nil {
		return LanguageSettings{}, SettingMeta{}, err
	}
	old, meta, err := loadSetting(ctx, s.d.Q(ctx), p.FarmID, keyLanguage, LanguageSettings{DefaultLanguage: "id"})
	if err != nil {
		return old, meta, internal(err)
	}
	if meta.Version != *version {
		return old, meta, apperr.StaleVersion()
	}
	cur := old
	if lang.Set {
		if lang.Null || (lang.Value != "id" && lang.Value != "en") {
			var v apperr.Validation
			v.Add("default_language", apperr.FieldInvalid, "Bahasa tidak didukung.")
			return old, meta, v.Err()
		}
		cur.DefaultLanguage = lang.Value
	}
	nv, ok, err := saveSetting(ctx, s.d.Q(ctx), p.FarmID, keyLanguage, cur, *version, p.UserID)
	if err != nil {
		return old, meta, internal(err)
	}
	if !ok {
		return old, meta, apperr.StaleVersion()
	}
	if err := s.auditSettings(ctx, p, "language", "Bahasa Default", old, cur); err != nil {
		return old, meta, internal(err)
	}
	return cur, SettingMeta{Version: nv, UpdatedAt: s.now()}, nil
}

// defaultLanguage dipakai pembuatan user baru.
func (s *Service) defaultLanguage(ctx context.Context, farmID string) (string, error) {
	l, _, err := loadSetting(ctx, s.d.Q(ctx), farmID, keyLanguage, LanguageSettings{DefaultLanguage: "id"})
	return l.DefaultLanguage, err
}

// ===============================================================================================
// 6.1.5 Informasi sistem
// ===============================================================================================

// SystemInfo adalah isi GET /v1/settings/system.
type SystemInfo struct {
	APIVersion       string
	Build            string
	Environment      string
	ServerTime       time.Time
	DBVersion        string
	DBStatus         string
	Counts           []CountItem
	LastAlertAt      *time.Time
	MaintenanceNotes []string
}

// GetSystem — GET /v1/settings/system.
func (s *Service) GetSystem(ctx context.Context, p *auth.Principal) (*SystemInfo, error) {
	info := &SystemInfo{
		APIVersion: APIVersion, Build: Build, Environment: s.opts.Environment, ServerTime: s.now(),
		DBStatus: "ok", MaintenanceNotes: append([]string{}, s.opts.MaintenanceNotes...),
	}
	ver, err := s.st.dbVersion(ctx)
	if err != nil {
		info.DBStatus = "unavailable"
	} else {
		info.DBVersion = ver
	}
	counts, err := s.st.coreCounts(ctx, p.FarmID)
	if err != nil {
		return nil, internal(err)
	}
	if s.stats != nil {
		extra, err := s.stats.Counts(ctx, p.FarmID)
		if err != nil {
			return nil, internal(err)
		}
		counts = append(extra, counts...)
		if t, err := s.stats.LastAlertAt(ctx, p.FarmID); err != nil {
			return nil, internal(err)
		} else {
			info.LastAlertAt = t
		}
	}
	sort.SliceStable(counts, func(i, j int) bool { return countOrder(counts[i].Key) < countOrder(counts[j].Key) })
	info.Counts = counts
	return info, nil
}

func countOrder(key string) int {
	for i, k := range []string{"livestock", "users", "employees", "customers", "sales_orders", "invoices", "expenses", "audit_logs"} {
		if k == key {
			return i
		}
	}
	return 99
}
