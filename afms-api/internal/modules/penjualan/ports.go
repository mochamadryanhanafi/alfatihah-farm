package penjualan

import (
	"context"
	"time"
)

// Port ke domain lain. Semuanya DIDEFINISIKAN di sini dan dipenuhi di internal/app (adaptor SQL / pemanggilan modul
// sebenarnya). Semua metode memakai ctx apa adanya: transaksi permintaan dibawa lewat ctx, jadi efeknya ikut
// commit/rollback bersama transaksi penjualan. Semua `farmID` adalah lingkup; data farm lain = "tidak ada".

// --- Ternak -----------------------------------------------------------------------------------------------

// LivestockInfo adalah ternak seperti yang dibutuhkan penjualan.
type LivestockInfo struct {
	ID           string
	Eartag       string
	CategoryName string // "Jantan Muda"
	BreedName    string // "Garut"
	PenName      string // "Kandang 2"
	BlockCode    string // "K2-A1"
	// Sellable = ternak aktif farm ini yang boleh dijual (bukan sakit berat/karantina/keluar/mati sesuai aturan modul Ternak).
	Sellable       bool
	LastWeightG    *int64     // bobot timbang terakhir; nil bila belum pernah ditimbang
	LastWeighedOn  *time.Time // tanggal kalender
	DefaultPrice   *int64     // harga bawaan untuk price_basis yang diminta; nil bila belum ada
	DefaultPriceOf string     // price_unit penyebut harga bawaan ("kg" | "ekor" | "paket")
}

// LivestockFilter adalah saringan sheet "Pilih Hewan Hidup".
type LivestockFilter struct {
	Q          string   // eartag (cocok sebagian, tanpa memperhatikan huruf besar/kecil)
	PenID      string   // chip kandang
	ExcludeIDs []string // ternak yang sudah terkunci di SO lain — jangan dikembalikan
	PriceBasis string
	Limit      int
	Offset     int
}

// Livestock adalah port ke modul Ternak.
type Livestock interface {
	// Get mengembalikan ternak (nil, nil bila tidak ada di farm ini). DefaultPrice diisi menurut priceBasis
	// ("per_kg" | "per_head" | "package").
	Get(ctx context.Context, farmID, livestockID, priceBasis string) (*LivestockInfo, error)
	// ListAvailable mengembalikan ternak yang Sellable dan bukan anggota ExcludeIDs, urut eartag, plus total yang cocok.
	ListAvailable(ctx context.Context, farmID string, f LivestockFilter) (items []LivestockInfo, total int, err error)
	// CheckWeight memeriksa bobot transaksi terhadap batas bobot modul Penimbangan. nil = wajar; selain itu
	// *WeightRangeError (dipetakan ke 422 out_of_range).
	CheckWeight(ctx context.Context, farmID, livestockID string, weightG int64) error
	// RecordSaleWeighing mencatat penimbangan berjenis "Timbang Jual" pada tanggal order (riwayat lama tidak ditimpa;
	// bobot terakhir ternak menjadi weightG). Idempoten per (livestockID, ref). Dalam transaksi pemanggil.
	RecordSaleWeighing(ctx context.Context, farmID, livestockID string, weightG int64, on time.Time, ref string) error
	// MarkSold menandai ternak berstatus keluar (terjual) saat surat jalan berangkat, membuat catatan Ternak Keluar
	// (KELUAR-…, sumber penjualan) dan mengurangi populasi blok/kandang. ref = nomor pengiriman. Idempoten per
	// (livestockID, ref). Dalam transaksi pemanggil.
	MarkSold(ctx context.Context, farmID, livestockID string, on time.Time, ref string) error
}

// WeightRangeError dikembalikan Livestock.CheckWeight untuk bobot di luar batas.
type WeightRangeError struct{ Message string }

func (e *WeightRangeError) Error() string { return e.Message }

// --- Stok produk & karkas (cold storage) ----------------------------------------------------------------

// WeightStock adalah stok produk berbobot (satu LOT, nomor stok "No. 000NN").
type WeightStock struct {
	StockID         string
	ProductID       string
	Name            string
	StockNumber     string
	Location        string     // "Cold Storage Utama" — dipakai subtitle
	PhysicalWeightG int64      // stok fisik saat ini (sebelum dikurangi pesanan SO)
	ExpiresOn       *time.Time // nil = tidak kedaluwarsa
	DefaultPrice    *int64     // per kg
	IsMeat          bool       // kelompok "Daging Potong" (group=meat)
}

// UnitProduct adalah ringkasan stok produk satuan (kepala, kaki, …).
type UnitProduct struct {
	ProductID    string
	Name         string
	PhysicalQty  int64 // satuan utuh
	Unit         string
	DefaultPrice *int64 // per satuan
}

// StockFilter adalah saringan sheet "Produk Cold Storage".
type StockFilter struct {
	Q      string
	Group  string // "meat" | "other" | ""
	Limit  int
	Offset int
}

