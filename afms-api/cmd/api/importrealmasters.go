package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealMasters: `api import-real-masters [--commit]` — obat (item stok + Master Obat) dan Jenis Hewan & Harga dari
// data-real/staging/medicines.csv + animal-types.csv. Bawaan PRATINJAU; "--commit" + AFMS_CONFIRM_IMPORT_REAL=yes baru menulis.
// Wajib AFMS_IMPORT_FARM_ID, AFMS_IMPORT_ACTOR_EMAIL. Hanya menambah; aman diulang.
func runImportRealMasters(cfg config.Config) int {
	farmID, actor := os.Getenv("AFMS_IMPORT_FARM_ID"), os.Getenv("AFMS_IMPORT_ACTOR_EMAIL")
	if farmID == "" || actor == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID dan AFMS_IMPORT_ACTOR_EMAIL wajib diisi (id farm tujuan + email akun yang dicatat di audit).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-masters --commit menulis data nyata ke farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	medPath := envOr("AFMS_IMPORT_MEDICINES_CSV", "data-real/staging/medicines.csv")
	meds, err := app.ParseImportRealMedicinesCSV(medPath)
	if err != nil {
		slog.Error("gagal membaca CSV obat", "path", medPath, "err", err)
		return 1
	}
	animalPath := envOr("AFMS_IMPORT_ANIMAL_TYPES_CSV", "data-real/staging/animal-types.csv")
	animals, err := app.ParseImportRealAnimalTypesCSV(animalPath)
	if err != nil {
		slog.Error("gagal membaca CSV jenis hewan", "path", animalPath, "err", err)
		return 1
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.ImportRealMasters(ctx, a.DB, farmID, actor, meds, animals, commit)
	if err != nil {
		slog.Error("import-real-masters gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-masters — %s ===\n", mode)
	if rep.CategoryCreated != "" {
		fmt.Println("Kategori Persediaan dibuat:", rep.CategoryCreated)
	}
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	list("Item stok obat ditambah (stok 0)", rep.ItemsCreated)
	list("Item stok sudah ada (tidak diubah)", rep.ItemsExisting)
	list("Master Obat ditambah", rep.MedicinesCreated)
	list("Master Obat sudah ada (tidak diubah)", rep.MedicinesExist)
	list("Jenis Hewan & Harga ditambah", rep.PricesCreated)
	list("Jenis Hewan & Harga sudah ada (harga tidak diubah)", rep.PricesExist)
	list("Perlu dicek", rep.Warnings)
	if len(rep.ItemsCreated) > 0 {
		fmt.Println("Catatan: item baru berstok 0, jadi tampil Habis di Beranda dan Stok & Persediaan sampai stoknya diisi. Obatnya tetap bisa dipilih di Kesehatan.")
	}
	return 0
}
