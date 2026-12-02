package home

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// AttentionItem adalah satu butir Perlu Perhatian (docs/endpoints/01-inti-umum.md §4.9). Teks dirender server;
// bagian rupiah subjudul hanya bila peminta boleh melihat uang.
type AttentionItem struct {
	Key        string  `json:"key"`
	Severity   string  `json:"severity"`
	Count      *int    `json:"count"`
	Title      string  `json:"title"`
	Subtitle   *string `json:"subtitle"`
	ShortLabel string  `json:"short_label"`
	Target     *Target `json:"target,omitempty"`
}

type attentionSpec struct {
	key  string
	perm string
	// danger menentukan tingkat; butir danger tampil lebih dulu (stabil).
	danger bool
	fn     func(b *builder, ctx context.Context) (*AttentionItem, error)
}

// Urutan kanonik (§3.5; juga urutan contoh di dummy-data). Butir tiap varian = irisan dengan attentionKeys[varian].
var attentionSpecs = []attentionSpec{
	{"overdue_invoices", "invoice.view", true, (*builder).attOverdueInvoices},
	{"overdue_tasks", "task.view", true, (*builder).attOverdueTasks},
	{"expired_product_stock", "inventory.view", true, (*builder).attExpired},
	{"low_stock_items", "feed.view", false, (*builder).attLowStock},
	{"handover_variance", "variance.view", false, (*builder).attHandoverVariance},
	{"unweighed_livestock", "weighing.view", false, (*builder).attUnweighed},
	{"pen_almost_full", "farm.view", false, (*builder).attPenAlmostFull},
	{"unpaid_purchases", "finance.view", false, (*builder).attUnpaidPurchases},
	{"draft_sales_orders", "sales.view", false, (*builder).attDraftSO},
	{"payroll_awaiting_payment", "payroll.view", false, (*builder).attPayroll},
	{"pending_approvals", "", false, (*builder).attPendingApprovals},
	{"shipments_not_departed", "shipment.view", false, (*builder).attShipments},
	{"carcass_awaiting_receipt", "inventory.view", false, (*builder).attCarcassReceipt},
	{"near_expiry_product_stock", "inventory.view", false, (*builder).attNearExpiry},
	{"product_stock_without_location", "inventory.view", false, (*builder).attNoLocation},
}

// Butir yang relevan per varian. Staff: hanya tugas terlambat milik sendiri (ABK tidak menerima butir keuangan).
var attentionKeys = map[string][]string{
	VariantManager:    {"overdue_invoices", "overdue_tasks", "low_stock_items", "handover_variance", "unweighed_livestock", "pen_almost_full"},
	VariantSuperAdmin: {"overdue_invoices", "overdue_tasks", "low_stock_items", "handover_variance", "unweighed_livestock", "pen_almost_full", "unpaid_purchases", "draft_sales_orders", "payroll_awaiting_payment", "pending_approvals"},
	VariantFinance:    {"overdue_invoices", "unpaid_purchases", "draft_sales_orders", "payroll_awaiting_payment"},
	VariantStaff:      {"overdue_tasks"},
	VariantColdStorage: {"expired_product_stock", "shipments_not_departed", "carcass_awaiting_receipt", "near_expiry_product_stock",
		"product_stock_without_location"},
}

// attention mengumpulkan semua butir yang lolos izin (urut prioritas: danger dulu, lalu urutan kanonik).
func (b *builder) attention(ctx context.Context) ([]AttentionItem, error) {
	want := map[string]bool{}
	for _, k := range attentionKeys[b.variant] {
		want[k] = true
	}
	items := []AttentionItem{}
	var danger []bool
	for _, sp := range attentionSpecs {
		if !want[sp.key] {
			continue
		}
		if sp.perm != "" && !b.p.Can(sp.perm) {
			continue
		}
		it, err := sp.fn(b, ctx)
		if err != nil {
			return nil, err
		}
		if it != nil {
			items = append(items, *it)
			danger = append(danger, sp.danger)
		}
	}
	idx := make([]int, len(items))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, c int) bool { return danger[idx[a]] && !danger[idx[c]] })
	out := make([]AttentionItem, len(items))
	for i, j := range idx {
		out[i] = items[j]
	}
	return out, nil
}

