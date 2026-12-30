// Package ternak adalah modul Ternak: master data ternak, ternak masuk, penimbangan, kesehatan, karantina,
// ternak keluar, dan kematian. Kontrak: docs/endpoints/02-ternak.md.
//
// Susunan: ternak.go (konstanta, baris domain) · ports.go (kebutuhan ke domain lain) · store.go (SQL) ·
// service_*.go (aturan bisnis) · views.go (bentuk JSON) · handler.go (HTTP) · effects.go (efek untuk modul lain).
package ternak

import "time"

// Izin yang dipakai modul ini (docs/endpoints/02-ternak.md §2 dan PERMISSIONS.md).
const (
	PermLivestockView   = "livestock.view"
	PermLivestockManage = "livestock.manage"
	PermWeighingView    = "weighing.view"
	PermWeighingManage  = "weighing.manage"
	PermHealthView      = "health.view"
	PermHealthManage    = "health.manage"
	PermExitView        = "exit.view"
	PermExitManage      = "exit.manage"
	PermMortalityView   = "mortality.view"
	PermMortalityManage = "mortality.manage"
	PermMortalityAppr   = "mortality.approve"
	PermTransferView    = "transfer.view"
	PermTransferManage  = "transfer.manage"
	PermSalesView       = "sales.view"
	PermShipmentView    = "shipment.view"
	PermInvoiceView     = "invoice.view"
	PermSlaughterView   = "slaughter.view"
)

// Enum livestock_status.
const (
	StatusActive      = "active"
	StatusDead        = "dead"
	StatusSoldAlive   = "sold_alive"
	StatusSlaughtered = "slaughtered"
	StatusExited      = "exited"
)

// Enum exit_category.
const (
	ExitSold          = "sold"
	ExitSlaughtered   = "slaughtered"
	ExitDead          = "dead"
	ExitGrant         = "grant"
	ExitFarmTransfer  = "farm_transfer"
	ExitOther         = "other"
	SourceInvoice     = "invoice"
	SourceSlaughter   = "slaughter"
	SourceMortality   = "mortality"
	SourceManual      = "manual"
	QuarantineActive  = "active"
	QuarantineCleared = "cleared"
	QuarantineDead    = "dead"
)

var (
	sexes        = map[string]bool{"male": true, "female": true}
	conditions   = map[string]bool{"healthy": true, "sick": true, "weak": true, "nursing": true, "weaned": true, "adapting": true}
	origins      = map[string]bool{"purchase": true, "born_on_farm": true, "partner_consignment": true}
	statuses     = map[string]bool{StatusActive: true, StatusDead: true, StatusSoldAlive: true, StatusSlaughtered: true, StatusExited: true}
	exitCats     = map[string]bool{ExitSold: true, ExitSlaughtered: true, ExitDead: true, ExitGrant: true, ExitFarmTransfer: true, ExitOther: true}
	destinations = map[string]bool{"origin_block": true, "other_pen": true, "stay": true}
	qStatuses    = map[string]bool{QuarantineActive: true, QuarantineCleared: true, QuarantineDead: true}
	mStatuses    = map[string]bool{"reported": true, "approved": true}
	hStatuses    = map[string]bool{"active": true, "quarantine": true}
)

// Config adalah pengaturan farm yang dibaca lewat port Settings (nilai bawaan dari spesifikasi; Q-06).
type Config struct {
	MaxWeightG          int64   // batas atas bobot wajar (g); bawaan 250.000
	UnusualPercent      float64 // ambang |Δ%| bobot tidak wajar; bawaan 30
	OverdueDays         int     // selang hari jadwal timbang; ternak "belum ditimbang" bila lebih lama dari ini; bawaan 14
	MortalityPricePerKg int64   // harga per kg bawaan untuk estimasi kerugian kematian; bawaan 90.000
}

// DefaultConfig adalah nilai bawaan spesifikasi.
var DefaultConfig = Config{MaxWeightG: 250_000, UnusualPercent: 30, OverdueDays: 14, MortalityPricePerKg: 90_000}

// Place adalah posisi kandang/blok. Repo mengisi ID; nama dan penanda karantina diisi lewat port Places.
type Place struct {
	PenID      string
	PenName    string
	BlockID    string // kosong = tanpa blok
	BlockCode  string
	Quarantine bool
}

// IsZero melaporkan posisi kosong (tanpa kandang).
func (p Place) IsZero() bool { return p.PenID == "" }

// Ref adalah rujukan ringkas {id, name}.
type Ref struct {
	ID   string
	Name string
}

// LRef adalah kartu tautan ternak (LivestockRef di kontrak).
type LRef struct {
	ID     string
	Eartag string
	Sex    string
	Breed  string // nama ras; kosong = null
	Status string
	Loc    Place
}

