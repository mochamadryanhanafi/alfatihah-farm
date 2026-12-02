package umum

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Retensi notifikasi yang terlihat (kontrak §5.14 ⚠).
const notificationRetentionDays = 90

// TopicNotify adalah topik outbox untuk pembuatan notifikasi; payload = JSON NotificationInput (NotifyJSON).
const TopicNotify = "notification.create"

// Severity notifikasi (§3.4).
const (
	SeverityImportant = "important"
	SeverityWarning   = "warning"
	SeverityInfo      = "info"
)

// typeDefaults: izin pelihat dan tingkat bawaan tiap jenis notifikasi (§3.10). Jenis di luar tabel ini boleh
// dipakai domain lain asal NotificationInput.RequiredPermission dan Severity diisi eksplisit.
var typeDefaults = map[string]struct{ perm, severity string }{
	"invoice_overdue":   {"invoice.view", SeverityImportant},
	"weight_anomaly":    {"weighing.view", SeverityWarning},
	"livestock_sick":    {"health.view", SeverityWarning},
	"feed_stock_low":    {"feed.view", SeverityWarning},
	"handover_variance": {"variance.view", SeverityWarning},
	"pen_almost_full":   {"farm.view", SeverityInfo},
	"livestock_death":   {"mortality.view", SeverityImportant},
}

// NotificationInput adalah masukan Notify. Tulis teks TANPA bergantung pembaca: Message boleh memuat rupiah (💰),
// MessagePlain adalah versi tanpa rupiah yang dikirim ke pembaca tanpa finance.view. Bila Message memuat "Rp "
// maka MessagePlain WAJIB diisi; Title tidak boleh memuat rupiah.
type NotificationInput struct {
	FarmID             string  `json:"farm_id"`
	Type               string  `json:"type"`
	Severity           string  `json:"severity,omitempty"` // kosong = bawaan jenis
	Title              string  `json:"title"`
	Message            string  `json:"message"`
	MessagePlain       string  `json:"message_plain,omitempty"`
	RequiredPermission string  `json:"required_permission,omitempty"` // kosong = bawaan jenis
	Target             *Target `json:"target,omitempty"`
	TargetPermission   string  `json:"target_permission,omitempty"` // kosong = ikut RequiredPermission
	UserID             string  `json:"user_id,omitempty"`           // penerima khusus; kosong = semua yang berizin di farm
	// DedupKey membuat Notify idempoten per (farm, kunci): pemanggilan ulang (mis. outbox diulang) tidak membuat
	// baris ganda. Disarankan: "<jenis>:<id sumber>[:<hari>]".
	DedupKey  string     `json:"dedup_key,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"` // nil = sekarang
}

// Notify membuat satu notifikasi dalam transaksi pemanggil (q = d.Q(ctx)). Mengembalikan id dan apakah baris
// baru dibuat (false = DedupKey sudah ada; id yang ada dikembalikan). Domain lain memanggil ini lewat adaptor
// atau pemroses outbox (TopicNotify). Galat validasi dikembalikan sebagai error biasa (kesalahan programmer).
func Notify(ctx context.Context, q db.Querier, in NotificationInput) (notificationID string, created bool, err error) {
	if !id.Valid(in.FarmID) {
		return "", false, errors.New("umum: Notify: FarmID tidak valid")
	}
	if in.UserID != "" && !id.Valid(in.UserID) {
		return "", false, errors.New("umum: Notify: UserID tidak valid")
	}
	if !validTypeName(in.Type) {
		return "", false, fmt.Errorf("umum: Notify: jenis %q tidak valid (huruf kecil, angka, garis bawah)", in.Type)
	}
	def := typeDefaults[in.Type]
	perm, sev := in.RequiredPermission, in.Severity
	if perm == "" {
		perm = def.perm
	}
	if sev == "" {
		sev = def.severity
	}
	if perm == "" || sev == "" {
		return "", false, fmt.Errorf("umum: Notify: jenis %q belum dikenal; isi RequiredPermission dan Severity", in.Type)
	}
	if sev != SeverityImportant && sev != SeverityWarning && sev != SeverityInfo {
		return "", false, fmt.Errorf("umum: Notify: severity %q tidak valid", sev)
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Message) == "" {
		return "", false, errors.New("umum: Notify: judul dan pesan wajib diisi")
	}
	if mentionsMoney(in.Title) {
		return "", false, errors.New("umum: Notify: judul tidak boleh memuat rupiah")
	}
	if mentionsMoney(in.Message) && strings.TrimSpace(in.MessagePlain) == "" {
		return "", false, errors.New("umum: Notify: pesan memuat rupiah, MessagePlain (tanpa rupiah) wajib diisi")
	}
	if mentionsMoney(in.MessagePlain) {
		return "", false, errors.New("umum: Notify: MessagePlain tidak boleh memuat rupiah")
	}

	var tScreen, tID *string
	params := []byte("{}")
	if t := in.Target; t != nil && t.Screen != "" {
		tScreen = &t.Screen
		if t.ID != "" {
			tID = &t.ID
		}
		if len(t.Params) > 0 {
			if params, err = json.Marshal(t.Params); err != nil {
				return "", false, err
			}
		}
	}
	nullable := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	notificationID = id.New()
	err = q.QueryRow(ctx, `INSERT INTO notifications (id, farm_id, type, severity, title, message, message_plain, required_permission,
			target_screen, target_id, target_params, target_permission, user_id, dedup_key, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, $12, $13, $14, COALESCE($15, now()))
		ON CONFLICT (farm_id, dedup_key) WHERE dedup_key IS NOT NULL DO NOTHING
		RETURNING id`,
		notificationID, in.FarmID, in.Type, sev, in.Title, in.Message, nullable(in.MessagePlain), perm,
		tScreen, tID, string(params), nullable(in.TargetPermission), nullable(in.UserID), nullable(in.DedupKey), in.CreatedAt).Scan(&notificationID)
	if err == nil {
		return notificationID, true, nil
	}
	if !db.IsNoRows(err) {
		return "", false, err
	}
	// DedupKey sudah ada.
	if err := q.QueryRow(ctx, `SELECT id FROM notifications WHERE farm_id = $1 AND dedup_key = $2`, in.FarmID, in.DedupKey).Scan(&notificationID); err != nil {
		return "", false, err
	}
	return notificationID, false, nil
}

