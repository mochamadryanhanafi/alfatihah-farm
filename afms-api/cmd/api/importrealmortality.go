package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealMortality: `api import-real-mortality` — menulis kematian lama (data-real/staging/mortality.csv)
// ke farm PRODUKSI. Harga per kg SELALU dari pengaturan farm (Pengaturan → Umum → Harga Default Kematian),
// tidak bisa diberikan lewat env — satu sumber kebenaran dengan form Catat Kematian di aplikasi. Status dibuat
// `reported` (menunggu persetujuan manual di web), tidak diasumsikan disetujui.
func runImportRealMortality(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID kosong — isi dengan id farm produksi tujuan.")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-mortality --commit menulis data nyata ke farm produksi.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan dry-run.")
		return 2
	}
	csvPath := os.Getenv("AFMS_IMPORT_MORTALITY_CSV")
	if csvPath == "" {
		csvPath = "data-real/staging/mortality.csv"
	}

	rows, err := app.ParseImportRealMortalityCSV(csvPath)
	if err != nil {
		slog.Error("gagal membaca CSV", "path", csvPath, "err", err)
		return 1
	}

	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()

	rep, err := app.ImportRealMortalityActive(ctx, a.DB, farmID, rows, commit)
	if err != nil {
		slog.Error("import-real-mortality gagal", "err", err)
		return 1
	}

	mode := "DRY-RUN (belum menulis apa pun)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-mortality — %s ===\n", mode)
	fmt.Printf("Harga per kg dipakai: Rp %d (dari pengaturan farm; ubah di web bila salah lalu jalankan ulang)\n", rep.PricePerKgUsed)
	fmt.Printf("Total baris CSV     : %d\n", rep.TotalRows)
	fmt.Printf("Akan/sudah ditulis  : %d (status reported — perlu disetujui manual di web)\n", rep.Inserted)
	fmt.Printf("Dilewati (bermasalah, kebanyakan bobot tak tercatat): %d\n", len(rep.SkippedProblem))
	for _, s := range rep.SkippedProblem {
		fmt.Println("  -", s)
	}
	fmt.Printf("Dilewati (eartag sudah ada): %d\n", len(rep.SkippedExisting))
	fmt.Printf("Ras baru        : %d %v\n", len(rep.BreedsCreated), rep.BreedsCreated)
	fmt.Printf("Supplier baru   : %d %v\n", len(rep.SuppliersCreated), rep.SuppliersCreated)
	fmt.Printf("Kandang baru    : %d %v\n", len(rep.PensCreated), rep.PensCreated)
	fmt.Printf("Blok baru       : %d\n", len(rep.BlocksCreated))
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_IMPORT_REAL=yes untuk benar-benar menulis.")
	}
	return 0
}
