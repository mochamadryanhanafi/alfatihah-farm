package ternak

import (
	"context"
	"time"
)

// Port = kebutuhan modul Ternak ke domain lain. Modul ini tidak mengimpor paket domain lain dan tidak
// menyentuh tabel domain lain; koordinator menulis adaptor di internal/app/wire_*.go. Semua metode menerima
// ctx apa adanya: transaksi permintaan dibawa lewat ctx, adaptor memakai d.Q(ctx).
// Semua pencarian berlingkup farm: ID farm lain diperlakukan "tidak ada" (nil, nil).

// PlaceKey adalah kunci pencarian nama posisi.
type PlaceKey struct{ PenID, BlockID string }

// BlockInfo adalah informasi blok untuk validasi penempatan.
type BlockInfo struct {
	ID           string
	PenID        string
	Code         string // kode tampil, mis. "A1"
	IsQuarantine bool
	Free         int // sisa kapasitas (ekor); adaptor menghitung dari ternak aktif di blok atau penghitung Kandang
}

// Places adalah port ke modul Kandang (kandang & blok).
type Places interface {
	// Pen mengembalikan kandang aktif milik farm; nil, nil bila tidak ada atau tidak aktif.
	Pen(ctx context.Context, farmID, penID string) (*Ref, error)
	// Block mengembalikan blok aktif milik farm; nil, nil bila tidak ada atau tidak aktif.
	Block(ctx context.Context, farmID, blockID string) (*BlockInfo, error)
	// Resolve mengisi nama kandang, kode blok, dan penanda karantina untuk semua kunci sekaligus
	// (pengambilan massal untuk daftar). Kunci yang tidak dikenal dibiarkan tidak ada di hasil.
	// Tidak boleh gagal hanya karena sebagian kunci tak dikenal.
	Resolve(ctx context.Context, farmID string, keys []PlaceKey) (map[PlaceKey]Place, error)
	// Adjust memberi tahu Kandang bahwa isi dan total bobot blok berubah (ternak masuk/keluar/pindah/timbang).
	// Delta bertanda. Adaptor yang menghitung isi dari tabel ternak boleh mengabaikannya. Ikut transaksi permintaan.
	Adjust(ctx context.Context, farmID string, deltas []BlockDelta) error
}

// BlockDelta adalah perubahan isi satu blok.
type BlockDelta struct {
	BlockID string
	Heads   int
	WeightG int64
}

// AutoTransfer meminta Kandang membuat dokumen Mutasi otomatis (langsung selesai) untuk perpindahan karantina.
type AutoTransfer struct {
	FarmID string
	Date   time.Time
	Kind   string // "quarantine_in" (masuk karantina) | "quarantine_out" (keluar karantina)
	Reason string // mis. "Karantina · Sakit"
	Moves  []TransferMove
}

// TransferMove adalah perpindahan satu ekor.
type TransferMove struct {
	LivestockID string
	Eartag      string
	From, To    Place
}

// Transfers adalah port ke modul Kandang (dokumen Mutasi).
type Transfers interface {
	// CreateAuto membuat satu dokumen Mutasi (nomor MUTASI-…) untuk semua Moves dan mengembalikan id + nomor
	// (Ref.Name = nomor). Adaptor TIDAK boleh memanggil balik modul Ternak untuk memindahkan ternak: lokasi
	// ternak diperbarui oleh modul Ternak sendiri dalam transaksi yang sama. Ikut transaksi permintaan.
	CreateAuto(ctx context.Context, t AutoTransfer) (Ref, error)
}

// Parties adalah port ke modul pemilik supplier, mitra, dan pegawai.
type Parties interface {
	Supplier(ctx context.Context, farmID, id string) (*Ref, error)
	Partner(ctx context.Context, farmID, id string) (*Ref, error)
	// Employee mengembalikan pegawai aktif farm (pemilih "Petugas").
	Employee(ctx context.Context, farmID, id string) (*Ref, error)
}

// Medicines adalah port ke modul Gudang (item stok berkategori obat).
type Medicines interface {
	// Medicine mengembalikan item obat; nil, nil bila bukan item stok berkategori obat milik farm.
	Medicine(ctx context.Context, farmID, id string) (*Ref, error)
}

// Commitments adalah port ke modul Penjualan/Pemotongan: apakah ternak terikat transaksi berjalan.
type Commitments interface {
	// InUse melaporkan true bila ternak dipesan di Sales Order aktif atau dijadwalkan potong (batch aktif).
	InUse(ctx context.Context, farmID, livestockID string) (bool, error)
}

// Jenis dokumen pada Activity (docs/endpoints/02-ternak.md §4.3 current_activities).
const (
	ActivitySalesOrder = "sales_order"
	ActivityShipment   = "shipment"
	ActivitySlaughter  = "slaughter_batch"
	ActivityTransfer   = "transfer"
)

// Activity adalah satu dokumen modul lain yang sedang memakai ternak.
type Activity struct {
	Kind, ID, Number, Status string
	Date                     time.Time
}

// Activities adalah port baca ke Penjualan, Pemotongan, dan Kandang: dokumen apa saja yang sedang memakai ternak.
// Penyaringan izin dilakukan service, bukan adaptor.
type Activities interface {
	Current(ctx context.Context, farmID, livestockID string) ([]Activity, error)
}

// Costs adalah port ke modul Keuangan (biaya yang dialokasikan ke ternak).
type Costs interface {
	// Accumulated menjumlahkan biaya berstatus posted yang dialokasikan ke ternak, termasuk biaya sistem
	// Pembelian Ternak dari catatan masuknya.
	Accumulated(ctx context.Context, farmID, livestockID string) (int64, error)
}

// Settings adalah port ke pengaturan farm.
type Settings interface {
	Config(ctx context.Context, farmID string) (Config, error)
}

// Notice adalah notifikasi yang diminta modul Ternak (dikirim modul Umum). Teks TIDAK memuat rupiah.
type Notice struct {
	FarmID               string
	Kind                 string // "weight_unusual" | "mortality_reported"
	Level                string // "info" | "warning"
	RequiredPermission   string // penerima = pemilik izin ini
	Title, Body          string
	EntityType, EntityID string
}

// Notifier adalah port ke modul Notifikasi.
type Notifier interface {
	Notify(ctx context.Context, n Notice) error
}

// Files adalah port ke penyimpanan berkas (URL bertanda tangan ≤ 5 menit).
type Files interface {
	SignedURL(ctx context.Context, storageKey string) (string, error)
}

// Ports adalah semua port modul Ternak.
type Ports struct {
	Places      Places
	Transfers   Transfers
	Parties     Parties
	Medicines   Medicines
	Commitments Commitments
	Activities  Activities
	Costs       Costs
	Settings    Settings
	Notifier    Notifier
	Files       Files
}
