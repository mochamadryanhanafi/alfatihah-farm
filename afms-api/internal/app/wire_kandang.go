package app

import (
	"sync"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "kandang". Berkas ini boleh ditulis ulang sepenuhnya oleh pemiliknya.

// KandangPorts adalah adaptor port modul Kandang (docs/endpoints/03-kandang-stok.md; paket kandang/ports.go).
//
// TODO(koordinator): ganti fake in-memory di bawah dengan adaptor sebenarnya saat integrasi:
//   - Livestock  → modul Ternak (populasi per kandang/blok, kandidat mutasi, Relocate + riwayat lokasi + karantina Kesehatan);
//   - Variance   → modul Variance (dokumen SELISIH-… + notifikasi);
//   - Placements → modul Tim Kandang (penempatan aktif pengguna).
//
// Fake memakai memori proses dan TIDAK ikut rollback transaksi; jangan dipakai di produksi.
type KandangPorts struct {
	Livestock  kandang.Livestock
	Variance   kandang.Variance
	Placements kandang.Placements
}

// kandangFakes menyimpan fake per *db.DB agar uji bisa mengisi data ternak tanpa berbagi keadaan antar-uji.
var kandangFakes sync.Map // *db.DB → *kandangMemory

type kandangMemory struct {
	Livestock  *kandang.MemoryLivestock
	Variance   *kandang.MemoryVariance
	Placements kandang.MemoryPlacements
}

func newKandangPorts(d *db.DB) KandangPorts {
	m := &kandangMemory{Livestock: kandang.NewMemoryLivestock(), Variance: &kandang.MemoryVariance{}, Placements: kandang.MemoryPlacements{}}
	kandangFakes.Store(d, m)
	ports := KandangPorts{Livestock: m.Livestock, Variance: m.Variance, Placements: m.Placements}
	// Adaptor nyata aktif hanya bila FK lintas domain terpasang (produksi / NewIntegration); uji modul
	// terisolasi (testdb.New) tetap memakai fake di atas.
	if ateEnabled(d) {
		if kandangLivestockAdapter != nil {
			if l := kandangLivestockAdapter(d); l != nil {
				ports.Livestock = l
			}
		}
		ports.Variance = KandangVariance(d)
		ports.Placements = KandangPlacements(d)
	}
	return ports
}

func registerKandang(w wireDeps) {
	ports := newKandangPorts(w.DB)
	svc := kandang.NewService(kandang.Deps{DB: w.DB, Livestock: ports.Livestock, Variance: ports.Variance, Placements: ports.Placements})
	kandang.NewHandler(svc).Register(w.Handle)
}