// Products adalah port ke modul Gudang/Produk.
type Products interface {
	// WeightStock mengembalikan stok berbobot (nil, nil bila tidak ada di farm ini). lock=true memakai
	// SELECT … FOR UPDATE pada barisnya agar pemeriksaan ketersediaan + penandaan dipesan aman terhadap balapan.
	WeightStock(ctx context.Context, farmID, stockID string, lock bool) (*WeightStock, error)
	// UnitProduct sama seperti WeightStock untuk produk satuan.
	UnitProduct(ctx context.Context, farmID, productID string, lock bool) (*UnitProduct, error)
	// ListWeightStocks: stok berbobot yang BELUM kedaluwarsa dan bersisa > 0, urut FEFO (expires_on menaik, nomor stok), plus total.
	ListWeightStocks(ctx context.Context, farmID string, f StockFilter) (items []WeightStock, total int, err error)
	// ListUnitProducts: ringkasan stok satuan (tanpa paging), stok 0 tidak dikirim.
	ListUnitProducts(ctx context.Context, farmID string, q string) ([]UnitProduct, error)
	// SetReserved menandai/melepas status produk "Dipesan" (tampilan di Gudang). Tidak mengubah stok fisik.
	// Ketersediaan sebenarnya dihitung penjualan dari pesanan SO aktif sendiri.
	SetReserved(ctx context.Context, farmID, stockID string, reserved bool) error
	// Consume mengeluarkan stok fisik saat surat jalan berangkat (kartu stok mencatat refType/refID). Tepat salah satu
	// dari stockID (+weightG, produk berbobot) atau productID (+qty, produk satuan) terisi. Stok tidak boleh minus:
	// kurang → *InsufficientStockError. Idempoten per (refID, stockID|productID).
	Consume(ctx context.Context, farmID string, in ConsumeInput) error
}

// ConsumeInput adalah satu pengeluaran stok produk.
type ConsumeInput struct {
	StockID   string
	ProductID string
	WeightG   int64
	Qty       int64
	On        time.Time
	RefType   string // "delivery_note"
	RefID     string
	RefNumber string
}

// InsufficientStockError dikembalikan Products.Consume / Carcasses.MarkSold saat stok fisik kurang.
type InsufficientStockError struct{ Name string }

func (e *InsufficientStockError) Error() string { return "stok tidak cukup: " + e.Name }

// CarcassInfo adalah karkas yang bisa dijual.
type CarcassInfo struct {
	ID            string
	Number        string // KARKAS-YYYY-MM-NNNN
	Status        string // "fresh" | "stored" | lain (tidak bisa dijual)
	Eartag        string
	WeightG       int64
	SlaughteredOn *time.Time
	Sold          bool
	DefaultPrice  *int64 // per kg
}

// CarcassFilter adalah saringan sheet "Pilih Karkas".
type CarcassFilter struct {
	Q          string   // nomor karkas / eartag
	Status     string   // "fresh" | "stored" | ""
	ExcludeIDs []string // karkas yang sudah ada di SO lain
	Limit      int
	Offset     int
}

// Carcasses adalah port ke modul Pemotongan/Karkas.
type Carcasses interface {
	// Get mengembalikan karkas (nil, nil bila tidak ada di farm ini).
	Get(ctx context.Context, farmID, carcassID string) (*CarcassInfo, error)
	// ListAvailable: karkas fresh/stored yang belum terjual dan bukan ExcludeIDs, plus total.
	ListAvailable(ctx context.Context, farmID string, f CarcassFilter) (items []CarcassInfo, total int, err error)
	// MarkSold mengeluarkan karkas utuh dari cold storage dan menandainya terjual saat surat jalan berangkat.
	// Sudah terjual / tidak tersedia → *InsufficientStockError. Idempoten per (carcassID, ref).
	MarkSold(ctx context.Context, farmID, carcassID string, on time.Time, ref string) error
}

// --- Keuangan (pendapatan) ------------------------------------------------------------------------------

// RevenueEvent adalah satu kejadian penjualan yang memengaruhi pendapatan (dimiliki domain Keuangan).
type RevenueEvent struct {
	FarmID        string
	Kind          string // "issued" (invoice terbit: nominal = total invoice) | "payment" (pembayaran diterima: nominal = pembayaran) | "cancelled"
	InvoiceID     string
	InvoiceNumber string
	CustomerID    string
	CustomerName  string
	PaymentID     string // hanya Kind "payment"
	Date          time.Time
	Amount        int64
}

// Revenue adalah port ke modul Pendapatan (AFMS-603).
type Revenue interface {
	// PostRevenue memposting/memperbarui baris pendapatan. Idempoten per (InvoiceID, Kind, PaymentID).
	// Dalam transaksi pemanggil; galat membatalkan seluruh permintaan.
	PostRevenue(ctx context.Context, ev RevenueEvent) error
}

// --- Notifikasi & berkas --------------------------------------------------------------------------------

// Notification adalah notifikasi yang ditulis lewat outbox. Teks TANPA rupiah dan tanpa data pribadi customer.
type Notification struct {
	FarmID             string
	Kind               string // "payment.recorded" | "shipment.departed" | "shipment.received" | "shipment.variance"
	Title              string
	Body               string
	RequiredPermission string // pembaca notifikasi harus punya izin ini
	RefType            string // "payment" | "shipment"
	RefID              string
}

// Notifier adalah port ke modul Notifikasi. Dalam transaksi pemanggil (outbox).
type Notifier interface {
	Notify(ctx context.Context, n Notification) error
}

// Files adalah port ke penyimpanan berkas.
type Files interface {
	// SignedURL mengembalikan URL bertanda tangan (≤ 5 menit) untuk unggahan (bukti bayar).
	SignedURL(ctx context.Context, farmID, uploadID string, ttl time.Duration) (string, error)
}

// Ports mengumpulkan semua port. Bidang nil diganti implementasi "dunia kosong" (lihat NoopPorts).
type Ports struct {
	Livestock Livestock
	Products  Products
	Carcasses Carcasses
	Revenue   Revenue
	Notifier  Notifier
	Files     Files
}
