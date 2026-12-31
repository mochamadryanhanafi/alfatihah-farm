package app

import (
	"context"
	"fmt"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// wireDeps dipakai tiap register<Modul>: pendaftaran rute dan akses basis data.
type wireDeps struct {
	DB     *db.DB
	router *httpx.Router
}

// Handle mendaftarkan handler untuk rute yang SUDAH didesain di docs/endpoints (indeks → routes_gen.go).
// Metadata rute (izin, layar, 🔁) diambil dari desain, bukan diketik ulang; rute tak dikenal = panic saat start.
func (w wireDeps) Handle(method, path string, h httpx.HandlerFunc) {
	for _, rt := range designedRoutes {
		if rt.Method == method && rt.Path == path {
			w.router.Handle(rt, h)
			return
		}
	}
	panic(fmt.Sprintf("app: rute %s %s tidak ada di desain (docs/endpoints)", method, path))
}

// registerAll mendaftarkan semua modul domain. Tiap baris dimiliki satu modul; berkas wire_<modul>.go
// berisi isinya. Stub 501 dipasang SETELAH ini untuk rute yang belum punya handler.
func registerAll(w wireDeps) {
	// Adaptor port lintas domain lebih dulu (menetapkan variabel port yang dibaca register<Modul>).
	adaptTernak(w)
	adaptPlaces(w)
	adaptMisc(w)
	adaptExporters(w)
	adaptEmail(w)
	registerKandang(w)
	registerTernak(w)
	registerGudang(w)
	registerPenjualan(w)
	registerKeuangan(w)
	registerTim(w)
	registerUmum(w)
	registerAdminCore(w)
	registerAdminTools(w)
	registerHome(w)
	registerDashboard(w)
	registerDokumen(w)
	registerMasterData(w)
	registerLaporan(w)
	registerImpor(w)
	registerOpsPenjualan(w)
	registerMitra(w)
	registerGajiMutasi(w)
	registerBackup(w)
	registerEmail(w)
}

// seedAll mengisi data contoh dev tiap modul (idempoten; dipanggil di dalam transaksi SeedDev, urut dependensi:
// kandang → ternak → gudang → penjualan → keuangan → tim → umum → admin). Data mengikuti dummy-data/ bila bisa.
func seedAll(ctx context.Context, d *db.DB) error {
	for _, fn := range []func(context.Context, *db.DB) error{
		seedKandang, seedTernak, seedGudang, seedPenjualan, seedKeuangan, seedTim, seedUmum, seedAdminCore, seedAdminTools,
		seedHome, seedDashboard, seedDokumen, seedMasterData, seedLaporan, seedImpor, seedOpsPenjualan, seedMitra, seedGajiMutasi,
	} {
		if err := fn(ctx, d); err != nil {
			return err
		}
	}
	return nil
}
