package umum

import "afms-api/internal/platform/auth"

// Katalog menu (docs/endpoints/01-inti-umum.md §3.7). Urutan = urutan tampil.
type menuItem struct{ key, perm string }

type menuGroup struct {
	key   string
	items []menuItem
}

var menuCatalog = []menuGroup{
	{"livestock", []menuItem{
		{"livestock_master", "livestock.view"}, {"livestock_intake", "livestock.view"}, {"weighing", "weighing.view"},
		{"health", "health.view"}, {"quarantine", "health.view"}, {"livestock_exit", "exit.view"}, {"mortality", "mortality.view"},
	}},
	{"pens", []menuItem{{"pens", "farm.view"}, {"transfers", "transfer.view"}, {"handovers", "handover.view"}}},
	{"stock", []menuItem{{"stock", "feed.view"}, {"feeding", "feed.view"}}},
	{"team", []menuItem{
		{"employees", "employee.view"}, {"tasks", "task.view"}, {"employee_transfers", "employee.view"},
		{"performance", "performance.view"}, {"payroll", "payroll.view"},
	}},
	{"slaughter_storage", []menuItem{
		{"slaughter", "slaughter.view"}, {"carcasses", "carcass.view"}, {"cold_storage", "inventory.view"}, {"meat_products", "inventory.view"},
	}},
	{"sales", []menuItem{
		{"customers", "customer.view"}, {"sales_orders", "sales.view"}, {"services", "sales.view"}, {"weighing_notes", "sales.view"},
		{"invoices", "invoice.view"}, {"receipts", "payment.view"}, {"delivery_notes", "sales.view"}, {"payments", "payment.view"},
		{"shipments", "shipment.view"},
	}},
	{"partner_finance", []menuItem{
		{"partners", "partner.view"}, {"expenses", "finance.view"}, {"revenues", "finance.view"}, {"profitability", "finance.view"},
	}},
}

// Aksi Cepat: urutan baris tabel AFMS-008 (sheet), lalu aksi Tim Cold Storage (P-12).
// scan_qr tidak ada di daftar (ia tombol besar terpisah: quick_actions.has_scan).
// ⚠ Deviasi dari §3.6: aksi "tasks" memakai task.manage (bukan task.view). Dengan task.view, peran lihat-saja
// (management/auditor yang punya *.view) ikut mendapat aksi ini, padahal kontrak §3.6 dan RBAC.md §4 menetapkan
// management hanya Scan QR dan auditor tanpa Aksi Cepat; task.manage menghasilkan matriks 12/9/8/3 yang sama.
var quickActionCatalog = []menuItem{
	{"weigh", "weighing.manage"}, {"health", "health.manage"}, {"feeding", "feed.manage"}, {"transfer", "transfer.manage"},
	{"handover", "handover.manage"}, {"mortality", "mortality.manage"}, {"livestock_intake", "livestock.manage"},
	{"purchase", "feed.manage"}, {"tasks", "task.manage"}, {"sales_order", "sales.manage"}, {"payment", "payment.manage"},
	{"expense", "finance.manage"},
}

var coldStorageActions = []menuItem{
	{"manual_receipt", "inventory.manage"}, {"cold_storage", "inventory.view"}, {"meat_products", "inventory.view"}, {"shipments", "shipment.view"},
}

var (
	frequentFinance = []string{"sales_orders", "invoices", "payments", "expenses"}
	frequentDefault = []string{"weighing", "feeding", "pens", "tasks"}
)

// MenuGroup / Menu adalah isi GET /v1/menu.
type MenuGroup struct {
	Key   string
	Items []string
}

type Menu struct {
	Groups    []MenuGroup
	Frequent  []string
	HasScan   bool
	Actions   []string
	BottomNav BottomNav
}

// BottomNav adalah konfigurasi bar bawah.
type BottomNav struct{ Center, Slot4 string }

// BuildMenu menurunkan katalog menu, "sering dipakai", Aksi Cepat, dan bottom nav dari izin pemanggil.
// Fungsi murni: tanpa basis data. Tidak memuat rupiah.
func BuildMenu(p *auth.Principal) Menu {
	perm := map[string]string{}
	var m Menu
	m.Groups = []MenuGroup{}
	for _, g := range menuCatalog {
		var items []string
		for _, it := range g.items {
			perm[it.key] = it.perm
			if p.Can(it.perm) {
				items = append(items, it.key)
			}
		}
		if len(items) > 0 { // grup tanpa butir tidak dikirim
			m.Groups = append(m.Groups, MenuGroup{Key: g.key, Items: items})
		}
	}

	// "Sering dipakai": statis menurut konfigurasi peran (keuangan vs lainnya), disaring izin, maks. 4.
	// ⚠ Kode peran dipakai di sini karena ini konfigurasi tampilan (kontrak §5.11), bukan otorisasi.
	freq := frequentDefault
	if p.RoleCode == "finance" {
		freq = frequentFinance
	}
	m.Frequent = []string{}
	for _, k := range freq {
		if len(m.Frequent) < 4 && p.Can(perm[k]) {
			m.Frequent = append(m.Frequent, k)
		}
	}

	m.HasScan = p.Can("scan.use")
	m.Actions = []string{}
	for _, a := range quickActionCatalog {
		if p.Can(a.perm) {
			m.Actions = append(m.Actions, a.key)
		}
	}
	// Aksi cold storage hanya untuk Tim Cold Storage (P-12). Pemetaan izin murni akan menambahkannya juga ke
	// Farm Manager/Finance/Super Admin (mereka punya inventory.view), padahal matriks RBAC §4 memberi mereka
	// 9/3/12 aksi — ikut dummy-data (asumsi #7).
	if p.RoleCode == "cold_storage" {
		for _, a := range coldStorageActions {
			if p.Can(a.perm) {
				m.Actions = append(m.Actions, a.key)
			}
		}
	}

	m.BottomNav = BottomNav{Center: "none", Slot4: "none"}
	if m.HasScan || len(m.Actions) > 0 {
		m.BottomNav.Center = "actions"
	}
	switch {
	case p.Can("report.view"):
		m.BottomNav.Slot4 = "reports"
	case p.Can("task.view"):
		m.BottomNav.Slot4 = "tasks"
	}
	return m
}
