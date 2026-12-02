// Package keuangan adalah modul Pendapatan (AFMS-603), Profitabilitas (AFMS-604), Mitra (AFMS-605/606),
// dan lookup kategori biaya / mitra. Biaya (§5.1) ada di paket expense.
// Kontrak: docs/endpoints/06-keuangan-tim-laporan.md §4.2–4.4, §5.2–5.4, §5.11.
package keuangan

import (
	"time"
)

// Izin.
const (
	PermFinanceView = "finance.view"
	PermPartnerView = "partner.view"
)

// Enum.
const (
	StatusPosted = "posted"
	StatusVoid   = "void"

	SourceInvoice = "invoice"
	SourceManual  = "manual"

	PartnerActive  = "active"
	PartnerSettled = "settled"

	SchemeProfitSharing = "profit_sharing"
	SchemeCustody       = "custody"

	DirIncrease = "increase"
	DirDecrease = "decrease"

	ViewPen     = "pen"
	ViewProduct = "product"
)

// ProductGroups adalah enum product_group (urutan tampil Profitabilitas tab Produk).
var ProductGroups = []string{"live_animal", "carcass", "meat_cut", "service"}

var productGroupName = map[string]string{
	"live_animal": "Hewan hidup", "carcass": "Karkas", "meat_cut": "Daging potong", "service": "Jasa aqiqah & pupuk",
}

// ExpenseGroups adalah enum expense_group menurut urutan master (Pembelian Ternak … Lainnya) beserta labelnya.
var ExpenseGroups = []struct{ Code, Label string }{
	{"purchase", "Pembelian Ternak"}, {"feed", "Pakan"}, {"medical", "Obat & Vaksin"}, {"slaughter", "Pemotongan"},
	{"transport", "Transport"}, {"labor", "Tenaga Kerja/ABK"}, {"operational", "Operasional"}, {"other", "Lainnya"},
}

var schemeLabel = map[string]string{SchemeProfitSharing: "Bagi hasil", SchemeCustody: "Titip ternak"}

// ---- Pendapatan ----------------------------------------------------------------------------------------

// Revenue adalah satu catatan pendapatan.
type Revenue struct {
	ID, Number     string
	Date           time.Time
	Status, Source string
	PartyName      string
	CategoryName   string
	Description    string
	TotalAmount    int64
	InvoiceID      string
	InvoiceNumber  string
	VoidReason     string
	PeriodClosed   bool // bulan tanggalnya sudah ditutup (untuk allowed_actions)
}

// RevenueFilter adalah saringan daftar pendapatan.
type RevenueFilter struct {
	FarmID   string
	From, To time.Time // zero = tanpa batas
	Status   []string
	Q        string
	Sort     string // "-date" (bawaan), "date", "-number", "number"
	Limit    int
	After    RevenueCursor
}

// RevenueCursor adalah posisi terakhir halaman sebelumnya.
type RevenueCursor struct {
	Date   string `json:"d,omitempty"`
	Number string `json:"n,omitempty"`
}

// RevenueSummary: total hanya posted; mengikuti periode dan q, TIDAK mengikuti status.
type RevenueSummary struct {
	TotalAmount int64
	PostedCount int
}

// RevenueLine adalah alokasi sebagian pendapatan ke kandang dan kelompok produk.
type RevenueLine struct {
	PenID        string // kosong = tanpa kandang (umum)
	ProductGroup string // salah satu ProductGroups
	Amount       int64  // rupiah > 0
}

// RevenueInput adalah pendapatan yang diposting otomatis dari invoice oleh domain Penjualan.
type RevenueInput struct {
	FarmID string
	Date   time.Time // tanggal kalender farm (tanggal invoice)
	// SourceRef WAJIB dan unik per transaksi sumber, mis. "invoice-<uuid>". Memposting ulang dengan SourceRef
	// sama MEMPERBARUI baris yang sama (idempoten), tidak membuat baris baru.
	SourceRef     string
	InvoiceID     string // uuid invoice
	InvoiceNumber string // INV-2026-11-0004
	PartyName     string // nama customer
	CategoryName  string // mis. "Penjualan domba"
	Description   string
	// Lines mengalokasikan pendapatan; total pendapatan = jumlah Amount. Minimal satu baris.
	Lines []RevenueLine
}

// ---- Profitabilitas -----------------------------------------------------------------------------------

// ProfitRow adalah satu baris profitabilitas.
type ProfitRow struct {
	Name          string
	PenID         string
	ProductGroup  string
	HeadCount     *int
	RevenueAmount int64
	CostAmount    int64
	ProfitAmount  int64
	MarginPercent *float64
}

// ProfitSummary adalah jumlah baris tab aktif.
type ProfitSummary struct {
	RevenueAmount, CostAmount, ProfitAmount int64
	MarginPercent                           *float64
}

// ---- Mitra ---------------------------------------------------------------------------------------------

// Partner adalah mitra (hanya-baca).
type Partner struct {
	ID, Name, Status, Scheme string
	NameKey                  string // lower(name) dari basis data; dasar kursor paging
	PicName                  string
	LiabilityAmount          int64 // saldo ledger; hanya dikirim dengan finance.view
	// Dari port Ternak:
	ActiveLivestockCount int
	PenNames             []string
	Position             LivestockPosition
	// Kolom tulis mitra (07 §6.14.1); hanya diisi store Postgres pada GetPartner (detail).
	Code, Phone, Email, Address, Notes             string
	BankName, BankAccountNumber, BankAccountHolder string
	Version                                        int
}

// PartnerFilter adalah saringan daftar mitra.
type PartnerFilter struct {
	FarmID string
	Q      string
	Status []string
	Desc   bool // sort=-name
	Limit  int
	After  PartnerCursor
}

// PartnerCursor adalah posisi terakhir halaman sebelumnya (nama huruf kecil + id).
type PartnerCursor struct {
	Name string `json:"n,omitempty"`
	ID   string `json:"i,omitempty"`
}

// PartnerSummary tidak mengikuti q/status.
type PartnerSummary struct {
	PartnerCount          int
	LivestockInStockCount int
	LiabilityAmount       int64
}

// Contract adalah kontrak mitra.
type Contract struct {
	ID, Number, Status, Scheme string
	ShareFirst, ShareSecond    *int
	StartDate, EndDate         time.Time
	LivestockCount             int
	ActiveLivestockCount       int
	PenNames                   []string
	Note                       string // kontrak 07 §6.14.2; kosong = tidak ada catatan
	Version                    int
}

// ContractCursor: urutan -start_date lalu -id.
type ContractCursor struct {
	Date string `json:"d,omitempty"`
	ID   string `json:"i,omitempty"`
}

// LedgerEntry adalah satu mutasi kewajiban.
type LedgerEntry struct {
	ID, Description, Direction string
	Date                       time.Time
	Amount, BalanceAfterAmount int64
}

// LedgerCursor: urutan -date lalu -seq.
type LedgerCursor struct {
	Date string `json:"d,omitempty"`
	Seq  int64  `json:"s,omitempty"`
}

// LedgerInput adalah mutasi baru ke buku besar mitra (dipakai domain lain / seed / modul web).
type LedgerInput struct {
	FarmID, PartnerID string
	Date              time.Time
	Description       string
	Direction         string // DirIncrease | DirDecrease
	Amount            int64  // > 0
	SourceRef         string // opsional; bila diisi, posting ulang tidak menggandakan
}

// ---- Lookup ----------------------------------------------------------------------------------------------

// LookupItem adalah butir lookup umum.
type LookupItem struct {
	ID, Label, Sublabel string
	Extra               string // group (kategori biaya) atau scheme (mitra)
}
