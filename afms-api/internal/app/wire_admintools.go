package app

import (
	"context"
	"crypto/rand"
	"net/http"
	"os"

	"afms-api/internal/modules/admintools"
)

// Dimiliki oleh agen modul "admintools" (Tutup Periode / Adjustment §6.6; Ekspor & pekerjaan latar §6.9).
// Cetak label (§6.12) DITUNDA: butuh tabel kandang/karkas/ternak/LOT milik domain lain.
//
// Titik sambung untuk koordinator (lihat laporan agen admintools):
//   - AdminToolsExporters : domain lain memanggil .Register(exporter) di register<Modul> mereka (per export_resource).
//   - AdminToolsWarnings  : tambahkan admintools.WarningSource per domain (peringatan Tutup Periode).
//   - AdminToolsRevenue   : isi dengan adaptor Keuangan (admintools.RevenueCorrection) agar revenue_correction hidup.
//   - AdminToolsReports   : isi dengan adaptor Laporan (admintools.ReportExporter) agar export-jobs hidup.
//   - StartAdminToolsWorker(ctx) : panggil dari cmd/ saat start; hentikan lewat fungsi yang dikembalikan.
//   - AdminToolsFileHandler : pasang di mux server pada "/files/" (BUKAN rute /v1; unduhan berkas hasil ekspor).
//
// Variabel di bawah dibaca saat registerAdminTools dijalankan (registerAll memanggilnya terakhir), jadi domain lain
// mengisinya di fungsi register-nya atau lewat init(). Mereka bersifat proses-global (satu App per proses di produksi).
var (
	AdminToolsExporters = admintools.NewRegistry()
	AdminToolsWarnings  []admintools.WarningSource
	AdminToolsRevenue   admintools.RevenueCorrection
	AdminToolsReports   admintools.ReportExporter

	// Terisi oleh registerAdminTools.
	AdminToolsFileHandler http.Handler
	AdminToolsWorker      *admintools.Worker
)

func registerAdminTools(w wireDeps) {
	d := w.DB
	secret := []byte(os.Getenv("AFMS_FILE_SIGNING_KEY"))
	if len(secret) == 0 {
		// Tanpa kunci tetap, URL unduhan hanya berlaku selama proses hidup (aman; tidak ada rahasia bawaan di repo).
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			panic("admintools: crypto/rand gagal: " + err.Error())
		}
	}
	signer := admintools.NewSigner(secret, os.Getenv("AFMS_PUBLIC_BASE_URL"))
	periodStore := admintools.NewPeriodStore(d)
	jobStore := admintools.NewJobStore(d)
	files := admintools.NewFileDB(d)

	periods := admintools.NewPeriodService(d, periodStore, AdminToolsWarnings)
	adjustments := admintools.NewAdjustmentService(d, admintools.NewAdjustmentStore(d), AdminToolsRevenue)
	exports := admintools.NewExportService(d, AdminToolsExporters, jobStore, files, AdminToolsReports)
	h := admintools.NewHandler(periods, adjustments, exports, admintools.NewJobService(jobStore), signer)
	h.Register(admintools.Handle(w.Handle))

	AdminToolsFileHandler = admintools.FileHandler(files, signer)
	AdminToolsWorker = admintools.NewWorker(jobStore, files, AdminToolsExporters, AdminToolsReports, periodStore)
}

// StartAdminToolsWorker menjalankan pekerja latar (ekspor besar, sapuan pekerjaan/berkas/periode). Panggil sekali
// dari cmd/ setelah app.New; fungsi yang dikembalikan menghentikan dan menunggu pekerjaan berjalan selesai.
func StartAdminToolsWorker(ctx context.Context) (stop func()) {
	if AdminToolsWorker == nil {
		return func() {}
	}
	return AdminToolsWorker.Start(ctx)
}