func nPtr(n int) *int { return &n }
func sPtr(s string) *string {
	return &s
}

func (b *builder) mineTaskClause(args *[]any) string {
	if b.variant != VariantStaff {
		return ""
	}
	*args = append(*args, b.p.EmployeeID)
	return fmt.Sprintf(` AND EXISTS (SELECT 1 FROM task_assignees a WHERE a.task_id = t.id AND a.employee_id = NULLIF($%d, '')::uuid)`, len(*args))
}

func (b *builder) attOverdueTasks(ctx context.Context) (*AttentionItem, error) {
	args := []any{b.farm, b.todayS}
	mine := b.mineTaskClause(&args)
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM tasks t WHERE t.farm_id = $1 AND t.status IN ('not_started', 'in_progress') AND t.task_date < $2::date`+mine, args...).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "overdue_tasks", Severity: "danger", Count: nPtr(n), Title: fmt.Sprintf("%d tugas terlambat", n),
		Subtitle: sPtr("Melewati batas waktu hari ini"), ShortLabel: "tugas terlambat",
		Target: target("AFMS-704", "", map[string]string{"status": "overdue"})}, nil
}

func (b *builder) attLowStock(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM stock_items WHERE farm_id = $1 AND status = 'active' AND (on_hand_qty <= 0 OR on_hand_qty < min_qty)`, b.farm).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	title, sub := fmt.Sprintf("%d item stok menipis", n), "Di bawah stok minimum"
	if b.variant == VariantSuperAdmin {
		title, sub = fmt.Sprintf("%d item stok di bawah minimum", n), "Perlu pembelian ulang"
	}
	return &AttentionItem{Key: "low_stock_items", Severity: "warning", Count: nPtr(n), Title: title, Subtitle: sPtr(sub), ShortLabel: "stok menipis",
		Target: target("AFMS-301", "", map[string]string{"filter": "low"})}, nil
}

// attHandoverVariance: serah terima ber-selisih dalam 7 hari terakhir; judul memakai yang terbaru.
func (b *builder) attHandoverVariance(ctx context.Context) (*AttentionItem, error) {
	cut := ymd(b.today.AddDate(0, 0, -7))
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM handovers WHERE farm_id = $1 AND difference <> 0 AND date >= $2::date`, b.farm, cut).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	var id, pen, shift string
	var diff int
	if err := b.q.QueryRow(ctx, `SELECT h.id::text, pe.name, fs.name, abs(h.difference) FROM handovers h
		JOIN pens pe ON pe.id = h.pen_id JOIN shifts fs ON fs.id = h.from_shift_id
		WHERE h.farm_id = $1 AND h.difference <> 0 AND h.date >= $2::date ORDER BY h.date DESC, h.handover_time DESC, h.created_at DESC LIMIT 1`, b.farm, cut).
		Scan(&id, &pen, &shift, &diff); err != nil {
		return nil, err
	}
	return &AttentionItem{Key: "handover_variance", Severity: "warning", Count: nPtr(n), Title: "Selisih serah terima " + pen,
		Subtitle: sPtr(fmt.Sprintf("Shift %s · selisih %d ekor", strings.ToLower(shift), diff)), ShortLabel: "selisih serah terima",
		Target: target("AFMS-209", id, nil)}, nil
}

func (b *builder) attOverdueInvoices(ctx context.Context) (*AttentionItem, error) {
	var n int
	var sum int64
	if err := b.q.QueryRow(ctx, `SELECT count(*), coalesce(sum(total_amount - paid_amount), 0)::bigint FROM invoices
		WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid') AND due_date < $2::date AND total_amount > paid_amount`, b.farm, b.todayS).Scan(&n, &sum); err != nil || n == 0 {
		return nil, err
	}
	it := &AttentionItem{Key: "overdue_invoices", Severity: "danger", Count: nPtr(n), Title: fmt.Sprintf("%d invoice jatuh tempo", n), ShortLabel: "invoice jatuh tempo",
		Target: target("AFMS-509", "", map[string]string{"status": "overdue"})}
	if b.money { // 💰 bagian rupiah subjudul hanya bila finance.view
		it.Subtitle = sPtr("Sisa tagihan " + formatRupiahShort(sum))
	}
	return it, nil
}

