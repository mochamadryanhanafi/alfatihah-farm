package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealPlace: `api import-real-place [--commit]` — bagi ternak yang belum punya blok ke blok kandangnya menurut jumlah di
// data-real/staging/placements-bondowoso.csv (eartag dipilih sembarang, ditandai sementara). Bawaan PRATINJAU; "--commit" +
// AFMS_CONFIRM_IMPORT_REAL=yes baru menulis. Wajib AFMS_IMPORT_FARM_ID & AFMS_IMPORT_ACTOR_EMAIL. Aman diulang.
func runImportRealPlace(cfg config.Config) int {
	farmID, actor := os.Getenv("AFMS_IMPORT_FARM_ID"), os.Getenv("AFMS_IMPORT_ACTOR_EMAIL")
	if farmID == "" || actor == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID dan AFMS_IMPORT_ACTOR_EMAIL wajib diisi.")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-place --commit menempatkan ternak nyata di farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	path := envOr("AFMS_IMPORT_PLACE_CSV", "data-real/staging/placements-bondowoso.csv")
	rows, err := app.ParseImportRealPlaceCSV(path)
	if err != nil {
		slog.Error("gagal membaca CSV pembagian blok", "path", path, "err", err)
		return 1
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.ImportRealPlace(ctx, a.DB, farmID, actor, rows, commit)
	if err != nil {
		slog.Error("import-real-place gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-place — %s ===\n", mode)
	fmt.Printf("Tanggal mutasi: %s · ternak ditempatkan: %d\n", rep.Date, rep.Placed)
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	list("Blok", rep.Blocks)
	list("Kurang ternak", rep.Short)
	list("Ditahan (tidak ditempatkan)", rep.Held)
	list("Sisa tanpa blok", rep.Unplaced)
	fmt.Println("Catatan: dibagi menurut jumlah saja; eartag di tiap blok belum dicocokkan dengan kondisi kandang.")
	return 0
}
