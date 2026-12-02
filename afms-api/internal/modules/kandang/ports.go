package kandang

import (
	"context"
	"time"
)

// Port ke domain lain. Modul ini dilarang mengimpor paket domain lain atau membaca tabelnya; koordinator
// menulis adaptor SQL/pemanggilan modul sebenarnya di internal/app/wire_kandang.go. Semua metode dipanggil
// dengan ctx permintaan apa adanya: adaptor memakai d.Q(ctx) sehingga ikut transaksi permintaan
// (satu transaksi per POST). farmID selalu dikirim; adaptor wajib memfilternya.

// Animal adalah ternak menurut modul Ternak (hanya yang dibutuhkan modul ini).
type Animal struct {
	ID            string
	Eartag        string
	Sex           string // "male" | "female"
	Breed         string
	Active        bool   // aktif di farm (belum keluar/mati)
	PenID         string // "" = tanpa kandang
	BlockID       string // "" = tanpa blok
	WeightG       *int64 // bobot timbang terakhir; nil = belum pernah ditimbang
	HealthStatus  string // "healthy" | "sick"
	Quarantined   bool   // punya episode karantina aktif
	QuarantineDay int    // hari ke-N karantina (0 bila tidak dikarantina)
}

// Stats adalah agregat populasi ternak AKTIF untuk satu kandang atau satu blok.
type Stats struct {
	Population       int
	Male, Female     int
	Sick             int
	Quarantined      int
	Weighed          int // ekor yang pernah ditimbang
	Unassigned       int // hanya agregat kandang: ternak di kandang tanpa blok
	TotalWeightG     int64
	AvgWeightG       *int64 // rata-rata bobot terakhir ternak yang pernah ditimbang
	MaxWeightG       *int64
	MinWeightG       *int64
	LastWeighingDate *time.Time
	UpdatedAt        *time.Time // perubahan terakhir (timbang/kesehatan/mutasi) pada ternak di dalamnya
}

// AnimalPreview adalah butir pratinjau ternak di Detail Blok.
type AnimalPreview struct {
	ID, Eartag, Sex, Breed, HealthStatus string
	WeightG                              *int64
}

// CandidateQuery adalah pertanyaan daftar ternak yang boleh dimutasi (AFMS-205 langkah 2).
type CandidateQuery struct {
	PenID, BlockID  string // "" = tanpa batas; keduanya "" = seluruh farm
	OnlyQuarantined bool   // hanya ternak ber-episode karantina aktif
	Q               string // awalan/bagian eartag, tidak peka huruf
	ExcludeIDs      []string
	Limit           int
	AfterEartag     string // kursor: eartag terakhir halaman sebelumnya (urut eartag naik)
}

// CandidatePage adalah halaman kandidat. SourcePopulation dan QuarantinedCount dihitung untuk cakupan
// PenID/BlockID TANPA memperhatikan Q, OnlyQuarantined maupun ExcludeIDs.
type CandidatePage struct {
	Items            []Animal
	Total            int // seluruh butir yang cocok dengan Q/OnlyQuarantined/ExcludeIDs (tanpa paging)
	SourcePopulation int
	QuarantinedCount int
}

// AnimalMove adalah satu ternak yang dipindahkan.
type AnimalMove struct {
	LivestockID string
	FromPenID   string
	FromBlockID string
	ToPenID     string
	ToBlockID   string
	// Quarantine: "" tidak berubah · "start" buka episode karantina · "end" tutup episode yang aktif.
	Quarantine       string
	QuarantineReason string // "sick" | "birth" untuk "start"
}

// Relocation adalah satu mutasi untuk dijalankan modul Ternak.
type Relocation struct {
	TransferID     string
	TransferNumber string
	Date           time.Time
	ActorID        string
	Moves          []AnimalMove
}

// Livestock adalah port ke modul Ternak (+ Kesehatan untuk karantina).
type Livestock interface {
	// PenStats mengembalikan agregat populasi aktif per kandang (kunci = id kandang). Kandang tanpa ternak boleh absen.
	PenStats(ctx context.Context, farmID string) (map[string]Stats, error)
	// BlockStats mengembalikan agregat populasi aktif per blok (kunci = id blok) untuk satu kandang;
	// penID "" = semua kandang. Blok tanpa ternak boleh absen.
	BlockStats(ctx context.Context, farmID, penID string) (map[string]Stats, error)
	// BlockPreview mengembalikan paling banyak limit ternak aktif di blok (urut eartag) untuk pratinjau AFMS-203.
	BlockPreview(ctx context.Context, farmID, blockID string, limit int) ([]AnimalPreview, error)
	// ActiveCount menghitung ternak aktif di kandang (blockID "" = seluruh kandang) pada saat dipanggil.
	// Dipakai cek kapasitas mutasi dan cuplikan system_count serah terima ("hitung buta").
	ActiveCount(ctx context.Context, farmID, penID, blockID string) (int, error)
	// Locate membaca ternak menurut id (yang tidak ada diabaikan; urutan hasil bebas). lock=true memakai
	// SELECT … FOR UPDATE pada baris ternak: wajib dalam transaksi mutasi agar dua mutasi tidak memindahkan
	// ternak yang sama. lock=false untuk bacaan biasa.
	Locate(ctx context.Context, farmID string, ids []string, lock bool) ([]Animal, error)
	// Candidates mengembalikan satu halaman ternak aktif yang boleh dimutasi (bukan keluar/mati), urut eartag.
	Candidates(ctx context.Context, farmID string, q CandidateQuery) (CandidatePage, error)
	// Relocate (satu transaksi dengan pemanggil) memindahkan ternak: memperbarui pen/blok, menulis riwayat
	// lokasi (tab Mutasi di Detail Ternak), serta membuka/menutup episode karantina menurut AnimalMove.Quarantine.
	// Mengembalikan lama karantina (hari) per ternak yang ditutup episodenya.
	Relocate(ctx context.Context, farmID string, in Relocation) (quarantineDays map[string]int, err error)
}

// HandoverVariance adalah masukan pembuatan dokumen selisih dari serah terima.
type HandoverVariance struct {
	HandoverID     string
	HandoverNumber string
	Date           time.Time
	PenID, BlockID string // BlockID "" = seluruh kandang
	SystemCount    int
	PhysicalCount  int
	Difference     int // physical − system (≠ 0)
	ActorID        string
}

// Variance adalah port ke modul Variance (+ Notifikasi).
type Variance interface {
	// CreateFromHandover membuat dokumen selisih `SELISIH-YYYY-MM-NNNN` dan notifikasi "Variance Serah Terima
	// Shift" bagi pemegang variance.view, dalam transaksi pemanggil. Mengembalikan id dan nomor dokumen.
	CreateFromHandover(ctx context.Context, farmID string, in HandoverVariance) (id, number string, err error)
}

// Placements adalah port ke modul Tim Kandang.
type Placements interface {
	// DefaultPen mengembalikan id kandang penempatan aktif pengguna; "" bila tidak punya penempatan.
	DefaultPen(ctx context.Context, farmID, userID string) (penID string, err error)
}