func (b *builder) attUnpaidPurchases(ctx context.Context) (*AttentionItem, error) {
	var n int
	var sum int64
	if err := b.q.QueryRow(ctx, `SELECT count(*), coalesce(sum(total_amount), 0)::bigint FROM stock_purchases
		WHERE farm_id = $1 AND payment_status = 'unpaid' AND deleted_at IS NULL`, b.farm).Scan(&n, &sum); err != nil || n == 0 {
		return nil, err
	}
	sub := "Persediaan"
	if b.money {
		sub += " · " + formatRupiahShort(sum)
	}
	return &AttentionItem{Key: "unpaid_purchases", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d pembelian belum dibayar", n), Subtitle: sPtr(sub),
		ShortLabel: "pembelian belum dibayar", Target: target("AFMS-304", "", nil)}, nil
}

func (b *builder) attDraftSO(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM sales_orders WHERE farm_id = $1 AND status = 'draft'`, b.farm).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "draft_sales_orders", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d sales order masih draft", n), Subtitle: sPtr("Belum diterbitkan"),
		ShortLabel: "sales order draft", Target: target("AFMS-504", "", map[string]string{"status": "draft"})}, nil
}

// attPayroll: gaji berstatus approved (disetujui, belum dibayar); periode = bulan terbaru yang menunggu.
func (b *builder) attPayroll(ctx context.Context) (*AttentionItem, error) {
	var month *string
	if err := b.q.QueryRow(ctx, `SELECT max(month) FROM payrolls WHERE farm_id = $1 AND status = 'approved'`, b.farm).Scan(&month); err != nil || month == nil {
		return nil, err
	}
	return &AttentionItem{Key: "payroll_awaiting_payment", Severity: "warning", Title: "Gaji menunggu pembayaran",
		Subtitle: sPtr("Tim Kandang · periode " + formatMonthID(*month)), ShortLabel: "gaji menunggu pembayaran", Target: target("AFMS-711", "", nil)}, nil
}

func (b *builder) attUnweighed(ctx context.Context) (*AttentionItem, error) {
	cut := ymd(b.today.AddDate(0, 0, -weighIntervalDays))
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM livestock l WHERE l.farm_id = $1 AND l.status = 'active' AND NOT EXISTS
		(SELECT 1 FROM weighings w WHERE w.livestock_id = l.id AND w.type = 'routine' AND w.correction_state <> 'superseded' AND w.date >= $2::date)`, b.farm, cut).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "unweighed_livestock", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d ternak belum ditimbang", n), Subtitle: sPtr("Melewati jadwal timbang"),
		ShortLabel: "belum ditimbang", Target: target("AFMS-106", "", map[string]string{"tab": "unweighed"})}, nil
}

func (b *builder) penWarnPercent(ctx context.Context) (int, error) {
	var pct *int
	err := b.q.QueryRow(ctx, `SELECT (value -> 'operations' ->> 'pen_utilization_warning_percent')::numeric::int FROM farm_settings WHERE farm_id = $1 AND key = 'general'`, b.farm).Scan(&pct)
	if err != nil && !db.IsNoRows(err) {
		return 0, err
	}
	if pct == nil || *pct < 1 || *pct > 100 {
		return defaultPenWarnPercent, nil
	}
	return *pct, nil
}

// attPenAlmostFull: kandang dengan populasi ≥ batas utilisasi (farm_settings, bawaan 90 %); judul = yang tertinggi.
func (b *builder) attPenAlmostFull(ctx context.Context) (*AttentionItem, error) {
	warn, err := b.penWarnPercent(ctx)
	if err != nil {
		return nil, err
	}
	pens, err := b.penRows(ctx)
	if err != nil {
		return nil, err
	}
	var top *penRow
	n := 0
	for i := range pens {
		p := &pens[i]
		if p.Capacity <= 0 || p.Occupied*100 < warn*p.Capacity {
			continue
		}
		n++
		if top == nil || p.Percent > top.Percent {
			top = p
		}
	}
	if top == nil {
		return nil, nil
	}
	return &AttentionItem{Key: "pen_almost_full", Severity: "warning", Count: nPtr(n), Title: "Kandang hampir penuh: " + top.Name,
		Subtitle:   sPtr(fmt.Sprintf("Populasi %d dari kapasitas %d (%d %%)", top.Occupied, top.Capacity, int(top.Percent+0.5))),
		ShortLabel: "kandang hampir penuh", Target: target("AFMS-202", top.ID, nil)}, nil
}

