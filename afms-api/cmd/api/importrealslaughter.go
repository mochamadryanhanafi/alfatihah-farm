package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealSlaughter: `api import-real-slaughter [--commit]` — pemotongan (produksi daging) + penjualan daging
// historis dari data-real/staging/slaughter.csv + meat-sales.csv. Bawaan PRATINJAU; "--commit" +
// AFMS_CONFIRM_IMPORT_REAL=yes baru menulis. Wajib AFMS_IMPORT_FARM_ID & AFMS_IMPORT_ACTOR_EMAIL. Aman diulang.
func runImportRealSlaughter(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	actor := os.Getenv("AFMS_IMPORT_ACTOR_EMAIL")
	if farmID == "" || actor == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID dan AFMS_IMPORT_ACTOR_EMAIL wajib diisi (id farm tujuan + email akun yang dicatat sebagai pembuat).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-slaughter --commit menulis data nyata ke farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	sp := envOr("AFMS_IMPORT_SLAUGHTER_CSV", "data-real/staging/slaughter.csv")
	mp := envOr("AFMS_IMPORT_MEAT_SALES_CSV", "data-real/staging/meat-sales.csv")
	rows, err := app.ParseImportRealSlaughterCSV(sp)
	if err != nil {
		slog.Error("gagal membaca CSV pemotongan", "path", sp, "err", err)
		return 1
	}
	meat, err := app.ParseImportRealMeatSalesCSV(mp)
	if err != nil {
		slog.Error("gagal membaca CSV penjualan daging", "path", mp, "err", err)
		return 1
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.ImportRealSlaughter(ctx, a.DB, farmID, actor, rows, meat, commit)
	if err != nil {
		slog.Error("import-real-slaughter gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	fmt.Printf("=== import-real-slaughter — %s ===\n", mode)
	fmt.Printf("Pemotongan: %d baris CSV · dipotong %d ekor (ternak baru dibuat %d) · bobot hidup %.1f kg · karkas %.1f kg\n",
		rep.SlaughterRows, rep.Slaughtered, rep.LivestockCreated, float64(rep.TotalLiveG)/1000, float64(rep.TotalCarcassG)/1000)
	list("Batch potong", rep.BatchesCreated)
	list("Tanggal yang sudah diimpor sebelumnya", rep.BatchesExisting)
	list("Konflik (ternak sudah tercatat dengan status lain, tidak diubah)", rep.Conflicts)
	list("Dilewati", rep.Skipped)
	fmt.Printf("Penjualan daging: %d baris CSV · invoice baru %d · sudah ada %d · total Rp %d\n",
		rep.MeatRows, len(rep.MeatInvoices), rep.MeatExisting, rep.MeatTotal)
	list("Invoice daging", rep.MeatInvoices)
	list("Penjualan daging dilewati", rep.MeatSkipped)
	list("Customer baru", rep.CustomersCreated)
	list("Ras baru", rep.BreedsCreated)
	list("Supplier baru", rep.SuppliersCreated)
	fmt.Printf("Batch potong yang sudah ada di aplikasi (bukan impor ini) — periksa kemungkinan dobel: %d\n", rep.ExistingManualCnt)
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_IMPORT_REAL=yes untuk menulis.")
	}
	return 0
}
