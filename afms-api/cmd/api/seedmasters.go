package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runSeedMasters: `api seed-masters [--commit]` — isi awal master data (Jenis Kegiatan Kesehatan, Penyakit, Penyebab Kematian,
// Kategori Persediaan, Shift, Kategori Biaya/Pendapatan, Produk nonaktif). Bawaan PRATINJAU (dijalankan lalu dibatalkan).
// Wajib: AFMS_IMPORT_FARM_ID, AFMS_IMPORT_ACTOR_EMAIL. "--commit" + AFMS_CONFIRM_SEED_MASTERS=yes baru menulis.
// Hanya menambah nama yang belum ada; aman diulang.
func runSeedMasters(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	actor := os.Getenv("AFMS_IMPORT_ACTOR_EMAIL")
	if farmID == "" || actor == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID dan AFMS_IMPORT_ACTOR_EMAIL wajib diisi (id farm tujuan + email akun yang dicatat di audit).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_SEED_MASTERS") != "yes" {
		fmt.Fprintln(os.Stderr, "seed-masters --commit menulis master data ke farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_SEED_MASTERS=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.SeedMasters(ctx, a.DB, farmID, actor, commit)
	if err != nil {
		slog.Error("seed-masters gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== seed-masters — %s ===\n", mode)
	total := 0
	for _, s := range rep.Sections {
		fmt.Printf("%s: sudah ada %d · ditambah %d\n", s.Label, s.Existing, len(s.Added))
		if s.Note != "" {
			fmt.Printf("  (%s)\n", s.Note)
		}
		for _, n := range s.Added {
			fmt.Println("  +", n)
		}
		total += len(s.Added)
	}
	fmt.Println("Sengaja TIDAK diisi (lengkapi di Master Data):")
	for _, s := range rep.NotSeeded {
		fmt.Printf("  - %s (sudah ada %d): %s\n", s.Label, s.Existing, s.Reason)
	}
	fmt.Printf("Total butir baru: %d\n", total)
	return 0
}
