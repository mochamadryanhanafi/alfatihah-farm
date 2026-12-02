package gudang

import (
	"context"
	"time"
)

// Status ternak yang dikenali modul ini (dipetakan adaptor dari modul Ternak).
const (
	LivestockActive     = "active"     // aktif di kandang
	LivestockSick       = "sick"       // sakit
	LivestockQuarantine = "quarantine" // karantina
	LivestockExited     = "exited"     // sudah keluar / mati / dipotong
)

// LivestockInfo adalah data ternak yang dibutuhkan modul ini (hanya baca).
type LivestockInfo struct {
	ID           string
	Eartag       string
	Sex          string // male | female (enum modul Ternak)
	BreedName    string
	SupplierName string // kosong = tidak ada
	EntryDate    time.Time
	PenID        string
	PenName      string
	BlockID      string
	BlockName    string
	LastWeightG  int64
	EntryWeightG int64
	Status       string // Livestock* di atas
	// CostAmount = HPP total ternak (rupiah) bila diketahui (nil = belum diketahui). 💰 tidak pernah dikirim apa adanya.
	CostAmount *int64
}

// CandidateQuery adalah saringan lookup ternak siap potong.
type CandidateQuery struct {
	Q           string // eartag (sebagian, tidak peka huruf besar)
	PenID       string
	IncludeSick bool     // true = ternak sakit/karantina ikut
	ExcludeIDs  []string // ternak yang sudah terkunci di batch potong aktif (dihitung modul ini)
	Limit       int      // 0 = hanya hitung total
	Offset      int
}

// SlaughterExit adalah permintaan menandai ternak keluar karena dipotong.
type SlaughterExit struct {
	LivestockID string
	BatchID     string
	BatchNumber string
	Date        time.Time // tanggal potong batch
	LiveWeightG int64
	ActorID     string
}

// Livestock adalah port ke modul Ternak/Kandang. Semua metode ikut transaksi permintaan (ctx dikirim apa adanya)
// dan berlingkup farm.
type Livestock interface {
	// Candidates mengembalikan ternak aktif di kandang yang boleh dipotong (status active; sick/quarantine hanya
	// bila IncludeSick), TANPA ExcludeIDs, terurut kandang → blok → eartag, beserta total yang cocok (tanpa paging).
	// Limit 0 = kembalikan hanya total.
	Candidates(ctx context.Context, farmID string, q CandidateQuery) (items []LivestockInfo, total int, err error)

	// Get mengembalikan info ternak menurut ID (kunci peta = ID). ID yang tidak ada di farm ini tidak ada di peta.
	// Mengembalikan juga ternak yang sudah keluar (Status = LivestockExited) untuk detail karkas.
	Get(ctx context.Context, farmID string, ids []string) (map[string]LivestockInfo, error)

	// MarkSlaughtered: status ternak → keluar (dipotong), membuat catatan Ternak Keluar (sumber pemotongan, rujukan
	// batch, bobot = LiveWeightG), melepas ternak dari kandang/blok, dan mencatat LiveWeightG sebagai penimbangan
	// terakhir bila berbeda. Idempoten per (LivestockID, BatchID). Galat bila ternak sudah keluar lewat jalur lain.
	MarkSlaughtered(ctx context.Context, farmID string, in SlaughterExit) error

	// UpdateSlaughterWeight memperbarui bobot pada catatan Ternak Keluar milik batch itu (koreksi bobot).
	UpdateSlaughterWeight(ctx context.Context, farmID, livestockID, batchID string, liveWeightG int64) error
}