// attPendingApprovals (⚠ P-4: definisi "persetujuan" belum diputuskan): kematian berstatus reported + gaji draft.
// Tanpa tujuan navigasi (kontrak: belum didefinisikan). Hanya varian super_admin.
func (b *builder) attPendingApprovals(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT (SELECT count(*) FROM mortalities WHERE farm_id = $1 AND status = 'reported')
		+ (SELECT count(*) FROM payrolls WHERE farm_id = $1 AND status = 'draft')`, b.farm).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "pending_approvals", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d menunggu persetujuan", n), ShortLabel: "persetujuan"}, nil
}

func (b *builder) attExpired(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM product_stocks WHERE farm_id = $1 AND weight_g > 0 AND expires_on < $2::date`, b.farm, b.todayS).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "expired_product_stock", Severity: "danger", Count: nPtr(n), Title: fmt.Sprintf("%d stok produk kedaluwarsa", n), Subtitle: sPtr("Pisahkan dan sesuaikan stok"),
		ShortLabel: "stok kedaluwarsa", Target: target("AFMS-411", "", map[string]string{"status": "expired"})}, nil
}

func (b *builder) attNearExpiry(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM product_stocks WHERE farm_id = $1 AND weight_g > 0 AND expires_on - $2::date BETWEEN 0 AND 7`, b.farm, b.todayS).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "near_expiry_product_stock", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d stok produk hampir kedaluwarsa", n), Subtitle: sPtr("≤ 7 hari"),
		ShortLabel: "stok hampir kedaluwarsa", Target: target("AFMS-411", "", map[string]string{"status": "near_expiry"})}, nil
}

func (b *builder) attNoLocation(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM product_stocks WHERE farm_id = $1 AND weight_g > 0 AND location_id IS NULL`, b.farm).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "product_stock_without_location", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d stok produk belum punya lokasi", n), Subtitle: sPtr("Perlu ditempatkan di rak"),
		ShortLabel: "stok tanpa lokasi", Target: target("AFMS-411", "", nil)}, nil
}

// attShipments: pengiriman belum berangkat dengan surat jalan bertanggal ≤ hari ini.
func (b *builder) attShipments(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM shipments s JOIN delivery_notes dn ON dn.id = s.delivery_note_id
		WHERE s.farm_id = $1 AND s.status = 'not_departed' AND dn.status = 'issued' AND dn.date <= $2::date`, b.farm, b.todayS).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return &AttentionItem{Key: "shipments_not_departed", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d pengiriman belum berangkat", n), Subtitle: sPtr("Dijadwalkan hari ini"),
		ShortLabel: "pengiriman belum berangkat", Target: target("AFMS-519", "", map[string]string{"status": "not_departed"})}, nil
}

// attCarcassReceipt: karkas fresh milik batch selesai (menunggu diterima di cold storage); subjudul = batch terlama.
func (b *builder) attCarcassReceipt(ctx context.Context) (*AttentionItem, error) {
	var n int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FROM carcasses c JOIN slaughter_batches sb ON sb.id = c.slaughter_batch_id
		WHERE c.farm_id = $1 AND c.status = 'fresh' AND sb.status = 'completed'`, b.farm).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	var id, num string
	var day time.Time
	if err := b.q.QueryRow(ctx, `SELECT sb.id::text, sb.number, sb.slaughter_date FROM slaughter_batches sb
		WHERE sb.farm_id = $1 AND sb.status = 'completed' AND EXISTS (SELECT 1 FROM carcasses c WHERE c.slaughter_batch_id = sb.id AND c.status = 'fresh')
		ORDER BY sb.slaughter_date, sb.number LIMIT 1`, b.farm).Scan(&id, &num, &day); err != nil {
		return nil, err
	}
	return &AttentionItem{Key: "carcass_awaiting_receipt", Severity: "warning", Count: nPtr(n), Title: fmt.Sprintf("%d karkas menunggu diterima", n),
		Subtitle: sPtr(num + " · potong " + formatDateID(day)), ShortLabel: "karkas menunggu diterima", Target: target("AFMS-409", id, nil)}, nil
}
