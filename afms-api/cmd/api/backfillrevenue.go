package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runBackfillRevenue: `api backfill-revenue [--commit]` — memposting Pendapatan untuk invoice yang belum punya
// baris Pendapatan (invoice hasil `import-real-sales`). Bawaan pratinjau; AFMS_IMPORT_FARM_ID wajib;
// "--commit" + AFMS_CONFIRM_BACKFILL=yes baru menulis. Aman diulang (idempoten per invoice).
func runBackfillRevenue(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID kosong — isi dengan id farm tujuan.")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_BACKFILL") != "yes" {
		fmt.Fprintln(os.Stderr, "backfill-revenue --commit menulis Pendapatan ke farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_BACKFILL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.BackfillRevenue(ctx, a.DB, farmID, commit)
	if err != nil {
		slog.Error("backfill-revenue gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (belum menulis apa pun)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== backfill-revenue — %s ===\n", mode)
	fmt.Printf("Invoice tanpa Pendapatan : %d\n", rep.Missing)
	if rep.Committed {
		fmt.Printf("Pendapatan diposting     : %d\n", rep.Posted)
	}
	for _, m := range rep.Months {
		fmt.Printf("  %s : Rp %d\n", m, rep.MonthTotals[m])
	}
	fmt.Printf("Dilewati                 : %d\n", len(rep.Skipped))
	for _, s := range rep.Skipped {
		fmt.Println("  -", s)
	}
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_BACKFILL=yes untuk menulis.")
	}
	return 0
}
