package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealWeighings: `api import-real-weighings` — menulis riwayat timbang ulang (data-real/staging/
// weighings.csv, sheet TIMBANG ULANG) sebagai catatan `routine` ke ternak yang SUDAH ADA di farm (dari
// import-real-livestock/sales/mortality). Tidak membuat ternak baru; eartag yang belum ada dilewati & dilaporkan.
func runImportRealWeighings(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID kosong — isi dengan id farm produksi tujuan.")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-weighings --commit menulis data nyata ke farm produksi.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan dry-run.")
		return 2
	}
	csvPath := os.Getenv("AFMS_IMPORT_WEIGHINGS_CSV")
	if csvPath == "" {
		csvPath = "data-real/staging/weighings.csv"
	}

	rows, err := app.ParseImportRealWeighingsCSV(csvPath)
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

	rep, err := app.ImportRealWeighingsActive(ctx, a.DB, farmID, rows, commit)
	if err != nil {
		slog.Error("import-real-weighings gagal", "err", err)
		return 1
	}

	mode := "DRY-RUN (belum menulis apa pun)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-weighings — %s ===\n", mode)
	fmt.Printf("Total baris CSV   : %d\n", rep.TotalRows)
	fmt.Printf("Akan/sudah ditulis: %d\n", rep.Inserted)
	fmt.Printf("Dilewati (bermasalah): %d\n", len(rep.SkippedProblem))
	fmt.Printf("Dilewati (eartag belum ada di farm ini): %d\n", len(rep.SkippedNoLivestock))
	for i, s := range rep.SkippedNoLivestock {
		if i >= 20 {
			fmt.Printf("  ... dan %d lagi\n", len(rep.SkippedNoLivestock)-20)
			break
		}
		fmt.Println("  -", s)
	}
	fmt.Printf("Dilewati (sudah ada persis sama): %d\n", rep.SkippedExisting)
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_IMPORT_REAL=yes untuk benar-benar menulis.")
	}
	return 0
}
