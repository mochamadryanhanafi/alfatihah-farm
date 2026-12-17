package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealBirths: `api import-real-births [--commit]` — tanggal lahir & induk cempe dari
// data-real/staging/births.csv. Tidak membuat ternak baru. Bawaan PRATINJAU; "--commit" +
// AFMS_CONFIRM_IMPORT_REAL=yes baru menulis. Wajib AFMS_IMPORT_FARM_ID. Aman diulang.
func runImportRealBirths(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID wajib diisi (id farm tujuan).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-births --commit menulis data nyata ke farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	path := envOr("AFMS_IMPORT_BIRTHS_CSV", "data-real/staging/births.csv")
	rows, err := app.ParseImportRealBirthsCSV(path)
	if err != nil {
		slog.Error("gagal membaca CSV kelahiran", "path", path, "err", err)
		return 1
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.ImportRealBirths(ctx, a.DB, farmID, rows, commit)
	if err != nil {
		slog.Error("import-real-births gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-births — %s ===\n", mode)
	fmt.Printf("Kelahiran: %d baris CSV · tanggal lahir diisi %d (induk ditautkan %d) · sudah ada %d\n",
		rep.Total, rep.Updated, rep.DamLinked, rep.Existing)
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	list("Dicocokkan lewat eartag lama", rep.AliasUsed)
	list("Induk tidak ada di aplikasi (tanggal lahir tetap diisi)", rep.DamNotFound)
	list("Induk tidak ditautkan", rep.DamConflicts)
	list("Dilewati", rep.Skipped)
	fmt.Printf("Ternak yang tanggal lahirnya sudah diisi di luar impor ini: %d\n", rep.ManualBirthDate)
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_IMPORT_REAL=yes untuk menulis.")
	}
	return 0
}
