package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealLivestock: `api import-real-livestock` — menulis ternak BERSTATUS AKTIF dari
// data-real/staging/livestock-active.csv (lihat README di folder itu) ke farm PRODUKSI (farm asli, bukan
// Farm Contoh). Bawaan: dry-run (hanya membaca & melaporkan). Menulis hanya bila:
//   - AFMS_IMPORT_FARM_ID diisi id farm tujuan (wajib, tidak ditebak dari nama);
//   - AFMS_CONFIRM_IMPORT_REAL=yes;
//   - argumen kedua "--commit" diberikan.
//
// Baris dengan masalah data (lihat kolom `problems` di CSV) atau eartag yang sudah ada di farm ini dilewati
// dan dilaporkan, tidak ditebak. Ternak yang sudah Terjual/Mati di xlsx BELUM diimpor (menyusul bersama
// modul Penjualan/Pemotongan agar status & dokumen sumbernya konsisten — lihat README).
func runImportRealLivestock(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID kosong — isi dengan id farm produksi tujuan (lihat `SELECT id, name FROM farms;`).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-livestock --commit menulis data nyata ke farm produksi.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan dry-run.")
		return 2
	}
	csvPath := os.Getenv("AFMS_IMPORT_CSV")
	if csvPath == "" {
		csvPath = "data-real/staging/livestock-active.csv"
	}

	rows, err := app.ParseImportRealLivestockCSV(csvPath)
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

	rep, err := app.ImportRealLivestockActive(ctx, a.DB, farmID, rows, commit)
	if err != nil {
		slog.Error("import-real-livestock gagal", "err", err)
		return 1
	}

	mode := "DRY-RUN (belum menulis apa pun)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-livestock — %s ===\n", mode)
	fmt.Printf("Total baris CSV     : %d\n", rep.TotalRows)
	fmt.Printf("Akan/sudah ditulis  : %d\n", rep.Inserted)
	fmt.Printf("Dilewati (bermasalah): %d\n", len(rep.SkippedProblem))
	for _, s := range rep.SkippedProblem {
		fmt.Println("  -", s)
	}
	fmt.Printf("Dilewati (eartag sudah ada di farm ini): %d\n", len(rep.SkippedExisting))
	for _, s := range rep.SkippedExisting {
		fmt.Println("  -", s)
	}
	fmt.Printf("Ras baru dibuat     : %d %v\n", len(rep.BreedsCreated), rep.BreedsCreated)
	fmt.Printf("Supplier baru dibuat: %d %v\n", len(rep.SuppliersCreated), rep.SuppliersCreated)
	fmt.Printf("Kandang baru dibuat : %d %v\n", len(rep.PensCreated), rep.PensCreated)
	fmt.Printf("Blok baru dibuat    : %d (kapasitas provisional = 1 ekor, PERIKSA & PERBAIKI di web setelah commit)\n", len(rep.BlocksCreated))
	for _, s := range rep.BlocksCreated {
		fmt.Println("  -", s)
	}
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_IMPORT_REAL=yes untuk benar-benar menulis.")
	}
	return 0
}
