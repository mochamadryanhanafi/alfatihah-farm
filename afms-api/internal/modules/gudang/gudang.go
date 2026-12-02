// Package gudang adalah modul Pemotongan & Gudang (AFMS-401…413): batch potong, karkas, cold storage,
// stok produk (FEFO/FIFO), kartu stok, penerimaan, penyesuaian, pindah lokasi, dan proses produk.
// Kontrak: docs/endpoints/04-pemotongan-gudang.md. Kebutuhan data/efek di domain lain (ternak) lewat port di ports.go.
package gudang

import "time"

// Izin yang diperiksa di dalam layanan (selain izin minimum rute).
const (
	PermSlaughterManage = "slaughter.manage"
	PermInventoryManage = "inventory.manage"
	PermFinanceView     = "finance.view"
)

// Status batch potong.
const (
	BatchScheduled      = "scheduled"
	BatchSlaughtering   = "slaughtering"
	BatchCarcassRecoded = "carcass_recorded"
	BatchCompleted      = "completed"
	BatchCancelled      = "cancelled"
)

// Alasan potong, status butir, status karkas.
const (
	ReasonSale = "sale"
	ReasonSick = "sick"

	ItemScheduled   = "scheduled"
	ItemSlaughtered = "slaughtered"

	CarcassFresh     = "fresh"
	CarcassStored    = "stored"
	CarcassProcessed = "processed"
	CarcassShipped   = "shipped"
	CarcassRejected  = "rejected"
)

// Status stok produk (dihitung saat dibaca).
const (
	StockOut        = "out_of_stock"
	StockExpired    = "expired"
	StockReserved   = "reserved"
	StockNearExpiry = "near_expiry"
	StockAvailable  = "available"
)

// Jenis mutasi stok.
const (
	MoveReceipt    = "receipt"
	MoveTransfer   = "transfer"
	MoveAdjustment = "adjustment"
	MoveProcessOut = "process_out"
	MoveProcessIn  = "process_in"
	MoveShipment   = "shipment"
)

// Batas bisnis.
const (
	// Bobot di luar 1–250.000 g ditolak (sama dengan modul Penimbangan, docs/endpoints/02 §bobot).
	MaxWeightG        = 250_000
	MaxNoteLen        = 500
	MaxBatchHeads     = 200
	MaxProcessOutputs = 20
	NearExpiryDays    = 7
)

// Ref adalah rujukan {id, name}.
type Ref struct {
	ID   string
	Name string
}

// NumRef adalah rujukan {id, number}.
type NumRef struct {
	ID     string
	Number string
}

// LocationRef adalah lokasi rak beserta gudangnya.
type LocationRef struct {
	ID            string
	Code          string
	WarehouseID   string
	WarehouseName string
}

// ProductType adalah master jenis produk.
type ProductType struct {
	ID                      string
	Code                    string
	Name                    string
	CategoryName            string
	Unit                    string
	ShelfLifeDays           int
	IsDefaultCarcassProduct bool
}

// Item adalah satu ternak dalam batch potong.
type Item struct {
	ID             string
	LivestockID    string
	Eartag         string
	Status         string
	PenName        string
	BlockName      string
	LastWeightG    *int64
	LiveWeightG    *int64
	CarcassWeightG *int64
	Carcass        *NumRef
	Version        int
}

// Batch adalah batch potong beserta agregatnya.
type Batch struct {
	ID               string
	FarmID           string
	Number           string
	Status           string
	SlaughterDate    time.Time
	Reason           string
	Note             string
	HeadCount        int
	SlaughteredCount int
	TotalLiveG       int64
	TotalCarcassG    int64
	ReceivableCount  int
	CreatedBy        Ref
	CreatedAt        time.Time
	CompletedAt      *time.Time
	CompletionNote   string
	FeePerHead       *int64
	FeeTotal         *int64
	Cost             *NumRef
	Items            []Item
	Version          int
}

// Carcass adalah karkas (butir daftar dan detail).
type Carcass struct {
	ID             string
	Number         string
	Eartag         string
	Status         string
	SlaughterDate  time.Time
	LiveWeightG    int64
	CarcassWeightG int64
	Location       *LocationRef
	LivestockID    string
	Batch          NumRef
	ReceivedOn     *time.Time
	StockID        string
}

// ProductStock adalah stok produk.
type ProductStock struct {
	ID            string
	FarmID        string
	Number        string
	Type          ProductType
	Qty           string
	WeightG       int64
	InitialG      int64
	Location      *LocationRef
	ReceivedOn    time.Time
	ProductionOn  *time.Time
	ExpiresOn     time.Time
	CostPerKg     *int64
	Note          string
	Batch         *NumRef
	Version       int
	Reserved      bool
	ReservedG     int64
	ReservedQty   string
	DaysToExpiry  int
	AgeDays       int
	CreatedAt     time.Time
	ReceiptID     string
	LivestockCost *int64 // tak dipakai klien; diisi saat menghitung HPP
}

// Movement adalah satu baris kartu stok.
type Movement struct {
	ID             string
	Type           string
	OccurredAt     time.Time
	QtyDelta       string
	WeightDeltaG   int64
	BalanceQty     string
	BalanceG       int64
	From, To       *LocationRef
	ActorName      string
	Note           string
	RefType, RefID string
}

// SourceCarcass adalah karkas sumber sebuah stok.
type SourceCarcass struct {
	ID             string
	Number         string
	Eartag         string
	SlaughterDate  time.Time
	SupplierName   string
	CarcassWeightG int64
	LivestockID    string
}