// NotifyJSON membuat notifikasi dari payload outbox (topik TopicNotify).
func NotifyJSON(ctx context.Context, q db.Querier, payload []byte) (string, bool, error) {
	var in NotificationInput
	if err := json.Unmarshal(payload, &in); err != nil {
		return "", false, fmt.Errorf("umum: payload notifikasi rusak: %w", err)
	}
	return Notify(ctx, q, in)
}

func validTypeName(s string) bool {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

func mentionsMoney(s string) bool { return strings.Contains(s, "Rp ") || strings.Contains(s, "Rp.") }

// FormatRupiah memformat rupiah penuh: 5600000 → "Rp 5.600.000".
func FormatRupiah(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprint(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-Rp " + b.String()
	}
	return "Rp " + b.String()
}

// FormatKg memformat gram menjadi kg 1 desimal berkoma: 38500 → "38,5".
func FormatKg(g int64) string {
	tenths := (g + 50) / 100
	return fmt.Sprintf("%d,%d", tenths/10, tenths%10)
}

// NotificationVars adalah nilai untuk StandardNotification; hanya field jenis yang bersangkutan yang dipakai.
type NotificationVars struct {
	EntityID string // ID sumber daya tujuan (invoice, ternak, item stok, serah terima, kandang, kematian, …)

	Number, Customer string // invoice_overdue
	Outstanding      int64  // invoice_overdue (💰)
	DaysLate         int    // invoice_overdue

	Eartag                 string // weight_anomaly, livestock_sick, livestock_death
	FromWeightG, ToWeightG int64  // weight_anomaly
	Symptoms               string // livestock_sick
	Item, Stock, Min, Unit string // feed_stock_low (Stock/Min sudah berupa teks kuantitas, mis. "300")
	Pen                    string // handover_variance, pen_almost_full
	Variance               int    // handover_variance (selisih ekor)
	Population, Capacity   int    // pen_almost_full
	Cause                  string // livestock_death
	LossEstimate           int64  // livestock_death (💰; 0 = tanpa estimasi)
}

// StandardNotification menyusun teks, tingkat, izin, dan tujuan tujuh jenis notifikasi baku (§3.10).
// Teks rupiah disertai versi tanpa rupiah (MessagePlain) otomatis.
func StandardNotification(farmID, typ string, v NotificationVars) (NotificationInput, error) {
	in := NotificationInput{FarmID: farmID, Type: typ}
	tgt := func(screen string, params map[string]any) *Target {
		return &Target{Screen: screen, ID: v.EntityID, Params: params}
	}
	switch typ {
	case "invoice_overdue":
		in.Title = "Invoice jatuh tempo: " + v.Number
		in.Message = fmt.Sprintf("%s · sisa %s · terlambat %d hari.", v.Customer, FormatRupiah(v.Outstanding), v.DaysLate)
		in.MessagePlain = fmt.Sprintf("%s · terlambat %d hari.", v.Customer, v.DaysLate)
		in.Target = tgt("AFMS-510", nil)
	case "weight_anomaly":
		in.Title = "Bobot tidak wajar: " + v.Eartag
		in.Message = fmt.Sprintf("Bobot berubah dari %s kg menjadi %s kg. Mohon verifikasi.", FormatKg(v.FromWeightG), FormatKg(v.ToWeightG))
		in.Target = tgt("AFMS-102", map[string]any{"tab": "weight"})
	case "livestock_sick":
		in.Title = "Ternak sakit: " + v.Eartag
		in.Message = "Gejala: " + v.Symptoms + "."
		in.Target = tgt("AFMS-111", nil)
	case "feed_stock_low":
		in.Title = "Stok pakan menipis: " + v.Item
		in.Message = fmt.Sprintf("Stok %s %s di bawah minimum %s %s.", v.Stock, v.Unit, v.Min, v.Unit)
		in.Target = tgt("AFMS-302", nil)
	case "handover_variance":
		in.Title = "Variance Serah Terima Shift: " + v.Pen
		in.Message = fmt.Sprintf("Expected vs actual berbeda %d ekor.", v.Variance)
		in.Target = tgt("AFMS-209", nil)
		in.TargetPermission = "handover.view" // pembaca variance.view belum tentu boleh membuka serah terima
	case "pen_almost_full":
		pct := 0
		if v.Capacity > 0 {
			pct = (v.Population*100 + v.Capacity/2) / v.Capacity
		}
		in.Title = "Kandang hampir penuh: " + v.Pen
		in.Message = fmt.Sprintf("Populasi %d dari kapasitas %d (%d %%).", v.Population, v.Capacity, pct)
		in.Target = tgt("AFMS-202", nil)
	case "livestock_death":
		in.Title = "Kematian ternak: " + v.Eartag
		in.Message = "Penyebab: " + v.Cause + "."
		if v.LossEstimate > 0 {
			in.MessagePlain = in.Message
			in.Message += " Estimasi kerugian " + FormatRupiah(v.LossEstimate) + "."
		}
		in.Target = tgt("AFMS-119", nil)
	default:
		return NotificationInput{}, fmt.Errorf("umum: jenis notifikasi baku %q tidak dikenal", typ)
	}
	return in, nil
}

// --- baca ----------------------------------------------------------------------------

// NotificationView adalah satu notifikasi yang sudah dirender untuk pembaca.
type NotificationView struct {
	ID        string
	Type      string
	Severity  string
	Title     string
	Message   string
	IsRead    bool
	CreatedAt time.Time
	Target    *Target // nil = dihilangkan
}

// NotificationCursor adalah posisi paging (created_at menurun, id menurun).
type NotificationCursor struct {
	T  time.Time `json:"t"`
	ID string    `json:"id"`
}

// NotificationList adalah hasil ListNotifications.
type NotificationList struct {
	Items       []NotificationView
	Total       int // ikut filter
	UnreadCount int // tidak ikut filter
	Next        *NotificationCursor
}

const visibleSQL = `n.farm_id = $1 AND n.created_at > $2 AND (n.user_id IS NULL OR n.user_id = $3) AND n.required_permission = ANY($4)`
const unreadSQL = ` AND NOT EXISTS (SELECT 1 FROM notification_reads r WHERE r.notification_id = n.id AND r.user_id = $3)`

// visibleArgs mengembalikan argumen $1..$4 untuk visibleSQL; ok=false bila pembaca tidak berizin untuk jenis apa pun.
func (s *Service) visibleArgs(ctx context.Context, p *auth.Principal) (args []any, ok bool, err error) {
	since := s.now().AddDate(0, 0, -notificationRetentionDays)
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT DISTINCT required_permission FROM notifications WHERE farm_id = $1 AND created_at > $2`, p.FarmID, since)
	if err != nil {
		return nil, false, apperr.Internal(err)
	}
	defer rows.Close()
	allowed := []string{}
	for rows.Next() {
		var perm string
		if err := rows.Scan(&perm); err != nil {
			return nil, false, apperr.Internal(err)
		}
		if p.Can(perm) {
			allowed = append(allowed, perm)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, false, apperr.Internal(err)
	}
	return []any{p.FarmID, since, p.UserID, allowed}, len(allowed) > 0, nil
}

// ListNotifications memuat notifikasi yang terlihat oleh p di farm aktif (penyaringan izin saat baca).
// filter: "all" | "unread". limit sudah divalidasi pemanggil.
func (s *Service) ListNotifications(ctx context.Context, p *auth.Principal, filter string, limit int, cur *NotificationCursor) (*NotificationList, error) {
	if filter != "all" && filter != "unread" {
		return nil, apperr.BadRequest("Parameter filter tidak dikenal.")
	}
	out := &NotificationList{Items: []NotificationView{}}
	err := s.db.InReadTx(ctx, func(ctx context.Context) error {
		args, ok, err := s.visibleArgs(ctx, p)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		q := s.db.Q(ctx)
		if err := q.QueryRow(ctx, `SELECT count(*) FROM notifications n WHERE `+visibleSQL+unreadSQL, args...).Scan(&out.UnreadCount); err != nil {
			return apperr.Internal(err)
		}
		where := visibleSQL
		if filter == "unread" {
			where += unreadSQL
			out.Total = out.UnreadCount
		} else if err := q.QueryRow(ctx, `SELECT count(*) FROM notifications n WHERE `+where, args...).Scan(&out.Total); err != nil {
			return apperr.Internal(err)
		}
		qargs := append([]any{}, args...)
		if cur != nil {
			qargs = append(qargs, cur.T, cur.ID)
			where += fmt.Sprintf(` AND (n.created_at, n.id) < ($%d, $%d::uuid)`, len(qargs)-1, len(qargs))
		}
		qargs = append(qargs, limit+1)
		rows, err := q.Query(ctx, `SELECT n.id, n.type, n.severity, n.title, n.message, n.message_plain, n.target_screen, n.target_id,
				n.target_params, n.target_permission, n.created_at,
				EXISTS (SELECT 1 FROM notification_reads r WHERE r.notification_id = n.id AND r.user_id = $3)
			FROM notifications n WHERE `+where+fmt.Sprintf(` ORDER BY n.created_at DESC, n.id DESC LIMIT $%d`, len(qargs)), qargs...)
		if err != nil {
			return apperr.Internal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var (
				v                          NotificationView
				plain, tScreen, tID, tPerm *string
				params                     []byte
			)
			if err := rows.Scan(&v.ID, &v.Type, &v.Severity, &v.Title, &v.Message, &plain, &tScreen, &tID, &params, &tPerm, &v.CreatedAt, &v.IsRead); err != nil {
				return apperr.Internal(err)
			}
			if plain != nil && !p.CanSeeMoney() {
				v.Message = *plain
			}
			if tScreen != nil && (tPerm == nil || p.Can(*tPerm)) {
				t := &Target{Screen: *tScreen}
				if tID != nil {
					t.ID = *tID
				}
				if len(params) > 0 {
					_ = json.Unmarshal(params, &t.Params)
				}
				v.Target = t
			}
			out.Items = append(out.Items, v)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	if len(out.Items) > limit {
		out.Items = out.Items[:limit]
		last := out.Items[limit-1]
		out.Next = &NotificationCursor{T: last.CreatedAt, ID: last.ID}
	}
	return out, nil
}

// UnreadCount menghitung notifikasi belum dibaca yang terlihat oleh p.
func (s *Service) UnreadCount(ctx context.Context, p *auth.Principal) (int, error) {
	args, ok, err := s.visibleArgs(ctx, p)
	if err != nil || !ok {
		return 0, err
	}
	var n int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM notifications n WHERE `+visibleSQL+unreadSQL, args...).Scan(&n); err != nil {
		return 0, apperr.Internal(err)
	}
	return n, nil
}

