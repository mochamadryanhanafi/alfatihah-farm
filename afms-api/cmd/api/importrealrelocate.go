package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sort"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealRelocate: `api import-real-relocate [--commit]` — pindahkan ternak aktif sesuai padanan blok di
// data-real/staging/relocate.csv lewat dokumen MUTASI bertanggal hari ini. Bawaan PRATINJAU; "--commit" +
// AFMS_CONFIRM_IMPORT_REAL=yes baru menulis. Wajib AFMS_IMPORT_FARM_ID & AFMS_IMPORT_ACTOR_EMAIL. Aman diulang.
func runImportRealRelocate(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	actor := os.Getenv("AFMS_IMPORT_ACTOR_EMAIL")
	if farmID == "" || actor == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID dan AFMS_IMPORT_ACTOR_EMAIL wajib diisi.")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-relocate --commit memindahkan ternak nyata di farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	path := envOr("AFMS_IMPORT_RELOCATE_CSV", "data-real/staging/relocate.csv")
	rows, err := app.ParseImportRealRelocateCSV(path)
	if err != nil {
		slog.Error("gagal membaca CSV padanan blok", "path", path, "err", err)
		return 1
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.ImportRealRelocate(ctx, a.DB, farmID, actor, rows, commit)
	if err != nil {
		slog.Error("import-real-relocate gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-relocate — %s ===\n", mode)
	fmt.Printf("Tanggal mutasi: %s · ternak dipindah: %d · dokumen mutasi: %d\n", rep.Date, rep.Moved, len(rep.Transfers))
	dests := make([]string, 0, len(rep.DestTotals))
	for k := range rep.DestTotals {
		dests = append(dests, k)
	}
	sort.Strings(dests)
	for _, k := range dests {
		fmt.Printf("  %s: +%d ekor\n", k, rep.DestTotals[k])
	}
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	list("Mutasi", rep.Transfers)
	list("Dipecah ke blok lain (melebihi kapasitas)", rep.Overflow)
	list("Ditahan di tempat (tidak dimutasi)", rep.Held)
	list("Tidak dipindah", rep.NotMoved)
	list("Masih di kandang asal (di luar padanan)", rep.LeftInPen)
	return 0
}
