// Package expense adalah modul Biaya (AFMS-601, AFMS-602) dan menjadi IMPLEMENTASI ACUAN:
// modul lain meniru susunan berkas, pola validasi, galat bisnis, idempotensi, dan allowed_actions di sini.
// Kontrak: docs/endpoints/06-keuangan-tim-laporan.md §4.1 dan §5.1.
package expense

import (
	"context"
	"time"
)

// Sumber dan status biaya.
const (
	SourceManual = "manual"
	SourceSystem = "system" // diposting otomatis modul lain; hanya-baca
	StatusPosted = "posted"
	StatusVoid   = "void" // void dilakukan di web
)

// Groups adalah enum expense_group.
var Groups = map[string]bool{
	"purchase": true, "feed": true, "medical": true, "slaughter": true,
	"transport": true, "labor": true, "operational": true, "other": true,
}

// Ref adalah rujukan ringkas {id, name} ke sumber daya lain.
type Ref struct {
	ID   string
	Name string
}

// Category adalah kategori biaya (master data, dikelola di web).
type Category struct {
	ID    string
	Name  string
	Group string
}

// LivestockRef adalah ternak yang menjadi alokasi biaya.
type LivestockRef struct {
	ID      string
	Eartag  string
	Pen     *Ref // kandang saat ini
	Partner *Ref // mitra pemilik
}

// Allocation adalah alokasi biaya; semua bagian opsional.
type Allocation struct {
	Pen       *Ref
	Livestock *LivestockRef
	Partner   *Ref
	Product   *Ref
}

// Expense adalah satu catatan biaya.
type Expense struct {
	ID          string
	FarmID      string
	Number      string // BIAYA-YYYY-MM-NNNN, dibuat server
	Date        time.Time
	Status      string
	Source      string
	SourceRef   string // rujukan transaksi sumber untuk biaya sistem
	Category    Category
	Amount      int64 // rupiah
	Description string
	Supplier    *Ref
	Allocation  Allocation
	VoidReason  string
	VoidedAt    *time.Time
	CreatedBy   *Ref // nil untuk biaya sistem
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int
}

// Filter adalah saringan daftar.
type Filter struct {
	FarmID     string
	From, To   time.Time // zero = tanpa batas
	Group      string
	CategoryID string
	PenID      string
	SupplierID string
	Status     []string
	Q          string
	Limit      int
	AfterID    string // kursor: ID terakhir halaman sebelumnya
}

// GroupTotal adalah satu kartu "per kelompok biaya".
type GroupTotal struct {
	Group        string
	TotalAmount  int64
	Count        int
	SharePercent float64
}

// Summary adalah angka ringkasan daftar.
type Summary struct {
	TotalAmount int64        // hanya posted; tidak mengikuti saringan status
	RowCount    int          // baris cocok termasuk void
	Groups      []GroupTotal // mengikuti semua saringan kecuali group
}

// Repo adalah port penyimpanan biaya.
type Repo interface {
	// List mengembalikan satu halaman, total baris (mengikuti semua saringan), dan ringkasan.
	List(ctx context.Context, f Filter) (items []Expense, total int, sum Summary, err error)
	Get(ctx context.Context, farmID, id string) (*Expense, error) // nil, nil bila tidak ada
	// Create menetapkan Number secara atomik (urutan per farm, tahun, bulan).
	Create(ctx context.Context, e *Expense) error
	// Update menyimpan bila versi cocok; ok=false berarti versi basi.
	Update(ctx context.Context, e *Expense, expectVersion int) (ok bool, err error)
}

// Periods adalah port ke modul periode akuntansi.
type Periods interface {
	IsClosed(ctx context.Context, farmID string, date time.Time) (bool, error)
}

// Refs adalah port ke modul lain untuk memvalidasi rujukan. Semua mengembalikan nil, nil bila tidak ada.
type Refs interface {
	Category(ctx context.Context, farmID, id string) (*Category, error)
	Supplier(ctx context.Context, farmID, id string) (*Ref, error)
	Pen(ctx context.Context, farmID, id string) (*Ref, error)
	Partner(ctx context.Context, farmID, id string) (*Ref, error)
	Product(ctx context.Context, farmID, id string) (*Ref, error)
	LivestockByEartag(ctx context.Context, farmID, eartag string) (*LivestockRef, error)
}