// MarkRead menandai satu notifikasi dibaca (idempoten). 404 bila tidak ada, milik farm lain, kedaluwarsa,
// atau jenisnya tidak boleh dilihat p.
func (s *Service) MarkRead(ctx context.Context, p *auth.Principal, notificationID string) error {
	if !id.Valid(notificationID) {
		return apperr.NotFound()
	}
	args, ok, err := s.visibleArgs(ctx, p)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.NotFound()
	}
	q := s.db.Q(ctx)
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notifications n WHERE `+visibleSQL+` AND n.id = $5)`, append(args, notificationID)...).Scan(&exists); err != nil {
		return apperr.Internal(err)
	}
	if !exists {
		return apperr.NotFound()
	}
	if _, err := q.Exec(ctx, `INSERT INTO notification_reads (notification_id, user_id, read_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		notificationID, p.UserID, s.now()); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// MarkAllRead menandai dibaca semua notifikasi yang terlihat dan dibuat ≤ sekarang. Mengembalikan jumlah yang
// baru ditandai dan sisa belum dibaca.
func (s *Service) MarkAllRead(ctx context.Context, p *auth.Principal) (marked, unread int, err error) {
	args, ok, err := s.visibleArgs(ctx, p)
	if err != nil || !ok {
		return 0, 0, err
	}
	now := s.now()
	q := s.db.Q(ctx)
	tag, err := q.Exec(ctx, `INSERT INTO notification_reads (notification_id, user_id, read_at)
		SELECT n.id, $3::uuid, $5::timestamptz FROM notifications n WHERE `+visibleSQL+unreadSQL+` AND n.created_at <= $5
		ON CONFLICT DO NOTHING`, append(args, now)...)
	if err != nil {
		return 0, 0, apperr.Internal(err)
	}
	marked = int(tag.RowsAffected())
	if err := q.QueryRow(ctx, `SELECT count(*) FROM notifications n WHERE `+visibleSQL+unreadSQL, args...).Scan(&unread); err != nil {
		return 0, 0, apperr.Internal(err)
	}
	return marked, unread, nil
}