// Livestock adalah baris ternak lengkap.
type Livestock struct {
	LRef
	FarmID             string
	Condition          string
	IsQuarantined      bool
	LastWeightG        *int64
	LastWeighedOn      *time.Time
	BreedID            string
	BirthDate          *time.Time
	EartagColor        string
	Origin             string
	SupplierID         string
	PartnerID          string
	DamID              string
	DamEartag          string
	PhotoUploadID      string
	PhotoURL           string // URL bertanda tangan (diisi service)
	SupplierName       string // diisi service lewat port Parties
	PartnerName        string
	AccumulatedCost    *int64 // 💰 diisi service hanya bila boleh
	EntryDate          time.Time
	InitialWeightG     int64
	LocatedSince       *time.Time
	ActiveQuarantineID string
	Activities         []Activity // diisi service, sudah disaring izin
	PurchasePrice      *int64
	Notes              string
	Version            int
	// Keluar (bila ada catatan ternak keluar)
	ExitID       string
	ExitCategory string
	ExitDate     *time.Time
	ExitWeightG  *int64
	ExitCause    string
}

// Weighing adalah satu catatan timbang beserta turunannya.
type Weighing struct {
	ID              string
	LivestockID     string
	Livestock       *LRef // hanya pada daftar lintas ternak
	Date            time.Time
	Type            string
	WeightG         int64
	PreviousG       *int64
	IsUnusual       bool
	State           string
	CorrectsID      string
	CorrectsWeightG *int64
	Reason          string
	CorrectedBy     Ref
	OfficerID       string
	OfficerName     string
	Notes           string
	CreatedAt       time.Time
}

// Health adalah satu catatan kesehatan.
type Health struct {
	ID            string
	Livestock     LRef
	Date          time.Time
	TreatmentType Ref
	Complaint     string
	Action        string
	Medicine      Ref
	Dose          string
	ResultNotes   string
	Officer       Ref
	StatusAfter   string
	QuarantineID  string
	QuarantineLoc Place
	IsRecovered   bool
	RecoveredAt   *time.Time
	RecoveredBy   Ref
	RecordedBy    Ref
	CreatedAt     time.Time
}

// Quarantine adalah satu episode karantina.
type Quarantine struct {
	ID              string
	Livestock       LRef
	Status          string
	Source          string
	QuarantineLoc   Place
	OriginLoc       Place
	StartDate       time.Time
	EndDate         *time.Time
	Complaint       string
	Officer         Ref
	IsHealthCleared *bool
	Destination     string
	EndTransfer     Ref // ID + nomor mutasi (Name = nomor)
	EndNotes        string
	LastHealth      *Health
	Health          []Health
}

// Exit adalah satu catatan ternak keluar.
type Exit struct {
	ID           string
	Number       string
	Livestock    LRef
	Category     string
	Date         time.Time
	OriginLoc    Place
	ExitWeightG  *int64
	LastWeightG  *int64
	SourceType   string
	SourceID     string
	SourceNumber string
	CustomerID   string
	CustomerName string
	PIC          Ref
	Cause        string
	Destination  string
	Notes        string
	RecordedAt   time.Time
}

// Mortality adalah satu laporan kematian.
type Mortality struct {
	ID           string
	Number       string
	Livestock    LRef
	ExitID       string
	Date         time.Time
	DeathWeightG int64
	Cause        string
	Officer      Ref
	PricePerKg   int64
	LossAmount   int64
	Notes        string
	PhotoUpload  string
	PhotoURL     string
	Status       string
	ReportedBy   Ref
	CreatedAt    time.Time
	ApprovedBy   Ref
	ApprovedAt   *time.Time
}

// Intake adalah satu catatan ternak masuk.
type Intake struct {
	ID            string
	Livestock     LRef
	EntryDate     time.Time
	InitialG      int64
	Origin        string
	SourceName    string
	Placement     Place
	QuarantineID  string
	SupplierID    string
	LivestockPtr  *Livestock
	PurchasePrice *int64
}

// Movement adalah satu baris riwayat lokasi.
type Movement struct {
	ID             string
	Type           string
	Date           time.Time
	From, To       Place
	TransferID     string
	TransferNumber string
}

// Document adalah dokumen ternak.
type Document struct {
	ID          string
	Name        string
	ContentType string
	Size        int64
	StorageKey  string
	UploadedAt  time.Time
	UploadedBy  Ref
}

// LookupItem adalah butir pilihan (lookup).
type LookupItem struct {
	ID       string
	Label    string
	Sublabel string
	WeightG  *int64
	PenName  string
}
