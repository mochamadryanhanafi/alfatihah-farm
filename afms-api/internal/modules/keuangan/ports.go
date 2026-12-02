package keuangan

import (
	"context"
	"time"
)

// Port ke domain lain. DIDEFINISIKAN di sini, diadaptasi koordinator di internal/app/wire_*.go.
// Semua metode baca-saja, berlingkup farm, dan menerima ctx apa adanya (ikut transaksi permintaan).

// LivestockPosition adalah posisi ternak milik satu mitra.
type LivestockPosition struct {
	InStockCount int      // ternak aktif (masih di stok)
	DeadCount    int      // ternak mitra yang mati
	TotalWeightG int64    // jumlah bobot terakhir ternak aktif (gram)
	PenNames     []string // nama kandang tempat ternak aktif, unik, urut nama
}

// PartnerLivestock adalah satu ternak aktif milik mitra.
type PartnerLivestock struct {
	LivestockID string
	Eartag      string
	PenName     string // kosong = tanpa kandang
	EntryDate   time.Time
	LastWeightG *int64
}

// LivestockQuery adalah parameter daftar ternak aktif milik mitra.
type LivestockQuery struct {
	Desc  bool   // sort=-eartag
	After string // eartag terakhir halaman sebelumnya; kosong = awal
	Limit int
}

// ContractLivestock adalah statistik ternak satu kontrak.
type ContractLivestock struct {
	Total    int      // jumlah ternak kontrak
	Active   int      // yang masih di stok
	PenNames []string // kandang tempat ternak aktif, unik, urut nama
}

// Livestock adalah port ke domain Ternak.
type Livestock interface {
	// PartnerPositions mengembalikan posisi ternak per mitra (kunci = partner id). Mitra tanpa ternak
	// boleh tidak ada di peta (dianggap nol).
	PartnerPositions(ctx context.Context, farmID string, partnerIDs []string) (map[string]LivestockPosition, error)
	// ListActive mengembalikan satu halaman ternak aktif milik mitra, urut eartag (naik; turun bila Desc),
	// dimulai setelah q.After, beserta jumlah seluruhnya (tanpa paging).
	ListActive(ctx context.Context, farmID, partnerID string, q LivestockQuery) (items []PartnerLivestock, total int, err error)
	// ContractStats mengembalikan statistik ternak per kontrak (kunci = contract id).
	ContractStats(ctx context.Context, farmID string, contractIDs []string) (map[string]ContractLivestock, error)
}

// PenInfo adalah ringkasan satu kandang.
type PenInfo struct {
	Name      string
	HeadCount int // jumlah ternak saat ini
}

// Pens adalah port ke domain Kandang (nama & populasi untuk baris Profitabilitas tab Kandang).
type Pens interface {
	// PenInfos mengembalikan info kandang (kunci = pen id). Id yang tidak ada di farm itu tidak muncul.
	PenInfos(ctx context.Context, farmID string, penIDs []string) (map[string]PenInfo, error)
}

// Products adalah port ke domain Gudang/Penjualan (alokasi biaya "Produk", kontrak §6 no. 13).
type Products interface {
	// ProductGroups memetakan product id → product_group (live_animal|carcass|meat_cut|service).
	// Id yang tidak dikenal tidak muncul; biayanya masuk baris "Tanpa produk (umum)".
	ProductGroups(ctx context.Context, farmID string, productIDs []string) (map[string]string, error)
}

// Deps adalah port ke domain lain yang dibutuhkan Service.
type Deps struct {
	Livestock Livestock
	Pens      Pens
	Products  Products
}

// NoPorts adalah adaptor kosong untuk lingkungan tanpa domain lain (uji terisolasi, dev sebelum integrasi):
// tanpa ternak, kandang tanpa nama, produk tak dikenal.
type NoPorts struct{}

func (NoPorts) PartnerPositions(context.Context, string, []string) (map[string]LivestockPosition, error) {
	return nil, nil
}

func (NoPorts) ListActive(context.Context, string, string, LivestockQuery) ([]PartnerLivestock, int, error) {
	return nil, 0, nil
}

func (NoPorts) ContractStats(context.Context, string, []string) (map[string]ContractLivestock, error) {
	return nil, nil
}

func (NoPorts) PenInfos(context.Context, string, []string) (map[string]PenInfo, error) {
	return nil, nil
}

func (NoPorts) ProductGroups(context.Context, string, []string) (map[string]string, error) {
	return nil, nil
}

// DefaultDeps memasang NoPorts untuk semua port.
func DefaultDeps() Deps { return Deps{Livestock: NoPorts{}, Pens: NoPorts{}, Products: NoPorts{}} }
