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

// runImportRealBlocks: `api import-real-blocks [--commit]` — blok & kapasitas kandang dari
// data-real/staging/blocks.csv. Bawaan PRATINJAU; "--commit" + AFMS_CONFIRM_IMPORT_REAL=yes baru menulis.
// Wajib AFMS_IMPORT_FARM_ID. Aman diulang.
func runImportRealBlocks(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID wajib diisi (id farm tujuan).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-blocks --commit menulis data nyata ke farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	path := envOr("AFMS_IMPORT_BLOCKS_CSV", "data-real/staging/blocks.csv")
	rows, err := app.ParseImportRealBlocksCSV(path)
	if err != nil {
		slog.Error("gagal membaca CSV blok", "path", path, "err", err)
		return 1
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.ImportRealBlocks(ctx, a.DB, farmID, rows, commit)
	if err != nil {
		slog.Error("import-real-blocks gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-blocks — %s ===\n", mode)
	fmt.Printf("Blok di CSV: %d · dibuat %d · kapasitas diubah %d · sudah sesuai %d · konflik %d\n",
		rep.Total, len(rep.BlocksCreated), len(rep.Updated), rep.Unchanged, len(rep.Conflicts))
	pens := make([]string, 0, len(rep.PenCapacity))
	for p := range rep.PenCapacity {
		pens = append(pens, p)
	}
	sort.Strings(pens)
	for _, p := range pens {
		fmt.Printf("  %s: kapasitas total %d ekor\n", p, rep.PenCapacity[p])
	}
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	list("Kandang dibuat", rep.PensCreated)
	list("Blok dibuat", rep.BlocksCreated)
	list("Kapasitas diubah", rep.Updated)
	list("Konflik (tidak diubah)", rep.Conflicts)
	list("Blok nonaktif (kapasitas tetap diselaraskan)", rep.Inactive)
	fmt.Println("Kandang/blok di luar CSV (mis. Kandang 3, Kandang Bondowoso) tidak diubah.")
	return 0
}
