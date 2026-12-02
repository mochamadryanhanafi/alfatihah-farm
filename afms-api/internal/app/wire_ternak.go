package app

import (
	"context"
	"sync"

	"afms-api/internal/modules/ternak"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "ternak". Berkas ini boleh ditulis ulang sepenuhnya oleh pemiliknya.

// ternakPorts merakit semua port modul Ternak. Bawaan = fake dalam-memori yang diisi data dev
// (kandang/blok/supplier/mitra/pegawai/obat dari dummy-data/_shared.json) + adaptor SQL untuk Costs.
// TODO(koordinator): ganti Places/Transfers/Parties/Medicines/Commitments/Notifier/Settings/Files dengan
// adaptor modul sebenarnya saat integrasi (lihat internal/modules/ternak/ports.go untuk kontrak tiap metode).
// Variabel ini sengaja dapat ditimpa dari berkas wire lain (init) tanpa menyunting berkas ini.
var ternakPorts = func(d *db.DB) ternak.Ports {
	p := tkDevDirectory(d).Ports()
	p.Costs = ternakCosts{d: d}
	return p
}

// ternakPortsCache menyimpan hasil ternakPorts per *db.DB: pabrik port dipanggil SEKALI per aplikasi. Modul lain yang
// butuh ternak.Service (mis. impor) harus memakai ternakPortsFor, bukan memanggil ternakPorts lagi — pabrik fake uji
// (ternak_test) menyimpan direktori per pemanggilan, sehingga panggilan kedua menimpanya dan uji memeriksa instans yang
// tidak dipakai handler.
var ternakPortsCache sync.Map // *db.DB → ternak.Ports

func ternakPortsFor(d *db.DB) ternak.Ports {
	if v, ok := ternakPortsCache.Load(d); ok {
		return v.(ternak.Ports)
	}
	v, _ := ternakPortsCache.LoadOrStore(d, ternakPorts(d))
	return v.(ternak.Ports)
}

func registerTernak(w wireDeps) {
	svc := ternak.NewService(w.DB, ternakPortsFor(w.DB))
	for _, r := range ternak.NewHandler(svc).Routes() {
		w.Handle(r.Method, r.Path, r.H)
	}
}

// ternakCosts menjumlahkan biaya berstatus posted yang dialokasikan ke ternak. Membaca tabel `expenses`
// (tabel inti 0001_core milik infrastruktur Biaya, bukan tabel domain lain).
type ternakCosts struct{ d *db.DB }

func (c ternakCosts) Accumulated(ctx context.Context, farmID, livestockID string) (int64, error) {
	var sum int64
	err := c.d.Q(ctx).QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM expenses WHERE farm_id = $1 AND livestock_id = $2 AND status = 'posted'`,
		farmID, livestockID).Scan(&sum)
	return sum, err
}

// tkDevDirectory mengisi fake dengan data dev. Isi awal blok dihitung dari ternak aktif di tabel ternak.
func tkDevDirectory(d *db.DB) *ternak.MemoryDirectory {
	m := ternak.NewMemoryDirectory()
	farm := DevFarmID
	for _, p := range tkPens {
		m.AddPen(farm, p.id, p.name)
	}
	for _, b := range tkBlocks {
		m.AddBlock(farm, b.id, b.pen, b.code, b.quarantine, b.capacity)
	}
	for _, s := range tkSuppliers {
		m.AddSupplier(farm, s.id, s.name)
	}
	for _, s := range tkPartners {
		m.AddPartner(farm, s.id, s.name)
	}
	for _, s := range tkEmployees {
		m.AddEmployee(farm, s.id, s.name)
	}
	for _, s := range tkMedicines {
		m.AddMedicine(farm, s.id, s.name)
	}
	if rows, err := d.Pool().Query(context.Background(), `SELECT block_id::text, count(*) FROM livestock WHERE farm_id = $1 AND status = 'active' AND block_id IS NOT NULL GROUP BY block_id`, farm); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id string
			var n int
			if rows.Scan(&id, &n) == nil {
				m.SetOccupancy(id, n)
			}
		}
	}
	return m
}
